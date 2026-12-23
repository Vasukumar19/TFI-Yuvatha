# TFI Yuvatha Frontend Audit — API Contract Proposal

> **Critical Distinction**:
> - **Existing Backend/API Contracts in Code**: **ZERO (0).** There are no `fetch()`, `XMLHttpRequest`, `WebSocket`, GraphQL, SDK, or OpenAPI files anywhere in the repository.
> - **Existing Implicit URL/Nav Contracts Found in Code** (only 2):
>   1. Query flag: `?round=5` read by `05_live_quiz_the_film/code.html:362` (passed by `05b_climax_round_5_intro/code.html:149`).
>   2. Invite URL pattern displayed as static text: `https://tfiyuvatha.app/show/{code}` (example `TFI-894` in `01_home_poster_wall/code.html:318`).
> - **Everything else in this document is `[PROPOSED]`** — recommended REST & WebSocket contracts derived from the actual 23 screens' requirements. All endpoints assume base prefix `/api/v1` and JSON payloads with ISO-8601 UTC timestamps.

---

## 1. Conventions & Standard Error Format `[PROPOSED]`

- **Auth Modes**: `Public` (no token required), `Auth` (valid Bearer JWT or HTTP-only session cookie required), `Mod` (`role IN ('moderator','admin')`).
- **Standard Error Body**:
  ```json
  { "error": { "code": "DUPLICATE_VOTE", "message": "You have already voted on this item.", "details": {} }, "requestId": "req_..." }
  ```
- **Common HTTP Errors**: `400 VALIDATION_ERROR`, `401 UNAUTHENTICATED`, `403 FORBIDDEN`, `404 NOT_FOUND`, `409 CONFLICT`, `422 SAFETY_BLOCKED`, `429 RATE_LIMITED`, `500 INTERNAL_ERROR`.
- **Idempotency**: Mutating endpoints creating battles, invites, or ledger entries should honor `Idempotency-Key` header.

---

## 2. Proposed REST API Contracts `[PROPOSED]`

### 2.1 Auth, Profile & Actors
| Method | Endpoint | Auth | Purpose | Request Body | Response (`200`/`201`) | Key Errors |
| --- | --- | --- | --- | --- | --- | --- |
| `POST` | `/auth/otp/request` *(or `/auth/oauth/:provider`)* | Public | Start login/signup (auth method TBD) | `{ "channel": "phone", "destination": "+91..." }` | `{ "challengeId": "...", "expiresAt": "..." }` | `400`, `429` |
| `POST` | `/auth/otp/verify` | Public | Verify OTP & issue session | `{ "challengeId": "...", "code": "123456" }` | `{ "user": {...}, "needsHandle": true, "accessToken": "..." }` *(+ refresh cookie)* | `401`, `429` |
| `POST` | `/auth/refresh` | Cookie | Rotate access/refresh tokens | — | `{ "accessToken": "..." }` | `401` |
| `POST` | `/auth/logout` | Auth | Revoke session | — | `{ "ok": true }` | `401` |
| `GET` | `/me` | Auth | Current user, stats, hero, loyalty, badges, daily streak (`02`, `08`) | — | `{ "id", "handle", "avatarKey", "selectedHero", "level", "loyaltyTier", "stats": { "battles", "wins", "accuracyPct", "points", "dailyStreak", "lossStreak" }, "badges": [] }` | `401` |
| `PATCH` | `/me` | Auth | Set handle (onboarding) or avatar | `{ "handle": "KukatpallyKing", "avatarKey": "popcorn_watcher" }` | Updated user object | `409 HANDLE_TAKEN`, `422 SAFETY_BLOCKED` |
| `PUT` | `/me/hero` | Auth | Persist selected hero cut-out (`02`) | `{ "heroId": "prabhas" }` | `{ "selectedHero": {...}, "oathLine": "...", "oathMovie": "..." }` | `404`, `409 HERO_COOLDOWN` |
| `GET` | `/me/battles?cursor=&limit=20` | Auth | Paginated Old Ticket Stubs (`08`) | — | `{ "items": [{ "battleId", "opponentHandle", "opponentHero", "myScore", "opponentScore", "outcome", "mode", "finishedAt" }], "nextCursor": null }` | `401` |
| `GET` | `/users/:handle` | Auth | Public profile summary | — | `{ "handle", "avatarKey", "hero", "level", "loyaltyTier", "stats", "badges", "friendshipStatus" }` | `404` |
| `GET` | `/friends` | Auth | Accepted friends & pending requests | — | `{ "friends": [], "incoming": [], "outgoing": [] }` | `401` |
| `POST` | `/friends/requests` | Auth | Send friend request | `{ "targetHandle": "VizagTiger" }` | `{ "requestId", "status": "pending" }` | `404`, `409` |
| `POST` | `/friends/requests/:id/respond` | Auth | Accept/decline/block | `{ "action": "accept" }` | `{ "status": "accepted" }` | `403`, `404` |
| `GET` | `/heroes` | Public | All 10 hero cut-outs (`02`) | — | `{ "heroes": [{ "id", "slug", "displayRank", "name", "monogram", "epithet", "fanCount", "cutoutUrl", "oathText", "oathMovie", "chantText", "chantMovie" }] }` | — |

