# Contributing

Thanks for helping improve this starter package.

## Local Setup

1. Install Go 1.23 or newer.
2. Clone the repository.
3. Run `go mod tidy`.
4. Run `go test ./...`.

## Development Rules

- Keep connection helpers small and predictable.
- Do not commit real secrets, `.env` files, certificates, keys, or `README_sec.md`.
- Add or update tests when behavior changes.
- Keep public APIs backward compatible when possible.
- Prefer explicit configuration structs and `FromEnv` helpers over hidden global clients.

## Pull Request Checklist

- Tests pass with `go test ./...`.
- Documentation is updated for new environment variables or public APIs.
- Errors are returned instead of panics, except for clearly named `Must...` helpers.
- New dependencies are necessary and maintained.

## Reporting Issues

Please include:

- Go version
- Package version or commit hash
- The connector or helper involved
- A small code sample or reproduction steps
