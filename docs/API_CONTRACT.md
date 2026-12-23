# TFI Yuvatha — REST API Contract (Phase 0 Baseline)

Base path: `/api/v1` (except health probes at root `/healthz` and `/readyz`).
All payloads are JSON with ISO-8601 UTC timestamps. Session auth uses a secure **`HttpOnly; SameSite=Lax` cookie** (`tfi_session`).

## Error Envelope
```json
{
  "error": { "code": "HERO_CHANGE_COOLDOWN", "message": "You can change hero once every 7 days.", "details": {} },
  "requestId": "req_..."
}
```
Standard status codes: `400 VALIDATION_ERROR`, `401 UNAUTHENTICATED`, `403 FORBIDDEN`, `404 NOT_FOUND`, `409 CONFLICT`, `410 EXPIRED`, `422 SAFETY_BLOCKED`, `429 RATE_LIMITED`, `500 INTERNAL_ERROR`.

---

## Phase 0 — Health (Implemented Now)
| Method | Path | Auth | Response |
| --- | --- | --- | --- |
| `GET` | `/healthz` | Public | `200 { "status": "ok", "service": "tfi-yuvatha-api", "time": "..." }` |
| `GET` | `/readyz` | Public | `200` when Postgres & Redis ping succeed (`503` if either is down): `{ "status": "ready\|degraded", "postgres": "ok\|down", "redis": "ok\|down" }` |

---

## Phase 1 — Accounts, Heroes & Profile (Planned)
| Method | Path | Auth | Purpose |
| --- | --- | --- | --- |
| `POST` | `/api/v1/auth/guest` | Public (RL) | Create guest user (`{ handle, heroId }`), safety-check handle, set `HttpOnly` cookie |
| `POST` | `/api/v1/auth/google/link` | Guest/Auth | Link Google ID token to current guest ("Save my progress"), keeping history |
| `POST` | `/api/v1/auth/google/login` | Public | Sign into an existing Google-saved account |
| `POST` | `/api/v1/auth/logout` | Auth | Revoke session & clear cookie |
| `GET` | `/api/v1/heroes` | Public | List all 10 heroes in `#01–#10` order with live fan counts & oath/chant text |
| `GET` | `/api/v1/me` | Auth | Profile, `accountType`, `selectedHero`, `heroChangeAvailableAt`, stats, loyalty tier, badges |
| `PATCH` | `/api/v1/me` | Auth | Update `avatarKey` or `handle` (safety-checked + unique) |
| `PUT` | `/api/v1/me/hero` | Auth | Change hero (enforces 7-day cooldown; `409 HERO_CHANGE_COOLDOWN`) |

---

## Phase 3 — Matchmaking, Invites & Battle Control (Planned)
| Method | Path | Auth | Purpose |
| --- | --- | --- | --- |
| `POST` | `/api/v1/matchmaking/queue` | Auth | Enqueue `quiz_1v1` or `draft_1v1` (returns `ticketCode`, `timeoutSec: 30`) |
| `DELETE` | `/api/v1/matchmaking/queue` | Auth | Cancel queued ticket |
| `POST` | `/api/v1/invites` | Auth | Create 8-random-char private room code with 10-minute expiry |
| `GET` | `/api/v1/invites/:code` | Auth | Inspect pending invite preview (rate-limited) |
| `POST` | `/api/v1/invites/:code/accept` | Auth | Atomically claim invite & start battle/draft (`409` if claimed/self, `410` if expired) |
| `DELETE` | `/api/v1/invites/:code` | Auth | Host cancels pending invite |
| `POST` | `/api/v1/battles/practice` | Auth | Start clearly labeled solo/practice 5-round quiz (0 ranking points) |
| `GET` | `/api/v1/battles/:id` | Auth | Fetch reconnect snapshot (never includes `correctOption` for active round) |
| `POST` | `/api/v1/battles/:id/claim-win` | Auth | Verify opponent exceeded 15s disconnect window & grant forfeit win |
| `POST` | `/api/v1/battles/:id/rematch` | Auth | Request rematch (requires both players to accept) |

