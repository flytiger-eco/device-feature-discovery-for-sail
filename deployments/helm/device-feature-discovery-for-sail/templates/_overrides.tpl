{{- define "device-feature-discovery-for-sail.overrides" -}}
{{- $items := list -}}
{{- range $name, $key := .Values.labels.overrides -}}
{{- $items = append $items (printf "%s=%s" $name $key) -}}
{{- end -}}
{{- join "," $items -}}
{{- end -}}
