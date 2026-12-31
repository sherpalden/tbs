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
belongs to the scaled design below (the payment workers and reservation sweeper):

- A **reconciler** (or a provider webhook), keyed by the idempotency key, queries
  the gateway for the true charge status and then settles the booking —
  `CONFIRMED`, or `FAILED` with the inventory released.
- Reservations carry an expiry so a never-resolved `PENDING` is swept back into
  availability after a grace period.

The mock gateway is deterministic, so the demo only exercises the clear
approved/declined paths; the in-doubt `PENDING` case is designed for, not
simulated.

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
- **`booking_items` as a child table, not a JSONB array** — items are an
  aggregate-internal value list: never queried or mutated on their own, and
  carrying none of the no-oversell invariant (that lives in `event_inventory`).
  So embedding them as a JSONB array on `bookings` would be equally valid and
  would drop a query/join from every read. Kept relational here for per-item
  constraints (defense-in-depth) and clarity; the multi-region "my bookings"
  read-model projects them as a single document regardless.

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

## Non-Functional Design — Single Region (at scale)

Targets below aren't implemented — this describes how the design scales to
**~1M DAU / ~50k peak concurrent within one region**. Multi-region HA builds on
this foundation and is covered separately.

The architecture separates three planes that scale and fail independently —
**reads**, **writes**, and **asynchronous payment**:

```
                      Clients (browser / SPA)
                              │  HTTPS  (X-User-Id, Idempotency-Key)
                              ▼
            ┌─────────────────────────────────────────┐
            │  CDN / Edge                              │  caches GET /events +
            │  TLS · WAF / rate-limit                  │  availability (short TTL)
            └─────────────────────────────────────────┘
                              │  cache miss / all writes
                              ▼
            ┌─────────────────────────────────────────┐
            │  Regional Load Balancer                  │  spreads across AZs
            └─────────────────────────────────────────┘
                              ▼
            ┌─────────────────────────────────────────┐
            │  Stateless App   (AZ-a · AZ-b · AZ-c)    │  Go net/http · autoscaled
            └─────────────────────────────────────────┘  · behind PgBouncer
              READ │                         │ WRITE (one short tx)
                   ▼                         ▼
       ┌────────────────────┐   ┌─────────────────────────────────┐
       │  Read Replicas     │   │  Postgres Primary               │
       │  /events,/bookings,│   │  guarded decrement (no oversell)│
       │  availability      │   │  + PENDING booking + outbox row │
       │  async WAL, stale- │   │  — all in ONE transaction       │
       │  tolerant          │   └─────────────────────────────────┘
       └────────────────────┘      │ sync repl.         ▲ settle
                                    ▼                    │ (CONFIRMED /
                           ┌──────────────────┐         │  FAILED+release)
                           │ Sync Standby (AZ)│         │
                           │ lossless failover│         │
                           └──────────────────┘         │
   ── asynchronous payment plane ────────────────────────────────────────
     Primary→Outbox ─▶ Relay ─▶ Queue ─▶ Payment Workers ─▶ Payment Provider
                                 (buffers    (autoscale on queue   (external,
                                  the spike)  depth; charge         the slow I/O)
                                              idempotently)
     Reservation Sweeper (cron): expire never-settled PENDING → return inventory
```

**The decoupling that makes it scale.** Today payment is a synchronous saga step.
At scale the slow external call is lifted off the request path: the request
commits **one short transaction** — guarded decrement + `PENDING` booking + a
**transactional outbox** row, all atomic — and returns `202 Accepted`. A relay
tails the outbox and publishes a payment job to a queue; **workers** charge the
provider idempotently and settle the booking (`CONFIRMED`, or `FAILED` + release
the held inventory). The outbox avoids the dual-write problem — the payment job
can't be lost or orphaned relative to the booking — and the request path makes no
external calls at all.

Why the three targets hold:

- **Performance (booking p95 < 500ms).** The synchronous request is one short
  indexed transaction (~8 ms, dominated by the WAL commit) — no scans, no long
  locks, no payment round-trip on the hot path. Reads are edge-cached /
  replica-served (short TTL, tolerant of brief staleness); writes stay on the
  primary. PgBouncer bounds DB concurrency.
- **Scale (1M DAU / 50k concurrent).** By Little's Law (in-flight =
  arrival-rate × service-time), a peak ~500 bookings/s × ~8 ms leaves only a handful of
  requests in flight, so the app tier scales for *availability*, not throughput.
  The real concurrency — `payment-latency × booking-rate` — is isolated in the
  worker pool, which autoscales on queue depth. The queue also absorbs spikes; a
  virtual **waiting room** can front very hot on-sales to bound the thundering
  herd.
