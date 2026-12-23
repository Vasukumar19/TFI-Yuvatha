# TFI Yuvatha — Backend Implementation Roadmap

> This roadmap sequences backend development strictly by **data & runtime dependencies**, starting from a thin end-to-end **Vertical Slice #1** before broadening to social, Studio, and real-time Draft modes.

---

## 1. Recommended First Vertical Slice (MVP Core Loop)

**Goal**: Prove the core value proposition end-to-end with real persistence, auth, and authoritative WebSocket scoring.

> **Vertical Slice #1**: **OTP/OAuth Login + Handle Claim → Seeded 10-Hero Catalog + Persist Hero (`02`) → Friend-Invite OR Quick 1v1 Queue (`03`) → Authoritative 5-Round Live Quiz WS Engine (`04`, `05`, `05a`→R4, `05b`→R5 2×) → Atomic Battle Settlement & `score_ledger` (`06`) → Live Profile History (`08`) & Hero Rankings (`07`).**

**Why this slice first?**
- Covers the highest-risk engineering unknowns early: **auth identity, Redis hot-room FSM, server-clock synchronization, reconnect snapshot recovery, idempotent settlement, and anti-cheat grading**.
- Touches **10 of the 23 screens** (`01` core slice, `02`, `03`, `04`, `05`, `05a`, `05b`, `06`, `07`, `08`) and validates the exact data model needed by every later feature.
- Unblocks beta playtesting with real Telugu cinema questions long before building 7 Studio modes.

---

## 2. Dependency Graph

```mermaid
flowchart TD
    P0["Phase 0: Infra, DB, Redis, CI, OpenTelemetry"] --> P1["Phase 1: Auth, Profiles, 10-Hero Catalog, Question Bank"]
    P1 --> P2["Phase 2: Matchmaking + Private Invites + Quiz WS Engine"]
    P2 --> P3["Phase 3: Battle Settlement, Ledger, Rankings, Home Pulse"]
    P3 --> P4["Phase 4: Daily Morning Show, Practice Round, Rematch, Stickers"]
    P1 --> P5["Phase 5: Friends Graph, Safety/Moderation Engine, Reports"]
    P5 --> P6["Phase 6: Studio Core + Votes + Chips + Dialogue Factory + Dream Cast"]
    P6 --> P7["Phase 7: Release Clash + Flop Doctor + Multiverse + Fan Court"]
    P2 --> P8["Phase 8: Real-Time Fanbase Draft (1v1 Snake Pick WS)"]
    P5 --> P8
    P3 --> P9["Phase 9: Notifications, Share Card PNG, Hardening & Load Testing"]
    P7 --> P9
    P8 --> P9
```

---

## 3. Phased Development Plan

### Phase 0 — Platform Foundation & Frontend Shell Bootstrap
- **Backend**: Provision PostgreSQL, Redis, migrations tool, WebSocket-capable runtime (deployed in an India region for low quiz latency), structured logging, OpenTelemetry tracing, error tracking, CI pipeline, rate limiter, and strict CSP/CORS baseline.
- **Parallel Frontend Prep**: Initialize real frontend app (e.g., Next.js + TS + compiled Tailwind with `1612706C` tokens), deduplicate & optimize 13 cartoon assets (WebP/AVIF, drop `lh3.googleusercontent.com` & 1.49 MB inline base64 PNG), replace broken static links.
- **Exit Criteria**: Health check endpoint + WS echo + DB/Redis migrations pass in staging.

### Phase 1 — Identity, Profiles, Heroes & Question Bank
- **Modules**: 1 (Auth), 2 (Profiles core), 3 (Actors & Fanbases), Question Bank seed.
- **Deliverables**: Auth flow + unique handle claim (resolving `[username]`), `GET /me`, `GET /heroes` (all 10 heroes in `#01–#10` order with Balakrishna oath), `PUT /me/hero`, admin-seeded question bank (`SONGS`, `DIALOGUES`, `DIRECTORS`, `BOX_OFFICE`, initial 200+ reviewed questions across difficulties).
- **Exit Criteria**: A real user logs in, picks a hero, refreshes across devices, and keeps their identity & hero.

