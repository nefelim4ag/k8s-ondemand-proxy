{{- if .Values.pdb.enabled }}
{{- with .Values.pdb }}
apiVersion: policy/v1
kind: PodDisruptionBudget
metadata:
  name: {{ $.Release.Name }}
  labels:
    app: {{ $.Release.Name }}
spec:
  selector:
    matchLabels:
      app: {{ $.Release.Name }}
  minAvailable: {{ .minAvailable }}
{{- end }}
{{- end }}
{{- if (.Values.config.guard).enabled }}
---
# The proxy labels itself while it has connections, clients can't reconnect
apiVersion: policy/v1
kind: PodDisruptionBudget
metadata:
  name: {{ .Release.Name }}-guard
  labels:
    app: {{ .Release.Name }}
spec:
  selector:
    matchLabels:
      app: {{ .Release.Name }}
      k8s-ondemand-proxy/busy: "true"
  maxUnavailable: 0
  unhealthyPodEvictionPolicy: AlwaysAllow
{{- end }}