- **Availability (single region ≈ 99.95%; four nines reached with multi-region, below).** Stateless app across AZs behind the regional LB (no
  in-process state → freely replaceable); Postgres primary + **synchronous
  standby** in another AZ — because the primary waits for the standby to confirm
  each commit, failover promotes the standby without losing a single confirmed
  booking. A provider outage backs up the queue instead of failing user requests.

**Per-region capacity — a worked estimate.** The claim "scales for availability,
not throughput" has arithmetic behind it, derived *per region* from the two real
choke points — the **payment gateway rate limit** and the **DB connection pool** —
with sample values: gateway 200 TPS, payment latency 2 s, write-primary pool 30,
reserve tx ~8 ms, settle tx ~4 ms. Each resource's safe sustainable rate follows
from Little's Law (`in-flight = rate × hold-time`), leaving headroom so nothing
queues:

- **Payment gateway** — raw 200 TPS; run at ~80% to avoid `429`s → **~160
  bookings/s**.
- **DB write primary** — each booking holds a connection for `8 ms (reserve) +
  4 ms (settle) = 12 ms`. The settle is run by a *payment worker*, so workers draw
  on the pool too — but only for the short settle, never across the 2 s payment
  call. `30 / 0.012 = 2,500/s` at full pool; at 70% utilization → **~1,750
  bookings/s**.
- **App tier** — thousands/s on cheap goroutines; never the wall.

The binding constraint is the **gateway** — safe sustained throughput **≈ 160
bookings/s per region**, with the DB pool ~11× idle. In-flight at that operating
point:

| Stage | `rate × hold-time` | In-flight |
| ----- | ------------------ | --------- |
| Sync request path | 160 × 8 ms | **~1** (up to ~4 during an admitted burst) |
| DB connections (reserve + worker settle) | 160 × 12 ms | **~2 of 30** (`ρ ≈ 0.06` → no PgBouncer wait) |
| Payment calls / busy workers | 160 × 2 s | **~320** |

Concurrency is placed deliberately: **near-zero on the request path and in the
connection pool** (where it's expensive — blocked users, pinned connections, row
locks) **and ~320 in the worker pool** (where it's cheap I/O-wait, holding no lock
and no user connection). The worker pool is sized to `gateway_rate ×
payment_latency` (≈ 320–400) and autoscales on queue depth; the queue absorbs
demand bursts (a peak ~500/s, or a 50k flash-sale spike) and drains at the
sustained ~160/s, with the waiting room admitting no faster than that. **Scaling
order follows the binding constraint:** raise the gateway limit first (the DB has
headroom to ~1,750/s); past that the write primary binds, and sharding it is
exactly the multi-region step below.

**Trade-off.** Decoupling makes the booking contract **asynchronous** — `POST`
returns `202` + a `PENDING` booking the client polls (or is pushed) to its final
status — and inventory is held a little longer, which is why the sweeper exists.

**Remaining ceiling.** The single write primary is the one component a single
region can't scale horizontally — deliberately, because that is exactly what the
multi-region design (next) picks up from here.

## Non-Functional Design — Multi-Region (global latency + surviving region loss)

Single-region multi-AZ already gives strong availability (~99.95%), but the
assignment's **four-nines (99.99%) design intent** needs more — an AZ standby is
useless if the *entire* region is gone. Two requirements push past a single
region: **global read latency** (p95 < 500ms for users far from the one region)
and **surviving a whole-region outage**. Multi-region is just **N copies of the
single-region stack**, plus a global entry layer and a data-placement scheme —
and it is the layer that **reaches four nines**: a single **AZ** failure is masked
by the in-region synchronous standby, and a whole-**region** failure is survived
by the others (every region serves reads, and writes continue for all events not
homed in the dead region), so no single AZ-or-region outage takes the platform
down.