### 2.2 Home, Leaderboards & Battle History
| Method | Endpoint | Auth | Purpose | Request Body | Response (`200`/`201`) | Key Errors |
| --- | --- | --- | --- | --- | --- | --- |
| `GET` | `/home` | Public (opt Auth) | Composite Poster Wall feed (`01`) | — | `{ "onlineCount", "fanbaseWar": { "heroA", "heroB", "endsAt", "shareA", "shareB" }, "pulse": { "showsToday", "roundsPerShow": 5, "peakAccuracyPct" }, "trendingRivalries": [], "topHeroes": [], "recentBattles": [], "topFans": [], "dailyShow": { "completedToday", "streak", "entryMode": "streak\|return", "banterLine", "movie" } \| null }` | — |
| `GET` | `/rankings?tab=knowledge\|power\|weekly\|monthly\|all_time&period=` | Public | Box Office hero rankings (`07`, all 10 heroes) | — | `{ "tab", "periodKey", "updatedAt", "rankOneChant": { "heroId", "line", "movie" }, "entries": [{ "rank", "delta", "heroId", "name", "monogram", "fanCount", "accuracyPct", "points" }] }` | `400` |
| `GET` | `/rankings/fans?period=weekly\|all_time&limit=20` | Public | Individual Top Fans (`01:454`) | — | `{ "entries": [{ "rank", "handle", "heroName", "points" }] }` | — |
| `GET` | `/battles/:battleId` | Auth | Reconnect/resume active battle snapshot (`04`/`05`/`05a`/`05b`) | — | Full `battle.snapshot` (never includes `correctOptionId` for active round!) | `403`, `404` |
| `GET` | `/battles/:battleId/result` | Auth | Full Result, Report Card, Review, Story Card data (`06`) | — | `{ "battleId", "mode", "outcome", "outcomeVariant": "win\|narrowWin\|perfect\|loss\|narrowLoss\|threeLoss\|draw\|forfeit", "banter": { "line", "movie", "memeKey" }, "leftPlayer": {...}, "rightPlayer": {...}, "reportCard": { "songs", "dialogues", "directors", "boxOffice", "remark" }, "pointsAddedToHero", "questions": [{ "round", "prompt", "correctOptionText", "myOptionText", "points", "multiplier" }], "breakingNews": { "headline", "ticker" } \| null, "shareCardUrl": "..." }` | `403`, `404`, `409 NOT_FINISHED` |
| `POST` | `/battles/:battleId/claim-win` | Auth | Fallback REST forfeit claim when rival exceeds disconnect grace (`05:169`) | — | `{ "status": "forfeited", "battleId" }` | `403`, `409 GRACE_NOT_EXPIRED` |
| `POST` | `/battles/:battleId/rematch` | Auth | Create rematch invite (`06:258`) | — | `{ "inviteId", "code", "expiresAt" }` | `403`, `409` |
| `POST` | `/battles/daily/start` | Auth | Start Daily Morning Show (`01:281`) | — | `{ "battleId", "round": 1, "question": {...}, "roundExpiresAt" }` | `409 ALREADY_PLAYED_TODAY` |
| `POST` | `/battles/practice/start` | Auth | Start Practice Round (`06:179`) | — | `{ "battleId", "round": 1, "question": {...}, "roundExpiresAt" }` | `401` |

