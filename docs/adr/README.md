# Architecture Decision Records

This directory tracks the key design decisions made in app-template.

| # | Title | Status |
|---|-------|--------|
| [ADR-001](adr-001-grpc-internal.md) | gRPC for all internal service communication | Accepted |
| [ADR-002](adr-002-otel-tracing.md) | OpenTelemetry for distributed tracing and metrics | Accepted |
| [ADR-003](adr-003-two-repo-topology.md) | Two-repo topology: gokit + app-template | Accepted |
| [ADR-004](adr-004-true-isolation.md) | True infra isolation per service (separate DB + Redis) | Accepted |
| [ADR-005](adr-005-config-generics.md) | Generic config with `config.Config[T]` for service extensions | Accepted |

---

## ADR-001 — gRPC for internal comms

All service-to-service calls use gRPC instead of REST. Benefits: strongly-typed contracts via proto, bidirectional streaming, efficient binary encoding, and generated client/server stubs that prevent drift. The gateway translates public REST to internal gRPC at the edge.

## ADR-002 — OpenTelemetry

OTel is wired in `gokit/tracing` and `gokit/metrics`. Each service exports traces and metrics to an OTLP collector. The no-op fallback means services start cleanly without a collector in local dev.

## ADR-003 — Two-repo topology

`gokit` is a separate module consumed via a `replace` directive in local dev and as a versioned dependency in CI. This keeps shared infrastructure primitives (bootstrap, middleware, health, tracing) independently versioned and reusable across multiple apps.

## ADR-004 — True infra isolation

Each service owns its own PostgreSQL and Redis container. Avoids cross-service schema coupling and lets teams evolve their data layer independently. Shared NATS is the only intentional cross-service resource, used only for async events.

## ADR-005 — Generic config

`config.Config[T]` embeds `Base` (common infra config) and promotes `T` as `Service`. Services declare only their own config extension as a plain struct — no reflection hacks, no global config singletons.
