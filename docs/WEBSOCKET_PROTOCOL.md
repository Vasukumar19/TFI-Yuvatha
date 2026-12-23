# TFI Yuvatha — WebSocket Protocol (`coder/websocket`)

Endpoint: `wss://<host>/ws` (local dev: `ws://localhost:8080/ws`, proxied by Vite at `/ws`).
Authentication: Same `HttpOnly` session cookie verified during HTTP upgrade.

## Frame Envelope
```json
{
  "type": "battle.answer",
  "eventId": "uuid-v4",
  "roomId": "battle-or-draft-uuid",
  "payload": {},
  "ts": "2026-12-22T12:30:00.000Z"
}
```
Server responds to every mutating client event with either an ack (`type: "ack"`) or error (`type: "error"`) echoing `eventId`.

---

## 1. Session & Matchmaking Events
| Direction | `type` | Payload | Notes |
| --- | --- | --- | --- |
| C → S | `ping` | `{}` | Sent every 10s; refreshes `presence:{userId}` TTL (30s) |
| S → C | `pong` | `{ "serverNow": "..." }` | Client computes clock offset `serverNow - clientNow` |
| C → S | `queue.join` | `{ "mode": "quiz_1v1\|draft_1v1" }` | Uses server's `users.selected_hero_id` |
| C → S | `queue.cancel` | `{}` | Removes from Redis ZSET |
| S → C | `queue.status` | `{ "ticketCode", "elapsedSec", "state": "searching\|long_wait" }` | Emitted on join & wait milestones |
| S → C | `queue.timeout` | `{ "elapsedSec": 30, "actions": ["invite", "practice", "bot_opt_in"] }` | Fired at **30s** per game rules |
| S → C | `match.found` | `{ "mode", "roomId", "opponent": { "handle", "heroName", "monogram", "epithet", "accountType", "isBot" }, "startsAt", "serverNow" }` | Moves client to Face-Off (`04`) or Draft (`11`) |

---

## 2. 1v1 Quiz Battle Events
| Direction | `type` | Payload | Notes |
| --- | --- | --- | --- |
| C → S | `battle.join` | `{}` (`roomId` set) | Replies with `battle.snapshot` (used on load & reconnect) |
| C → S | `battle.ready` | `{}` | Starts 3-2-1 countdown once both connected |
| C → S | `battle.answer` | `{ "round": 1..5, "option": "A\|B\|C\|D" }` | Immutable; server grades using `serverReceivedAt` |
| C → S | `battle.sticker` | `{ "stickerId": "SHOCKED\|WHISTLE\|CRYING\|SLOW_CLAP\|POPCORN\|SLEEPING" }` | Rate-limited during Interval / reveal |
| C → S | `battle.claim_win` | `{}` | Allowed only after 15s disconnect grace expires |
| C → S | `battle.rematch` | `{ "action": "request\|accept\|decline" }` | Needs **both** players to accept |
| S → C | `battle.snapshot` | `{ "state", "round", "totalRounds": 5, "multiplier", "scores", "question"?, "roundExpiresAt"?, "phaseEndsAt"?, "myChoice"?, "rivalAnswered", "opponentDisconnectGraceEnd"?, "serverNow" }` | Never leaks active round's `correctOption` |
| S → C | `battle.countdown` | `{ "startsAt", "serverNow" }` | Synchronized `3-2-1-GO!` |
| S → C | `battle.round_start` | `{ "round", "category", "prompt", "options": [{ "key": "A", "text": "..." }], "multiplier": 1\|2, "roundStartedAt", "roundExpiresAt", "serverNow" }` | **Never contains `correctOption`** |
| S → C | `battle.rival_answered` | `{ "round", "answeredAt" }` | Triggers banter only — no choice or correctness leaked |
| S → C | `battle.round_reveal` | `{ "round", "correctOption", "choices": { "me", "rival" }, "sameChoice", "scores", "roundAward": { "me": { "base", "speedBonus", "multiplier", "total" }, "rival": {...} }, "streak3": bool, "serverNow" }` | Fired when both answered OR `roundExpiresAt` reached |
| S → C | `battle.interval` | `{ "endsAt", "scores", "roundStrip": [{ "round", "points", "status" }], "serverNow" }` | Fired **after R3** (5s) → next event is **R4**! |
| S → C | `battle.sticker` | `{ "senderHandle", "stickerId" }` | Relays rival reaction sticker |
| S → C | `battle.climax_intro` | `{ "endsAt", "scores", "serverNow" }` | Fired **after R4** → next event is **R5 (2×)** |
| S → C | `battle.opponent_disconnected` | `{ "handle", "lastSeenRound", "graceExpiresAt", "serverNow" }` | Starts **15s** reconnect window |
| S → C | `battle.opponent_reconnected` | `{ "handle" }` | Cancels forfeit window |
| S → C | `battle.finished` | `{ "reason": "completed\|tie_time\|draw\|forfeit", "winnerHandle": string\|null, "scores", "correctResponseMs" }` | Client loads `/api/v1/battles/:id/result` |
| S → C | `battle.rematch_state` | `{ "meAccepted": bool, "rivalAccepted": bool, "newBattleId"?: string }` | Launches new battle once both accept |

---

## 3. Live Fanbase Draft Events (Phase 6 — Same WS Hub)
`HERO`, `VILLAIN`, `DIRECTOR`, `MUSIC` picked in **`A-B-B-A-A-B-B-A`** snake order, **20s per pick**, auto-pick on timeout, **no shared picks**.

| Direction | `type` | Payload | Notes |
| --- | --- | --- | --- |
| C → S | `draft.join` | `{}` (`roomId` set) | Replies with `draft.snapshot` |
| C → S | `draft.pick` | `{ "turnIndex": 0..7, "talentId": "..." }` | Atomic Redis lock + DB unique constraint |
| S → C | `draft.snapshot` / `draft.turn` | `{ "turnIndex", "activeUserId", "pickExpiresAt", "pool": [...], "picks": [...], "serverNow" }` | Full recovery on reconnect |
| S → C | `draft.picked` | `{ "turnIndex", "side": "A\|B", "role", "talentId", "autoPicked": bool }` | Broadcasts lock to both players |
| S → C | `draft.ready` | `{ "creationId", "filmA", "filmB" }` | Transitions to blind community vote |

---

## 4. Error Codes (`type: "error"`)
`UNAUTHENTICATED`, `FORBIDDEN`, `RATE_LIMITED`, `INVALID_PAYLOAD`, `ROUND_CLOSED`, `ALREADY_ANSWERED`, `GRACE_NOT_EXPIRED`, `NOT_YOUR_TURN`, `CARD_TAKEN`, `TURN_EXPIRED`, `ROLE_ALREADY_PICKED`, `INTERNAL_ERROR`.