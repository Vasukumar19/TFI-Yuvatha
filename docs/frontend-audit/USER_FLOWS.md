# TFI Yuvatha Frontend Audit — User Flows & State Transitions

> Every journey below is traced directly from the HTML/JS source code. Broken links (`../02-hero-select/HeroSelect.html`, etc.) mean none of these flows actually navigate end-to-end in a browser without rewriting URLs, and zero state survives page transitions.

---

## Journey A: First-Time User

**Intended flow**: Open app → Home → Select Hero → View fanbase info → Explore Studio / Rankings / Profile.

```mermaid
flowchart TD
    A["Open 01_home_poster_wall/code.html"] --> B["No Auth / No Onboarding Gate"]
    B --> C["Reads hardcoded Fanbase War, Pulse, Top 3, Recent Battles"]
    C --> D["Tap ENTER THE ARENA or BACK YOUR HERO (01:200, 246)"]
    D -.->|"broken href ../02-hero-select/HeroSelect.html"| E["02_hero_select_cut_outs/code.html"]
    E --> F["Prabhas (#01) pre-selected by default"]
    F --> G["Tap hero card (.hero-card, 02:339)"]
    G --> H["Updates DOM highlight, #selectedLabel & #oathLine (local only)"]
    H --> I["Oath shows literal '[username] ane nenu...' (or 'Jai Balayya!' for NBK)"]
    C --> J["Bottom Nav: Studio (09) / Rankings (07) / Profile (08)"]
```

### Actual Code Verification
- **Authentication / Onboarding**: **NOT implemented.** Zero login, signup, phone/OTP, OAuth, guest ID, handle-claim, or tutorial screens exist. Literal `[username]` placeholders appear at `02_hero_select_cut_outs/code.html:131,361` and `06_result_share_card/code.html:206`.
- **Entry Home (`01`)**: Renders hardcoded fanbase stats (`1,428 FANS ONLINE (DEMO)`, `Prabhas 142,850 PTS` vs `Jr. NTR 138,410 PTS`, `51% VS 49%`). Includes a `STREAK`/`RETURN` preview toggle (`01:270-302`) illustrating two returning-user greetings (`Roju vasthunnav ga, super.` vs `Boss is back!` / `Khaidi No. 150`).
- **Hero Selection (`02`)**: Default-selects `PRABHAS` (`02:142`). Clicking any of the 10 hero cards mutates DOM classes and `#selectedLabel` (`YOU REPRESENT <HERO>`), plus a special Balakrishna Easter egg (`02:357-359`). **Does not save** to `localStorage`, URL, or API.
- **Viewing Fanbase Information**: Shown as hardcoded fan counts (`42.8K Fans` down to `21.5K Fans`) on `02`, weekly tug-of-war on `01:212-250`, and Top-7 leaderboard on `07` (Chiranjeevi, Balakrishna, Ravi Teja are absent on `07`).
- **Navigation**: 5-tab bottom nav links all top-level tabs (`Home`, `Battle`, `Studio`, `Rankings`, `Profile`), all using broken relative paths.

---

## Journey B: 1v1 Quiz Battle

**Intended flow**: Home → Hero Select → Matchmaking → Face-Off → Live Quiz (R1–R3) → Interval → Live Quiz (R4) → Climax Intro → Live Quiz (R5 2×) → Result & Share Card.

```mermaid
flowchart LR
    H["01 Home"] --> HS["02 Hero Select"]
    HS --> MM["03 Matchmaking"]
    MM --> FO["04 Face-Off"]
    FO --> Q13["05 Live Quiz (R1-R3)"]
    Q13 --> IV["05a Interval (after R3)"]
    IV -->|"BUG: skips R4 in static link!"| CL["05b Climax (R5 Intro)"]
    IV -.->|"Intended: R4"| Q4["05 Live Quiz (R4)"]
    Q4 -.-> CL
    CL -->|"href ?round=5"| Q5["05 Live Quiz (R5 2X)"]
    Q5 --> RS["06 Result & Share Card"]
    Q13 -->|"disconnect + CLAIM WIN"| RS
    RS -->|"Malli chuskundama? (Rematch)"| FO
    RS -->|"PLAY AGAIN"| HS
    RS -->|"3 Losses -> PRACTICE ROUND"| Q13
    H -->|"PLAY MORNING SHOW"| Q13
```

