# HookFlow

Reliable webhook delivery in Go: PostgreSQL, Redis Streams, a worker pool, retries with backoff, and a dead-letter queue.

![HookFlow demo](docs/demo.gif)

When something happens in one system (a payment succeeds, an order ships), another system usually needs to hear about it. That message is a webhook: an HTTP POST from one server to another. Sending one is easy. Making sure it actually arrives, even when the other side is slow, down, or restarting, is the hard part.

HookFlow is a small webhook relay that takes that problem seriously. It accepts events fast, stores them safely, and delivers them in the background with retries, signatures, and full delivery history. It's the same pattern Stripe, GitHub, and Razorpay use for their webhooks, built small and honestly.

## The idea in one example

Say Razorpay needs to tell a shop called ChaiKart that a payment went through.

1. Razorpay sends the event to HookFlow's API.
2. HookFlow saves it in Postgres and replies `202 Accepted` in milliseconds. Razorpay is done.
3. In the background, a worker picks up the event and POSTs it to ChaiKart's server, signed so ChaiKart can verify it really came from HookFlow.
4. If ChaiKart's server is down, HookFlow retries after 2s, 4s, 8s, 16s. If it still fails, the event is parked in a dead-letter state for a human to look at, never silently lost.

Accept fast, save first, deliver reliably.

## Architecture

![HookFlow architecture](docs/architecture.png)

The system is split into two programs that share one codebase:

- API service: accepts events, validates them, and writes the event plus an outbox row to Postgres in a single transaction. A background dispatcher moves outbox rows onto a Redis Stream every second.
- Worker service: a pool of goroutines reading jobs from the Redis Stream through a consumer group, delivering them over HTTP, and recording every attempt back in Postgres.

Postgres is the source of truth. Redis is just the conveyor belt that hands each job to exactly one worker.

## What happens when things go wrong

This is the part HookFlow is really about.

- Redis is down: the API keeps accepting events. They wait in the Postgres outbox and are published as soon as Redis is back (the transactional outbox pattern).
- The destination returns 500 or times out: the job is parked in a Redis sorted set and retried with exponential backoff plus jitter, so a recovering server isn't hit by a wall of retries all at once.
- The destination returns 404 or 401: that won't fix itself, so the event goes straight to dead letter instead of being retried pointlessly.
- A worker crashes mid-delivery: the job stays in the Redis pending list. A reclaimer finds jobs stuck for over a minute and hands them to a live worker.
- A job gets processed twice: every worker checks the event's status in Postgres first, so a finished event is never delivered again from our side.

HookFlow promises at-least-once delivery, not exactly-once. In rare crash windows a destination can receive the same event twice, so every request carries a stable `X-HookFlow-Event-ID` the receiver can use to ignore duplicates.

## Dashboard

The Next.js dashboard lists recent events and lets you filter them by delivery status.
Open an event to inspect its payload and delivery-attempt timeline.
Dead-lettered events can be replayed with one click from the dead-letter list or event details.
The event list refreshes automatically, and an event in flight refreshes while it is queued, processing, or retrying.

![HookFlow landing page](docs/screenshots/landing.png)
Landing page.

![HookFlow events list](docs/screenshots/events.png)
Live events list and status filters.

![HookFlow delivery inspector](docs/screenshots/inspector.png)
Event details, payload, and delivery-attempt timeline.

![HookFlow dead letters](docs/screenshots/dead-letters.png)
Dead-letter list with replay actions.

### Running the dashboard

Start the API with `CORS_ORIGIN` set to the dashboard's exact origin (default `http://localhost:3000`). If the dashboard runs on another host or port, update `server/.env` and restart the API. Multiple trusted origins can be comma-separated. From the repository root:

```
cd client
npm install
copy .env.local.example .env.local
npm run dev
```