The principle that avoids distributed-write pain: **the data partitions cleanly
by event.** An event's inventory is touched only by bookings for that event, so
each event gets a **home region** (from its venue's country → region map), and
that region is the single writer for its inventory and bookings. No two regions
ever write the same row → no oversell, and no cross-region consensus on the hot
path.

```
                   Global entry — anycast / GeoDNS
      reads → nearest region   ·   writes → event's HOME region
        │                          │                          │
        ▼                          ▼                          ▼
   ┌─────────────┐        ┌─────────────┐        ┌─────────────┐
   │  Region EU  │        │  Region AP  │        │  Region US  │
   │ full single-│        │ full single-│        │ full single-│
   │ region stack│        │ region stack│        │ region stack│
   ├─────────────┤        ├─────────────┤        ├─────────────┤
   │ PRIMARY: EU │        │ PRIMARY: AP │        │ PRIMARY: US │
   │ + sync      │        │ + sync      │        │ + sync      │
   │   standby   │        │   standby   │        │   standby   │
   │ replica AP  │        │ replica EU  │        │ replica EU  │
   │ replica US  │        │ replica US  │        │ replica AP  │
   └─────────────┘        └─────────────┘        └─────────────┘
         └─── async cross-region replication (read-only, small lag) ───┘

   intra-region primary↔standby = synchronous   (lossless failover)
   cross-region replicas        = asynchronous  (small lag, read-only)

   Write      : SG user → London (EU) event → nearest app (AP) forwards → EU
   Read       : served from the nearest region's local replicas (any shard)
   My bookings: CDC streams every shard → global user_id-keyed read-model
   Catalog    : one global events primary, replicated read-only to all regions
```

**Three data classes, placed differently:**

| Data | Placement | Why |
| ---- | --------- | --- |
| Event catalog (name, venue, deadline, `home_region`) | one global primary, replicated read-only everywhere | tiny write volume; must be globally consistent and readable |
| Inventory + bookings (hot, contended) | sharded by event home region; **one writer per shard** | single-writer correctness per event |
| "My bookings" read-model | global, CDC-fed, keyed by `user_id` | resolves the cross-shard scatter-gather (below) |

**Routing — reads by proximity, writes by data-home.** Reads (`/events`,
availability, `/bookings`) go to the user's **nearest region**, served from local
replicas — the global read-latency win. Writes (`POST /bookings`) must reach the
event's **home-region primary**: the nearest region terminates TLS, then forwards
the write to the home region if it isn't local. Example: a Singapore user booking
a London (EU) event browses from AP replicas, but the booking is forwarded AP → EU
and runs the normal single-region write path there. That write pays one
cross-region round trip — unavoidable, since a shared inventory row has exactly
one home. It only costs when buyer and event sit in different regions, which for
concerts is the minority (locals buy local events) — an explicit assumption the
design rests on.

**Cross-region replication is asynchronous.** Within a region the primary↔standby
link is synchronous (lossless, as above); across regions it is **asynchronous** —
you can't wait for an ocean-crossing acknowledgment on every commit without
blowing the latency budget. So cross-region replicas lag by a small window and are
read-only. That lag is the price of fast writes, and it has one consequence worth
stating plainly: **cross-region failover is not lossless.**

**"My bookings" across shards.** Because a booking is co-located with its event's
inventory, one user's bookings are scattered across every region whose events they
booked. Rather than fan out and merge on each request, a **CDC (change-data-
capture) stream** projects every region's bookings into a global, `user_id`-keyed
**read-model**, so "my bookings" stays one local, keyset-paginated read. Cost:
it's eventually consistent — a fresh booking appears after a short lag.

**Surviving a region outage (the sharp edge).** A region is the *only* writer for
its events, so losing all of (say) EU means EU events can't be booked until
something resolves it. Two options, and the choice reflects the project's
"correctness over a convenient guess" philosophy:

- **Default — graceful degradation:** EU events stay fully **browsable** from
  replicas in surviving regions, but booking them returns "temporarily
  unavailable" until EU recovers. **Zero data loss**, and the blast radius is just
  one region's events — every other region's events and all reads stay up.
- **Operator-triggered promotion (DR):** for a prolonged outage, an operator
  promotes EU's async replica (held in another region) to primary. Booking
  resumes, at the cost of possibly losing the last few seconds of EU writes (the
  async-replication window) and requiring the dead region to be **fenced** so it
  can't return as a second writer (split-brain → double-selling).

Automatic promotion is deliberately avoided: silently promoting an async replica
can lose or double-sell confirmed bookings, so for a never-double-sell system that
failover is a conscious trade, not a reflex.

**The honest trade-offs:**

- **Cross-region failover can lose a few seconds of writes** — the direct cost of
  async replication; you can't make it lossless without taxing every write with a
  cross-region commit.
- **Cross-region writes pay the round trip** — mitigated, not removed, by
  home-region sharding; rests on the locals-buy-local assumption.
- **"My bookings" is eventually consistent** — read-model lag.
- **Operational weight** — N full stacks, CDC pipelines, shard-aware write
  routing, fencing. Multi-region is a real cost, justified here only by the
  global-latency and survive-region-loss requirements that drove us to it.
