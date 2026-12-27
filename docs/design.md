# Addis Eats Backend API — Design Document

## 1. Scope

Addis Eats is a food-delivery API for Addis Ababa serving three roles: customers, couriers, and restaurants. It handles dish browsing, ordering, the order lifecycle, authentication/authorization, dish images, order notifications, real-time status streaming, and complaint triage.

**In scope (Must):**
- Public dish catalogue (`GET /v1/dishes`, `GET /v1/dishes/{id}`) and restaurant dish management (`POST`, `PATCH`, `POST .../image`).
- Order placement, role-scoped listing, detail view, and state-transition updates (`POST`, `GET`, `PATCH /v1/orders`).
- JWT authentication with refresh-token rotation and role/ownership authorization (404 for cross-user objects, 403 for wrong roles).
- Structured JSON logging with request IDs, graceful shutdown, OpenAPI/Swagger docs, and Postman/Newman contract tests.
- Advanced features: dish image upload validation, async notifications with retry/dedup, WebSocket order stream, and AI complaint triage.

**Out of scope (Will not):**
- **Live TeleBirr payment:** Money is modelled in integer santim and computed server-side, never charged externally.
- **Real database (PostgreSQL):** Module 5 swaps the in-memory stores behind the existing `Store` interfaces without changing handlers.
- **Multi-instance hub & rate limiter:** WebSocket hub and rate-limit counters are per-process in memory.
- **AI support assistant:** Deliberately limited to complaint triage (Day 67) so a hallucination cannot misstate an order's status.

**Should (only if Day 74 has room):**
- Background image resizing via the worker pool.
- Second notification channel (SMS) behind `notify.Notifier`.

## 2. Users & Order Lifecycle

| Role | Needs to | API Consequence |
| :--- | :--- | :--- |
| Customer | Browse dishes, place orders, watch live status, cancel while pending | Public catalogue, authenticated writes, `user_id` scoping |
| Courier | View assigned orders, update delivery progress | `courier_id` scoping, courier-only state transitions |
| Restaurant | Manage own dishes, view own orders, accept/reject | Ownership check on dishes, restaurant-only transitions |
| Operator | Verify health and trace requests in logs | `/v1/healthcheck`, structured logs with `request_id` |

### Order Status Transition Table

Illegal transitions return **422 Unprocessable Entity** (about state, not **403** permission).

| From | To | Allowed Role | Refusal |
| :--- | :--- | :--- | :--- |
| `pending` | `accepted` | restaurant | 422 if other state; 403 if wrong role |
| `pending` | `cancelled` | customer, restaurant | 422 if already accepted/preparing/delivered |
| `accepted` | `preparing` | restaurant | 422 if other state |
| `preparing` | `on_the_way` | courier | 422 if other state |
| `on_the_way` | `delivered` | courier | 422 if other state |
| `delivered` | *any* | none | 422 (terminal state) |
| `cancelled` | *any* | none | 422 (terminal state) |

## 3. Endpoint Contract

| Method & Path | Who | Purpose |
| :--- | :--- | :--- |
| `GET /v1/healthcheck` | public | Readiness probe |
| `POST /v1/auth/login` | public | Exchange credentials for token pair |
| `POST /v1/auth/refresh` | public | Rotate refresh token for new pair |
| `GET /v1/dishes` | public | Filtered, paginated dish catalogue |
| `GET /v1/dishes/{id}` | public | Single dish detail |
| `POST /v1/dishes` | restaurant | Add a dish to own menu |
| `PATCH /v1/dishes/{id}` | restaurant | Update own dish |
| `POST /v1/dishes/{id}/image` | restaurant | Upload image for own dish |
| `POST /v1/orders` | customer | Place an order |
| `GET /v1/orders` | authed | Own orders, scoped by role |
| `GET /v1/orders/{id}` | authed | One order, if owned |
| `PATCH /v1/orders/{id}` | authed | Status transition, if permitted |
| `POST /v1/complaints` | customer | Submit complaint for async triage |
| `GET /v1/orders/{id}/stream` | authed | Live order status via WebSocket |

### Specified Write Endpoints

**`POST /v1/orders`**
- **Auth:** `customer`
- **Request:** `{ "area": "Bole", "items": [{ "dish_id": "d2", "quantity": 2 }] }`
- **Notes:** Identity comes from the JWT, never the body. Total is computed server-side in integer santim.
- **Success:** `201 Created` `{ "data": { order } }` + `Location` header
- **Failures:** `400` malformed JSON; `401` missing/invalid token; `403` wrong role; `422` validation (`fields` object); `429` rate limit (`Retry-After`); `500` store error (no internal detail)