Open [http://localhost:3000](http://localhost:3000).

The client reads `NEXT_PUBLIC_API_URL`; its local default points to `http://localhost:8080`.

## Delivery details

Every webhook is a POST with the original JSON payload and these headers:

| Header | Purpose |
| --- | --- |
| `X-HookFlow-Event-ID` | Stable ID for deduplication |
| `X-HookFlow-Event-Type` | e.g. `payment.success` |
| `X-HookFlow-Timestamp` | When it was signed (Unix seconds) |
| `X-HookFlow-Signature` | `sha256=` HMAC of `timestamp.body` using the endpoint's secret |

Any 2xx response counts as delivered. 5xx, 408, 429, and network errors are retried up to 5 attempts. Other 4xx responses go straight to dead letter.

## API

Everything lives under `/api/v1` and speaks JSON:

| Method | Path | What it does |
| --- | --- | --- |
| POST | /api/v1/events | Accept an event (returns 202 + event ID) |
| GET | /api/v1/events?status=&limit= | List events, newest first, optionally filtered by status (limit 1-200, default 50) |
| GET | /api/v1/events/{id} | One event with its payload and every delivery attempt |
| POST | /api/v1/events/{id}/replay | Re-send a dead-lettered event (returns 202) |
| POST | /api/v1/endpoints | Register a destination; returns a whsec_ signing secret, shown only once (201) |

Replay only works on events in `dead_letter` (anything else gets a 409), and it continues the attempt numbering, so the history stays complete. A replayed event gets one fresh try and goes back to `dead_letter` if it fails again. Endpoint IDs are 3-64 characters of lowercase letters, digits and dashes, URLs must be absolute http(s), and registering a duplicate ID returns 409. The API allows browser calls from the exact trusted origins listed in `CORS_ORIGIN` (default `http://localhost:3000`; multiple origins can be comma-separated) so the dashboard can talk to it directly.

## Tech stack

- Go (standard library `net/http`, no web framework)
- PostgreSQL with `pgx`
- Redis Streams and sorted sets with `go-redis`
- Docker Compose for local Postgres and Redis

## Project structure

```
HookFlow-Webhook/
├── docker-compose.yml          Postgres + Redis for local dev
├── docs/
│   ├── architecture.png        architecture diagram
│   └── screenshots/            dashboard screenshot placeholders
├── server/
│   ├── cmd/
│   │   ├── api/                API service (accepts events, runs the dispatcher)
│   │   ├── worker/             worker pool, retry scheduler, reclaimer
│   │   └── receiver/           sample receiver that verifies signatures (for testing)
│   ├── db/                     SQL schema, one file per table, plus dev seed data
│   ├── internal/
│   │   ├── config/             settings from environment variables
│   │   ├── events/             event types, validation, HTTP handler
│   │   ├── endpoints/          register destination endpoints
│   │   ├── store/              all Postgres queries
│   │   ├── queue/              all Redis Streams and retry-queue operations
│   │   ├── dispatcher/         outbox to Redis mover
│   │   ├── worker/             delivery, worker pool, backoff, crash recovery
│   │   └── httpx/              JSON response helpers
│   └── scripts/
│       └── sendevents/         fires a batch of test events at the API
└── client/
    ├── app/
    │   ├── page.tsx            landing page
    │   └── dashboard/
    │       ├── layout.tsx      dashboard navigation shell
    │       ├── page.tsx        event list
    │       ├── events/[id]/    event detail inspector
    │       └── dead-letters/   dead-letter list and replay
    ├── components/             landing and dashboard UI
    └── lib/                    API client and formatting helpers
```

## Running it locally

You'll need Go 1.22+ and Docker.

1. Start Postgres and Redis from the repo root. The SQL files in `server/db/` run automatically the first time:

   ```
   docker compose up -d
   ```

2. Create `server/.env` using `server/.env.example` as a template. Set `DATABASE_URL` to your Postgres connection string; `REDIS_URL` defaults to the local Redis instance, and `CORS_ORIGIN` defaults to `http://localhost:3000`. Set `CORS_ORIGIN` to the dashboard's exact scheme, host, and port; comma-separate values if the dashboard has multiple trusted origins.

   A hosted Postgres like Neon works too: use its direct (non-pooled) connection string.

3. From `server/`, start each program in its own terminal:

   ```
   go run ./cmd/receiver
   go run ./cmd/api
   go run ./cmd/worker
   ```

## Trying it out

Send an event:

```
curl -X POST http://localhost:8080/api/v1/events \
  -H "Content-Type: application/json" \
  -d '{"event_type":"payment.success","endpoint_id":"chaikart-main","payload":{"amount":499}}'
```

You'll get back something like `{"id":"evt_c4bf176e6158b3c1","status":"queued"}`, and within a second the receiver prints the delivered event.

Send a batch of 50 concurrent events:

```
go run ./scripts/sendevents -n 50 -c 10
```

Watch failures and retries by making the sample receiver fail on purpose:

```
FAIL_RATE=100 go run ./cmd/receiver
```

(On Windows PowerShell: `$env:FAIL_RATE="100"` first, then `go run ./cmd/receiver`.)

The worker log shows each retry waiting a little longer, ending in dead letter after the fifth attempt:

```
evt_c62440b9735eb40b retry #2 in 2.12s
evt_c62440b9735eb40b retry #3 in 4.547s
evt_c62440b9735eb40b retry #4 in 8.45s
evt_c62440b9735eb40b retry #5 in 16.282s
evt_c62440b9735eb40b → dead_letter (500)
```

Every attempt is stored in the `delivery_attempts` table with its status code, duration, and error.

## The sample receiver

`cmd/receiver` stands in for a real destination like ChaiKart. In real life that code belongs to whoever receives the webhooks, not to HookFlow. It's included to show how a receiver should verify HookFlow's signature: recompute the HMAC over the raw body and compare it in constant time. A production receiver should also reject timestamps older than a few minutes to block replayed requests.

## Results

To see how it holds up, a batch of 51 events was sent through with the sample receiver failing 30% of requests at random. All 51 were delivered. 12 failed on their first try; 10 of those got through on the second attempt and the last 2 on the third, with zero dead letters.

## Known trade-offs

- Delivery order across events isn't guaranteed. Parallel workers trade ordering for throughput.
- Moving a retry from the sorted set back to the stream is two Redis commands. A crash between them can drop that one retry (the event stays safe in Postgres as `retrying`). A Lua script would make it atomic.
- Replay updates Postgres and then publishes to Redis as two separate steps. If Redis is down at that exact moment, the event stays `queued` without a job. Routing replays through the outbox would close this gap.
- Signing secrets are stored in plain text because workers need them to compute signatures. A production system should encrypt them at rest.
- Destination URLs aren't yet checked against private or internal IP ranges (SSRF). In production you'd resolve the host and block 10.x, 172.16-31.x, 192.168.x, 127.x and 169.254.x, both at registration and at delivery time.

## Roadmap

- Go unit tests for backoff and `decideStatus`
- SSRF protection for destination endpoint URLs
- Encrypting endpoint secrets at rest
- Deployment: Vercel for the client, Railway or Render for the Go services, Neon for Postgres, and Upstash for Redis
- Metrics and observability