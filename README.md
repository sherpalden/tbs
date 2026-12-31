# Ticket Booking System

An end-to-end concert ticket booking app. Users browse events, see live
availability per tier, and book tickets. The core design goal is **correctness
under concurrency** — a ticket is never sold twice.

> **Status:** backend (Go + Postgres) and frontend (React + TypeScript + Vite)
> both implemented.

## Assumptions

- **Multiple events, shared catalog.** Many events; all offer the same three
  tiers at the same prices (below). Only quantity varies per event.
- **Finite, enforced inventory.** Every `(event, tier)` stores a `capacity`
  (configured total) and a live `available` counter; `sold = capacity -
  available`. Both are strictly enforced in the database — this is what the
  no-double-booking guarantee protects.
- **Sales deadline per event.** Each event has a `sales_deadline`; bookings are
  accepted only before it.
- **Mocked users, no auth.** No user management or login, per the brief. A
  booking is attributed to a client-supplied `X-User-Id` header — the stand-in
  for the principal an auth middleware would inject.
- **Simulated payments.** No real provider; success/failure is simulated behind
  a swappable gateway interface.

## Tiers & Pricing

| Tier      | Price |
| --------- | ----- |
| VIP       | $100  |
| Front Row | $50   |
| GA        | $10   |

Fixed global catalog, displayed in USD. `internal/domain` is the single source
of truth for the tier set and prices; other layers delegate to it.

## Stack

| Layer    | Choice                                  |
| -------- | --------------------------------------- |
| Frontend | React + TypeScript (Vite)               |
| Backend  | Go, standard-library `net/http` router  |
| Store    | PostgreSQL (via `pgx`)                   |
| Run      | Docker Compose                          |

`net/http` (Go 1.22+ method/path patterns) over a framework: a handful of routes
don't justify the dependency, and the stdlib router covers method + path params.

## Running Locally

**Prerequisites:** Docker + Docker Compose.

**1. Backend + database** (Docker):

```bash
docker compose up --build        # starts Postgres + backend
```

- API: http://localhost:8080
- The backend **applies migrations and seed data on startup**, so the API is
  ready once the container is up. Health check: `GET /healthz`.

**2. Frontend** (Vite dev server):

```bash
cd frontend
npm install
npm run dev                      # http://localhost:5173
```

The dev server proxies `/api` to the backend on :8080, so the UI uses clean
same-origin URLs with no CORS. Switch the active mocked user from the header to
place bookings as different people.

### Backend only, against a local Postgres

```bash
docker compose up -d db                      # just Postgres
cd backend
DATABASE_URL="postgres://postgres:postgres@localhost:5432/tbs?sslmode=disable" \
  go run ./cmd/server
```

### Try it

```bash
curl localhost:8080/api/events
curl localhost:8080/api/events/evt_aurora/tiers

# Book 2 VIP + 4 GA. X-User-Id is the mocked user; Idempotency-Key makes the
# request safe to retry.
curl -X POST localhost:8080/api/bookings \
  -H 'Content-Type: application/json' \
  -H 'X-User-Id: user-42' \
  -H 'Idempotency-Key: demo-123' \
  -d '{"eventId":"evt_aurora","items":[{"tier":"VIP","quantity":2},{"tier":"GA","quantity":4}]}'
```

## API

| Method | Path                     | Description                               |
| ------ | ------------------------ | ----------------------------------------- |
| GET    | `/api/events`            | List events (with sales deadline)             |
| GET    | `/api/events/{id}/tiers` | Tier catalog + live availability              |
| POST   | `/api/bookings`          | Book 1+ tickets across one or more tiers      |
| GET    | `/api/bookings`          | The current user's bookings (`?status=`)      |
| GET    | `/api/bookings/{id}`     | Fetch a booking's status                      |

`GET /api/bookings` requires the `X-User-Id` header and returns that user's
bookings, newest first. `?status=` accepts `active` (default — not failed),
`all`, `confirmed`, `pending`, or `failed`.

**Pagination.** The two list endpoints (`/api/events`, `/api/bookings`) are
**cursor-paginated**: `?limit=` (default 20, max 100) and `?cursor=` (an opaque
token). They return an envelope `{ "items": [...], "nextCursor": "…" }`;
`nextCursor` is absent on the last page — pass it back as `?cursor=` to fetch the
next one. Cursors are **keyset-based** (`(timestamp, id)` — a timestamp sort key
plus a unique id tiebreaker), so paging is stable under concurrent inserts and
has no offset drift. The seed data includes 30+ events and a `user-demo` with 30
bookings so this is easy to exercise.

`POST /api/bookings` requires an `Idempotency-Key` header and an `X-User-Id`
header (the mocked user). Status codes:
`201` booked · `402` payment declined · `409` sold out · `410` sales closed ·
`404` unknown event/booking · `400` invalid request.

## Architecture

