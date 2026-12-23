# TFI Yuvatha Frontend Audit — State Management & Real-Time Requirements

## 1. Current Frontend State Audit

Because the repository consists of 23 standalone static HTML documents with inline ES5 IIFEs, **there is zero shared or durable application state**.

| Dimension | Actual Implementation Found in Code | Source Evidence |
| --- | --- | --- |
| **Global State** | **None.** No Redux, Zustand, Context API, Pinia, MobX, `window.*` store, or shared JS module. | All 23 `code.html` files |
| **Local State** | Tiny closure variables inside individual `<script>` IIFEs + direct DOM mutation (`classList`, `textContent`, `img.src`, `hidden`). Examples: `correctIdx`, `wrongIdx`, `isRound5` (`05:260-261,343`); `vis` (`12a:200`, `13a:221`, `14a:207`, `15a:216`, `16a:213`); `timer` (`04:199`). | 20 files with logic JS (`05a`, `05b`, `09` have zero logic JS) |
| **Derived State** | Minimal DOM-derived values only: `#charCount` (`input.value.length + ' / 80'`, `12:271`), `#fdCount` (`prob.value.length + ' / 120'`, `14a:221`), `#posterTitlePreview` (`input.value.trim() || 'UNTITLED'`, `10:304`), `#sitPreview` (uppercased, `12a:208`), `#mvTitlePreview` (`13a:231`), `#mvRolePreview` (`13a:234`), `#fdFilmPreview`/`#fdProbPreview` (`14a:218,222`), `#fcQPreview`/`#fcAPreview`/`#fcBPreview` (`15a:227-229`), `#rcPrevA`/`#rcPrevB` (`16a:220-221`), `hasBlocked` (`12a:225`, `13a:249`, `14a:237`, `15a:245`). No derived totals, percentages, rankings, or levels exist. | Listed lines |
| **Persistent Browser Storage** | **None.** Zero occurrences of `localStorage`, `sessionStorage`, `indexedDB`, or `document.cookie` across all 23 files. Refreshing or navigating resets everything. | Verified via regex scan across all 23 HTML files |
| **URL-Based State** | **1 single query parameter check in the entire codebase**: `window.location.search.indexOf('round=5') !== -1` in `05_live_quiz_the_film/code.html:362` (linked from `05b_climax_round_5_intro/code.html:149`). No hash routing, no `URLSearchParams`, no battle/room/creation IDs. | `05:362`, `05b:149` |
| **Timers & Countdowns** | **Only 1 real timer exists**: `setInterval(..., 650)` in `04_face_off_title_card/code.html:204` cycling `['3','2','1','GO!']` **only on manual button click** (`#replayCountdown`). All other clocks are static strings: `18H 42M` (`01:220`), `08`/`14`/`00` (`03:127,192-194`), `09s` (`05:136`), `05s` (`05a:109`), `04H 18M LEFT` (`09:133`), `16s` (`11:115`). | Listed lines |
| **Polling** | **None.** Zero `fetch` / interval polling. | Verified across all 23 files |
| **WebSocket / SSE Connections** | **None.** Zero `WebSocket`, `EventSource`, or Socket.IO references. | Verified across all 23 files |
| **Optimistic Updates** | **None** (no server mutations exist to be optimistic about). Local click updates (`df-vote`, `mv-vote`, `fd-rate`, `fc-vote`, `rc-vote`, `draft-vote`, `publishBtn`) mutate DOM permanently without rollback or pending state. | `11`–`16a` |
| **Loading States** | **None**, except `03_matchmaking_waiting_room` manual preview buttons (`SEARCHING`, `LONG WAIT`, `FOUND`). Zero spinners, skeletons, or disabled submit states. | `03:166-174` |
| **Error Recovery** | **None** for network/server errors. Only client-side `#safetyError` banner (`12a`–`15a`), manual `timeout`/`disconnect` preview (`05`), and simulated `offlineState` + `RETRY` toggle (`07:117-152`). | `05:309-326`, `07:117-152`, `12a`–`15a` |
| **Reconnection Behavior** | **None.** `05:318-326` shows a mocked `'MISSING: @VizagTiger. Last seen: Round 3.'` state, with no heartbeat, backoff, session resume, or state resync logic. | `05:318-326` |

---

## 2. Deep Dive: Quiz Battle State Machine (Required)

The current prototype jumps manually between `03` → `04` → `05` → `05a` → `05b` → `05?round=5` → `06` via static links (and mistakenly skips Round 4!). Production requires an **authoritative server-driven finite state machine (FSM)**:

