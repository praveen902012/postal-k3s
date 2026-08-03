{{- define "email-service-controller.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{- define "email-service-controller.fullname" -}}
{{- printf "%s-%s" .Release.Name (include "email-service-controller.name" .) | trunc 63 | trimSuffix "-" -}}
{{- end -}}
