{{- define "monitoring.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{- define "monitoring.fullname" -}}
{{- printf "%s-%s" .Release.Name (include "monitoring.name" .) | trunc 63 | trimSuffix "-" -}}
{{- end -}}
