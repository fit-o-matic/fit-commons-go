package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/fit-o-matic/fit-commons-go/httpc"
	"github.com/fit-o-matic/fit-commons-go/jira"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load("../.env") // Load .env file if present

	// Get credentials from environment
	baseURL := os.Getenv("JIRA_URL")
	token := os.Getenv("JIRA_TOKEN")

	if baseURL == "" || token == "" {
		log.Fatal("Set JIRA_URL and JIRA_TOKEN environment variables")
	}

	client := jira.New(
		baseURL,
		jira.WithCredentials(httpc.StaticToken(token)),
	)

	// Get current user
	user, err := client.GetCurrentUser(context.Background())
	if err != nil {
		log.Fatalf("Failed to get current user: %v", err)
	}

	fmt.Printf("Logged in as: %s (%s)\n", user.DisplayName, user.EmailAddress)

	// Get allowed field values for "SPRINT_NR" custom field
	field, err := client.GetFieldByName(context.Background(), "SPRINT_NR")
	if err != nil {
		log.Fatalf("Failed to get field: %v", err)
	}
	values, err := client.GetAllowedValues(context.Background(), *field)
	if err != nil {
		log.Fatalf("Failed to get allowed values: %v", err)
	}
	fmt.Printf("Allowed values for %s:\n", field.Name)
	for _, v := range values {
		fmt.Printf("- %s\n", v)
	}
}