```mermaid
stateDiagram-v2
    [*] --> QUEUED: join matchmaking / invite created
    QUEUED --> MATCHED: rival paired (match.found)
    QUEUED --> CANCELLED: cancel / timeout
    MATCHED --> COUNTDOWN: both connected (startsAt = now + 3s)
    COUNTDOWN --> ROUND_ACTIVE: Round 1..3 start
    ROUND_ACTIVE --> ROUND_REVEAL: both answered OR roundExpiresAt
    ROUND_REVEAL --> ROUND_ACTIVE: after R1 or R2 (short reveal delay)
    ROUND_REVEAL --> INTERVAL: after R3 (5s + stickers)
    INTERVAL --> ROUND_ACTIVE: Round 4 start
    ROUND_ACTIVE --> CLIMAX_INTRO: after R4 reveal
    CLIMAX_INTRO --> ROUND_ACTIVE: Round 5 start (2X points)
    ROUND_ACTIVE --> FINISHED: after R5 reveal
    ROUND_ACTIVE --> DISCONNECT_GRACE: player socket lost
    DISCONNECT_GRACE --> ROUND_ACTIVE: player reconnected before deadline
    DISCONNECT_GRACE --> FORFEITED: grace expired + CLAIM WIN / auto-forfeit
    FORFEITED --> FINISHED: settle forfeit outcome
    FINISHED --> [*]
```

**Critical Synchronization Invariants**:
1. Both players receive identical `questionId`, options (without `isCorrect`), `roundStartedAt`, `roundExpiresAt`, and `serverNow` so clients compute clock offset (`clientNow - serverNow`).
2. `round.rival_answered` notifies the opponent **without leaking option ID or correctness**.
3. `round.reveal` fires only once **both** players answer or `roundExpiresAt + graceMs` elapses, returning both choices, `correctOptionId`, `sameChoice` flag, earned points (`base + speedBonus`), multiplier, streak count, and updated scores.
4. On reconnect during any non-terminal state, the server sends a full **`battle.snapshot`** so the browser immediately recovers exact round, remaining ms, current scores, whether the player already answered, and whether rival already answered.

---

## 3. Deep Dive: Fanbase Draft State Machine (Required)

Currently `11_fanbase_draft_1v1_snake_pick/code.html` has **zero** real draft state — only 3 preview buttons (`YOUR TURN`, `TAKEN`, `BOTH READY`) and 4 dead pool cards.

Intended 1v1 snake-pick draft FSM:
```text
WAITING_FOR_OPPONENT → READY → PICKING (turnIndex = 0..N-1, snake order e.g. A, B, B, A, A, B)
  ├─ Valid pick received before pickExpiresAt → lock talent atomically → advance turnIndex
  ├─ pickExpiresAt reached without pick → server auto-picks highest-priority available talent → advance turnIndex
  ├─ Player disconnects → grace timer / auto-pick fallback (no infinite stall!)
  └─ All slots filled → BOTH_READY → publish anonymously to Studio voting pool (HIDDEN CREATOR)
```
Note: **Pool vs Film mismatch in code** must be resolved first: `11:147-170` shows 4 pool cards (`DIRECTOR`, `HERO`, `MUSIC`, `VILLAIN`), while `11:185,196` shows 3-item final films (`Allu Arjun • DSP • Fahadh` vs `Mahesh • Trivikram • Thaman` — 6 total talents!).

---

## 4. Recommended 5-Bucket State Ownership Matrix

