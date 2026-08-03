{{- define "controller.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{- define "controller.fullname" -}}
{{- printf "%s-%s" .Release.Name (include "controller.name" .) | trunc 63 | trimSuffix "-" -}}
{{- end -}}