### 2.3 Matchmaking & Friend Challenge Invites
| Method | Endpoint | Auth | Purpose | Request Body | Response (`200`/`201`) | Key Errors |
| --- | --- | --- | --- | --- | --- | --- |
| `POST` | `/matchmaking/queue` | Auth | Join 1v1 queue (`02→03` or `11`) | `{ "mode": "quiz_1v1\|draft_1v1", "heroId": "prabhas" }` | `{ "ticketCode": "TFI-042", "status": "searching", "joinedAt": "..." }` | `409 ALREADY_IN_QUEUE_OR_BATTLE` |
| `DELETE` | `/matchmaking/queue` | Auth | Leave queue (`03:115`) | — | `{ "ok": true }` | `404` |
| `POST` | `/invites` | Auth | Create private 1v1 challenge link (`01:318`) | `{ "mode": "quiz_1v1", "heroId": "prabhas" }` | `{ "code": "TFI-8K2P", "url": "https://tfiyuvatha.app/show/TFI-8K2P", "expiresAt": "..." }` | `429` |
| `GET` | `/invites/:code` | Auth | Resolve invite preview before accepting | — | `{ "code", "mode", "host": { "handle", "heroName", "level" }, "status", "expiresAt" }` | `404`, `410 EXPIRED` |
| `POST` | `/invites/:code/accept` | Auth | Atomically join private room | `{ "heroId": "jr_ntr" }` | `{ "battleId", "roomId" }` | `404`, `409 ALREADY_CLAIMED\|SELF_JOIN`, `410 EXPIRED` |
| `DELETE` | `/invites/:code` | Auth | Host cancels pending invite | — | `{ "status": "cancelled" }` | `403`, `409` |

