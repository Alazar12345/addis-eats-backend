# Addis Eats Backend API

Go REST API for the Addis Eats food delivery platform in Addis Ababa. It provides versioned dish, order, auth, file upload, real-time WebSocket streaming, notification, and AI complaint-triage endpoints behind clean interfaces and a graceful shutdown lifecycle.

## What This Is

| Area | Status |
| :--- | :--- |
| Endpoints | Dishes, orders, auth (login/refresh), image uploads, stream ticket & WS, complaints |
| Middleware | Panic recovery, request ID, structured logging, CORS whitelist, security headers, rate limiting |
| Interfaces | `menu.DishReader`, `order.OrderStore`, `storage.Store`, `notify.Notifier`, `ai.Client` |
| Background | Bounded worker pool (`internal/jobs`), jittered scheduler, 5 recurring sweeps |
| Verification | Go unit/middleware tests, `go vet`, Postman/Newman contract suite |

## Running It

    export JWT_SECRET=dev-secret
    go run ./cmd/api

## Configuration

| Variable | Default | Required | Description |
| :--- | :--- | :--- | :--- |
| `ADDR` | `:8080` | No | Server listen address |
| `ENV` | `development` | No | Environment (`development` or `production`) |
| `JWT_SECRET` | — | Yes | Secret used to sign HS256 JWTs |
| `CORS_ORIGINS` | `http://localhost:3000` | No | Comma-separated allowed origins |
| `UPLOAD_DIR` | `./uploads` | No | Local directory for dish image uploads |

## The API

- OpenAPI / Swagger docs live in `docs/`.
- Postman collection, local environment, and CSV data live in `postman/`.

## Architecture

- `cmd/api`: HTTP handlers, middleware chain, composition root (`main.go`), error door (`errors.go`), routes.
- `internal/menu`: Dish domain model and store interface.
- `internal/order`: Order domain model and store interface.
- `internal/user`: User accounts, roles, and seeding.
- `internal/auth`: JWT manager, claims, and refresh-token rotation store.
- `internal/storage`: Local file storage backend with path-traversal protection.
- `internal/upload`: Upload validation (size, MIME sniffing, dimensions, sharded keys).
- `internal/notify`: Embedded Amharic/English email templates, retry with jitter, deduplication.
- `internal/stream`: Thread-safe WebSocket hub and single-use ticket store.
- `internal/ai`: AI client interface, versioned prompts, stub client, and quota guard.
- `internal/jobs`: Bounded worker pool with panic isolation and jittered scheduler.
- `internal/validator`: Input validation helpers (including Ethiopian phone formats).

## Decisions

| Day | Decision | Reason |
| :--- | :--- | :--- |
| 52 | Integer santim, never float | Avoids binary floating-point rounding errors in money. |
| 55 | `data` envelope, `crypto/rand` IDs | Consistent shape; non-enumerable IDs. |
| 57 | Versioned path (`/v1`), clamped paging | Safe breaking-change path and bounded responses. |
| 61 | Bearer JWT, HS256, bcrypt, refresh rotation | Stateless auth with revocable refresh tokens. |
| 62 | 404 for objects, 403 for routes | Prevents disclosing existence of other users' resources. |
| 65 | At-least-once delivery, deduplicated by key | Exactly-once does not exist across a network. |
| 67 | Complaint triage only; no support assistant | A misrouted ticket is survivable; a hallucinated order status is not. |

## Security

- JWT secret required at startup (fails loudly if missing).
- Security headers, CORS origin whitelist, per-IP rate limiting, and body/upload caps.
- Real MIME sniffing and path-traversal guards on uploads.
- AI prompt separation, output whitelist, and per-user/global daily quotas.

## Known Limitations

- **Per-process hub & rate limiter**: WebSocket connections and rate-limit counters live in memory on one instance.
- **In-memory stores & outbox**: PostgreSQL replaces the in-memory stores behind the existing interfaces in Module 5.
- **Single-instance scheduler**: Recurring sweeps assume a single instance until DB locks are introduced.
- **Race detector on Windows**: `go test -race` requires `CGO_ENABLED=1` with a C compiler (e.g., MinGW-w64) or running in Linux/CI.

## Testing

    make verify

Runs `gofmt`, `go vet ./...`, `go test -count=1 ./...`, and headless Newman contract tests.
