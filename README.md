# Addis Eats API

A backend API for Addis Eats built with Go.

The project provides menu management and order creation functionality for a food delivery service.

## Features

- Health check endpoint
- View available dishes
- View a single dish by ID
- Create customer orders
- View created orders
- JSON request and response handling
- Input validation
- In-memory data storage

## Technologies

- Go
- net/http standard library
- JSON API
- In-memory storage

## Project Structure


# Addis Eats API

A backend API for Addis Eats built with Go (`net/http`), providing menu browsing, filtering, sorting, and customer order management for a food delivery service in Addis Ababa.

## Project Structure

```text
addis-eats-backend/
├── cmd/
│   └── api/
│       ├── main.go       # Server wiring, logger, and graceful timeouts
│       ├── routes.go     # Resource-grouped ServeMux routing & catch-all 404
│       ├── menu.go       # Health and menu resource handlers
│       ├── orders.go     # Order resource handlers
│       ├── helpers.go    # Envelope writer and typed URL/query helpers
│       └── errors.go     # Standardized JSON error helpers
├── internal/
│   ├── menu/
│   │   ├── menu.go       # Dish model, DishReader interface, Query, ValidSort
│   │   └── memory.go     # Thread-safe in-memory DishReader implementation
│   └── order/
│       ├── orders.go     # Order/OrderItem models, Query, ValidArea, sentinels
│       ├── request.go    # CreateOrderRequest payload struct
│       ├── status.go     # Status enum with String() and MarshalJSON()
│       └── order_store.go# Thread-safe in-memory OrderStore implementation
├── go.mod
├── README.md
└── requests.http

# Addis Eats Backend (`addis-eats-backend`)

REST API for the Addis Eats food delivery platform built in Go (`net/http`).

## Architecture & Design Decisions

### REST Constraints & Richardson Maturity Model
Addis Eats targets **Richardson Maturity Level 2**—using distinct resource nouns, standard HTTP verbs (`GET`, `POST`, `PATCH`), and semantic HTTP status codes (`200`, `201`, `304`, `400`, `404`, `409`, `422`).
* **Statelessness:** No client session or draft cart state is stored in server process memory. Every request carries all information needed to serve it, allowing horizontal scaling behind a load balancer without sticky sessions.
* **Cacheability:** Public dish endpoints emit `Cache-Control: public, max-age=60` and strong `ETag` headers so clients and proxies can revalidate with `If-None-Match` (`304 Not Modified` with an empty body). Private order endpoints emit `Cache-Control: no-store` to prevent intermediary caching leaks.
* **Why Level 2 over Level 3 (HATEOAS):** Level 3 hypermedia embeds state-transition links inside every response payload. While valuable for open public APIs where third-party clients discover capabilities dynamically at runtime, Addis Eats serves known mobile and web clients built against this contract, making Level 2 simpler, lighter on mobile bandwidth, and the pragmatic production standard.

### Trust Boundary, Validation & Error Taxonomy
Write endpoints enforce a strict three-stage pipeline: **Parse -> Normalize & Validate -> Act**.
* **`400 Bad Request` ("I could not read you"):** Malformed JSON syntax, unknown JSON fields (`DisallowUnknownFields`), oversized bodies (`MaxBytesReader`), or non-integer query parameters (`?page=abc`) that fail at the parsing layer.
* **`422 Unprocessable Entity` ("I read you and the answer is no"):** Syntactically valid requests whose values violate business or domain rules (e.g., invalid TeleBirr phone shape, unserved delivery area, unknown `dish_id`, item quantity outside `1..20`, or out-of-bounds pagination/sort values). All independent failures are collected in one pass and returned under `error.fields` keyed by JSON field name.
* **`409 Conflict` ("I read you, but not now"):** Valid values that contradict current resource state (e.g., attempting to transition an order from `placed` directly to `delivered`).
* **Why `GET /v1/dishes` query bounds return `422` while parse errors return `400`:** Non-numeric strings like `?page=abc` cannot be parsed into an integer at all (`400 Bad Request`). Once `page`, `limit`, or `sort` parses cleanly into its expected Go type, checking `page >= 1`, `limit >= 1`, and allow-listed `sort` values is domain validation—so both write bodies and query parameters return the same structured `422` `fields` envelope (`{"page": "must be at least 1"}`) for uniform client handling.

### Versioning & Evolution (`/v1`)
* **Strategy:** URL path versioning (`/v1/...`) from the first release. Path prefixes are explicit in server logs, curl commands, and proxy cache keys.
* **Additive vs. Breaking Changes:**
  1. *Additive (non-breaking):* Adding an optional field (e.g., `prep_time_minutes`) to dish objects—existing clients ignoring unknown JSON fields continue working unchanged.
  2. *Breaking:* Renaming `/menu` to `/v1/dishes` (Day 57) and replacing `dish_ids` with `items` (`dish_id` + `quantity`) in `POST /v1/orders` (Day 58)—made deliberately before external clients exist, documented in commit history and this contract.
  3. *Quietly Breaking (tightening validation):* Restricting `delivery_area` to an explicit allow-list and enforcing TeleBirr phone formats—syntactically valid requests that previously succeeded now fail with `422`.
* **Deprecation Schedule:** When `/v2` is introduced, `/v1` runs concurrently with `Deprecation: true`, `Sunset: <HTTP-date>`, and `Link: </v2/...>; rel="successor-version"` headers plus a `meta.deprecation` notice until sunset traffic reaches zero.

### Pagination: Offset vs. Cursor
`GET /v1/dishes` supports **Offset pagination** (`?page=1&limit=20`, clamped to `100`) as its default mode and **Cursor pagination** (`?after={id}&limit=20`) as a secondary mode.
* **If keeping only one mode:** I would keep **Offset pagination** for `/v1/dishes`. The restaurant menu is a relatively small, slow-changing catalog where customers and restaurant admins benefit from knowing total item counts (`total`, `pages`) and jumping directly to specific pages.
* **Trade-offs:** Offset pagination degrades on deep pages (`OFFSET 100000` forces the database to scan and discard rows) and can skip or duplicate rows if items are inserted during browsing. Cursor pagination solves both problems with constant-time key lookups and stability under concurrent writes, making it superior for high-volume, real-time feeds (such as live courier or order streams), even though it sacrifices random page jumps and cheap total counts.

### REST vs. GraphQL vs. gRPC
* **REST (chosen for Addis Eats):** Best for public and mobile-facing APIs where HTTP caching (`ETag`, `Cache-Control`), universal tooling, and human-readable JSON debugging matter most. Its main trade-off is over-fetching fixed resource shapes.
* **GraphQL:** Eliminates over-fetching by letting clients query exact fields through a single endpoint, ideal when diverse web/mobile clients need tailored data graphs—at the cost of losing standard HTTP caching and adding query-complexity/rate-limiting overhead.
* **gRPC:** Uses HTTP/2 and binary Protocol Buffers for strict contracts, low latency, and streaming between internal microservices, though it is not natively browser-readable without a proxy.

---

## API Contract (`v1`)

All JSON responses follow a standard envelope:
* **Success:** `{"data": ..., "meta": {...}}` (`meta` included on collection endpoints)
* **Error:** `{"error": {"message": "...", "fields": {...}}}` (`fields` included on `422` validation responses)

### System & Dishes (`v1`)

| Method | Path | Query Params (Type, Default, Max) | Success Status & Payload | Error Statuses |
| :--- | :--- | :--- | :--- | :--- |
| `GET` | `/health` | None | `200 OK` -> `{"data":{"status":"ok"}}` | `500` Internal Server Error |
| `GET` | `/v1/dishes` | `fasting` (`bool`, absent, `-`)<br>`sort` (`enum`: `name`, `price`, `-price`; default `name`)<br>`page` (`int`, default `1`, min `1`)<br>`limit` (`int`, default `20`, max `100`)<br>`after` (`string` dish ID cursor, optional) | `200 OK` -> `{"data":[Dish...], "meta":{"page","limit","total","pages","sort","filters"}}` (or `"next_cursor"` without `"total"`/`"pages"` when `after` is set)<br>`304 Not Modified` (empty body on `If-None-Match` hit) | `400` Non-integer `page` or `limit`<br>`422` Invalid `fasting`, unknown `sort`, `page < 1`, or `limit < 1`<br>`500` Internal Server Error |
| `GET` | `/v1/dishes/{id}` | Path: `id` (`string`) | `200 OK` -> `{"data": Dish}`<br>`304 Not Modified` (empty body on `If-None-Match` hit) | `404` Dish not found<br>`500` Internal Server Error |

### Orders (`v1`)

| Method | Path | Query / Body Params | Success Status & Payload | Error Statuses |
| :--- | :--- | :--- | :--- | :--- |
| `GET` | `/v1/orders` | Query: `status` (`placed`, `accepted`, `cooking`, `on_the_way`, `delivered`), `area` (`Bole`, `Kazanchis`, `Piazza`, `CMC`, `Sarbet`, `Megenagna`) | `200 OK` (`Cache-Control: no-store`) -> `{"data":[Order...], "meta":{"count","filters"}}` | `422` Invalid `status` or `area`<br>`500` Internal Server Error |
| `POST` | `/v1/orders` | Body: `{"phone":"string", "items":[{"dish_id":"string","quantity":1}], "delivery_area":"string"}`<br>Rules: normalized TeleBirr `09`/`07` + 8 digits; `1..50` unique items; `quantity` `1..20`; served `delivery_area` | `201 Created` (`Location: /v1/orders/{id}`) -> `{"data": Order}` | `400` Malformed JSON or unknown fields<br>`422` Field validation failure (`phone`, `delivery_area`, `items`, `items[i].dish_id`, `items[i].quantity`) or unknown `dish_id`<br>`500` Internal Server Error |
| `GET` | `/v1/orders/{id}` | Path: `id` (`string`) | `200 OK` (`Cache-Control: no-store`) -> `{"data": Order}` | `404` Order not found<br>`500` Internal Server Error |
| `PATCH` | `/v1/orders/{id}` | Path: `id` (`string`)<br>Body: `{"status":"string"}` (allowed transitions: `placed -> accepted -> cooking -> on_the_way -> delivered`) | `200 OK` (`Cache-Control: no-store`) -> `{"data": Order}` | `400` Malformed JSON or unknown fields<br>`404` Order not found<br>`409` Illegal status transition<br>`422` Missing or invalid `status`<br>`500` Internal Server Error |

---

## Couriers Resource Design (`v1` — Day 64 Specification)

| Method | Path | Query / Request Payload | Success Status & Response Payload | Error Statuses |
| :--- | :--- | :--- | :--- | :--- |
| `GET` | `/v1/couriers` | Query: `status` (`offline`, `available`, `busy`, optional), `area` (delivery zone, optional), `page` (`int`, default `1`), `limit` (`int`, default `20`, max `100`) | `200 OK` -> `{"data":[{"id":"c1","name":"Dawit T.","phone":"0911223344","vehicle_type":"motorbike","area":"Bole","status":"available"}], "meta":{"page":1,"limit":20,"total":1,"pages":1,"filters":{}}}` | `400` Non-integer `page`/`limit`<br>`422` Invalid `status`, `area`, `page`, or `limit`<br>`500` Internal Server Error |
| `POST` | `/v1/couriers` | Body: `{"name":"Dawit T.","phone":"0911223344","vehicle_type":"motorbike","area":"Bole"}` | `201 Created` (`Location: /v1/couriers/c1`) -> `{"data":{"id":"c1","name":"Dawit T.","phone":"0911223344","vehicle_type":"motorbike","area":"Bole","status":"offline"}}` | `400` Malformed JSON<br>`422` Validation failed (invalid Ethiopian phone, unsupported `vehicle_type`, unknown `area`)<br>`409` Courier phone already registered |
| `PATCH` | `/v1/couriers/{id}` | Path: `id` (`string`)<br>Body (partial pointer fields): `{"status":"available","area":"Kazanchis"}` | `200 OK` -> `{"data":{"id":"c1","name":"Dawit T.","phone":"0911223344","vehicle_type":"motorbike","area":"Kazanchis","status":"available"}}` | `400` Malformed JSON or empty patch body<br>`404` Courier not found<br>`409` Illegal status transition (e.g., setting `offline` while actively assigned an `on_the_way` order)<br>`422` Invalid `status` or `area` |
## Security Posture (Day 63)

### Nine-Check Audit
| Check | Pass condition | Status |
| :--- | :--- | :--- |
| Login brute force | `429` after 5 attempts/min with `Retry-After` | Covered (`loginLimiter` on `POST /v1/auth/login`) |
| Cross-user object access | `404` on any resource not owned by caller | Covered (`cmd/api/policy.go` + `authz_test.go`) |
| Mass assignment on `PATCH` | Server-owned fields (`total_santim`, `user_id`) ignored/refused | Separate request structs + `DisallowUnknownFields` |
| Oversized body | `400` instead of hanging | `http.MaxBytesReader` on write routes |
| `?limit=9999999999` | Clamped to `100` | Enforced in pagination helper |
| Error verbosity | No stack trace, file path, or SQL in responses | Single error door (`writeError`) |
| CORS whitelist | Unlisted origin gets no `Allow-Origin` header | Exact-match origin whitelist |
| Secrets | None in repo or logs | Env vars only; `JWT_SECRET` required at startup |
| Security headers | `nosniff`, `DENY`, and `Vary` present | `secureHeaders` + `enableCORS` + `requireAuth` |

### Residual Risks (Known & Deferred)
* **Single-process rate limiter:** Counts live in memory per instance; multi-instance deployments (Day 98) need a shared store such as Redis.
* **HTTPS / HSTS:** Local dev uses plain HTTP. TLS terminates at the reverse proxy in production, and HSTS (`Strict-Transport-Security`) is deferred until TLS is live.
* **Secret rotation:** `JWT_SECRET` is loaded from the environment without automated rotation yet.
* **Trusting `X-Forwarded-For`:** Currently keys unauthenticated traffic on `r.RemoteAddr` so clients cannot spoof `X-Forwarded-For` to bypass the limiter.
