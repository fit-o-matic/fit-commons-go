# jira

A Go client for the [Jira](https://www.atlassian.com/software/jira) REST API (v3).

## Installation

```bash
go get github.com/fit-o-matic/fit-commons-go/jira
```

## Usage

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/fit-o-matic/fit-commons-go/jira"
    "github.com/fit-o-matic/fit-commons-go/httpc"
)

func main() {
    client := jira.New(
        "https://your-domain.atlassian.net",
        jira.WithCredentials(httpc.BasicAuth{
            Username: "your-email@example.com",
            Password: "your-api-token",
        }),
    )

    // Get an issue
    issue, err := client.GetIssue(context.Background(), "PROJ-123")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("%s: %s\n", issue.Key, issue.Fields.Summary)

    // Search with JQL
    result, err := client.Search(context.Background(), jira.SearchOptions{
        JQL:        "project = PROJ AND status = Open",
        MaxResults: 10,
    })
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Found %d issues\n", result.Total)
}
```

## API

### Client Methods

| Method | Description |
|--------|-------------|
| `GetIssue(ctx, keyOrID)` | Get issue by key or ID |
| `Search(ctx, opts)` | Search issues with JQL |
| `CreateIssue(ctx, req)` | Create a new issue |
| `GetProject(ctx, keyOrID)` | Get project by key or ID |
| `GetProjects(ctx)` | Get all projects |
| `GetCurrentUser(ctx)` | Get authenticated user |

### Authentication

Jira Cloud uses API tokens with Basic Auth:

```go
jira.WithCredentials(httpc.BasicAuth{
    Username: "your-email@example.com",
    Password: "your-api-token",  // Generate at https://id.atlassian.com/manage-profile/security/api-tokens
})
```

## License

See [LICENSE](../LICENSE) for details.
