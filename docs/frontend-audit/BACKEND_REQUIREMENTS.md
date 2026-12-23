# TFI Yuvatha Frontend Audit — Backend Requirements Document

> Every requirement below is traced back to the 23 audited frontend screens. Capabilities marked **`[INFERRED]`** or **`[PROPOSED]`** are required by the UX/security boundary but are not explicitly implemented in the static HTML prototype.

---

## Non-Functional Requirements (Cross-Cutting)
- **Latency**: Real-time quiz & draft actions (`answer.submit`, `draft.pick`, `battle.sticker`) target `< 100ms` p95 server processing (India region deployment close to Telugu-speaking users).
- **Concurrency & Atomicity**: Zero race conditions on matchmaking pairing, private-room claiming, simultaneous draft picks, duplicate voting, and double battle settlement.
- **Clock Integrity**: Single server-authoritative UTC clock for round timers, speed bonuses, daily 6:00 AM IST reset (`01:279`), weekly rivalry countdown, Friday Release Clash window, and invite expiry.
- **Idempotency & Resilience**: Mobile-first flaky network resilience (explicitly hinted by `07:120` `"Signal interval teesukundi."`) — retries must be safe; WS reconnect must recover snapshot.
- **Safety & Compliance**: `"Banter ok. Abuse no."` — server-side moderation covering English, Telugu script, and romanized Tenglish slurs/obfuscations (blocking abuse, personal lives, families, caste, region topics).
- **Observability**: Structured logs, OpenTelemetry traces across REST/WS/DB/Redis, metrics for matchmaking wait time, disconnect rate, vote anomalies, and moderation queue depth.
- **Scalability**: Stateless HTTP/WS nodes backed by PostgreSQL (source of truth) + Redis (queues, hot room state, rate limiting, pub/sub, leaderboard caches).

---

## Module 1: Authentication and Identity
- **Responsibilities**: User registration/login, unique handle claiming (replacing `[username]` in `02:131`, `06:206`), session/token issuance & revocation, guest-to-registered upgrade (if desired), account ban/suspension checks.
- **Required Data**: User credentials/provider identity (OAuth/phone OTP — **product decision needed**), unique case-insensitive `handle`, display avatar ID, role (`user`/`moderator`/`admin`), status (`active`/`suspended`).
- **Frontend Operations**: *(No screens exist yet)* Login/signup, claim unique handle, logout, session restore, WS handshake auth.
- **Expected Backend Ops**: Issue HTTP-only secure cookies or short-lived access + rotating refresh JWTs; authenticate every REST & WS request; enforce handle uniqueness & profanity filtering.
- **Dependencies**: None (foundation module).
- **Real-Time**: Token validation on WS connect & graceful rejection/re-auth on expiry.
- **Security & Validation**: Passwordless OTP or OAuth recommended over homegrown passwords; handle regex (`^[a-zA-Z0-9_]{3,20}$`) + blocklist + reserved words; rate-limit OTP/login attempts.

## Module 2: User Profiles
- **Responsibilities**: Manage player profile, season fan pass stats (`08`), active selected hero, XP/level, loyalty tier (`FAN` / `DIE-HARD` / `KATTAPPA`), Theatre Badges, daily streak & returning-user greeting state (`01:266-302`), friend graph (`Friends only` support).
- **Required Data**: Profile record, selected hero FK, aggregated stats (`battles`, `wins`, `accuracyPct`, `totalPoints`, `dailyStreak`, `lossStreak`, `lastPlayedAt`), badges, friendship edges (`pending`/`accepted`/`blocked`).
- **Frontend Operations**: View Season Fan Pass (`08`), Oath username (`02:131`), Battle corners (`04`, `05`), Breaking News/Story Card (`06`), friend list/requests *(missing UI)*.
- **Expected Backend Ops**: Get own/public profile, update avatar/bio (if allowed) & selected hero, compute loyalty tier (`0` / `10,000` / `25,000+` PTS) and level, award badges (`Interval Bang`, `Dialogue King`, `First Day First Show`), manage friend requests/blocks.
- **Dependencies**: Modules 1, 3, 7.
- **Real-Time**: Optional badge-unlock & friend-request notifications (Module 20).
- **Security & Validation**: Only profile owner can mutate own profile/selected hero; block friend-graph enumeration; validate friend-only visibility checks against accepted bidirectional edges.