### Detailed Investigation of Every Battle Mechanic

| Mechanic | Current Code Behavior (Exact File & Lines) | Runs in Browser vs Must Move to Backend |
| --- | --- | --- |
| **Player selection** | Hardcoded everywhere: `KukatpallyKing` (`Prabhas`, `LVL 14`) vs `VizagTiger` (`Jr. NTR`, `LVL 12`) (`04:131-164`, `05:112-122`, `05a:127-132`, `05b:124-129`). Hero chosen in `02` is discarded. | **Backend**: Authenticated user session + persisted hero + matchmaking rival assignment. |
| **Matchmaking** | Manual 3-button preview switcher (`SEARCHING`, `LONG WAIT`, `FOUND`) in `03:166-213`; queue ticket `#TFI-042` & `PRABHAS SIDE` hardcoded (`03:148,153`). `CANCEL` is a plain link (`03:115`). `ENTER FACE-OFF` bypasses queue (`03:181`). | **Backend (Redis + WS)**: Queue join/cancel, Elo/level/hero pairing, queue wait telemetry, `match.found` push, optional bot fallback after timeout. |
| **Pre-match countdown** | `04:198-212`: `setInterval` cycles `['3','2','1','GO!']` every `650ms` **only when clicking `3 - 2 - 1`**. Never auto-starts, never auto-navigates. | **Backend + Frontend**: Server sets authoritative `startsAt` epoch; client renders synchronized countdown. |
| **Question selection** | **Only 1 hardcoded question** (`WHO DIRECTED SIMHADRI?`) in `05:155-206`. Five question titles appear retrospectively in `06:276-306` (`Baahubali release year`, `Simhadri director`, `Athadu music director`, `Pokiri lead villain`, `RRR Oscar song`). | **Backend (PostgreSQL + Redis)**: Curated question bank by category/difficulty; server selects 5 non-repeating questions per battle without sending `isCorrect`. |
| **Answer storage** | **None.** Clicking `.quiz-opt` (`05:438-442`) checks `data-correct` DOM attribute and swaps CSS classes. No answer array, no lock, no persistence. | **Backend (Redis + PostgreSQL)**: Record `(battleId, round, userId, optionId, serverReceivedAt)` idempotently; lock first submission per round. |
| **Round timers** | Static text `09s` & `w-[60%]` (`05:136,141`). Preview buttons jump timer bar to `09s/60%`, `07s/45%`, `08s/55%`, `05s/35%`, `06s/40%`, `00s/0%` (`05:268-323`). Implies ~15s round (`9/15 = 60%`, `6/15 = 40%`, `7/15 ≈ 46%`, `8/15 ≈ 53%`, `5/15 ≈ 33%`). Interval header shows static `05s` (`05a:109`). **No ticking timer exists on `05` or `05a`!** | **Backend**: Server sets `roundStartedAt` & `roundExpiresAt` (reject late answers after grace); **Frontend**: smooth local countdown synced to server clock offset. |
| **Speed bonus** | Copy says `"100 PTS PER CORRECT ANSWER, UP TO 25 EXTRA FOR SPEED"` (`01:422`, `05:143`). JS hardcodes `'+118 PTS'` / `'+236 PTS'` (`05:421`). Exact formula is **NOT defined** in code (note `06` review values `+110`, `+118`, `+115`, `+232` [2×116] — all in `[100, 125]` range, doubled for R5!). | **Backend**: Server calculates exact bonus from authoritative elapsed time `(serverReceivedAt - roundStartedAt)`. Product must confirm formula (linear vs stepped vs latency grace). |
| **Streaks** | `05:219,282-290` has a manual `3X STREAK` preview button showing `'Nenu trend follow avvanu, set chesta.'` (`Gabbar Singh`). **No streak counter or bonus points** are calculated anywhere! Separately, `01:260` shows daily streak `07`, and `06:138,445-458` previews `3 LOSSES IN A ROW`. | **Backend**: Track in-battle answer streak (for banter trigger), daily Morning Show streak (`01`), and consecutive loss streak (`06` → `PRACTICE ROUND`). |
| **Round 5 double points** | `05b:149` appends `?round=5`; `05:362-364` switches border to thick mustard (`border-[6px]`), shows `2X` badge, changes round label to `ROUND 05 / 05` & stamp to `'+236 PTS'`. Toggle button `#toggleRound5Btn` (`05:151`) switches it manually. | **Backend**: Round 5 multiplier (`2x`) applied server-side to both base (100→200) and speed bonus (0..25→0..50), max 250 pts for R5 (max 750 total). |
| **Rival-answered-first** | `05:213,264-272` default preview state shows `'Vaadu already pettesadu.'` + shocked-uncle cartoon. **No live event exists.** | **Backend (WS)**: Broadcast `round.rival_answered` with timestamp **without revealing rival's chosen option or correctness** until round ends. |
| **Same-answer banter** | `05:222,291-299` `SAME` preview shows `'Anthega, anthega!'` (`F2`). | **Backend (WS)**: At round reveal, flag `sameChoice: true` when both players picked the same option. |
| **Disconnect & `CLAIM WIN`** | `05:231,318-326` `MISSING` preview shows `'MISSING: @VizagTiger. Last seen: Round 3.'` and reveals `#claimWinBtn` (`05:169`), which is a bare `<a href="../06-result-share/ResultAndShareCard.html">`. | **Backend (WS + Redis)**: Heartbeat/presence tracking, reconnect grace timer (e.g., 15–30s), authoritative forfeit state, idempotent `CLAIM WIN` API that verifies opponent is actually timed out. |
| **Interval stickers** | `05a:164-192` renders 6 sticker buttons (`SHOCKED`, `WHISTLE`, `CRYING`, `SLOW CLAP`, `POPCORN`, `SLEEPING`) with **no click handlers**. | **Backend (WS)**: Relay rate-limited sticker enum events (`battleId`, `senderId`, `stickerId`) between matched players. |
| **Final result calculation** | Hardcoded in `06` (`475 - 350` win, `420 - 415` narrow win, `625 - 350` 5/5, `350 - 475` loss, `410 - 425` narrow loss, `290 - 440` 3 losses). **Arithmetic bug**: Q1–Q5 review sums to **575**, not **475**; `05a` R1–R3 sums to **228**, not **315**! | **Backend**: Sum authoritative per-round scores, determine winner/draw/forfeit, compute category accuracy (`SONGS`, `DIALOGUES`, `DIRECTORS`, `BOX OFFICE`), detect narrow margin & 5/5 & loss streak, credit hero & user points atomically. |
| **Rematch & Play Again** | `Malli chuskundama?` (`06:258`) links straight to `FaceOff.html` (no consent/handshake). `PLAY AGAIN` (`06:261`) links to `HeroSelect.html`. `PRACTICE ROUND` (`06:179`) links to `LiveQuiz.html`. | **Backend**: Rematch creates a pending private invite with TTL and notifies opponent via WS/push; Play Again routes to hero select/matchmaking; Practice launches solo/bot session. |