Packages are grouped **by domain, not by technical layer**, and split along axes
of independent change — the read path (`catalog`) and the write path (`booking`)
evolve and scale differently, so they're separate units, each owning its own
service + repository.

```
backend/
├── cmd/server/        # composition root: load config, open pool, migrate, wire, serve
├── internal/
│   ├── domain/        # entities + pure rules — the shared vocabulary (LEAF: no internal imports)
│   ├── config/        # env -> Config
│   ├── store/         # pool, Querier, WithTx, migrations runner
│   ├── catalog/       # read path:  service + repository
│   ├── booking/       # write path: service + repository + payment port  ← critical section
│   ├── payment/       # mock gateway (adapter implementing booking's port)
│   └── httpapi/       # router, middleware, handlers + DTOs (the HTTP adapter)
└── migrations/        # versioned SQL, embedded and applied on startup
```

**The one rule that keeps it honest:** dependencies point *inward* toward
`domain`; `domain` imports nothing internal, so it can't be in an import cycle.
Entities are shared across the booking and catalog packages, so they live in this
one leaf package rather than being scattered.

A few deliberate choices:

- **The service owns the transaction boundary**, not the repository. Repositories
  take a `store.Querier` (satisfied by both the pool and a `pgx.Tx`), so the
  service composes several repository calls inside one `WithTx` and makes them
  atomic. This is the mechanism behind no-double-booking.
- **Payment is a port + adapter.** `booking` defines the `PaymentGateway`
  interface it needs; `internal/payment` implements it; `main` injects it. The
  domain stays transport- and provider-agnostic.
- **`httpapi` is one package, not split per domain.** The HTTP contract
  (routing, middleware, error envelope, DTO conventions) changes along the
  *transport* axis and moves together — so it's one cohesive adapter exposing a
  single `NewRouter` constructor. Handlers never carry business logic.

## Frontend

React + TypeScript (Vite), organized by concern and kept dependency-light — the
only runtime dependency beyond React is TanStack Query.

```
frontend/src/
├── api/        # typed client + DTO types mirroring the backend contract
├── hooks/      # React Query hooks (events, tiers, book mutation)
├── user/       # mocked-user context (switch between preset users)
├── lib/        # formatting helpers (money, dates, tier labels)
├── components/ # presentational + container components
└── index.css   # one design-token stylesheet
```

- **Server state via React Query** — declarative fetching/caching; after a
  booking, the tier query is invalidated so availability updates immediately.
- **Typed API client** — a single `api` module; DTO types mirror the backend, so
  contract drift surfaces at compile time.
- **Mocked users** — a header switcher sends `X-User-Id`; booking as two
  different users demonstrates the no-double-booking scenario live.
- **Two views** — browse/book events, and **My bookings** (defaults to active;
  toggle to all) scoped to the selected user and refreshed after each booking.
- **UX** — per-tier availability bars, quantity steppers bounded by live
  availability and the per-order cap, and clear sold-out / sales-closed /
  payment-declined states.

## No Double-Booking (Concurrency)

Inventory is the single source of truth, guarded at the database level. Each
booking's reservation runs in **one transaction**, issuing a **single guarded
decrement** that covers every tier in the order
(`internal/booking/repository.go`):

```sql
UPDATE event_inventory ei
SET    available = ei.available - d.qty
FROM   unnest($2::text[], $3::int[]) AS d(tier, qty)
WHERE  ei.event_id = $1
  AND  ei.tier = d.tier
  AND  ei.available >= d.qty;   -- the guard: never oversell
```

- The `UPDATE` takes **row locks** on the matched inventory rows, so concurrent
  bookings of the same event-tier are serialized by Postgres — no read-then-write
  (TOCTOU) race. One statement also locks rows in a consistent order, avoiding
  the deadlock a per-tier loop could hit.
- The `available >= d.qty` guard means a short tier simply doesn't match; when
  fewer rows are updated than items requested, the reservation is rejected, the
  transaction rolls back, and the API returns `409 Conflict`. Orders are
  all-or-nothing across tiers.
- A `CHECK (available >= 0 AND available <= capacity)` constraint is a hard
  backstop even against buggy code.
- The **sales-deadline check runs inside the same transaction**, so a booking
  can't slip past the boundary.
- **Idempotency:** a unique index on `(user_id, idempotency_key)` makes retries
  safe and scopes keys per user — two users may pick the same key independently. A
  racing duplicate loses the insert and is turned into a replay of that user's own
  booking rather than a second booking or a double charge.

> We deliberately do **not** pre-check availability as validation — that's the
> double-booking race in disguise. The atomic decrement *is* the check.

## Booking Flow (Saga)

Payment is an external call, so it must not run inside the DB transaction (that
would pin the inventory row lock for the provider's full latency, wrecking
throughput). The booking is a small saga (`internal/booking/service.go`):