**`PATCH /v1/orders/{id}`**
- **Auth:** `authed` (customer, courier, or restaurant)
- **Request:** `{ "status": "cancelled" }`
- **Notes:** Policy checks ownership before domain checks `CanTransition(from, to, role)`.
- **Success:** `200 OK` `{ "data": { order } }`
- **Failures:** `400` malformed JSON; `401` missing/invalid token; `404` missing or not yours; `422` illegal state transition; `429` rate limit; `500` store error

## 4. Data Model & Invariants

**Entities:**
- `User`: `id`, `phone`, `role`, `password_hash`
- `Dish`: `id`, `restaurant_id`, `name`, `price_santim`, `is_fasting`, `image_key`, `image_type`
- `Order`: `id`, `user_id`, `courier_id?`, `restaurant_id`, `area`, `status`, `subtotal_santim`, `delivery_santim`, `service_santim`, `total_santim`, `created_at`
- `OrderItem`: `order_id`, `dish_id`, `quantity`, `unit_santim` (copied at order time so price edits never rewrite history)
- `Complaint`: `id`, `order_id`, `user_id`, `text`, `category`, `created_at`
- `RefreshToken` / `StreamTicket`: `hash`, `user_id`, `expires_at` (live in `auth` / `stream`)

**Invariants:**

| Must Always Be True | Enforced By | Violation |
| :--- | :--- | :--- |
| Order has at least one item | Validator | `422` with `fields.items` |
| `total = subtotal + delivery + service` | Domain (computed) | Impossible |
| Money is non-negative integer santim | Type & validator | Compile error / `422` |
| Status change follows transition table | Domain | `422` about state |
| Only owner may read/modify an order | Policy layer | `404` indistinguishable |
| Phone is valid Ethiopian mobile | Validator | `422` with `fields.phone` |
| Image key belongs to one dish | Upload handler | Old key deleted |

## 5. Architecture & Non-Functional Requirements

| Layer | Lives In | Responsibility |
| :--- | :--- | :--- |
| Transport | `cmd/api` | HTTP, JSON, status codes, middleware |
| Policy | `cmd/api` (`app.can*`) | Claims + object ownership checks |
| Domain | `internal/order`, `menu`, `user` | Business rules, zero HTTP imports |
| Store | Interfaces + in-memory maps | Persistence returning domain errors (`ErrNotFound`) |
| Services | `storage`, `notify`, `ai`, `jobs`, `stream` | External boundaries behind interfaces |

**Traced Request: `PATCH /v1/orders/{id}`**
1. `recoverPanic`, `requestID`, `logRequest`, `secureHeaders`, `CORS`
2. `rateLimit` -> `429`
3. `requireAuth` -> `401`
4. Decode & validate -> `400` or `422`
5. `store.ByID` -> `404` if missing
6. `app.can*` policy check -> `404` if not yours
7. `order.CanTransition(from, to, role)` -> `422` if illegal
8. `store.SetStatus` -> `500` if store fails
9. `hub.ToUser` (best-effort, non-blocking)
10. `pool.Submit(notify)` (best-effort, bounded queue)
11. `writeJSON` `200` `{ "data": order }`
12. `logRequest` emits one structured JSON line with status and duration

**Non-Functional Requirements:**
- **Latency:** Reads < 50ms locally (Postman assertion).
- **Throughput:** 200 requests, 20 concurrent, zero `500`s (load smoke check).
- **Recovery:** Panics never crash the process (panic middleware + pool tests).
- **Shutdown:** Clean drain within 20s (`shutdown_probe.sh`).
- **Security:** Day 63 checks passing (`audit.sh`).
- **Observability:** One structured JSON log line per request with `request_id`.

## 6. Three-Day Build Plan

| Day | Focus | Done When |
| :--- | :--- | :--- |
| 72 | Core resources, transition table, scoped lists | `make verify` green; endpoint table implemented |
| 73 | Auth, security audit, advanced features end to end | Audit passes; Postman collection covers matrix |
| 74 | Swagger, README, decisions, optional Should item | Fresh clone runs from README; demo rehearsed |
| 75 | Assessment & walkthrough (no coding) | Reading and demoing, not typing |