> **Static Navigation Bug**: In `05a_interval_half_time/code.html:197`, clicking `SECOND HALF • CLIMAX` jumps straight to `05b` (Before Round 5), **skipping Round 4** entirely!

---

## Journey C: Friend Challenge

**Code evidence**: Only **two** places mention friend challenges in the entire prototype:
1. `01_home_poster_wall/code.html:308-324`: `"CHALLENGE A FRIEND"` / `"1V1 INVITE"` card displaying static URL `tfiyuvatha.app/show/TFI-894` and `#copyInviteBtn` (`COPY LINK`).
2. `16a_create_release_clash/code.html:132` (`"Challenge @VizagTiger's Film"`) and `15a_create_fan_court/code.html:137` (`"INVITE A FRIEND OR OPEN TO EVERYONE"`).

| Audit Question | Finding in Code |
| --- | --- |
| How is an invite created? | **Not implemented.** Hardcoded string `tfiyuvatha.app/show/TFI-894` only (`01:318`). `#copyInviteBtn` has **no JS listener**. |
| What information does an invite contain? | Only a short alphanumeric code pattern (`TFI-894`) inside the path `/show/{code}` is implied. No host hero, mode, expiry, or participant fields exist. |
| Do invite links or codes exist? | **Static display string only** (`tfiyuvatha.app/show/TFI-894`). No deep-link parser or route handler exists. |
| How are private rooms represented? | **Not represented.** No room ID, lobby screen, waiting status, or ready-check exists. |
| How does the invited user join? | **Not implemented.** No join-by-code input or invite landing screen exists. |
| Are expiration & cancellation implemented? | **Not implemented.** No TTL, cancelled state, or already-used error exists. |

