# Architecture

This project follows a hexagonal (ports and adapters) architecture.

## Layers

- Domain: entities, value objects, and domain rules.
- Application: use cases that orchestrate business logic.
- Ports: interfaces that define inbound and outbound contracts.
- Adapters: HTTP, database, cache, metrics, and other infrastructure.
- Bootstrap: composition root and lifecycle wiring.