1. **Reserve (tx):** a single guarded decrement covering all tiers + deadline
   check + persist a `PENDING` booking.
2. **Pay (no tx):** charge the gateway, passing the idempotency key through so a
   retry can't double-charge.
3. **Settle (tx):** `CONFIRMED`, or on decline `FAILED` **+ release** the held
   inventory (compensation). A decline records a `failure_reason` on the booking
   so failures are explainable (surfaced in the API and UI). The mock's decline
   threshold is configurable via `PAYMENT_DECLINE_OVER_CENTS` to exercise this.

## Validation

Two kinds, two layers — *shape at the edge, semantics in the core*:

- **Input validation** (`httpapi`): a `Validate()` method on the request DTO —
  required fields, `quantity >= 1`, known tiers (delegated to `domain.ParseTier`
  so the tier set isn't duplicated), no duplicate tiers → `400`.
- **Business/stateful validation** (`booking` + `domain`): event exists, before
  deadline, enough inventory, per-order cap. Pure invariants are re-asserted in
  `domain.NewBooking` as defense in depth, since the service isn't only reached
  via HTTP.

## Failure Modes

The payment gateway is an external service, so a call can fail with an **unknown
outcome** (e.g. a timeout) — we genuinely cannot tell whether the charge
succeeded or failed. Guessing either way is unsafe: assume success and we may
hand out tickets never paid for; assume failure and release inventory for a
charge that actually went through. So the booking is deliberately left `PENDING`,
with its inventory still reserved — correctness over a convenient guess.

The cost of that choice is a **reservation that stays held** until something
resolves it. For this exercise we stop there intentionally; the proper resolution
belongs to the scaled design above:

- A **reconciler** (or a provider webhook), keyed by the idempotency key, queries
  the gateway for the true charge status and then settles the booking —
  `CONFIRMED`, or `FAILED` with the inventory released.
- Reservations carry an expiry so a never-resolved `PENDING` is swept back into
  availability after a grace period.

The mock gateway is deterministic, so the demo only exercises the clear
approved/declined paths; the in-doubt `PENDING` case is designed for, not
simulated.

## Non-Functional Design (at scale)

Targets below aren't implemented — this describes how the design reaches them for
~1M DAU / ~50k peak concurrent.

- **Availability (99.99%).** Stateless API behind a load balancer across multiple
  AZs; Postgres primary + synchronous standby with automated failover;
  multi-region active-passive closes the rest. No in-process state, so instances
  are freely replaceable.
- **Performance (booking p95 < 500ms).** The booking path is one short
  transaction with a single indexed `UPDATE` for the whole order — no scans, no
  long locks.
  Availability reads are cache/replica-served (short TTL, tolerant of brief
  staleness); writes stay on the primary. PgBouncer bounds DB concurrency.
- **Spikes.** API tier autoscales horizontally; for very hot events a virtual
  waiting room / queue smooths the thundering herd so the booking path sees
  bounded concurrency. Timeouts and backpressure isolate failures.

## Trade-offs & Decisions

- **Postgres over in-memory** — row locks + durability for free, exactly what
  correct booking needs.
- **Guarded atomic decrement** over `SELECT … FOR UPDATE` then update — fewer
  round-trips and the guard expresses the invariant directly; simpler than an
  optimistic version column for the same safety.
- **Idempotency keys** over dedup-by-payload — explicit, retry-safe, standard for
  payment-adjacent flows.
- **Saga over one big transaction** — you can't hold a DB transaction across an
  external payment call; reserve/settle with compensation is the correct shape.
- **Shared tier catalog, per-event inventory** — tiers/prices are fixed, so
  they're a domain constant; only quantity is persisted, per `(event, tier)`.
- **Simulated payments** keep the focus on the inventory/consistency problem.

## Testing

```bash
cd backend
go test ./...                    # fast domain unit tests, no infrastructure

# plus the DB-backed concurrency + idempotency tests (need Postgres running):
TEST_DATABASE_URL="postgres://postgres:postgres@localhost:5432/tbs?sslmode=disable" \
  go test ./...
```

Two layers, matching where correctness actually lives:

- **Domain unit tests** (`internal/domain`) — pure and fast, no infrastructure:
  the `NewBooking` invariants (quantity, duplicate tiers, per-order cap, missing
  user), price totals, tier parsing, and sales-deadline logic.
- **Integration tests** (`internal/booking`) — the no-double-booking and
  idempotency guarantees live in Postgres (row locks + the guarded decrement), so
  a mock can't prove them; these run against a real database. They fire many
  concurrent bookings at a tier with less capacity than demand and assert exactly
  capacity succeed (never oversold), and that concurrent requests with the same
  user + key create exactly one booking. They **skip automatically** when
  `TEST_DATABASE_URL` is unset, so `go test ./...` stays green without Docker.

Comprehensive coverage is a bonus per the brief; the focus here is the critical
concurrency invariant.