---

## Journey D: Studio Creation & Community Lifecycle

Every Studio mode begins at `09_studio_home_director_s_wall/code.html`. The table below traces **every mode** end-to-end against actual code:

| Mode | Create Screen | Form Inputs | Client Validation | Submit Payload / Result | Visibility Toggle | Review State | Share | Report | Vote | Comments |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| **Dream Cast** (`10`) | **None** (`10a` missing) | `#filmTitleInput` only (cast cards are static `<div>`s) | **None** (no `maxlength`/filter/budget calc) | **No Save/Publish button** | Missing | Missing | Dead btn (`10:205`) | Dead btn (`10:209`) | Missing (42 votes static on `09:241`) | 3 dead chips (`10:218-226`) |
| **Fanbase Draft** (`11`) | Live 1v1 (`11`, no create form) | 4 dead pool `<button>`s | **None** | **No pick/submit JS** | Missing | Missing | Dead btn (`11:209`) | Dead btn (`11:213`) | Reveals creators only, no count/lock (`11:279-283`) | None |
| **Dialogue Factory** (`12` + `12a`) | `12a` (+ inline writer on `12`) | `12a`: `#sitInput` (`maxlength=90`). `12`: `#punchInput` (`maxlength=80`) | `12a`: 5-word blocklist. `12`: `.trim()` non-empty only (**no blocklist!**) | `12a`: flips `#reviewBadge`. `12`: flips `#dfBanner`. Zero persist/append. | `12a`: `friends`/`everyone` (default `everyone`). `12`: none. | `In review` vs `Friends only` badge only | Dead btn (`12:189`) | Dead btns (`12:193`, `12a:150`) | Reveals both `data-creator`s, no count/lock (`12:279-286`) | 2 dead chips (`12:202-207`) |
| **Multiverse Casting** (`13` + `13a`) | `13a` | `#mvFilm`, `#mvRole` (`HERO`/`VILLAIN`/`HEROINE`/`DIRECTOR`), `#mvOpt1..3` | 5-word blocklist on **`#mvFilm` ONLY** (skips `#mvOpt1..3`!); no min-2 or `maxlength` | Flips `#reviewBadge`. **Schema mismatch vs `13`!** | `friends`/`everyone` | `In review` vs `Friends only` badge only | Dead btn (`13:175`) | Dead btns (`13:179`, `13a:166`) | `AGREE`/`NO CHANCE` reveals creator & hardcodes 74%/12% (`13:233-246`) | 2 dead chips (`13:188-193`) |
| **Flop Doctor** (`14` + `14a`) | `14a` (+ inline fix on `14`) | `14a`: `#fdFilm`, `#fdProb` (`maxlength=120`). `14`: 4 `.fd-part` + `#fixInput` | `14a`: blocklist on `film + prob`. `14`: **NONE** (empty submits!) | `14a`: flips badge. `14`: shows success banner. | `14a`: `friends`/`everyone`. `14`: none. | `In review` vs `Friends only` badge only | Dead btn (`14:190`) | Dead btns (`14:194`, `14a:157`) | `HIT`/`AVG`/`FLOP` reveals creator, ignores rating (`14:249-253`) | None |
| **Fan Court** (`15` + `15a`) | `15a` | `#fcQuestion`, `#fcSideA`, `#fcSideB` | 5-word blocklist on `q + a + b`; no `maxlength`/empty/A≠B | Flips `#reviewBadge` | `friends`/`everyone` (copy hints friend invite) | `In review` vs `Friends only` badge only | Dead btn (`15:192`) | Dead btns (`15:196`, `15a:162`) | Reveals lawyers, hardcodes `VERDICT: SIDE A` (`15:262-268`) | None |
| **Release Clash** (`16` + `16a`) | `16a` | `#rcFilmA` (`select`), `#rcFilmB` (`select` incl. `@VizagTiger`) | **NONE** (no blocklist despite copy at `16a:146`!) | Flips `#reviewBadge` | `friends`/`everyone` | `In review` vs `Friends only` badge only | Dead btn (`16:206`) | Dead btns (`16:210`, `16a:160`) | Reveals creators, always sets Film 1 `BLOCKBUSTER` (`16:320-326`) | 5 dead chips (`16:219-233`) |

