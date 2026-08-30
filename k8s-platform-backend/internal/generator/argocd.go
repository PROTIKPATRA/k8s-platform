package generator

import (
	"bytes"
	"text/template"
)

const argocdTemplate = `apiVersion: argoproj.io/v1alpha1
kind: Application
metadata:
  name: {{.AppName}}
  namespace: argocd
spec:
  project: default
  source:
    repoURL: 'https://github.com/YOUR_GITHUB_USERNAME/{{.AppName}}.git'
    targetRevision: HEAD
    path: k8s
  destination:
    server: 'https://kubernetes.default.svc'
    namespace: default
  syncPolicy:
    automated:
      prune: true
      selfHeal: true
`

// GenerateArgoCD renders the Argo CD Application manifest
func GenerateArgoCD(config AppConfig) (string, error) {
	tmpl, err := template.New("argocd").Parse(argocdTemplate)
	if err != nil {
		return "", err
	}
	
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, config); err != nil {
		return "", err
	}
	
	return buf.String(), nil
}