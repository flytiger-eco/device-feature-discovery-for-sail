{{- define "ppu-feature-discovery.overrides" -}}
{{- $items := list -}}
{{- range $name, $key := .Values.labels.overrides -}}
{{- $items = append $items (printf "%s=%s" $name $key) -}}
{{- end -}}
{{- join "," $items -}}
{{- end -}}
