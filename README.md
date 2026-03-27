# Product Catalog Service

A production-grade Go microservice implementing a Product Catalog with DDD, CQRS, and the Golden Mutation Pattern, backed by Google Cloud Spanner.

## Architecture

```
┌─────────────────────────────────────────────────────────┐
│                   gRPC Transport Layer                  │
│  (validate → map → call usecase → map response)        │
├─────────────────────────────────────────────────────────┤
│             Application Layer (Use Cases)               │
│  Commands: create, update, activate, apply_discount     │
│  Queries:  get_product, list_products                   │
├──────────────────────┬──────────────────────────────────┤
│    Domain Layer      │    Infrastructure Layer          │
│  Pure business logic │  Spanner repos, read models      │
│  No external deps    │  CommitPlan (tx management)      │
│  *big.Rat for money  │  Outbox event persistence        │
└──────────────────────┴──────────────────────────────────┘
```

### Key Patterns

1. **Domain-Driven Design** — Product aggregate with encapsulated business rules, value objects (Money, Discount), domain events
2. **CQRS** — Commands go through domain aggregate; queries bypass it via read models
3. **Golden Mutation Pattern** — Every write: Load → Domain Logic → Build Plan → Apply atomically
4. **Transactional Outbox** — Domain events stored in the same Spanner transaction as mutations
5. **Change Tracking** — Repositories build targeted updates based on dirty fields only
6. **CommitPlan** — Custom workaround for `github.com/Vektor-AI/commitplan` (unavailable internal library); collects Spanner mutations and applies them atomically in a single `ReadWriteTransaction`

### Domain Layer Purity

The domain package (`internal/app/product/domain/`) has **zero external dependencies**:
- No `context.Context`
- No database imports
- No proto imports
- Uses only `math/big`, `time`, `errors`, `fmt` from stdlib

## Prerequisites

- [Go 1.21+](https://go.dev/dl/)
- [Docker](https://www.docker.com/) (for Spanner emulator)
- [gcloud CLI](https://cloud.google.com/sdk) (for database setup)
- [protoc](https://grpc.io/docs/protoc-installation/) + plugins (optional, for proto regeneration)

## Quick Start

### 1. Start Spanner Emulator

```bash
docker-compose up -d
```

This starts the Spanner emulator on:
- gRPC: `localhost:9010`
- REST: `localhost:9020`

### 2. Create Database & Apply Migrations

```bash
export SPANNER_EMULATOR_HOST=localhost:9010
make migrate
```

This creates the instance, database, and applies the DDL from `migrations/001_initial_schema.sql`.

### 3. Run Tests

```bash
# Unit tests (domain logic — no emulator needed)
make test-unit

# E2E tests (requires running emulator)
make test-e2e

# All tests
make test
```

### 4. Start the gRPC Server

```bash
make run
```

The server listens on `:50051` by default. Override with `GRPC_PORT` env var.

### 5. Test with grpcurl

```bash
# List services
grpcurl -plaintext localhost:50051 list

# Create a product
grpcurl -plaintext -d '{
  "name": "Wireless Mouse",
  "description": "Ergonomic wireless mouse",
  "category": "electronics",
  "base_price_numerator": 2999,
  "base_price_denominator": 100
}' localhost:50051 product.v1.ProductService/CreateProduct

# Get product
grpcurl -plaintext -d '{"product_id": "<ID>"}' \
  localhost:50051 product.v1.ProductService/GetProduct
```

## Project Structure

```
product-catalog-service/
├── cmd/server/main.go              # Entry point, DI wiring
├── internal/
│   ├── app/product/
│   │   ├── domain/                 # Pure domain logic (ZERO external deps)
│   │   │   ├── product.go          # Product aggregate root
│   │   │   ├── money.go            # Money value object (*big.Rat)
│   │   │   ├── discount.go         # Discount value object
│   │   │   ├── domain_events.go    # Event intents
│   │   │   ├── domain_errors.go    # Sentinel errors
│   │   │   ├── change_tracker.go   # Field-level dirty tracking
│   │   │   └── services/           # Domain services
│   │   ├── usecases/               # Command handlers (Golden Mutation Pattern)
│   │   ├── queries/                # Read-side query handlers
│   │   ├── contracts/              # Repository & read model interfaces
│   │   └── repo/                   # Spanner implementations
│   ├── models/                     # DB model structs + field constants
│   ├── transport/grpc/             # gRPC handlers (thin, validate+map only)
│   ├── services/options.go         # DI container
│   └── pkg/
│       ├── committer/              # CommitPlan workaround
│       └── clock/                  # Time abstraction
├── proto/product/v1/               # Proto definitions + generated code
├── migrations/                     # Spanner DDL
├── tests/e2e/                      # End-to-end tests
├── docker-compose.yml              # Spanner emulator
└── Makefile                        # Build, test, run commands
```

## Design Decisions & Trade-offs

### CommitPlan Workaround
The task references `github.com/Vektor-AI/commitplan` — an internal/private library that is not publicly accessible. I implemented a functionally equivalent `committer.Plan` that collects `*spanner.Mutation` values and applies them atomically via `ReadWriteTransaction`. This preserves the same transactional semantics the pattern requires.

### Money as *big.Rat
All monetary values use `math/big.Rat` for exact arithmetic. Stored in Spanner as `INT64` numerator/denominator pairs to avoid any floating-point precision loss.

### Proto Stubs
Since `protoc` tooling may not be available, generated Go stubs are provided manually in `proto/product/v1/product_service.pb.go`. In production, regenerate with `make proto`.

### Event Serialization
Domain events are serialized as JSON in the outbox table. The outbox processor (not implemented per task spec) would read these and publish to Pub/Sub/Kafka.

### Pagination
List queries use cursor-based pagination with base64-encoded `product_id` as the page token. This avoids offset-based pagination issues at scale.

### gRPC Reflection
Server reflection is enabled for easy debugging with `grpcurl` and `grpcui`.

## Environment Variables

| Variable | Default | Description |
|---|---|---|
| `GRPC_PORT` | `50051` | gRPC server port |
| `SPANNER_DATABASE` | `projects/product-catalog/instances/main/databases/catalog` | Spanner database path |
| `SPANNER_EMULATOR_HOST` | (unset) | Spanner emulator address (e.g., `localhost:9010`) |

## License

Internal project — not for public distribution.