### 2.4 Studio, Creations, Votes, Comments & Moderation
| Method | Endpoint | Auth | Purpose | Request Body | Response (`200`/`201`) | Key Errors |
| --- | --- | --- | --- | --- | --- | --- |
| `GET` | `/studio/home` | Auth | Director's Wall stats, active clash countdown, My Creations (`09`) | — | `{ "totalCreations", "featuredClash": { "id", "endsAt", "title" }, "myCreations": [{ "id", "type", "title", "status", "visibility", "voteCount", "metaLabel" }] }` | `401` |
| `GET` | `/studio/creations?type=&scope=public\|friends\|mine&cursor=` | Auth | Paginated creations feed per mode (`09`–`16`) | — | `{ "items": [], "nextCursor": null }` | `400` |
| `GET` | `/studio/dream-cast/talent` | Auth | Talent catalog with server coin costs (`10`) | — | `{ "maxBudget": 100, "talent": [{ "id", "name", "role", "coinCost" }] }` | — |
| `POST` | `/studio/dream-cast` | Auth | Save/publish Dream Cast (`10`) | `{ "filmTitle", "talentIds": ["..."], "visibility": "friends\|everyone" }` | `{ "id", "totalCoins", "status": "in_review\|published", "posterUrl" }` | `400 OVER_BUDGET\|INVALID_ROLES`, `422 SAFETY_BLOCKED` |
| `GET` | `/studio/dream-cast/mine` | Auth | User's films for Release Clash selector (`16a:124`) | — | `{ "films": [{ "id", "filmTitle", "totalCoins", "credits" }] }` | `401` |
| `POST` | `/studio/dialogue-factory/situations` | Auth | Create situation (`12a`) | `{ "promptText": "...", "visibility": "friends\|everyone" }` | `{ "id", "status": "in_review\|published" }` | `400`, `422 SAFETY_BLOCKED` |
| `GET` | `/studio/dialogue-factory/situations/:id/matchup` | Auth | Active blind A/B punchline pair (`12`, no creator handles pre-vote!) | — | `{ "situation": {...}, "pairId", "entries": [{ "entryId", "label": "A", "punchText" }, { "entryId", "label": "B", "punchText" }], "hasVoted": false }` | `403`, `404` |
| `POST` | `/studio/dialogue-factory/situations/:id/entries` | Auth | Submit ≤ 80-char punchline (`12`) | `{ "punchText": "..." }` | `{ "entryId", "status": "published\|in_review" }` | `400`, `409 ALREADY_SUBMITTED`, `422 SAFETY_BLOCKED` |
| `POST` | `/studio/multiverse` | Auth | Create recast (`13a` — **reconcile schema vs `13`!**) | `{ "filmTitle", "role": "HERO\|VILLAIN\|HEROINE\|DIRECTOR", "options": ["..."], "defenseLine": "...", "visibility": "..." }` | `{ "id", "status" }` | `400`, `422 SAFETY_BLOCKED` |
| `POST` | `/studio/flop-doctor/cases` | Auth | Create Flop Doctor case (`14a`) | `{ "filmTitle", "problemText", "visibility": "..." }` | `{ "id", "status" }` | `400`, `422 SAFETY_BLOCKED` |
| `POST` | `/studio/flop-doctor/cases/:id/fixes` | Auth | Submit script fix (`14`) | `{ "part": "SECOND_HALF\|CLIMAX\|VILLAIN\|SONGS", "prescriptionText": "..." }` | `{ "fixId", "status" }` | `400`, `422 SAFETY_BLOCKED` |
| `POST` | `/studio/fan-court/cases` | Auth | Create Fan Court case (`15a`) | `{ "question", "sideALabel", "sideBLabel", "invitedFriendHandle"?, "visibility": "..." }` | `{ "id", "caseNumber", "status" }` | `400`, `422 SAFETY_BLOCKED` |
| `POST` | `/studio/release-clash` | Auth | Create Friday clash (`16a`) | `{ "filmACreationId", "filmBCreationId"?, "challengeFriendHandle"?, "visibility": "..." }` | `{ "id", "status" }` | `400`, `403 NOT_OWNER`, `422` |
| `POST` | `/studio/creations/:id/votes` | Auth | Cast blind vote on any Studio item (`11`–`16`) | `{ "choice": "A\|B\|AGREE\|REJECT\|HIT\|AVG\|FLOP\|SIDE_A\|SIDE_B\|FILM_A\|FILM_B" }` | `{ "choice", "revealedCreators": {...}, "tallies": {...}, "verdict"?: "..." }` | `403`, `409 DUPLICATE_VOTE\|SELF_VOTE`, `429` |
| `GET` | `/studio/comment-chips` | Public | Approved 5 one-tap chips | — | `{ "chips": [{ "key", "text" }] }` | — |
| `POST` | `/studio/creations/:id/comments` | Auth | Post 1-tap comment chip (`10`, `12`, `13`, `16`) | `{ "chipKey": "fdfs" }` | `{ "commentId", "chipKey", "text", "counts": {...} }` | `400`, `403`, `429` |
| `POST` | `/reports` | Auth | Report creation / entry / user (`09`–`16`) | `{ "targetType", "targetId", "reason": "abuse\|personal\|family\|caste_region\|spam\|other", "notes"?: "..." }` | `{ "reportId", "status": "open" }` | `409 DUPLICATE_REPORT`, `429` |
| `GET` | `/notifications?cursor=` | Auth | Fetch notification inbox | — | `{ "unreadCount", "items": [], "nextCursor": null }` | `401` |
| `POST` | `/notifications/:id/read` | Auth | Mark notification read | — | `{ "ok": true }` | `403`, `404` |
| `GET` | `/admin/moderation/queue?status=in_review` | Mod | Review queue for public UGC & reports | — | `{ "items": [] }` | `403` |
| `POST` | `/admin/moderation/:id/decision` | Mod | Approve / reject / hide / suspend | `{ "decision": "approve\|reject\|hide", "reason": "..." }` | `{ "status": "published\|rejected\|hidden" }` | `403`, `404` |
---

