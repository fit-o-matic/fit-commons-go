package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/fit-o-matic/fit-commons-go/httpc"
)

// Entity represents a Backstage catalog entity.
type Entity struct {
	APIVersion string `json:"apiVersion"`
	Kind       string `json:"kind"`
	Metadata   struct {
		Name      string `json:"name"`
		Namespace string `json:"namespace"`
	} `json:"metadata"`
}

func main() {
	client := httpc.New(
		httpc.WithBaseURL("https://backstage.smarttech.at"),
		httpc.WithTimeout(10*time.Second),
	)

	var entities httpc.PrettyJSON
	err := client.Get(context.Background(), "/api/catalog/entities?filter=kind=template", &entities)
	if err != nil {
		log.Fatalf("Request failed: %v", err)
	}

	fmt.Println(entities.String())
}
