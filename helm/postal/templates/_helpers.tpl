{{- define "postal.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{- define "postal.fullname" -}}
{{- printf "%s-%s" .Release.Name (include "postal.name" .) | trunc 63 | trimSuffix "-" -}}
{{- end -}}
