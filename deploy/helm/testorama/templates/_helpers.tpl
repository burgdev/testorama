{{/* The standard helpers, without the override values: the chart's
values are the handbook's, and a name override would desync the
Service's selector from the Deployment's labels no operator expects. */}}

{{/* The chart's name: testorama. */}}
{{- define "testorama.name" -}}
{{- .Chart.Name | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/* The object name: the release name when it already names the chart,
release-chart otherwise (a release named testorama renders testorama). */}}
{{- define "testorama.fullname" -}}
{{- $name := .Chart.Name }}
{{- if contains $name .Release.Name }}
{{- .Release.Name | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- printf "%s-%s" .Release.Name $name | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- end }}

{{/* The chart label: name-version, `+` folded to `_`. */}}
{{- define "testorama.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/* The selector labels — the Deployment's immutable selector and the
Service's, the Ingress's and the PDB's match. */}}
{{- define "testorama.selectorLabels" -}}
app.kubernetes.io/name: {{ include "testorama.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{/* The recommended labels, plus app.kubernetes.io/version at the
chart's appVersion (the release tag). */}}
{{- define "testorama.labels" -}}
helm.sh/chart: {{ include "testorama.chart" . }}
{{ include "testorama.selectorLabels" . }}
{{- if .Chart.AppVersion }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
{{- end }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{/* The image reference: tag empty means the chart's appVersion — a
default install always pulls a tag that exists at a release. */}}
{{- define "testorama.image" -}}
{{ .Values.image.repository }}:{{ default .Chart.AppVersion .Values.image.tag }}
{{- end }}
