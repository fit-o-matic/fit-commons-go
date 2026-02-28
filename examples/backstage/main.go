package main

import (
	"context"
	"fmt"
	"log"

	"github.com/fit-o-matic/fit-commons-go/backstage"
)

func main() {
	client := backstage.New("https://backstage.smarttech.at")

	users, err := client.GetUsers(context.Background())
	if err != nil {
		log.Fatalf("Failed to get users: %v", err)
	}

	fmt.Printf("Found %d users:\n\n", len(users))
	for _, u := range users {
		name := u.Metadata.Name
		title := u.Metadata.Title
		if title == "" {
			title = name
		}
		fmt.Printf("- %s (%s)\n", title, name)
	}
}
