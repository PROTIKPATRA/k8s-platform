package generator

import (
	"bytes"
	"text/template"
)

// AppConfig holds the data needed to render the manifests
type AppConfig struct {
	AppName  string
	Replicas int
	Language string
}

const deployTemplate = `apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{.AppName}}
  labels:
    app: {{.AppName}}
    language: {{.Language}}
spec:
  replicas: {{.Replicas}}
  selector:
    matchLabels:
      app: {{.AppName}}
  template:
    metadata:
      labels:
        app: {{.AppName}}
    spec:
      containers:
      - name: {{.AppName}}
        image: internal-registry/{{.AppName}}:latest
        ports:
        - containerPort: 8080
`

// GenerateDeployment renders the Kubernetes Deployment YAML
func GenerateDeployment(config AppConfig) (string, error) {
	tmpl, err := template.New("deployment").Parse(deployTemplate)
	if err != nil {
		return "", err
	}
	
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, config); err != nil {
		return "", err
	}
	
	return buf.String(), nil
}