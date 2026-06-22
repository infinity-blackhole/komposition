{{- define "komposition.labels" -}}
app.kubernetes.io/name: {{ include "komposition.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
app.kubernetes.io/part-of: komposition
helm.sh/chart: {{ include "komposition.chart" . }}
{{- end -}}

{{- define "komposition.selectorLabels" -}}
app.kubernetes.io/name: {{ include "komposition.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
control-plane: controller-manager
{{- end -}}

{{- define "komposition.name" -}}
{{- default .Release.Name .Values.nameOverride | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{- define "komposition.fullname" -}}
{{- if .Values.fullnameOverride -}}
{{- .Values.fullnameOverride | trunc 63 | trimSuffix "-" -}}
{{- else -}}
{{- $name := default .Release.Name .Values.nameOverride -}}
{{- if contains $name .Release.Name -}}
{{- .Release.Name | trunc 63 | trimSuffix "-" -}}
{{- else -}}
{{- printf "%s-%s" .Release.Name $name | trunc 63 | trimSuffix "-" -}}
{{- end -}}
{{- end -}}
{{- end -}}

{{- define "komposition.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{- define "komposition.serviceAccountName" -}}
{{- if .Values.serviceAccount -}}
{{- default .Release.Name .Values.serviceAccount.name -}}
{{- else -}}
{{- include "komposition.fullname" . -}}
{{- end -}}
{{- end -}}
