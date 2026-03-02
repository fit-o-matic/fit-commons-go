# fit-commons-go

A collection of reusable Go libraries for common functionality.

## Installation

```bash
go get github.com/fit-o-matic/fit-commons-go/<package>
```

## Packages

| Package | Description |
|---------|-------------|
| [httpc](./httpc/README.md) | HTTP client utilities |
| [backstage](./backstage/README.md) | Backstage Developer Portal client |
| [jira](./jira/README.md) | Jira REST API client |
| [entsoe](./entsoe/README.md) | ENTSO-E EDI Library client |

## Requirements

- Go 1.21+

## Examples

See [examples/](./examples/README.md) for runnable examples demonstrating library usage.

```bash
cd examples/httpc && go run .
cd examples/backstage && go run .
cd examples/jira && go run .     # requires JIRA_URL, JIRA_EMAIL, JIRA_TOKEN env vars
cd examples/entsoe && go run .   # scrapes the ENTSO-E EDI Library
```

## Contributing

1. Fork the repository
2. Create a feature branch: `git checkout -b feature/my-feature`
3. Write tests for new functionality
4. Ensure all tests pass: `go test ./...`
5. Run linter: `golangci-lint run`
6. Commit with clear messages
7. Open a pull request

### Guidelines

- Keep packages focused and minimal
- Document exported types and functions
- Maintain backward compatibility
- Add examples where helpful

## License

See [LICENSE](LICENSE) for details.