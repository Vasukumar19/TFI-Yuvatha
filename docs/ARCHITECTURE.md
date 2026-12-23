# TFI Yuvatha â€” System Architecture (Phase 0)

## 1. High-Level Topology

One modular Go service owns both REST (`/api/v1/*`) and WebSocket (`/ws`) traffic, backed by PostgreSQL (source of truth) and Redis (hot ephemeral state). A single-page React/TypeScript frontend talks exclusively to this service.

```text
Browser (Mobile-first >= 360px)
  React + TS + Vite + Tailwind + React Router + TanStack Query
        â”‚
        â”œâ”€â”€ HTTPS /api/v1/*  (HttpOnly session cookie)
        â””â”€â”€ WSS   /ws        (coder/websocket, cookie auth)
                â”‚
                â–¼
     â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
     â”‚             Go + Gin Modular Monolith             â”‚
     â”‚  auth | users | heroes | questions | matchmaking  â”‚
     â”‚  battle | scoring | rankings | studio | voting    â”‚
     â”‚  moderation | health                              â”‚
     â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”¬â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”¬â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜
                         â”‚                   â”‚
                 pgx/v5                go-redis/v9
                         â”‚                   â”‚
                         â–¼                   â–¼
              PostgreSQL 16             Redis 7
       (durable truth, ledger,   (queues, presence, invites,
        questions, UGC, votes)    rate limits, hot room FSM)
```

No Kubernetes, NATS, Envoy, or microservices. The `battle` and `matchmaking` modules communicate through clean Go interfaces (`BattleStarter`, `ScoreRecorder`, `QuestionSource`) so the battle engine can be extracted into a separate process later if load requires it.

## 2. Repository Structure

```text
.
â”œâ”€â”€ prototype/                   # 23 Stitch reference screens (relative links fixed)
â”œâ”€â”€ docs/
â”‚   â”œâ”€â”€ frontend-audit/          # Completed 10-file prototype audit
â”‚   â”œâ”€â”€ ARCHITECTURE.md
â”‚   â”œâ”€â”€ DATABASE.md
â”‚   â”œâ”€â”€ API_CONTRACT.md
â”‚   â”œâ”€â”€ WEBSOCKET_PROTOCOL.md
â”‚   â””â”€â”€ GAME_RULES.md
â”œâ”€â”€ AGENTS.md
â”œâ”€â”€ docker-compose.yml
â”œâ”€â”€ .env.example
â”œâ”€â”€ backend/
â”‚   â”œâ”€â”€ go.mod
â”‚   â”œâ”€â”€ Dockerfile
â”‚   â”œâ”€â”€ sqlc.yaml
â”‚   â”œâ”€â”€ cmd/server/main.go       # Entrypoint, wiring, graceful shutdown
â”‚   â”œâ”€â”€ db/
â”‚   â”‚   â”œâ”€â”€ migrations/          # goose SQL migrations (00001..00003)
â”‚   â”‚   â””â”€â”€ queries/             # sqlc query files
â”‚   â””â”€â”€ internal/
â”‚       â”œâ”€â”€ config/              # Env config parser
â”‚       â”œâ”€â”€ platform/
â”‚       â”‚   â”œâ”€â”€ db/              # pgxpool initialization & ping
â”‚       â”‚   â””â”€â”€ redis/           # go-redis initialization & ping
â”‚       â”œâ”€â”€ health/              # /healthz & /readyz handlers + tests
â”‚       â”œâ”€â”€ auth/                # Guest cookie sessions, Google account linking
â”‚       â”œâ”€â”€ users/               # Profile, handle, 7-day hero change, friends
â”‚       â”œâ”€â”€ heroes/              # 10-hero catalog, fan counts
â”‚       â”œâ”€â”€ questions/           # CSV importer, 30-day no-repeat selection
â”‚       â”œâ”€â”€ matchmaking/         # Redis queue, 30s timeout, 8-char invites
â”‚       â”œâ”€â”€ battle/              # Authoritative quiz FSM, timers, WS hub, draft room
â”‚       â”œâ”€â”€ scoring/             # Append-only score_ledger, caps, settlement tx
â”‚       â”œâ”€â”€ rankings/            # Fanbase War (Mon 00:00 IST), Knowledge (200+ ans), Player, Studio
â”‚       â”œâ”€â”€ studio/              # Unified creation lifecycle + 7 mode handlers
â”‚       â”œâ”€â”€ voting/              # Unique blind votes + fixed one-tap chips
â”‚       â””â”€â”€ moderation/          # Multi-script safety filter, reports, 3-report auto-hide, admin queue
â””â”€â”€ frontend/
    â”œâ”€â”€ package.json
    â”œâ”€â”€ vite.config.ts
    â”œâ”€â”€ tsconfig.json
    â”œâ”€â”€ tailwind.config.js
    â”œâ”€â”€ postcss.config.js
    â”œâ”€â”€ index.html
    â”œâ”€â”€ Dockerfile
    â””â”€â”€ src/
        â”œâ”€â”€ main.tsx
        â”œâ”€â”€ index.css            # Compiled Tailwind + design tokens
        â””â”€â”€ App.tsx              # Phase 0 shell (live health check only)
```