## 3. Proposed WebSocket Events `[PROPOSED]`

**Transport**: Authenticated WSS (`wss://api.tfiyuvatha.app/ws`) with access token verified at handshake (cookie or short-lived WS ticket). Every client event includes `eventId` (UUID) for idempotent acknowledgements.

### Envelope Format
```json
{ "type": "battle.answer.submit", "eventId": "evt_01J...", "battleId": "bat_...", "payload": { ... }, "sentAt": "2026-12-22T12:30:00.000Z" }
```

### 3.1 Client → Server Events
| Event | Required Identifiers | Payload | Ack / Behavior |
| --- | --- | --- | --- |
| `presence.ping` | `sessionId` | `{}` | Ack `{ serverNow }` — resets heartbeat TTL |
| `queue.join` | `eventId` | `{ "mode": "quiz_1v1\|draft_1v1", "heroId": "prabhas" }` | Ack `{ ticketCode, joinedAt }` |
| `queue.cancel` | `eventId` | `{ "ticketCode": "TFI-042" }` | Ack `{ cancelled: true }` |
| `battle.join` | `eventId`, `battleId` | `{}` | Ack full `battle.snapshot` (used on load & reconnect) |
| `battle.ready` | `eventId`, `battleId` | `{}` | Ack `{ ready: true }` (triggers `COUNTDOWN` once both ready) |
| `battle.answer.submit` | `eventId`, `battleId` | `{ "round": 2, "optionId": "opt_a" }` | Ack `{ accepted: true, receivedAt }` (NO correctness leaked until reveal!) |
| `battle.sticker.send` | `eventId`, `battleId` | `{ "stickerId": "SHOCKED\|WHISTLE\|CRYING\|SLOW_CLAP\|POPCORN\|SLEEPING" }` | Ack `{ ok: true }` (rate-limited, allowed during Interval/reveal) |
| `battle.claim_win` | `eventId`, `battleId` | `{}` | Ack `{ forfeited: true }` or error `GRACE_NOT_EXPIRED` |
| `draft.join` | `eventId`, `roomId` | `{}` | Ack full `draft.snapshot` |
| `draft.pick` | `eventId`, `roomId` | `{ "turnIndex": 1, "talentId": "dsp" }` | Ack `{ accepted: true }` or error `NOT_YOUR_TURN\|CARD_TAKEN\|TURN_EXPIRED` |

