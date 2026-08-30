package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/go-github/v60/github"
	"golang.org/x/oauth2"
)

// CreateRepoAndPush creates a private repository and commits all generated infrastructure files
func CreateRepoAndPush(appName, manifestYAML, ciYAML, terraformYAML, argoYAML, token string) (string, error) {
	ctx := context.Background()
	ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: token})
	tc := oauth2.NewClient(ctx, ts)
	client := github.NewClient(tc)

	// 1. Create a new private repository
	repo := &github.Repository{
		Name:    github.String(appName),
		Private: github.Bool(true),
	}
	
	createdRepo, _, err := client.Repositories.Create(ctx, "", repo)
	if err != nil {
		return "", fmt.Errorf("failed to create repo: %v", err)
	}

	// Pause briefly to ensure GitHub backend initializes the empty repo before committing
	time.Sleep(2 * time.Second)

	// Helper function to commit files
	commitFile := func(path, message, content string) error {
		opts := &github.RepositoryContentFileOptions{
			Message: github.String(message),
			Content: []byte(content),
			Branch:  github.String("main"),
		}
		_, _, err := client.Repositories.CreateFile(ctx, *createdRepo.Owner.Login, *createdRepo.Name, path, opts)
		return err
	}

	// 2. Commit Core Files
	if err := commitFile("k8s/deployment.yaml", "feat: add k8s deployment", manifestYAML); err != nil {
		return "", fmt.Errorf("k8s commit failed: %v", err)
	}
	
	if err := commitFile(".github/workflows/build.yml", "ci: add GitHub Actions", ciYAML); err != nil {
		return "", fmt.Errorf("ci commit failed: %v", err)
	}

	// 3. Conditionally Commit Terraform File
	if terraformYAML != "" {
		if err := commitFile("terraform/main.tf", "infra: add Azure Postgres Terraform", terraformYAML); err != nil {
			return "", fmt.Errorf("terraform commit failed: %v", err)
		}
	}

	// 4. Commit Argo CD Application
	if err := commitFile("argocd/application.yaml", "gitops: add Argo CD sync manifest", argoYAML); err != nil {
		return "", fmt.Errorf("argo commit failed: %v", err)
	}

	return *createdRepo.HTMLURL, nil
}