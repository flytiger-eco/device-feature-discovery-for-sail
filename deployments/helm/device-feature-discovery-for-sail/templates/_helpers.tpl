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

{{/*
Stack-level node placement contract.

An umbrella chart may set global.nodeSelector (map) and
global.nodeAffinity.matchExpressions (list); Helm propagates them to every
subchart as .Values.global. Final placement = global ∧ local: globals merge
in and local values win key conflicts. ignoreGlobalNodePlacement=true opts the
component out of the globals entirely.
*/}}

{{- define "device-feature-discovery-for-sail.stackNodeSelector" -}}
{{- $local := .Values.nodeSelector | default dict -}}
{{- $global := dict -}}
{{- if and (not .Values.ignoreGlobalNodePlacement) .Values.global -}}
{{- $global = .Values.global.nodeSelector | default dict -}}
{{- end -}}
{{- $merged := mergeOverwrite (deepCopy $global) $local -}}
{{- if $merged }}{{ toYaml $merged }}{{ end -}}
{{- end -}}

{{/*
stackAffinity renders the complete pod affinity value: the chart's local
`affinity` knob with any global matchExpressions appended into every rendered
nodeSelectorTerm. When no local terms exist and globals provide expressions,
a single term is created from them.
*/}}
{{- define "device-feature-discovery-for-sail.stackAffinity" -}}
{{- $exprs := list -}}
{{- if and (not .Values.ignoreGlobalNodePlacement) .Values.global .Values.global.nodeAffinity -}}
{{- $exprs = .Values.global.nodeAffinity.matchExpressions | default list -}}
{{- end -}}
{{- $local := .Values.affinity | default dict | deepCopy -}}
{{- if $exprs -}}
{{- $terms := dig "nodeAffinity" "requiredDuringSchedulingIgnoredDuringExecution" "nodeSelectorTerms" list $local -}}
{{- if $terms -}}
{{- range $term := $terms -}}
{{- $_ := set $term "matchExpressions" (concat ($term.matchExpressions | default list) $exprs) -}}
{{- end -}}
{{- else -}}
{{- $local = dict "nodeAffinity" (dict "requiredDuringSchedulingIgnoredDuringExecution" (dict "nodeSelectorTerms" (list (dict "matchExpressions" $exprs)))) -}}
{{- end -}}
{{- end -}}
{{- if $local }}{{ toYaml $local }}{{ end -}}
{{- end -}}