### 3.2 Server → Client Events
| Event | Required Identifiers | Payload | Purpose |
| --- | --- | --- | --- |
| `queue.status` | `ticketCode` | `{ "state": "searching\|wait", "elapsedSec": 14, "banterLine": "..." }` | Drives `03` reel counter & `LONG WAIT` state |
| `match.found` | `battleId` \| `roomId` | `{ "mode", "players": [{ "handle", "heroName", "monogram", "epithet", "level" }, ...], "startsAt", "serverNow" }` | Transitions `03` → `04` (or Draft room) |
| `battle.snapshot` | `battleId` | `{ "state", "round", "totalRounds": 5, "isDouble": false, "scores": {...}, "question"?: {...}, "roundExpiresAt"?, "myChoice"?: string\|null, "rivalAnswered": bool, "opponentDisconnectDeadline"?: string\|null, "serverNow" }` | Full state recovery on join/reconnect |
| `battle.countdown` | `battleId` | `{ "startsAt": "...", "serverNow": "..." }` | Drives synchronized `3-2-1-GO!` (`04`) |
| `round.start` | `battleId`, `round` | `{ "round": 2, "category": "DIRECTORS", "prompt": "...", "options": [{ "id", "label": "A", "text": "..." }], "multiplier": 1\|2, "roundStartedAt", "roundExpiresAt", "serverNow" }` | Starts round (**NEVER contains `isCorrect`**!) |
| `round.rival_answered` | `battleId`, `round` | `{ "answeredAt": "..." }` | Shows `'Vaadu already pettesadu.'` (`05:265`) without leaking option |
| `round.reveal` | `battleId`, `round` | `{ "correctOptionId", "choices": { "me", "rival" }, "sameChoice": bool, "scores": { "me", "rival" }, "roundPoints": { "me": { "base", "speedBonus", "multiplier", "total" }, "rival": {...} }, "streak": { "me", "rival" }, "banter": { "key", "line", "movie", "memeKey" } }` | Reveals grading, speed bonus, `3X STREAK`, `SAME`, `TIME UP` |
| `battle.interval` | `battleId` | `{ "endsAt", "serverNow", "scores", "roundStrip": [{ "round", "points", "status" }] }` | Shows `05a` after R3 (then server advances to **R4**, NOT R5!) |
| `battle.sticker` | `battleId` | `{ "senderHandle", "stickerId", "sentAt" }` | Displays rival reaction sticker (`05a`) |
| `battle.climax_intro` | `battleId` | `{ "endsAt", "serverNow", "scores", "dialogue": { "line": "Okkokkarini kaadu Sher Khan...", "movie": "Magadheera" } }` | Shows `05b` before R5 (`2X`) |
| `opponent.disconnected` | `battleId` | `{ "handle", "lastSeenRound": 3, "graceExpiresAt", "claimWinAvailableAt", "serverNow" }` | Shows `MISSING: @... Last seen: Round 3.` (`05:319`) |
| `opponent.reconnected` | `battleId` | `{ "handle" }` | Dismisses `MISSING` banner & resumes normal play |
| `battle.finished` | `battleId` | `{ "reason": "completed\|forfeit", "winnerId": string\|null, "scores": {...}, "resultEndpoint": "/api/v1/battles/.../result" }` | Transitions to `06` Result & Share Card |
| `draft.snapshot` / `draft.turn` | `roomId` | `{ "round", "totalRounds", "turnIndex", "activeUserId", "pickExpiresAt", "pool": [{ "talentId", "role", "name", "status": "available\|taken\|mine" }], "serverNow" }` | Keeps 1v1 snake-pick pool synced (`11`) |
| `draft.picked` | `roomId` | `{ "turnIndex", "talentId", "pickedBy": "me\|rival", "autoPicked": bool }` | Marks card `TAKEN` / `YOUR PICK` |
| `draft.completed` | `roomId`, `creationId` | `{ "filmA", "filmB", "status": "published_anonymous" }` | Shows `BOTH READY` & opens blind vote (`11`) |
| `invite.updated` | `code` | `{ "status": "accepted\|cancelled\|expired", "battleId"? }` | Updates host waiting on private challenge / rematch |
| `notification.new` | `notificationId` | `{ "type", "title", "body", "targetUrl", "unreadCount" }` | Live badge & toast |

### 3.3 WebSocket Error Event
```json
{ "type": "error", "eventId": "evt_01J...", "code": "ROUND_CLOSED", "message": "Time aipoyindi ra.", "retryable": false }
```
Expected WS error codes: `UNAUTHENTICATED`, `FORBIDDEN`, `RATE_LIMITED`, `ALREADY_ANSWERED`, `ROUND_CLOSED`, `GRACE_NOT_EXPIRED`, `NOT_YOUR_TURN`, `CARD_TAKEN`, `TURN_EXPIRED`, `INTERNAL_ERROR`.