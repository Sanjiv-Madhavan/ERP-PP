package models

type BOMComponentsRequest struct {
	Plant         string   `json:"plant"`
	MaterialCodes []string `json:"material_codes"`
}