### Phase 2 — Matchmaking, Invites & Authoritative 1v1 Quiz Engine
- **Modules**: 5 (Matchmaking), 6 (Quiz Engine core), 8 (Private Invite Rooms core).
- **Deliverables**: Redis matchmaking queue + cancel + `match.found`; WS authenticated room gateway; `POST/GET/POST-accept/DELETE /invites` with high-entropy codes (`TFI-8K2P` style); full Quiz FSM (`COUNTDOWN → R1 → R2 → R3 → INTERVAL → R4 → CLIMAX_INTRO → R5 [2X] → FINISHED` — **fixing the static R4 skip bug!**); server timer + speed bonus; `round.rival_answered` (no leak); `sameChoice` & streak flags; heartbeat disconnect grace + verified `CLAIM WIN` forfeit; `battle.snapshot` reconnect recovery.
- **Exit Criteria**: Two clients complete a full 5-round battle on flaky connections (simulate tab drop + reconnect + timeout forfeit) with zero answer leakage in network frames.

### Phase 3 — Battle Settlement, Score Ledger, Rankings & Home Feed
- **Modules**: 7 (Results & History), 9 (Leaderboards & Scoring), 4 (Home Feed).
- **Deliverables**: Transactional `battle.settle` writing `score_ledger`, category Report Card, Question Review, breaking-news trigger, loyalty tier (`FAN`/`DIE-HARD`/`KATTAPPA`), level & Theatre Badge rules; `GET /me/battles`; `GET /rankings` (all 10 heroes, `knowledge`/`power`/`weekly`/`monthly`, deltas); `GET /rankings/fans`; `GET /home` cached composite feed + weekly Fanbase War config & cron.
- **Exit Criteria**: Re-running settlement twice never double-credits points; rankings match ledger sum 100%; `01`, `06`, `07`, `08` show zero hardcoded numbers.

### Phase 4 — Core Quiz Completeness (Daily Show, Practice, Rematch, Stickers)
- **Deliverables**: `POST /battles/daily/start` (6:00 AM IST reset, 1 attempt/day, daily streak + returning-user banter), `POST /battles/practice/start` (triggered on 3-loss streak), `POST /battles/:id/rematch` handshake, rate-limited WS `battle.sticker.send` for all 6 stickers (`05a`).
- **Exit Criteria**: Morning Show enforces once-per-day reset; rematch requires opponent consent; sticker spam is throttled.

### Phase 5 — Friends Graph, Server Moderation & Reporting
- **Modules**: 2 (Friends), 19 (Moderation & Reporting).
- **Deliverables**: Bidirectional friend requests/blocks (`Friends only` visibility predicate helper), server-side multi-script safety engine (English + Telugu + Tenglish + confusable normalization), `in_review` status workflow for `Everyone` UGC, `POST /reports` with dedupe & auto-hide threshold, RBAC-protected `/admin/moderation/*` endpoints (+ basic admin queue UI).
- **Exit Criteria**: Non-friends receive `403`/`404` on friends-only records; blocked phrases are caught regardless of casing/spacing; reports deduplicate per user.

### Phase 6 — Studio Core, Engagement Engine, Dialogue Factory & Dream Cast
- **Modules**: 10 (Studio Core), 18 (Votes & One-Tap Chips), 13 (Dialogue Factory), 11 (Dream Cast).
- **Deliverables**: `studio_creations` polymorphic base + `GET /studio/home`; unified `community_votes` (`UNIQUE` constraint + blind creator reveal) + 5 allowlisted one-tap comment chips; Dialogue Factory situations (`12a`) & ≤ 80-char punchlines (`12`) + blind pair voting; Dream Cast talent catalog + server 100-coin budget validator + save/publish + `GET /studio/dream-cast/mine`.
- **Exit Criteria**: Creator handles never appear in pre-vote JSON; duplicate votes return `409`; Dream Cast rejects server-computed `totalCoins > 100`.

### Phase 7 — Remaining Async Studio Modes
- **Modules**: 17 (Release Clash), 15 (Flop Doctor), 14 (Multiverse Casting), 16 (Fan Court).
- **Deliverables**: Release Clash (`16`/`16a`) with owned Dream Casts + scheduled Friday window + friend challenge acceptance + 1-ticket vote + `HOUSEFULL`/`EMPTY HALL`; Flop Doctor (`14`/`14a`) with part/rating enums & full validation; Multiverse Casting (`13`/`13a`) using reconciled schema + all-field moderation; Fan Court (`15`/`15a`) with lawyer assignment & dynamic verdict stamping.
- **Exit Criteria**: Every creation form enforces server moderation on ALL fields; every vote tallies truthfully without hardcoded Side A / Film 1 bias.

### Phase 8 — Real-Time Fanbase Draft (1v1 Snake Pick)
- **Modules**: 12 (Fanbase Draft).
- **Deliverables**: Dedicated draft matchmaking queue, balanced draft pool generator, WS draft room FSM with atomic Redis pick locks, strict snake turn order, 20s server timer + auto-pick fallback, anonymous pair publication into `studio_creations` for blind community voting.
- **Exit Criteria**: Simultaneous taps on the same card yield exactly 1 winner & 1 `CARD_TAKEN` error; disconnecting player triggers auto-pick without freezing the room.

