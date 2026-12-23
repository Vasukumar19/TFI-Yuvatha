# AGENTS.md â€” TFI Yuvatha Engineering Rules

Read this file before making any change in this repository.

## Project Summary
TFI Yuvatha is a mobile-first web app where fans of rival Telugu film heroes play real-time 1v1 quiz battles that score points for their hero's fanbase, plus a daily 5-question solo round and the 7-mode Fan Studio (`Dream Cast`, `Fanbase Draft`, `Dialogue Factory`, `Multiverse Casting`, `Flop Doctor`, `Fan Court`, `Release Clash`).

## Reference Inputs (DO NOT MODIFY OR DELETE)
- `prototype/` contains the 23 Stitch prototype folders (`01_home_poster_wall/` through `16a_create_release_clash/`, relative links fixed) as **visual reference only**. They have no backend and contain known bugs (exposed `data-correct`, skipped Round 4, inconsistent totals).
- `docs/frontend-audit/` contains the complete reverse-engineering audit of those 23 screens.
- Phase 0 specs (source of truth for implementation):
  - [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)
  - [docs/DATABASE.md](docs/DATABASE.md)
  - [docs/API_CONTRACT.md](docs/API_CONTRACT.md)
  - [docs/WEBSOCKET_PROTOCOL.md](docs/WEBSOCKET_PROTOCOL.md)
  - [docs/GAME_RULES.md](docs/GAME_RULES.md)

## Tech Stack (Locked)
- **Frontend**: React, TypeScript, Vite, Tailwind CSS (compiled â€” **no CDN**), React Router, TanStack Query.
- **Backend**: Go, Gin, **single modular monolith** under `backend/internal/` (`auth`, `users`, `heroes`, `questions`, `matchmaking`, `battle`, `scoring`, `rankings`, `studio`, `voting`, `moderation`).
- **Real time**: WebSockets in the same Go service via `coder/websocket`.
- **Database**: PostgreSQL with `pgx/v5` and `goose` SQL migrations (`backend/db/migrations/`).
- **Redis**: Matchmaking queues, presence/heartbeats, invite codes, rate limits, hot active battle/draft state.
- **Local dev**: Docker Compose (`docker-compose.yml`).
- **Forbidden infra**: No Kubernetes, NATS, Envoy, or microservices.

## Non-Negotiable Engineering Rules
1. **Server is the sole authority** for identity, timers, answers, scores, winners, coin budgets, draft turns, and moderation status.
2. **Never send `correct_option` before a round closes.** Never send `creator_id`/`handle` or pre-vote tallies on blind Studio items before the user votes.
3. **Append-only `score_ledger`**: Every point award is a row in `score_ledger`; totals derive from it. Battle settlement must be idempotent (cannot award points twice).
4. **Database safety**: Every migration uses `-- +goose Up` and `-- +goose Down`. Enforce uniqueness in PostgreSQL (`UNIQUE` constraints on votes, reports, daily attempts, battle answers, ledger idempotency keys).
5. **Tenglish dialogues rule**: All Tenglish UI dialogues live in a single file `frontend/src/data/dialogues.ts` (extracted verbatim from the 23 prototype screens). **Do not invent new Tenglish lines. No Telugu script.**
6. **No invented film facts**: Only seed obvious placeholder rows clearly marked `TEST`. Real verified trivia and Dream Cast talent CSVs will be supplied by the project owner.
7. **Text moderation everywhere**: Every user-supplied text field (including nicknames, titles, poll options, punchlines, script fixes, court sides) must pass server-side safety filtering blocking abuse, personal lives, families, caste, or region topics.
8. **Assets**: Store optimized images inside `frontend/src/assets/` (no `cdn.tailwindcss.com`, no external `lh3.googleusercontent.com/aida/...` URLs, no multi-MB inline base64 PNGs).
9. **Mobile-first**: Every screen must work cleanly at **360px** width with zero horizontal scrolling.
10. **Secrets**: Keep all secrets in environment variables (`.env` is gitignored; document keys in `.env.example`).
11. **Prototype fixes**: Do not copy prototype bugs (fix Round 4 skip after Interval, dynamic wrong-option highlight, server-computed sums, `#03` before `#04` ordering, all 10 heroes on Rankings, Multiverse `13` updated to match `13a`).
12. **Phase discipline**: After each phase, run tests, report exact commands to verify, list anything unfinished, and **stop**. Never claim something works unless you actually ran it.

## Commands (Local)
- Start stack (with Docker Desktop running): `docker compose up --build`
- Backend tests: `cd backend; go test ./...`
- Frontend typecheck & build: `cd frontend; npm run typecheck; npm run build`
- Migrations (via goose CLI or container): `goose -dir backend/db/migrations postgres "$DATABASE_URL" up`
- Codegen (via sqlc CLI): `cd backend; sqlc generate`