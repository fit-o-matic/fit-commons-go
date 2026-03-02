# bitbucket

A Go client for the [Bitbucket Server / Data Center](https://developer.atlassian.com/server/bitbucket/rest/v819/) REST API (1.0).

## Installation

```bash
go get github.com/fit-o-matic/fit-commons-go/bitbucket
```

## Usage

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/fit-o-matic/fit-commons-go/bitbucket"
    "github.com/fit-o-matic/fit-commons-go/httpc"
)

func main() {
    client := bitbucket.New(
        "https://bitbucket.example.com",
        bitbucket.WithCredentials(httpc.StaticToken("your-personal-access-token")),
    )

    // List repositories in a project
    repos, err := client.ListRepositories(context.Background(), "MYPROJECT", nil)
    if err != nil {
        log.Fatal(err)
    }

    for _, r := range repos.Values {
        fmt.Printf("%s: %s\n", r.Slug, r.Description)
    }
}
```

## API

### Client Methods

| Method | Description |
|--------|-------------|
| `ListProjects(ctx, opts)` | List all projects |
| `GetProject(ctx, key)` | Get a project by key |
| `GetRepository(ctx, project, slug)` | Get a repository |
| `ListRepositories(ctx, project, opts)` | List repositories in a project |
| `ListAllRepositories(ctx, opts)` | List all visible repositories |
| `GetPullRequest(ctx, project, repo, id)` | Get a pull request |
| `ListPullRequests(ctx, project, repo, opts)` | List pull requests |
| `CreatePullRequest(ctx, project, repo, input)` | Create a pull request |
| `MergePullRequest(ctx, project, repo, id, version)` | Merge a pull request |
| `DeclinePullRequest(ctx, project, repo, id, version)` | Decline a pull request |
| `ApprovePullRequest(ctx, project, repo, id)` | Approve a pull request |
| `GetPullRequestDiff(ctx, project, repo, id)` | Get PR diff |
| `ListBranches(ctx, project, repo, opts)` | List branches |
| `GetDefaultBranch(ctx, project, repo)` | Get default branch |
| `ListTags(ctx, project, repo, opts)` | List tags |
| `GetCommit(ctx, project, repo, commitID)` | Get a commit |
| `ListCommits(ctx, project, repo, opts)` | List commits |
| `GetUser(ctx, slug)` | Get a user |
| `ListUsers(ctx, opts)` | List users |

### Authentication

Use a personal access token (recommended for Bitbucket Server):

```go
bitbucket.WithCredentials(httpc.StaticToken("your-token"))
```

Or HTTP Basic Auth:

```go
bitbucket.WithCredentials(httpc.BasicAuth{
    Username: "your-username",
    Password: "your-password",
})
```

### Pagination

All list methods return `Page[T]` with Bitbucket Server pagination fields:

```go
repos, _ := client.ListRepositories(ctx, "PROJ", &bitbucket.ListOptions{
    Start: 0,
    Limit: 25,
})

fmt.Println(repos.IsLastPage)    // true/false
fmt.Println(repos.NextPageStart) // use as Start for next page
```