> **Publication Flow Implication**: Setting visibility to `Everyone` consistently puts content into **`In review`** (pre-moderation queue before public feed!), while `Friends only` appears to bypass public review (`Friends only` badge). This is an important implicit product rule that must be confirmed and enforced server-side.

---

## Journey E: Fanbase Rankings & Progression

| Concept | Actual Frontend Representation | Local / Hardcoded / Remote |
| --- | --- | --- |
| **Individual scores** | `01:459-464` (`AmeerpetAce` `14,820 PTS`, `MadhapuraMass` `14,190 PTS`), `08:142` (`14.8K POINTS`). Battle score `475` added directly to hero (`06:247`). | **Hardcoded** |
| **Hero fanbase scores** | `01:227,231` (Weekly Fanbase War: Prabhas `142,850` vs Jr. NTR `138,410` → 51%/49%); `07:226-274` (scores `84,120`, `81,950`, `76,400`, `74,890` + accuracies `88.4%`–`80.5%`). Notice `01` weekly total (`142,850`) is **higher** than `07` rank #4 (`84,120`) — no shared dataset! | **Hardcoded** |
| **Weekly rankings** | `07:164` tab `Weekly` (`data-tab="weekly"`). Clicking tab **does not change displayed data**. Also `01:215` says `WEEKLY RIVALRY` (`18H 42M` left). | **Hardcoded / UI-only tab** |
| **All-time rankings** | **Does NOT exist in UI.** `07:158-169` has `Fan Knowledge` (accuracy-based, per subtitle `07:133`), `Fan Power`, `Weekly`, and **`Monthly`** — no `All-time` tab! | **Absent (product decision needed)** |
| **Loyalty levels** | `08:149-168`: 3 tiers defined by point thresholds: `FAN` (`0+ PTS`), `DIE-HARD` (`10K+ PTS`, active for `14.8K`), `KATTAPPA` (`25K+ PTS`). Also `LVL 14` (`04:131`, `08:122`) and `LVL 12` (`04:163`) have **no formula** in code. | **Hardcoded** |
| **Studio participation → rankings** | **Unclear / not connected.** No text or script links Studio votes/creations to hero fanbase points or player XP. | **Cannot be determined from code (product decision needed)** |
| **Battle history** | `08:218-249` displays 3 hardcoded torn ticket stubs (`VS VIZAGTIGER`, `VS GUNTURMASS`, `VS DILSUKHDON`) + `#toggleEmptyHistoryBtn`. `01:435-448` displays 2 hardcoded recent battles. Not persisted or linked to `06`. | **Hardcoded** |