*(Planned CLI commands in later phases: `backend/cmd/import-questions`, `backend/cmd/import-talent`.)*

## 3. Module Boundaries & Allowed Dependencies

| Module | Owns | May Call |
| --- | --- | --- |
| `config`, `platform/*`, `health` | Env, DB/Redis pools, liveness/readiness | stdlib only |
| `moderation` | Safety filter, reports, review queue | `platform/db`, `platform/redis` |
| `heroes` | 10-hero catalog | `platform/db`, `platform/redis` |
| `auth` | Sessions (`HttpOnly` cookie), Google linking, guest rate limits | `platform/db`, `platform/redis`, `moderation` |
| `users` | Profile, handle, hero switch (7-day lock), friendships | `platform/db`, `heroes`, `moderation` |
| `questions` | Question bank, CSV import, 30-day non-repeat picker | `platform/db` |
| `scoring` | `score_ledger` writer, daily/opponent caps, idempotent battle settlement | `platform/db` |
| `rankings` | Read models for Fanbase War, Knowledge, Player, Studio rankings | `platform/db`, `platform/redis`, `heroes` |
| `matchmaking` | Redis queues, ticket codes, presence, 8-char invites (10-min TTL) | `platform/redis`, `platform/db`, `users`, `heroes` |
| `battle` | 1v1 Quiz FSM, Daily Show FSM, Practice/Bot, Fanbase Draft FSM, WS hub | `platform/redis`, `platform/db`, `questions`, `scoring`, `matchmaking`, `users` |
| `voting` | Unified `community_votes` & fixed comment chips | `platform/db`, `platform/redis` |
| `studio` | Creation lifecycle & typed handlers for 7 Studio modes | `platform/db`, `users`, `moderation`, `voting`, `battle` (Draft) |

No circular imports. Handlers parse/validate HTTP or WS frames and delegate to service structs; SQL lives strictly inside repository/service files using parameterized `pgx/v5` queries and explicit `pgx.Tx` transactions.

## 4. Redis Keyspace Design (Phase 2â€“7)

| Key Pattern | Type | TTL | Purpose |
| --- | --- | --- | --- |
| `mm:queue:quiz` | ZSET (score = join unix ms) | none (cleaned on leave/match) | 1v1 quiz matchmaking queue |
| `mm:queue:draft` | ZSET (score = join unix ms) | none | 1v1 Fanbase Draft queue |
| `mm:ticket:{userId}` | HASH (`mode`, `heroId`, `joinedAt`, `code`) | 120s | Prevent duplicate queue joins |
| `invite:{code}` | HASH (`id`, `hostId`, `hostHeroId`, `mode`, `status`) | 600s (10 min) | Fast invite lookup & atomic claim |
| `presence:{userId}` | STRING (`connId`) | 30s (refreshed by ping) | Online status & disconnect detection |
| `online:users` | ZSET (score = last seen unix s) | pruned > 60s | Accurate online fans counter |
| `battle:{battleId}` | HASH / JSON snapshot | 3600s | Hot active battle state (mirrored to PG on each round!) |
| `battle:{battleId}:dc:{userId}` | STRING (`graceExpiresAt`) | 60s | Disconnect reconnect grace marker |
| `draft:{roomId}` | HASH + pick lock keys `draft:{roomId}:lock:{talentId}` | 3600s | Atomic snake-pick lock (`SET NX EX`) |
| `rl:{scope}:{key}` | STRING counter | window | Rate limits (guest creation, OTP/auth, votes, stickers, reports) |
| `cache:home` / `cache:rankings:{tab}:{period}` | STRING JSON | 15â€“60s | Hot read caching |

## 5. Server Restart Recovery & Durability

- Active battle metadata, chosen 5 question IDs, both players' starting heroes, and every submitted answer are **written to PostgreSQL as they happen** (not held solely in Go memory).
- On server restart, a battle resumes cleanly from PostgreSQL + Redis state (rehydrating the active round deadline from `round_expires_at` UTC).
- Final battle settlement runs inside a single PostgreSQL transaction guarded by `battles.settled_at IS NULL` (`UPDATE ... WHERE settled_at IS NULL RETURNING id`) plus a `UNIQUE` idempotency key on `score_ledger`.

## 6. Deployment & Timezone Model

- **All timestamps stored in UTC (`TIMESTAMPTZ`)**.
- Business-day boundaries computed explicitly in **`Asia/Kolkata` (IST, UTC+05:30)**:
  - Weekly Fanbase War reset: **Monday 00:00 IST**.
  - Daily ranked battle & opponent caps reset: **00:00 IST** (10 ranked battles/day, 3/same opponent/day).
  - Daily Morning Show (`First Day First Show`) reset: **06:00 IST** (streak + badge only, zero points).
  - Release Clash voting window: **Friday 18:00 IST â†’ Sunday 23:59 IST**.
- Single container host or VPS running `backend`, `frontend` (static Nginx/Caddy build), `postgres`, and `redis` behind TLS termination.