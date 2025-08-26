{{/* vim: set filetype=mustache: */}}
{{/*
Expand the name of the chart.
*/}}
{{- define "erp.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{/*
Common labels
*/}}
{{- define "erp.labels" -}}
app.kubernetes.io/name: {{ include "erp.name" . }}
{{- if .Chart.AppVersion }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
{{- end }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
team: ERP

{{- end -}}

{{/*
Selector labels
*/}}
{{- define "erp.selectorLabels" -}}
app: {{ include "erp.name" . }}
{{- end -}}