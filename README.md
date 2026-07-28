# Go API Reference

### A production-shaped HTTP API, built to show DevOps practices end to end

**Author:** Kaique Silva — DevOps / Platform Engineering
Portuguese version: [README.pt-br.md](README.pt-br.md)

A small, deliberately simple task API used as a vehicle to demonstrate how
I structure, operate, and ship a Go service: layered architecture, structured
logging, Prometheus metrics, graceful shutdown, a multi-stage container
build, and a CI pipeline that gates every change. The business logic (an
in-memory task list) is intentionally trivial — the point is everything
around it.

## Why this project exists

Most portfolio APIs stop at "it responds to requests." This one is built to
answer the questions a platform or DevOps review actually asks:

- How does the service report health and readiness to an orchestrator?
- What does a request look like end to end in the logs?
- How is the container built, and how big is the attack surface?
- What does CI block before code reaches `main`?
- How does the process shut down without dropping in-flight requests?

## Architecture at a glance

```mermaid
flowchart LR
    client[Client] --> mux[net/http ServeMux]

    subgraph Middleware chain
        recover[Recover] --> reqid[Request ID] --> metrics[Metrics] --> reqlog[Request Logger]
    end

    mux --> recover
    reqlog --> handlers[Handlers]

    handlers --> health[Health handler]
    handlers --> tasks[Task handler]

    tasks --> service[Task service<br/>validation]
    service --> store[(In-memory store)]

    health -.-> probes[Liveness / Readiness probes]
    metrics -.-> prom[/metrics endpoint]
```

Handlers depend on the `task.Service` interface-free struct, which depends on
a `task.Store` interface. Swapping the in-memory store for a database-backed
one touches `cmd/api/main.go` and nothing else — handlers and business rules
are unaware of where data lives.

## Repository structure

```
.
├── cmd/
│   └── api/                  # Composition root: wires config, logger, store,
│                              # service, router and server together
├── internal/
│   ├── config/                # Environment-based configuration, all defaults
│   ├── handler/                # HTTP layer: routing, middleware, request/response mapping
│   ├── task/                   # Domain: model, validation, in-memory store
│   ├── server/                 # HTTP server lifecycle and graceful shutdown
│   └── platform/
│       ├── logger/              # slog-based structured JSON logging
│       ├── metrics/              # Prometheus instrumentation middleware
│       └── httpx/                 # Shared net/http helpers
├── .github/workflows/         # CI: lint, test with coverage gate, build, docker build
├── Dockerfile                 # Multi-stage, distroless, non-root runtime
├── Makefile                   # Standardized local developer commands
└── .golangci.yml              # Static analysis configuration
```

## API

All endpoints are versioned under `/api/v1`. Responses are JSON.

| Method | Path                  | Description              |
|--------|-----------------------|---------------------------|
| GET    | `/healthz`             | Liveness probe            |
| GET    | `/readyz`               | Readiness probe            |
| GET    | `/metrics`               | Prometheus metrics          |
| GET    | `/api/v1/tasks`           | List all tasks               |
| POST   | `/api/v1/tasks`             | Create a task                  |
| GET    | `/api/v1/tasks/{id}`          | Get a task by ID                 |
| PUT    | `/api/v1/tasks/{id}`            | Replace a task's title/done state  |
| DELETE | `/api/v1/tasks/{id}`              | Delete a task                        |

Example:

```bash
curl -s -X POST localhost:8080/api/v1/tasks \
  -H 'Content-Type: application/json' \
  -d '{"title":"write the README"}'
```

## What each layer demonstrates

| Area | Practice |
|---|---|
| [`internal/handler`](internal/handler/) | Middleware composition (recovery, request ID, metrics, logging), `net/http` pattern routing with no third-party router |
| [`internal/platform/logger`](internal/platform/logger/) | Structured JSON logs (`log/slog`) instead of unstructured `fmt.Println` output |
| [`internal/platform/metrics`](internal/platform/metrics/) | Prometheus counters and histograms, labeled by route pattern to keep cardinality bounded |
| [`internal/server`](internal/server/) | Context-driven graceful shutdown on `SIGINT`/`SIGTERM` with a bounded drain timeout |
| [`internal/task`](internal/task/) | Domain validation separated from storage; a `Store` interface so persistence is swappable |
| [`Dockerfile`](Dockerfile) | Multi-stage build producing a static binary on a distroless, non-root runtime image |
| [`.github/workflows/ci.yml`](.github/workflows/ci.yml) | Lint, race-enabled tests with a coverage gate, and a Docker build check, all required before merge |

## Running locally

Requires Go 1.23 or later.

```bash
make run
```

The server listens on `:8080` by default. Configuration is entirely
environment-driven — see [`internal/config/config.go`](internal/config/config.go)
for the full list of variables and their defaults.

## Testing

```bash
make test    # go test ./... -race -cover
make cover   # generates an HTML coverage report at coverage.html
```

## Static analysis

```bash
make fmt
make vet
make lint    # requires golangci-lint
```

## Container image

```bash
make docker-build
make docker-run
```

The final image is built from `gcr.io/distroless/static-debian12:nonroot`:
no shell, no package manager, and the process runs as an unprivileged user.

## Continuous integration

Every push and pull request against `main` runs, in parallel: `golangci-lint`,
the full test suite with the race detector and a minimum coverage threshold,
a plain `go build`, and a Docker image build. Merges are blocked if any of
these fail. See [`.github/workflows/ci.yml`](.github/workflows/ci.yml).

## Design decisions

- **Standard library first.** Routing uses Go 1.22+'s method- and
  wildcard-aware `http.ServeMux`; logging uses `log/slog`. The only
  third-party dependency is `prometheus/client_golang`, which has no
  standard-library equivalent.
- **In-memory storage is intentional.** This is a reference for service
  structure and delivery practices, not a persistence tutorial. The `Store`
  interface is the seam where a real database would be introduced.
- **Route-pattern metric labels, not raw paths.** `/api/v1/tasks/{id}`
  metrics are labeled by the registered pattern, not the interpolated path,
  so per-task IDs never leak into Prometheus label cardinality.

## Contact

Feedback and questions are welcome via GitHub Issues on this repository.
