{{- define "device-feature-discovery-for-sail.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{- define "device-feature-discovery-for-sail.fullname" -}}
{{- if .Values.fullnameOverride -}}
{{- .Values.fullnameOverride | trunc 63 | trimSuffix "-" -}}
{{- else -}}
{{- printf "%s" (include "device-feature-discovery-for-sail.name" .) | trunc 63 | trimSuffix "-" -}}
{{- end -}}
{{- end -}}
{{- define "device-feature-discovery-for-sail.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{- define "device-feature-discovery-for-sail.labels" -}}
helm.sh/chart: {{ include "device-feature-discovery-for-sail.chart" . }}
app.kubernetes.io/name: {{ include "device-feature-discovery-for-sail.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end -}}

{{- define "device-feature-discovery-for-sail.selectorLabels" -}}
app.kubernetes.io/name: {{ include "device-feature-discovery-for-sail.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end -}}

{{- define "device-feature-discovery-for-sail.serviceAccountName" -}}
{{- if .Values.serviceAccount.create -}}
{{- default (include "device-feature-discovery-for-sail.fullname" .) .Values.serviceAccount.name -}}
{{- else -}}
{{- default "default" .Values.serviceAccount.name -}}
{{- end -}}
{{- end -}}
