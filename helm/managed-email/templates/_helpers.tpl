{{- define "managed-email.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{- define "managed-email.fullname" -}}
{{- printf "%s-%s" .Release.Name (include "managed-email.name" .) | trunc 63 | trimSuffix "-" -}}
{{- end -}}
