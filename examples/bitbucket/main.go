package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/fit-o-matic/fit-commons-go/bitbucket"
	"github.com/fit-o-matic/fit-commons-go/httpc"
)

func main() {
	baseURL := os.Getenv("BITBUCKET_URL")
	token := os.Getenv("BITBUCKET_TOKEN")
	projectKey := os.Getenv("BITBUCKET_PROJECT")

	if baseURL == "" || token == "" || projectKey == "" {
		log.Fatal("Set BITBUCKET_URL, BITBUCKET_TOKEN, and BITBUCKET_PROJECT environment variables")
	}

	client := bitbucket.New(
		baseURL,
		bitbucket.WithCredentials(httpc.StaticToken(token)),
	)

	// List projects
	projects, err := client.ListProjects(context.Background(), nil)
	if err != nil {
		log.Fatalf("Failed to list projects: %v", err)
	}
	fmt.Printf("Found %d projects:\n", len(projects.Values))
	for _, p := range projects.Values {
		fmt.Printf("- %s (%s)\n", p.Name, p.Key)
	}

	// List repositories in a project
	fmt.Printf("\nRepositories in project %s:\n", projectKey)
	repos, err := client.ListRepositories(context.Background(), projectKey, nil)
	if err != nil {
		log.Fatalf("Failed to list repositories: %v", err)
	}
	for _, r := range repos.Values {
		fmt.Printf("- %s: %s\n", r.Slug, r.Description)
	}
}
