package generator

import (
	"bytes"
	"text/template"
)

const ciTemplate = `name: Build and Package

on:
  push:
    branches: [ "main" ]

jobs:
  build:
    runs-on: ubuntu-latest
    permissions:
      contents: read
      packages: write

    steps:
    - name: Checkout repository
      uses: actions/checkout@v4

    - name: Set up Docker Buildx
      uses: docker/setup-buildx-action@v3

    - name: Log in to the Container registry
      uses: docker/login-action@v3
      with:
        registry: ghcr.io
        username: ${{"{{"}} github.actor {{"}}"}}
        password: ${{"{{"}} secrets.GITHUB_TOKEN {{"}}"}}

    - name: Build and push Docker image
      uses: docker/build-push-action@v5
      with:
        context: .
        push: true
        tags: ghcr.io/${{"{{"}} github.repository {{"}}"}}:latest
`

// GenerateCIWorkflow renders the GitHub Actions YAML
func GenerateCIWorkflow(config AppConfig) (string, error) {
	tmpl, err := template.New("ci").Parse(ciTemplate)
	if err != nil {
		return "", err
	}
	
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, config); err != nil {
		return "", err
	}
	
	return buf.String(), nil
}