## Module 3: Actors and Fanbases
- **Responsibilities**: Master catalog of all **10 TFI heroes** (`02`: Prabhas, Jr. NTR, Ram Charan, Allu Arjun, Mahesh Babu, Pawan Kalyan, Chiranjeevi, Balakrishna, Nani, Ravi Teja), epithets, monograms, cutout image URLs, hero-specific oath/chant dialogues, and real-time fanbase member counts.
- **Required Data**: Actor ID/slug, name, short name, monogram, epithet, cutout asset URL, oath text/movie, chant text/movie, active flag, display order (fixing `#04` before `#03` in `02:175,190`), fan count, weekly/monthly points.
- **Frontend Operations**: Render 10 cut-out cards (`02`), featured rivalry posters (`01`), battle corners (`04`/`05`), podium & rows (`07`).
- **Expected Backend Ops**: Seed & serve actor catalog (cached), fetch hero details & fanbase stats, track hero switches (consider cooldown — **product decision needed**).
- **Dependencies**: Module 1 (for selection mutation).
- **Real-Time**: None (fan counts can be cached 30–60s).
- **Security & Validation**: Admin-only catalog mutations; validate `heroId` exists and is active.

## Module 4: Home Feed
- **Responsibilities**: Aggregate data for `01_home_poster_wall` in one fast composite endpoint (or modular cached endpoints).
- **Required Data**: Online player count, featured weekly rivalry (`Fanbase War`) + endsAt, user's daily Morning Show status/streak/return banter (`STREAK` vs `RETURN`), live pulse stats (`showsToday`, `roundsPerShow: 5`, `peakAccuracy`), trending rivalries, top 3 heroes, recent battles snippet, top fans snippet.
- **Frontend Operations**: Render `01` Poster Wall + countdown timer.
- **Expected Backend Ops**: Compose cached global aggregates (Redis, 15–60s TTL) with personalized user slice (`dailyStreak`, `returningUser`, active invite link if any).
- **Dependencies**: Modules 2, 3, 5, 7, 8, 9.
- **Real-Time**: Optional ticker update for online count & Fanbase War tug-of-war ratio.
- **Security & Validation**: Never leak private room battles or suspended users in recent battles / top fans.

## Module 5: Matchmaking
- **Responsibilities**: Pair queued players for 1v1 Quiz Battles (`03`) and 1v1 Fanbase Drafts (`11`), manage queue tickets (`#TFI-XXX`), handle cancels, timeouts, and optional bot fallback.
- **Required Data**: Redis queue entry (`userId`, `mode`, `heroId`, `rating`/`level`, `joinedAt`, `ticketCode`).
- **Frontend Operations**: Join queue (`02→03`), view waiting state/long-wait banter, cancel (`03:115`), transition to Face-Off (`04`).
- **Expected Backend Ops**: Enqueue idempotently (reject if already in active queue/battle), background matcher loop preferring rival heroes & similar level/rating, atomic match creation + ticket dequeue, handle cancel cleanly, emit `queue.status` & `match.found`.
- **Dependencies**: Modules 1, 2, 3, 6 (Quiz) / 12 (Draft).
- **Real-Time**: **Required (WS)** — `queue.status` (elapsed/long-wait trigger), `match.found`, `queue.timeout`.
- **Security & Validation**: Prevent self-matching, multi-tab duplicate queues, and match-fixing via repeated hero-pool farming (throttle rematches/same-pair point farming).