### Phase 9 — Notifications, Share Cards & Production Hardening
- **Modules**: 20 (Notifications) + Share Card Renderer + SRE Readiness.
- **Deliverables**: Persistent inbox + WS push + FCM/Web Push (challenges, rematches, draft turns, moderation verdicts, daily 6:00 AM reminder), server-side 9:16 PNG/OG Story Card renderer (`06` + Studio posters with safe text escaping), win-trading/bot-farming heuristics, load testing (concurrent WS quiz rooms + voting bursts), security pen-test checklist.
- **Exit Criteria**: Load test meets `< 100ms` p95 WS event handling at target concurrency; zero critical/high security audit findings open.

---

## 4. Open Product Decisions Blocking Final Backend Schema & Rules

These questions **cannot** be answered from the existing codebase and require explicit product sign-off before coding affected modules:

1. **Authentication method**: Phone OTP, Google OAuth, email magic link, or guest-first with upgrade?
2. **Speed-bonus formula**: Exact curve converting remaining ms (of how many seconds — 15s implied by `05:268-323`?) into `0..25` bonus points (e.g., linear vs buckets + network grace ms).
3. **Quiz tie-breaker**: What happens if both players finish Round 5 with identical scores (draw, sudden-death tie-breaker, or accuracy/speed tie-break)?
4. **Bot fallback in Matchmaking (`03`)**: After how many seconds in `LONG WAIT` do we pair a bot (if ever), and do bot matches award fanbase points?
5. **Hero switching policy**: Can users switch selected hero freely before every battle, or is there a cooldown/seasonal lock? (Affects loyalty & anti-bandwagoning.)
6. **Loyalty & Level formulas**: `08` defines `FAN (0+)`, `DIE-HARD (10K+)`, `KATTAPPA (25K+)`, **but `LVL 14` has no XP formula** — define XP curve & badge unlock criteria (`Interval Bang`, `Dialogue King`, `First Day First Show`).
7. **Rankings tab & scoring scope**: `07` has `Monthly` (no `All-time`). Do we want `Weekly` + `Monthly` + `All-time`? What minimum battle count qualifies for `Fan Knowledge` accuracy rank? Are Morning Show / Practice Round / Studio votes included in hero points or player points?
8. **Morning Show (`01:281`) & Practice Round (`06:179`)**: Confirm both are solo (non-1v1), question count (5 for FDFS), IST 6:00 AM reset, and whether they affect hero totals/accuracy.
9. **Multiverse Casting schema conflict (`13` vs `13a`)**: Is Multiverse a **1-to-1 hero swap with defense line + Agree/No Chance vote** (`13`), OR a **2–3 actor recast poll** (`13a`), OR both?
10. **Fanbase Draft rules (`11`)**: How many rounds/slots per player (4-card pool vs 3-slot films in `11` is inconsistent!), exact snake order (e.g., `A-B-B-A-A-B`), and pool categories?
11. **Dream Cast (`10`)**: Must all 5 roles be filled, or any subset ≤ 100 coins? Can users build multiple Dream Casts and edit them after saving?
12. **Fan Court (`15`/`15a`)**: Who writes the opening `Side A` & `Side B` arguments — the creator writes both, or an invited friend argues Side B (`15a:137`)?
13. **Release Clash (`16`/`16a`)**: Does challenging a friend (`@VizagTiger`) require opponent approval & selection of which film they enter? Are clashes always capped to a Friday voting window?
14. **Pre-vote tallies & self-voting**: Should vote percentages be hidden until after voting (fixing `13`, `15`, `16` pre-vote bars)? Can creators vote on their own public items? Can users change a vote?
15. **Pre-moderation SLA & Friends-only scope**: Confirm whether ALL `Everyone` UGC holds in `in_review` until human approval vs auto-approve when clean, and whether `Friends only` truly bypasses review (still needs hard-abuse filter!).
16. **One-tap vs free-text comments**: Are comments strictly restricted to the 5 fixed Tenglish chips (`10`, `12`, `13`, `16`), or will free-text replies be added later?
17. **Disconnect & `CLAIM WIN` grace duration**: Exact grace window (e.g., 15s / 20s / 30s) and whether forfeited players lose points or just miss out on winning points.
18. **Hero portrait / licensing**: Confirm whether real actor photos will be used (copyright/publicity rights!) or original illustrated cut-outs replacing `"CUT-OUT SLOT"`.
19. **Win-trading & rematch limits**: How many rated rematches vs the same opponent/day count toward leaderboards?