---

## Phase 4 — Results, Daily Round, Rankings & Home (Planned)
| Method | Path | Auth | Purpose |
| --- | --- | --- | --- |
| `GET` | `/api/v1/home` | Public (opt Auth) | Online count, Fanbase War bar, Pulse, Trending Rivalries, Top 3, Recent Battles, Top Fans, Daily status |
| `GET` | `/api/v1/battles/:id/result` | Auth | Full result, tie-break metadata, report card, answer review, `pointsAwarded`, share card URL |
| `GET` | `/api/v1/battles/:id/share.png` | Public/Signed | Server-rendered 9:16 Story Card PNG |
| `GET` | `/api/v1/me/battles?cursor=&limit=20` | Auth | Paginated Old Ticket Stubs |
| `POST` | `/api/v1/battles/daily/start` | Auth | Start Daily 5-question solo round (resets 06:00 IST) |
| `GET` | `/api/v1/rankings?tab=knowledge\|power\|weekly\|monthly\|players\|studio` | Public | Leaderboards (all 10 heroes; `knowledge` gated at `>= 200` answers; saved accounts only for public) |

---

## Phase 5 & 6 — Studio, Voting, Reports & Admin (Planned)
| Method | Path | Auth | Purpose |
| --- | --- | --- | --- |
| `GET` | `/api/v1/studio/home` | Auth | Total count, active Release Clash window, My Creations |
| `GET` | `/api/v1/studio/creations?type=&scope=public\|friends\|mine&cursor=` | Auth | Filtered creations (strictly strips creator handle & vote totals before voting!) |
| `POST` | `/api/v1/studio/fan-court` | Auth (saved for `everyone`) | Create Fan Court debate (48h window) |
| `POST` | `/api/v1/studio/dialogue-factory/situations` | Auth (saved for `everyone`) | Create situation (≤ 90 chars) |
| `POST` | `/api/v1/studio/dialogue-factory/:id/entries` | Auth | Submit punchline (≤ 80 chars, moderated) |
| `GET` | `/api/v1/studio/dialogue-factory/:id/pair` | Auth | Blind 2-entry pair (`authorId` omitted) |
| `POST` | `/api/v1/studio/flop-doctor` | Auth (saved for `everyone`) | Create Flop Doctor case (≤ 120 chars problem) |
| `POST` | `/api/v1/studio/flop-doctor/:id/fixes` | Auth | Submit fix (`part` + ≤ 120 chars text) |
| `POST` | `/api/v1/studio/multiverse` | Auth (saved for `everyone`) | Create 2–3 actor option poll (matches `13a`) |
| `GET` | `/api/v1/studio/dream-cast/talent` | Auth | CSV-seeded talent list with server prices |
| `POST` | `/api/v1/studio/dream-cast` | Auth (saved for `everyone`) | Create Dream Cast (server verifies total ≤ 100 coins) |
| `POST` | `/api/v1/studio/release-clash` | Auth (saved for `everyone`) | Create clash of 2 Dream Casts (Fri 18:00–Sun 23:59 IST) |
| `POST` | `/api/v1/studio/creations/:id/votes` | Auth | Unique blind vote (`409` duplicate or self-vote); returns revealed creators + tallies |
| `POST` | `/api/v1/studio/creations/:id/comments` | Auth | Fixed one-tap chip key only |
| `POST` | `/api/v1/reports` | Auth | Report creation/entry; **3 unique reports auto-hide item** |
| `POST` | `/api/v1/friends/requests` & `/:id/respond` | Auth | Friendships for `Friends only` visibility |
| `GET` | `/api/v1/admin/moderation/queue` | Admin | Review `in_review` public UGC + `hidden_by_reports` items |
| `POST` | `/api/v1/admin/moderation/:id/decision` | Admin | Approve / reject / keep hidden |
| `POST` | `/api/v1/admin/questions/import` | Admin | CSV question import |
| `POST` | `/api/v1/admin/talent/import` | Admin | CSV Dream Cast talent import |