# httpc

A lightweight Go library for building HTTP clients with sensible defaults and common patterns.

## Installation

```bash
go get github.com/fit-o-matic/fit-commons-go/httpc
```

## Features

- Configurable timeouts and retry policies
- Request/response middleware support
- JSON marshaling helpers
- Error handling utilities

## Usage

```go
package main

import (
    "context"
    "github.com/fit-o-matic/fit-commons-go/httpc"
)

func main() {
    client := httpc.New(
        httpc.WithTimeout(10 * time.Second),
        httpc.WithRetry(3),
    )

    var result MyResponse
    err := client.Get(context.Background(), "https://api.example.com/data", &result)
    if err != nil {
        log.Fatal(err)
    }
}
```

## Configuration Options

| Option | Description | Default |
|--------|-------------|---------|
| `WithTimeout` | Request timeout | 30s |
| `WithBaseURL` | Base URL for all requests | - |
| `WithHeader` | Add default header | - |
| `WithCredentials` | Set credentials provider | - |
| `WithHTTPClient` | Set custom http.Client | - |
| `WithTransport` | Set custom RoundTripper | - |

## Testing

The library provides test helpers for easy mocking:

```go
func TestMyAPI(t *testing.T) {
    client, cleanup := httpc.TestClient(func(w http.ResponseWriter, r *http.Request) {
        // Verify request
        if r.URL.Path != "/api/data" {
            t.Errorf("unexpected path: %s", r.URL.Path)
        }
        // Return mock response
        json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
    })
    defer cleanup()

    var result map[string]string
    err := client.Get(context.Background(), "/api/data", &result)
    // ... assertions
}
```

Or use `MockTransport` for more control:

```go
client := httpc.New(
    httpc.WithTransport(&httpc.MockTransport{
        RoundTripFunc: func(req *http.Request) (*http.Response, error) {
            // Custom mock logic
        },
    }),
)
```

## License

See [LICENSE](../LICENSE) for details.