## Module 6: Real-Time Quiz Engine
- **Responsibilities**: Authoritative 1v1 5-round quiz lifecycle (`04`, `05`, `05a`, `05b`), plus Morning Show (`01:281`, daily 6:00 AM IST 5 questions) and Practice Round (`06:179`, triggered on 3-loss streak).
- **Required Data**: Question bank (`category`: `SONGS`/`DIALOGUES`/`DIRECTORS`/`BOX_OFFICE`, prompt, 4 options, `correctOptionId`, difficulty, status, movie/hero tags), active battle state (FSM, players, selected 5 questions, round start/expiry timestamps, submissions, scores, streaks, disconnect deadlines).
- **Frontend Operations**: Synchronized `3-2-1-GO!` (`04`), answer options + timer (`05`), rival-answered badge, banter quotes, `3X STREAK`, `SAME` answer (`Anthega, anthega!`), Interval (`05a`) with 6 stickers & **proper transition to Round 4**, Climax intro (`05b`) → Round 5 **2×**, disconnect `MISSING` + `CLAIM WIN`.
- **Expected Backend Ops**: Pre-match countdown, deliver 1 question per round (**omitting `correctOptionId`**), grade answer + speed bonus (`100 + 0..25`, `×2` in R5), detect `sameChoice` & streak banter, manage 5s Interval + R4 + Climax intro + R5, relay rate-limited stickers, enforce heartbeat disconnect grace timer + validated `CLAIM WIN` forfeit, expose `battle.snapshot` for reconnects. Also support solo Daily Morning Show (1 attempt/day, 6:00 AM reset) & Practice Round (no competitive rank impact?).
- **Dependencies**: Modules 1, 2, 3, 5, 7.
- **Real-Time**: **Required (WS)** — full bidirectional room protocol (see [API_CONTRACT_PROPOSAL.md](API_CONTRACT_PROPOSAL.md#3-proposed-websocket-events)).
- **Security & Validation**: Never send `correctOptionId` or rival choice before reveal; reject answers before `roundStartedAt` or after `roundExpiresAt + networkGrace`; allow strictly 1 answer per player per round; verify opponent truly exceeded disconnect grace before honoring `CLAIM WIN`.

## Module 7: Battle Results and History
- **Responsibilities**: Idempotently settle finished battles, persist full round-by-round breakdown, compute Cinema Report Card (`SONGS`, `DIALOGUES`, `DIRECTORS`, `BOX OFFICE`), detect outcome variants (`win`, `narrowWin`, `perfect` 5/5, `loss`, `narrowLoss`, `threeLoss`, `draw` [undefined!], `forfeit`), credit player & hero points via append-only ledger, serve paginated history stubs (`08`) & shareable 9:16 card metadata (`06`).
- **Required Data**: `battles`, `battle_players`, `battle_rounds`, `score_ledger`, `share_cards`.
- **Frontend Operations**: Render `06` Result & Share Card, Breaking News card, Report Card, Question Review, 9:16 Story Card, `08` Old Ticket Stubs + empty state, `01` Recent Battles.
- **Expected Backend Ops**: Transactional settlement (exactly-once via `battles.settled_at` lock), update user stats/win-loss-streak/badges, expose `GET /battles/:id/result`, `GET /me/battles`, generate OG/9:16 PNG share card image (or signed client render payload + deep link).
- **Dependencies**: Modules 2, 3, 6, 9.
- **Real-Time**: Push `battle.finished` when settled.
- **Security & Validation**: Only battle participants (or public summary fields for recent feed) can view detailed answers; prevent client-submitted scores; enforce idempotency on settlement.

## Module 8: Friend Challenges and Private Rooms
- **Responsibilities**: Create, copy, resolve, accept, cancel, and expire 1v1 invite codes (`tfiyuvatha.app/show/TFI-894`, `01:318`), plus rematch handshakes (`Malli chuskundama?`, `06:258`), and private Release Clash / Fan Court invites (`15a:137`, `16a:132`).
- **Required Data**: `match_invites` (`code` unique short string, `creatorId`, `creatorHeroId`, `mode`, `targetUserId` nullable, `status`: `pending`/`accepted`/`cancelled`/`expired`, `battleId`, `expiresAt`).
- **Frontend Operations**: Generate/copy invite link (`01:320`), join via deep link/code *(missing screen)*, rematch button (`06:258`), cancel invite.
- **Expected Backend Ops**: Generate collision-free short code (`TFI-XXX` → recommend 6–8 chars for entropy against brute-force!), TTL expiration (e.g., 15 min), atomic accept/join (single-use!), cancel endpoint, rematch request with short TTL (e.g., 60s).
- **Dependencies**: Modules 1, 2, 3, 5, 6, 20.
- **Real-Time**: Push `invite.accepted`, `invite.cancelled`, `invite.expired`, `rematch.requested`/`accepted`.
- **Security & Validation**: Require auth to create/join; prevent creator joining own room; rate-limit code lookups against enumeration; enforce invite code entropy (3 digits `894` is trivially enumerable!).

## Module 9: Leaderboards and Scoring
- **Responsibilities**: Maintain append-only score ledger and serve accurate rankings for `Fan Knowledge` (accuracy-weighted, `07:133`), `Fan Power` (total points), `Weekly` (Monday/custom reset), `Monthly` *(and clarify `All-time`!)*, `Top Fans` (`01:454`), and `Fanbase War` (`01:212-250`).
- **Required Data**: `score_ledger` (`userId`, `heroId`, `sourceType`, `sourceId`, `points`, `correctCount`, `questionCount`, `periodKey`, `createdAt`), materialized rollups / Redis ZSETs, rivalry week config (`heroA`, `heroB`, `startsAt`, `endsAt`), previous-period rank snapshot for deltas (`+1`/`-1`/`+2`).
- **Frontend Operations**: `07` 4-tab rankings (all 10 heroes!), `01` Fanbase War + Top 3 Cut-Outs + Top Fans.
- **Expected Backend Ops**: Async/transactional score ingestion from battle settlements (+ Studio if approved), minimum-battles threshold for `Fan Knowledge` accuracy rank (to stop 1-game 100% accounts topping charts!), periodic cron/job to compute rank deltas and rotate weekly rivalry.
- **Dependencies**: Modules 2, 3, 7 (and optionally 10–17).
- **Real-Time**: Periodic push or fast cached polling for Fanbase War live tug-of-war bar.
- **Security & Validation**: Exclude flagged/bot/cheating accounts & Practice Round scores; guard against win-trading inflation (cap repeated same-opponent points/day).

## Module 10: Studio (Core Platform)
- **Responsibilities**: Unified parent hub (`09`) and polymorphic creation lifecycle across all Studio modes: ownership, visibility (`friends`/`everyone`), publication/review status (`draft`/`in_review`/`published`/`rejected`/`hidden`), feeds, My Creations, share links, and global creation count (`184 CREATIONS`).
- **Required Data**: Base `studio_creations` table (`id`, `type`, `creatorId`, `title`, `visibility`, `status`, `voteCount`, `commentCount`, `reportCount`, `createdAt`, `publishedAt`, `metadata` or joined mode table).
- **Frontend Operations**: `09` Director's Wall counts, mode links, My Creations list; shared Share/Report/Visibility across `10`–`16a`.
- **Expected Backend Ops**: List user's own creations (showing `In review`/`Friends only`/`Published`/`Rejected`), list public/friends-scoped feed per mode, enforce status state machine (public creations enter `in_review` until approved per `12a`–`16a`!), increment/decrement cached counts.
- **Dependencies**: Modules 1, 2, 18, 19.
- **Real-Time**: Optional status notification when `in_review` flips to `published`/`rejected`.
- **Security & Validation**: Enforce strict visibility filtering on every read query (`friends` requires accepted friendship OR creator/admin); creator-only edit/delete; never leak creator identity when mode requires `HIDDEN CREATOR` pre-vote.
## Module 11: Dream Cast
- **Responsibilities**: Manage server-authoritative talent catalog with role categories (`HERO`, `HEROINE`, `VILLAIN`, `DIRECTOR`, `MUSIC`) and coin prices, validate `<= 100` coin budget, persist user's Dream Cast films (which also feed Release Clash `16a`).
- **Required Data**: `dream_cast_talent` (`id`, `name`, `role`, `coinCost`, `active`), `dream_casts` (`creationId`, `filmTitle`, `totalCoins`, `selectedTalentIds`).
- **Frontend Operations**: View/build cast (`10`), edit film title, budget meter (`95/100`), poster preview, feed user's saved films into `16a:124-127`.
- **Expected Backend Ops**: List talent catalog by role; create/update Dream Cast validating required roles & server-computed sum `<= 100` coins; list own saved Dream Casts for `16a`.
- **Dependencies**: Modules 1, 10, 18, 19.
- **Real-Time**: None.
- **Security & Validation**: Ignore any client-sent `coinCost` or `totalCoins` — always recompute from DB; moderate `filmTitle` (missing in `10`!); enforce `maxlength` and uniqueness of talent per role.

## Module 12: Fanbase Draft
- **Responsibilities**: Real-time 1v1 snake-pick draft room (`11`), atomic talent-card locking, 20-second server turn timer + auto-pick fallback, post-draft blind publication as Film A vs Film B for community voting.
- **Required Data**: `draft_rooms`, `draft_pool_items`, `draft_picks` (`roomId`, `pickOrder`, `userId`, `talentId`, `autoPicked`), completed pair linked to `studio_creations`.
- **Frontend Operations**: Join/matchmake 1v1 draft, see turn state (`YOUR TURN`, `TAKEN`, `BOTH READY`), pick card within 20s, vote blind on Film A/B, reveal creators post-vote.
- **Expected Backend Ops**: Matchmake 2 players, generate balanced draft pool (reconcile pool size vs 3-slot films!), enforce strict snake turn order & atomic Redis lock per card, auto-pick on timeout, publish pair anonymously, serve blind vote + post-vote reveal.
- **Dependencies**: Modules 1, 2, 5, 10, 18, 19.
- **Real-Time**: **Required (WS)** — `draft.started`, `draft.turn`, `draft.picked`, `draft.pick_rejected`, `draft.completed`, `draft.snapshot`.
- **Security & Validation**: Reject out-of-turn picks, already-taken cards, and expired-timer picks; block participants from voting on their own draft pair; strip creator handles from pre-vote payload.

## Module 13: Dialogue Factory
- **Responsibilities**: Manage situation cards (`12a`, curated + user-created), collect ≤ 80-char punchline submissions (`12`), pair entries anonymously for blind A/B voting, resolve winning punchline (`WINNER` / `Leading`).
- **Required Data**: `dialogue_situations` (`creationId`, `promptText` ≤ 90 chars), `dialogue_entries` (`id`, `situationId`, `authorId`, `punchText` ≤ 80 chars, `status`, `voteCount`), blind matchup pairs.
- **Frontend Operations**: Create situation (`12a`), write/drop punchline (`12`), vote Entry A vs B with creator hidden until vote, view winner.
- **Expected Backend Ops**: CRUD situation (public → `in_review`, friends → visible to friends), submit moderated punchline (limit 1 per user per situation?), serve blind matchup pair without `authorId`, record vote & return revealed creators + tallies, compute leader/winner.
- **Dependencies**: Modules 1, 2, 10, 18, 19.
- **Real-Time**: None (optional live tally refresh).
- **Security & Validation**: Server-side length (≤ 90 prompt, ≤ 80 punchline), non-empty check, profanity/safety check on **both** `12a` AND `12` (currently missing in `12`!); strip creator handles pre-vote (unlike current `data-creator` DOM leak!).

## Module 14: Multiverse Casting
- **Responsibilities**: Manage classic-film recast topics (`13`/`13a`), community voting, and creator reveal post-vote.
  - **Product Reconciliation Required**: `13` uses *single hero swap + defense line + `AGREE`/`NO CHANCE`* while `13a` uses *film prompt + role enum + 2–3 actor options poll*. Backend schema must follow whichever unified spec product chooses (or support both variants explicitly via `format`).
- **Required Data**: `multiverse_cases` (`creationId`, `filmTitle`, `role`: `HERO`/`VILLAIN`/`HEROINE`/`DIRECTOR`, either `[originalActor, newPick, defenseLine]` OR `[option1, option2, option3?]`).
- **Frontend Operations**: Create swap/poll (`13a`), view & vote (`13`), view reveal & percentage.
- **Expected Backend Ops**: Create moderated recast (validate **all** text fields, including actor options!), serve card without creator or pre-vote percentage, record single vote, return revealed creator & true percentages.
- **Dependencies**: Modules 1, 2, 10, 18, 19.
- **Real-Time**: None.
- **Security & Validation**: Moderate **every** option field (fixing `13a:248` bug!), enforce 2–3 non-empty distinct options, max lengths, strip creator & tallies pre-vote, prevent duplicate/self-votes (if disallowed).

## Module 15: Flop Doctor
- **Responsibilities**: Manage bombed-film script-fix cases (`14a`), collect categorized prescriptions (`SECOND HALF`/`CLIMAX`/`VILLAIN`/`SONGS`, `14`), serve anonymous fan fixes for 3-tier rating (`HIT`/`AVG`/`FLOP`).
- **Required Data**: `flop_doctor_cases` (`creationId`, `filmTitle`, `problemText` ≤ 120 chars), `flop_doctor_fixes` (`id`, `caseId`, `authorId`, `part`, `prescriptionText`, `status`, `hitCount`, `avgCount`, `flopCount`).
- **Frontend Operations**: Create case (`14a`), pick part + submit fix (`14`), rate another fan's fix (`HIT`/`AVG`/`FLOP`) to reveal creator.
- **Expected Backend Ops**: Create moderated case, submit moderated length-capped fix (non-empty! enum `part`), serve random/unrated other-user fix without creator handle, record 3-tier rating & return creator + rating counts.
- **Dependencies**: Modules 1, 2, 10, 18, 19.
- **Real-Time**: None.
- **Security & Validation**: Enforce non-empty + `maxlength` + profanity filter on both `14a` and `14` (fixing `14:245` empty submit bug!), validate `part` & `rating` enums, prevent rating own fix.

## Module 16: Fan Court
- **Responsibilities**: Manage courtroom debates (`15a`, `CASE #42`), two sides (`Side A` / `Side B`), optional friend invite to argue opposite side (`15a:137`), blind voting, and verdict stamping (`VERDICT: SIDE A` / `SIDE B` / `TIE`).
- **Required Data**: `fan_court_cases` (`creationId`, `caseNumber`, `question`, `sideALabel`, `sideBLabel`, `sideAArgument`, `sideBArgument`, `sideALawyerId`, `sideBLawyerId`, `closesAt`, `verdict`).
- **Frontend Operations**: File case (`15a`), view arguments (lawyers hidden), vote Side A or B, see verdict (`15`).
- **Expected Backend Ops**: Create moderated case (distinct Side A ≠ Side B), optional lawyer assignment/invite workflow (**ambiguous in prototype — needs product spec!**), blind vote recording (single vote per user), close trial & stamp verdict.
- **Dependencies**: Modules 1, 2, 8, 10, 18, 19, 20.
- **Real-Time**: Optional live verdict/closing push.
- **Security & Validation**: Strip lawyer handles & pre-vote % bar until voted/closed; prevent self-voting by lawyers (if rule applies); moderate question/sides/arguments; enforce server-side verdict calculation (fixing `15:266` hardcoded Side A bug!).

## Module 17: Release Clash
- **Responsibilities**: Manage weekly Friday Release Clash featured event (`09:130`, `16`) and user-created film clashes (`16a`), linking two Dream Cast films (or challenging a friend's film), "ticket" voting (`BUY TICKET (VOTE)`), and `HOUSEFULL` / `EMPTY HALL` resolution.
- **Required Data**: `release_clashes` (`creationId`, `filmACreationId`, `filmBCreationId`, `challengerId`, `opponentUserId` nullable, `isFeatured`, `startsAt`, `endsAt`, `status`: `pending_opponent`/`in_review`/`open`/`closed`, `winnerSide`).
- **Frontend Operations**: View countdown (`09:133`), create clash (`16a`) picking own Dream Cast vs rival/friend's film, cast 1 ticket vote (`16`), view `BLOCKBUSTER`/`HOUSEFULL` or `EMPTY HALL` outcome.
- **Expected Backend Ops**: Serve active featured clash + timer; list user's own published Dream Casts for `rcFilmA` and friends'/public films for `rcFilmB`; handle friend-clash challenge accept/decline (`@VizagTiger`); enforce 1 ticket vote per user; close clash on schedule & award `BLOCKBUSTER`.
- **Dependencies**: Modules 1, 2, 8, 10, 11, 18, 19, 20.
- **Real-Time**: Optional live Box Office Meter updates.
- **Security & Validation**: Verify ownership of `filmACreationId`; ensure `filmA !== filmB`; validate safety on clash metadata (fixing `16a`'s missing check!); hide creators until voted; prevent duplicate/self-votes (if applicable).

## Module 18: Voting and Comments
- **Responsibilities**: Reusable community engagement engine serving Dream Cast (`10`/`09`), Fanbase Draft (`11`), Dialogue Factory (`12`), Multiverse (`13`), Flop Doctor (`14`), Fan Court (`15`), and Release Clash (`16`).
- **Required Data**: `community_votes` (`id`, `targetType`, `targetId`, `userId`, `choice`, `createdAt`, **UNIQUE `(targetType, targetId, userId)`**), `one_tap_comments` (`id`, `creationId`, `userId`, `chipKey` enum of 5 approved Tenglish phrases, `createdAt`), `comment_chips` catalog.
- **Frontend Operations**: Cast blind vote & reveal creator/tally; tap one-tap comment chip (no free-text comments exist in prototype!).
- **Expected Backend Ops**: Atomic vote insert (conflict → `409 Conflict` or idempotent return), check visibility & self-vote eligibility, return post-vote reveal payload; post approved chip enum (with duplicate/rate limit); fetch chip counts / recent comments.
- **Dependencies**: Modules 1, 2, 10–17.
- **Real-Time**: Optional live vote count broadcast.
- **Security & Validation**: **DB-level unique constraint** eliminates duplicate-vote races; validate `choice` & `chipKey` against strict per-mode allowlists; enforce `"Friends only"` membership check before allowing a vote or comment; rate-limit per user/IP.

## Module 19: Moderation and Reporting
- **Responsibilities**: Enforce `"Banter ok. Abuse no."` across ALL UGC (prompts, punchlines, titles, fixes, arguments, handles, optional invites), manage pre-publication review queue (`In review` when visibility = `Everyone`), handle `REPORT` flags from all Studio screens, and execute moderator actions (approve, reject, hide, warn, suspend).
- **Required Data**: `blocklist_terms` (English + Telugu + Tenglish + regex/leetspeak normalizer), `moderation_reports` (`id`, `reporterId`, `targetType`, `targetId`, `reason`, `notes`, `status`, `resolvedBy`, `resolvedAt`, `UNIQUE (reporterId, targetType, targetId)`), `moderation_actions` audit log.
- **Frontend Operations**: Display `#safetyError` on blocked submission (`12a`–`15a`, plus add to `10`, `12`, `13a` opts, `14`, `16a`), `REPORT` buttons (`09`–`16`), `In review` badge (`12a`–`16a`). *(Report dialog & Admin console UI do not exist yet.)*
- **Expected Backend Ops**: Server-side text safety filter (Unicode normalization, leetspeak/spacing strip, multi-script dictionary + optional ML toxicity API), auto-hold `Everyone` creations in `in_review`, ingest report submissions, auto-hide after N unique reports threshold, admin/mod queue APIs (`GET /admin/moderation/queue`, `POST /admin/moderation/:id/decision`).
- **Dependencies**: Modules 1, 2, 10–18, 20.
- **Real-Time**: Push alert to creator on approval/rejection; alert moderators on high-severity spikes.
- **Security & Validation**: **Never rely on client blocklist** (`['caste', 'family', 'personal', 'region', 'abuse']` is trivially bypassed!); RBAC strictly restricting moderation endpoints to `moderator`/`admin`; log every decision immutably; prevent report-brigading (1 report per user per item + rate limits).

## Module 20: Notifications
- **Responsibilities**: Deliver in-app & push notifications for async and real-time social/gameplay events.
- **Required Data**: `notifications` (`id`, `userId`, `type`, `payloadJson`, `readAt`, `createdAt`), `push_tokens` (FCM/APNs/Web Push).
- **Frontend Operations**: *(No UI exists yet — implied by multiple screens!)* Challenge invites (`01`), rematch requests (`06`), friend Fan Court/Release Clash challenges (`15a:137`, `16a:132`), draft-turn alerts (`11`), moderation decisions (`In review` → approved/rejected), winner announcements (`12`, `16`), Daily Morning Show 6:00 AM reminder (`01:279`), badge/loyalty unlocks (`08`).
- **Expected Backend Ops**: Enqueue & persist notification records, fan out via WS (when online) or push/email fallback (when offline), mark-read APIs, user notification preference toggles, quiet hours / rate capping.
- **Dependencies**: Modules 1, 2, 5, 8, 10, 12, 16, 17, 19.
- **Real-Time**: **Required (WS)** — `notification.new` + unread counter sync.
- **Security & Validation**: Owner-only read/mark-read; sanitize payloads to avoid leaking private room codes or hidden creator handles before reveal.