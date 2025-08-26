package schedule

// internal/schedule/schedule.go

import (
	"time"
)

// Schedule is the computed plan for a single proposal.
// StartDate / FinishDate are returned as UTC-midnight timestamps that
// represent calendar dates in the plant's timezone (see PlantClock docs).
type Schedule struct {
	StartDate   time.Time // UTC midnight of the plant-local start calendar day
	FinishDate  time.Time // UTC midnight of the plant-local available (finish) calendar day
	IsForwarded bool      // true if the backward-computed start crossed the time fence and was pushed forward
	IsLate      bool      // true if the available date is after the requested need-by date
}

// PlantClock encapsulates calendar-day math in a plant's timezone.
// All internal arithmetic is done in the plant's location; outputs are
// normalized to UTC midnight of the same Y-M-D so DB ::date casts are stable.
type PlantClock struct {
	loc *time.Location
}

// NewPlantClock loads the plant timezone (e.g., "Europe/London").
func NewPlantClock(plantTZ string) (*PlantClock, error) {
	loc, err := time.LoadLocation(plantTZ)
	if err != nil {
		return nil, err
	}
	return &PlantClock{loc: loc}, nil
}

// ExternalInput defines the parameters to schedule a PURCHASE_REQ (external buy).
type ExternalInput struct {
	ReqDate         time.Time // desired available (need-by) calendar date (any zone); treated as plant-local date
	GRDays          int       // goods-receipt buffer (days)
	PlannedDelivery int       // vendor delivery lead time (days)
	PurchProcDays   int       // purchasing admin lead time (days)
	TimeFenceDays   int       // freeze horizon length (days from local "today")
	TodayUTC        time.Time // current instant in UTC (used to compute fence in plant local)
}

// InhouseInput defines the parameters to schedule a PLANNED_ORDER (in-house make).
type InhouseInput struct {
	ReqDate         time.Time // desired available (need-by) calendar date (any zone); treated as plant-local date
	GRDays          int       // goods-receipt buffer (days)
	TotalLeadDays   int       // routing total lead time (days), or mp.inhouse_days
	FloatBeforeDays int       // float before (days)
	FloatAfterDays  int       // float after (days)
	TimeFenceDays   int       // freeze horizon length (days from local "today")
	TodayUTC        time.Time // current instant in UTC
}

// ScheduleExternal computes start/finish for external procurement.
// Algorithm: backward (ideal) → fence clamp → forward recompute → flags.
func (pc *PlantClock) ScheduleExternal(in ExternalInput) Schedule {
	// Normalize inputs
	reqLocal := pc.localMidnight(in.ReqDate)
	gr := clampNonNeg(in.GRDays)
	pld := clampNonNeg(in.PlannedDelivery)
	ppd := clampNonNeg(in.PurchProcDays)

	// Backward pass (ideal)
	finishBeforeGR := pc.addDaysLocal(reqLocal, -gr)
	startBack := pc.addDaysLocal(finishBeforeGR, -(pld + ppd))

	// Time fence
	fence := pc.fenceStartLocal(in.TodayUTC, in.TimeFenceDays)
	startLocal := startBack
	isFwd := false
	if startLocal.Before(fence) {
		startLocal = fence
		isFwd = true
	}

	// Forward recompute
	finishBeforeGR2 := pc.addDaysLocal(startLocal, ppd+pld)
	availLocal := pc.addDaysLocal(finishBeforeGR2, gr)

	// Lateness
	isLate := availLocal.After(reqLocal)

	return Schedule{
		StartDate:   pc.toUTCDate(startLocal),
		FinishDate:  pc.toUTCDate(availLocal),
		IsForwarded: isFwd,
		IsLate:      isLate,
	}
}

// ScheduleInhouse computes start/finish for in-house manufacturing.
// Algorithm: backward (ideal) → fence clamp → forward recompute → flags.
func (pc *PlantClock) ScheduleInhouse(in InhouseInput) Schedule {
	// Normalize inputs
	reqLocal := pc.localMidnight(in.ReqDate)
	gr := clampNonNeg(in.GRDays)
	lead := clampNonNeg(in.TotalLeadDays)
	fb := clampNonNeg(in.FloatBeforeDays)
	fa := clampNonNeg(in.FloatAfterDays)

	// Backward pass (ideal)
	finishBeforeGR := pc.addDaysLocal(reqLocal, -gr)
	startBack := pc.addDaysLocal(finishBeforeGR, -(fb + lead))

	// Time fence
	fence := pc.fenceStartLocal(in.TodayUTC, in.TimeFenceDays)
	startLocal := startBack
	isFwd := false
	if startLocal.Before(fence) {
		startLocal = fence
		isFwd = true
	}

	// Forward recompute
	finishBeforeGR2 := pc.addDaysLocal(startLocal, fb+lead+fa)
	availLocal := pc.addDaysLocal(finishBeforeGR2, gr)

	// Lateness
	isLate := availLocal.After(reqLocal)

	return Schedule{
		StartDate:   pc.toUTCDate(startLocal),
		FinishDate:  pc.toUTCDate(availLocal),
		IsForwarded: isFwd,
		IsLate:      isLate,
	}
}

// --------- helpers (time & calendar) ---------

// localMidnight returns the plant-local midnight of the same Y-M-D as t (interpreting t in the plant zone).
func (pc *PlantClock) localMidnight(t time.Time) time.Time {
	lt := t.In(pc.loc)
	y, m, d := lt.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, pc.loc)
}

// addDaysLocal adds whole calendar days in the plant timezone.
func (pc *PlantClock) addDaysLocal(localDate time.Time, days int) time.Time {
	// localDate is expected to already be in pc.loc at midnight
	return localDate.AddDate(0, 0, days)
}

// fenceStartLocal = plant-local "today" (from TodayUTC) at midnight + TimeFenceDays.
func (pc *PlantClock) fenceStartLocal(todayUTC time.Time, timeFenceDays int) time.Time {
	localToday := pc.localMidnight(todayUTC)
	return pc.addDaysLocal(localToday, clampNonNeg(timeFenceDays))
}

// toUTCDate converts a plant-local date to UTC-midnight with the same Y-M-D.
// This stabilizes DB ::date casts regardless of server/session timezones.
func (pc *PlantClock) toUTCDate(localDate time.Time) time.Time {
	y, m, d := localDate.In(pc.loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func clampNonNeg(n int) int {
	if n < 0 {
		return 0
	}
	return n
}