| State Category / Item | Frontend (Local UI) | Backend (App Server Logic) | WebSockets (Real-Time Channel) | PostgreSQL (Durable DB) | Redis (Ephemeral / Hot State) | Why |
| --- | :---: | :---: | :---: | :---: | :---: | --- |
| Active tab, modal open/close, animation state, reduced-motion | **Yes** | — | — | — | — | Pure presentation state; zero server impact. |
| Form input drafts (unsaved textarea, live poster preview, char count) | **Yes** | — | — | — | — | Instant keystroke responsiveness; server validates again on submit. |
| Selected hero preview before save | **Yes** (temp) | **Yes** (persist) | — | **Yes** (`users.selected_hero_id`) | Optional cache | Instant UI feedback, durable across devices/sessions. |
| Auth session, user identity, permissions, roles | Read-only claims | **Yes** | Verified at handshake | **Yes** (`users`, `sessions`) | Session/revocation cache | Security boundary; never trust browser claims. |
| Matchmaking queue (`#TFI-XXX`, hero, rating, joinedAt) | Render status | **Yes** | `queue.status`, `match.found` | — (only resulting battle) | **Yes** (sorted sets / queues + locks) | High-churn ephemeral pairing; needs atomic dequeue & TTL. |
| Online fans count / presence / heartbeats | Display | **Yes** | `presence.ping`/`pong` | — | **Yes** (TTL keys / HLL / pub-sub) | Sub-second expiry; pointless to write to Postgres. |
| Private room / Friend challenge invite (`TFI-894`) | Display/copy | **Yes** | `invite.accepted` | **Yes** (audit/history) | **Yes** (TTL lookup, atomic claim) | Short-lived code (e.g. 10–30 min TTL) + single-use lock prevents double-join races. |
| Live Quiz battle active state (round, deadline, choices, streaks, clock) | Sync countdown & render | **Yes** (FSM & grading) | `battle.*` events | **Yes** (finalized record + round log) | **Yes** (hot state + distributed locks) | Sub-100ms answer validation, zero race conditions, fast reconnect snapshot; persisted to Postgres on completion/round reveal for durability & disputes. |
| Quiz question bank (incl. `correctOptionId`) | Never receives `correctOptionId` pre-reveal! | **Yes** | Question pushed without answer | **Yes** | Cache active pool | Source of truth; protects integrity from DevTools cheating. |
| Interval stickers (`SHOCKED`, `WHISTLE`, ...) | Render burst | Validate & rate-limit | `battle.sticker` | — | Rate-limit counter | Ephemeral banter; no audit value unless reported. |
| Disconnect grace deadline & forfeit eligibility | Show `MISSING` + `CLAIM WIN` button | **Yes** (authoritative timer) | `opponent.disconnected`, `opponent.reconnected` | Final forfeit flag in `battles` | **Yes** (heartbeat TTL + grace key) | Prevents false forfeit claims or client-clock spoofing. |
| Final battle results, history stubs, report cards, XP/points ledger | Read-only render | **Yes** (idempotent tx) | Push `battle.finished` | **Yes** (append-only ledger + battles) | Invalidate leaderboard cache | Financial-style integrity: points must never double-credit or vanish. |
| Leaderboards (`Knowledge`, `Power`, `Weekly`, `Monthly`, `Top Fans`, Fanbase War) | Read-only render | **Yes** (aggregation) | Optional live war ticker | **Yes** (source ledger + rollup tables) | **Yes** (Redis ZSETs / cached snapshots) | Fast O(log N) rank reads; rebuilt from Postgres source of truth. |
| Fanbase Draft active room (pool, turn owner, 20s timer, locked picks) | Render pool & countdown | **Yes** (atomic lock + auto-pick) | `draft.*` events | Persist finished draft pair | **Yes** (Lua/atomic lock per pick + TTL timer) | Prevents simultaneous double-picks of same talent card; zero lost turns. |
| Studio creations, Dream Casts, Flop Doctor fixes, Fan Court cases, Release Clashes | Render & form input | **Yes** (validation, moderation) | Optional live vote count | **Yes** | Hot feed / rate-limit cache | Durable UGC with ownership, visibility, and audit history. |
| Votes (blind reveal, 1 vote per user per item) | Render chosen state | **Yes** (dedupe + reveal) | Optional live updates | **Yes** (unique constraint `(target, user)`) | Counter cache | Postgres UNIQUE constraint guarantees zero duplicate votes even under bursts. |
| Comments (one-tap chips), Reports, Moderation queue | Render / submit | **Yes** (rate-limit, review flow) | Admin notification | **Yes** | Spam rate-limit keys | Auditable safety & trust/safety compliance. |
| Notification inbox & read states | Render badge/list | **Yes** | `notification.new` push | **Yes** | Unread count cache | Must survive offline sessions; real-time badge update when online. |
| Local UI clock offset (`serverNow - clientNow`) | **Yes** | Supplies `serverNow` | On connect / round start | — | — | Smooth accurate timers across skewed phone clocks. |

---

## 5. Multi-Instance Scaling & Persistence Notes

- **Redis Pub/Sub / Socket.IO Adapter** (or equivalent WS broker) is required once running >1 backend instance so two rival players connected to different server pods share the same Quiz Battle or Fanbase Draft room.
- **Graceful Failover**: Writing each completed round result to PostgreSQL (while keeping hot active state in Redis) ensures a Redis flush or node restart never corrupts completed battles or lets players replay answered rounds.
- **Idempotency Keys**: `answer.submit`, `draft.pick`, `battle.claim_win`, `battle.settle`, and all `POST /votes` operations MUST accept/derive idempotency guarantees so network retries on flaky mobile connections ("Signal interval teesukundi.") never double-score or double-vote.