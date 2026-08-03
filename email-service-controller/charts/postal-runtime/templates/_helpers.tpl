{{- define "postal-runtime.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{- define "postal-runtime.fullname" -}}
{{- printf "%s-%s" .Release.Name (include "postal-runtime.name" .) | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{- define "postal-runtime.labels" -}}
app.kubernetes.io/name: {{ include "postal-runtime.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
app.kubernetes.io/part-of: managed-email-platform
helm.sh/chart: {{ .Chart.Name }}-{{ .Chart.Version | replace "+" "_" }}
{{- end -}}

{{- define "postal-runtime.selectorLabels" -}}
app.kubernetes.io/name: {{ include "postal-runtime.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end -}}

{{- define "postal-runtime.databaseHost" -}}
{{- if .Values.mariadb.enabled -}}
{{ include "postal-runtime.fullname" . }}-mariadb
{{- else -}}
{{ required "externalDatabase.host is required when mariadb.enabled=false" .Values.externalDatabase.host }}
{{- end -}}
{{- end -}}

{{- define "postal-runtime.databasePasswordSecret" -}}
{{- if .Values.externalDatabase.existingSecret -}}
{{ .Values.externalDatabase.existingSecret }}
{{- else -}}
{{ .Values.postal.secrets.database }}
{{- end -}}
{{- end -}}

{{- define "postal-runtime.rabbitmqHost" -}}
{{- if .Values.rabbitmq.enabled -}}
{{ include "postal-runtime.fullname" . }}-rabbitmq
{{- else -}}
{{ required "externalRabbitMQ.host is required when rabbitmq.enabled=false" .Values.externalRabbitMQ.host }}
{{- end -}}
{{- end -}}

{{- define "postal-runtime.rabbitmqPasswordSecret" -}}
{{- if .Values.externalRabbitMQ.existingSecret -}}
{{ .Values.externalRabbitMQ.existingSecret }}
{{- else -}}
{{ .Values.postal.secrets.rabbitmq }}
{{- end -}}
{{- end -}}
