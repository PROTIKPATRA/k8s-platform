package handlers

import (
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"k8s-platform/internal/generator"
	"k8s-platform/internal/service"
)

type CreateAppRequest struct {
	AppName     string `json:"appName" binding:"required"`
	Language    string `json:"language" binding:"required"`
	Environment string `json:"environment" binding:"required"`
	Replicas    int    `json:"replicas" binding:"required,min=1,max=10"`
	Database    bool   `json:"database"`
}

func CreateApplication(c *gin.Context) {
	var req CreateAppRequest
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	// 1. Map request data to the generator config
	config := generator.AppConfig{
		AppName:  req.AppName,
		Replicas: req.Replicas,
		Language: req.Language,
	}

	// 2. Generate Kubernetes and CI Manifests
	manifestYAML, err := generator.GenerateDeployment(config)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate k8s manifests"})
		return
	}

	ciYAML, err := generator.GenerateCIWorkflow(config)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate CI pipeline"})
		return
	}

	// 3. Conditionally generate Terraform for Database
	var terraformYAML string
	if req.Database {
		terraformYAML, err = generator.GenerateTerraform(config)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate Terraform"})
			return
		}
	}

	// 4. Generate Argo CD Manifest
	argoYAML, err := generator.GenerateArgoCD(config)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate Argo CD manifest"})
		return
	}

	// 5. Retrieve GitHub Token
	githubToken := os.Getenv("GITHUB_TOKEN")
	if githubToken == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "GITHUB_TOKEN environment variable is not set"})
		return
	}

	// 6. Push all generated assets to GitHub
	repoUrl, err := service.CreateRepoAndPush(req.AppName, manifestYAML, ciYAML, terraformYAML, argoYAML, githubToken)
	if err != nil {
		// Handle repository name collision smoothly
		if strings.Contains(err.Error(), "already exists") {
			c.JSON(http.StatusConflict, gin.H{"error": "An application with this name already exists. Please choose a unique name."})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 7. Return success response to the Angular frontend
	c.JSON(http.StatusCreated, gin.H{
		"repoUrl": repoUrl,
	})
}