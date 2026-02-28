# backstage

A Go client for the [Backstage](https://backstage.io) Developer Portal API.

## Installation

```bash
go get github.com/fit-o-matic/fit-commons-go/backstage
```

## Usage

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/fit-o-matic/fit-commons-go/backstage"
    "github.com/fit-o-matic/fit-commons-go/httpc"
)

func main() {
    client := backstage.New(
        "https://backstage.example.com",
        backstage.WithCredentials(httpc.StaticToken("your-token")),
    )

    // Get all templates
    templates, err := client.GetTemplates(context.Background())
    if err != nil {
        log.Fatal(err)
    }

    for _, t := range templates {
        fmt.Printf("%s: %s\n", t.Metadata.Name, t.Metadata.Description)
    }
}
```

## API

### Client Methods

| Method | Description |
|--------|-------------|
| `GetEntities(ctx, filter)` | Get entities with optional filter |
| `GetEntity(ctx, kind, namespace, name)` | Get single entity by coordinates |
| `GetEntityByRef(ctx, ref)` | Get entity by reference |
| `GetTemplates(ctx)` | Get all templates |
| `GetComponents(ctx)` | Get all components |
| `GetAPIs(ctx)` | Get all APIs |
| `GetGroups(ctx)` | Get all groups |
| `GetUsers(ctx)` | Get all users |

### Filtering

```go
entities, err := client.GetEntities(ctx, &backstage.CatalogFilter{
    Kind:      "component",
    Namespace: "default",
    Filters: map[string]string{
        "spec.type": "service",
    },
})
```

## License

See [LICENSE](../LICENSE) for details.
