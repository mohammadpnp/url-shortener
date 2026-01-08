# URL Shortener

Hexagonal architecture starter for a URL shortener service.

## Structure

- cmd/api: API entrypoint.
- internal/domain: domain entities and rules.
- internal/application: use cases.
- internal/ports: inbound and outbound interfaces.
- internal/adapters: HTTP and infrastructure bindings.
- internal/bootstrap: dependency wiring.
- internal/config: configuration and env samples.

## Getting Started

1. Review `internal/config/env.sample` and export needed variables.
2. Run the API:

```bash
go run ./cmd/api
```

## Development

```bash
make test
```
