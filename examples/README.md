# Examples

Runnable examples demonstrating usage of fit-commons-go libraries.

## Running Examples

Each example is a separate Go module. Navigate to the example directory and run:

```bash
go run .
```

## Available Examples

### httpc

Demonstrates the HTTP client library by fetching templates from a Backstage API.

```bash
cd httpc && go run .
```

### backstage

Demonstrates the Backstage client by fetching all users from a Backstage instance.

```bash
cd backstage && go run .
```

### jira

Demonstrates the Jira client by listing projects and recent issues.

```bash
export JIRA_URL="https://your-domain.atlassian.net"
export JIRA_EMAIL="your-email@example.com"
export JIRA_TOKEN="your-api-token"
cd jira && go run .
```

## Adding New Examples

1. Create a directory under `examples/`
2. Initialize a Go module: `go mod init github.com/fit-o-matic/fit-commons-go/examples/<name>`
3. Add dependencies with replace directives to point to local modules
4. Add to workspace: `go work use ./examples/<name>` (from repo root)
