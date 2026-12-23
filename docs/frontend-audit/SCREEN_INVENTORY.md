# TFI Yuvatha Frontend Audit — Complete Screen Inventory (All 23 Screens)

> **Classification Legend**:
> - **Fully implemented (local DOM)** — works completely in browser DOM (still zero backend persistence).
> - **UI-only** — visual element or preview toggle with no business logic or handler.
> - **Mocked / hardcoded** — static display data embedded directly in HTML/JS.
> - **Partially implemented** — handler exists but omits persistence, validation, dynamic computation, or has a bug.
> - **Requires backend** — cannot function authentically without server-side APIs/state/storage.
>
> **Global baseline applicable to ALL 23 screens**:
> - **Zero shared runtime components** exist (all screens are standalone static HTML files). Every "child component" below is a semantic HTML section/block inside that file.
> - **100% of cross-screen `<a href>` links use broken legacy paths** (e.g., `../02-hero-select/HeroSelect.html` instead of `../02_hero_select_cut_outs/code.html`; see [PROJECT_OVERVIEW.md](PROJECT_OVERVIEW.md#4-routing--broken-link-audit)).
> - **Zero backend API calls, browser storage, auth, or WebSockets exist on any screen.**
> - **Persistent 5-Tab Bottom Nav** (`Home`, `Battle`, `Studio`, `Rankings`, `Profile`) appears on **18 screens** (omitted on `03`, `04`, `05`, `05a`, `05b`).

---

## Core & 1v1 Quiz Flow (Screens 1–10)

### 1. Home — Poster Wall
- **File**: `01_home_poster_wall/code.html` (501 lines) | Asset: `images/image_1.png` | Screenshot: `screen.png`
- **Route / Entry**: Logical landing screen (no root `index.html`). Bottom Nav `Home` (`../01-home/Home.html`), Back on `02` (`02:110`).
- **Structural Blocks**:
  1. Top Red Strip Header (`129–135`): `badge-dot`, `NOW SHOWING`, `1,428 FANS ONLINE (DEMO)`.
  2. Brand & Headline (`140–152`): `TFI YUVATHA`, `TELUGU CINEMA. NO NEUTRAL FANS.`, `Mee hero kosam entha dooram veltav?`.
  3. Featured Poster Face-Off (`155–196`): Side A `PRABHAS` (`#01`, `P`, `REBEL STAR`) vs Side B `JR. NTR` (`#02`, `NTR`, `MAN OF MASSES`) + `VS` seal; `"CUT-OUT SLOT"` placeholders.
  4. Primary CTAs (`199–209`): `ENTER THE ARENA` (`button-primary`), `VIEW LEADERBOARD` (`button-secondary`).
  5. Fanbase War (`212–250`): `WEEKLY RIVALRY`, `18H 42M`, Prabhas `142,850 PTS` (51%) vs Jr. NTR `138,410 PTS` (49%), `BACK YOUR HERO`.
  6. First Day First Show Daily Ticket (`253–305`): Streak `07`, `#entryBanter`, `#entryMovie` (`Khaidi No. 150`), `STREAK`/`RETURN` preview buttons (`#btnStreakState`, `#btnReturnState`), `PLAY MORNING SHOW`.
  7. Challenge a Friend (`308–324`): Static URL `tfiyuvatha.app/show/TFI-894`, `#copyInviteBtn` (`COPY LINK`).
  8. Box Office Pulse (`327–346`): `3,842` Shows Today, `5` Rounds/Show, `94%` Peak Accuracy (`DEMO DATA`).
  9. Trending Rivalries (`349–372`): Prabhas vs Mahesh (`412 BATTLES`), Pawan vs Allu Arjun (`389 BATTLES`).
  10. Top 3 Cut-Outs (`375–406`): `#1 PRABHAS` (`88.4%`), `#2 JR. NTR` (`86.9%`), `#3 ALLU ARJUN` (`85.2%`).
  11. How To Play (`409–425`): 3 rules (100 pts/correct + up to 25 speed bonus, 5 rapid-fire questions).
  12. Recent Battles & Top Fans (`428–468`): `KukatpallyKing` vs `VizagTiger` (`475-350`), `DilsukhnagarDon` vs `GunturMass` (`420-405`); `AmeerpetAce` (`14,820 PTS`), `MadhapuraMass` (`14,190 PTS`).
  13. Bottom Nav (`473–496`, `Home` active).
- **Data / Sources**: 100% **hardcoded/mocked** HTML literals.
- **Interactions / Handlers**: `#btnStreakState`/`#btnReturnState` (`270–302`) *UI-only toggle*; `#copyInviteBtn` (`320`) **dead (no listener)**; CTAs link to `02`, `07`, and `05` (`PLAY MORNING SHOW` bypasses `02`/`03`/`04`).
- **State / Validation / Edge States**: DOM-only; no JS state, validation, loading, error, empty, or offline states.
- **Dependencies & Backend Ops**: Parent of `02`, `05`, `07`, `08`, `09`. Needs online count, weekly fanbase war, daily challenge + streak/return state, invite link generator, live pulse stats, trending rivalries, top 3 heroes, recent battles, top fans.

### 2. Hero Select — Cut-Outs
- **File**: `02_hero_select_cut_outs/code.html` (371 lines) | Asset: `images/image_1.png` | Screenshot: `screen.png`
- **Route / Entry**: `ENTER THE ARENA` / `BACK YOUR HERO` (`01:200,246`), Bottom Nav `Battle`, `PLAY AGAIN` (`06:261`), `PLAY NOW` (`08:200`), `CANCEL` (`03:115`).
- **Structural Blocks**: Header (`109–114`), Title (`117–124`), Oath Banner (`127–137`, literal `[username] ane nenu...` / `Bharat Ane Nenu`), `#heroGrid` (`140–291`) with **10 `<button class="hero-card">`** cards (default `#01 PRABHAS`), Fixed Action Bar (`295–302`, `#selectedLabel` + `FIND MY RIVAL`), Bottom Nav (`305–328`, `Battle` active).
- **10 Hardcoded Heroes** (note **`#04` precedes `#03` in DOM!**): `#01` PRABHAS (`PRB`, `REBEL STAR`, `42.8K Fans`), `#02` JR. NTR (`NTR`, `MAN OF MASSES`, `39.4K`), `#04` RAM CHARAN (`RC`, `MEGA POWER STAR`, `35.1K`), `#03` ALLU ARJUN (`AA`, `ICON STAR`, `37.6K`), `#05` MAHESH BABU (`MB`, `SUPER STAR`, `34.9K`), `#06` PAWAN KALYAN (`PK`, `POWER STAR`, `33.2K`), `#07` CHIRANJEEVI (`CHIRU`, `MEGA STAR`, `29.7K`), `#08` BALAKRISHNA (`NBK`, `NATASIMHAM`, `26.4K`), `#09` NANI (`NANI`, `NATURAL STAR`, `24.1K`), `#10` RAVI TEJA (`RT`, `MASS MAHARAJA`, `21.5K`).
- **Interactions / Handlers**: `.hero-card` click (`338–366`) *partially implemented (local DOM only)* — highlights card, updates `#selectedLabel`, triggers Balakrishna Easter egg (`'Jai Balayya!'`, hides movie subtitle). **Does NOT persist choice.** `FIND MY RIVAL` (`299`) links statically to `../03-matchmaking/Matchmaking.html` with no hero parameter.
- **State / Validation / Edge States**: DOM `data-hero` only; cannot deselect all; no loading/error/empty/offline states.
- **Dependencies & Backend Ops**: Feeds `03`. Needs hero catalog with live fan counts & order, user's username for oath, and persisted hero selection.

### 3. Matchmaking — Waiting Room
- **File**: `03_matchmaking_waiting_room/code.html` (218 lines) | Asset: `images/image_1.png` | Screenshot: `screen.png`
- **Route / Entry**: `FIND MY RIVAL` (`02:299`). No bottom nav.
- **Structural Blocks**: Header (`114–120`, `CANCEL` → `02`), pulsing reel circle (`125–130`, `#reelNumber` `08`), status/banter card (`132–142`, `#stateMeme`, `#banterLine`), Ticket Queue card (`145–160`, hardcoded `PRABHAS SIDE`, `#TFI-042`, `5 ROUNDS`), Preview State Switcher (`163–176`: `SEARCHING`, `LONG WAIT`, `FOUND`), Footer CTA (`180–185`, `ENTER FACE-OFF` → `04`).
- **Data / Sources**: **Hardcoded**; `lines` map (`191–195`) swaps `#stateMeme.src` to **external `lh3.googleusercontent.com/aida/...` URLs** (originals in `data-stitch-original-script`: `cartoon_popcorn_watcher.jpg`, `cartoon_sleeping_rival.jpg`, `cartoon_whistling_fan.jpg`).
- **Interactions / Handlers**: `.state-btn` (`200–213`) *UI-only preview switcher* (`08` / `14` / `00` + banter + img); `CANCEL` does not dequeue; `ENTER FACE-OFF` manually jumps to `04`.
- **State / Validation / Edge States**: Manual preview for `searching`, `wait`, `found`. No real timer, timeout/error, cancel API, or reconnect UI.
- **Dependencies & Backend Ops**: Needs hero from `02`, pushes match to `04`. Needs Redis queue, WS `match.found` push, cancel API, queue wait updates, bot/timeout policy.

### 4. Face-Off — Title Card
- **File**: `04_face_off_title_card/code.html` (217 lines) | Asset: `images/image_1.png` | Screenshot: `screen.png`
- **Route / Entry**: `ENTER FACE-OFF` (`03:181`), Rematch `Malli chuskundama?` (`06:258`). No bottom nav.
- **Structural Blocks**: Diagonal split polygon (`.split-teal`), Player A (`YOU • LVL 14`, `KukatpallyKing`, `PRB`, `PRABHAS`), `VS` seal, Player B (`JR. NTR`, `NTR`, `VizagTiger`, `RIVAL • LVL 12`), Footer (`168–190`: `Thaggede Le.` / `Pushpa`, `5 ROUNDS. ONE WINNER.`, `#countdownBadge` `3`, `#replayCountdown` `3 - 2 - 1`, `START SHOW` → `05`).
- **Data / Sources**: **Hardcoded**.
- **Interactions / Handlers**: `#replayCountdown` (`200–212`) *locally functional preview* — `setInterval` cycles `['3','2','1','GO!']` every `650ms`; does **not** auto-run or auto-navigate. `START SHOW` is a static link.
- **State / Validation / Edge States**: Closure vars `timer`, `idx`. No loading/error/offline/rival-dropped states.
- **Dependencies & Backend Ops**: Needs matched battle payload (`battleId`, players, server `startsAt`) and pre-match disconnect handling.

### 5. Live Quiz — The Film
- **File**: `05_live_quiz_the_film/code.html` (447 lines) | Asset: `images/image_1.png` | Screenshot: `screen.png`
- **Route / Entry**: `START SHOW` (`04:186`), `PLAY ROUND 5 (2X)` (`05b:149`, `?round=5`), `PLAY MORNING SHOW` (`01:281`), `PRACTICE ROUND` (`06:179`). No bottom nav.
- **Structural Blocks**: Scoreboard (`109–125`: `#scoreA` `220`, `#scoreB` `240`), Round & Timer Bar (`128–144`: `#roundLabel` `ROUND 02 / 05`, hidden `#doubleStamp` `2X`, `#timerText` `09s`, `#timerBar` `w-[60%]`, rule `100 PTS PER CORRECT ANSWER, UP TO 25 EXTRA FOR SPEED`), Question Card (`148–158`: `#questionTag`, `#toggleRound5Btn` `R5 2X`, single hardcoded question `WHO DIRECTED SIMHADRI?`), Banter Strip (`161–172`: `#quizMeme`, `#quizBanter`, `#quizMovie`, hidden `#claimWinBtn` → `06`), 4 Options (`175–207`: `A: S. S. Rajamouli` with `data-correct="true"`, `B: Trivikram`, `C: Sukumar`, `D: Puri Jagannadh`), Footer (`211–244`: 7 `.qstate-btn` previews + `INTERVAL` → `05a`, `CLIMAX RESULT` → `06`).
- **Data / Sources**: **Hardcoded**; only **1 question** exists. `stateConfig` (`263–327`) uses **external `lh3.googleusercontent.com/aida/...` URLs**. **Arithmetic bug**: `ROUND 02 / 05` shows scores `220` / `240` (impossible after 1 normal round where max = 125 pts!).
- **Interactions / Handlers**:
  - `?round=5` check (`362–364`): **Only URL-based state in repo** — enables R5 2× mustard border + badge.
  - `#toggleRound5Btn` (`366–368`): *UI-only dev toggle*.
  - `.quiz-opt` click (`438–442`): *Partially implemented / buggy* — reads `data-correct` from DOM; **bug (`423`)**: wrong branch **always marks `opts[1]` ("Trivikram")** even if C or D was clicked! Never locks options, never updates `#scoreA`/`#scoreB`, never advances rounds; stamps hardcoded `'+118 PTS'` / `'+236 PTS'`.
  - `.qstate-btn` (`432–436`): *UI-only preview* across `rival`, `correct` (3-line pool), `streak`, `same`, `wrong` (3-line pool), `timeout`, `disconnect`.
  - `#claimWinBtn` (`169`): Static link to `06` shown only in `disconnect` preview.
- **State / Validation / Edge States**: Vars `correctIdx`, `wrongIdx`, `isRound5`. Manual preview states only for `timeout` & `disconnect`; no real timer, WS reconnect, or offline UI. Security flaw: `data-correct="true"` leaks answer to browser.
- **Dependencies & Backend Ops**: Core real-time engine — question delivery (without correct flag), server timer deadline, answer submission/grading, speed bonus, streak, rival-answered-first, same-answer detection, R5 2× multiplier, disconnect grace period & verified forfeit (`CLAIM WIN`).

### 6. Interval — Half Time
- **File**: `05a_interval_half_time/code.html` (206 lines, **1,502,422 B!**) | Assets: `images/image_1..5.png` + **inline base64 PNG at line 176** (`1,490,498` chars) | Screenshot: `screen.png`
- **Route / Entry**: `INTERVAL` (`05:236`). No bottom nav.
- **Structural Blocks**: Top Strip (`105–111`, `AFTER ROUND 3`, static `05s`), Banner (`115–122`, `INTERVAL` / `Inka second half undi.`), Scores (`125–134`, `315` vs `290`), First Half Reel (`137–161`: `R1 +110`, `R2 +118`, `R3 MISS`, `R4 NEXT`, `R5 2X`), Sticker Tray (`164–192`: 6 `<button>`s: `SHOCKED`, `WHISTLE`, `CRYING`, `SLOW CLAP`, `POPCORN`, `SLEEPING`), Footer (`196–201`, `SECOND HALF • CLIMAX` → `05b`).
- **Data / Sources**: **Hardcoded**. **Arithmetic bug**: `R1 (110) + R2 (118) + R3 (0) = 228`, NOT `315`!
- **Interactions / Handlers**: **Zero JS logic**. All 6 sticker buttons are **dead (*UI-only*)**. Link **skips Round 4** and jumps straight to `05b` (Climax/R5).
- **State / Validation / Edge States**: None.
- **Dependencies & Backend Ops**: Authoritative half-time scores & round reel, 5s synchronized timer, WS reaction stickers (rate-limited), auto-advance to **Round 4**.

### 7. Climax — Round 5 Intro
- **File**: `05b_climax_round_5_intro/code.html` (158 lines) | Asset: `images/image_1.png` | Screenshot: `screen.png`
- **Route / Entry**: `SECOND HALF • CLIMAX` (`05a:197`). No bottom nav.
- **Structural Blocks**: Top Strip (`105–108`, `BEFORE ROUND 5`, `DOUBLE POINTS`), Title (`112–119`, `2X FINAL ROUND`, `CLIMAX`), Scores (`122–131`, `415` vs `395`), Dialogue (`134–144`, `Okkokkarini kaadu Sher Khan...` / `Magadheera`), Footer (`148–153`, `PLAY ROUND 5 (2X)` → `../05-live-quiz/LiveQuiz.html?round=5`).
- **Data / Interactions / State**: **Hardcoded**, **zero JS logic**, no edge states.
- **Dependencies & Backend Ops**: Pre-R5 scores, short intro timer, WS push to R5 question.

### 8. Result & Share Card
- **File**: `06_result_share_card/code.html` (508 lines) | Asset: `images/image_1.png` | Screenshot: `screen.png`
- **Route / Entry**: `CLIMAX RESULT` (`05:239`), `CLAIM WIN` (`05:169`). Bottom Nav marks `Battle` active (`351`).
- **Structural Blocks**: 6-State Preview Header (`117–142`: `WIN`, `NARROW WIN`, `5/5`, `LOSS`, `NARROW LOSS`, `3 LOSSES`), `#resultBanner` (`147–196`: confetti, `#blockbusterStamp`, `#resultTitle`, `#resultMeme`, `#resultBanter`, `#resultMovie`, hidden `#practiceCta` → `05`, `#scoreLeft` `475` vs `#scoreRight` `350`), `#breakingNewsCard` (`199–212`, literal `[username]` placeholder), Cinema Report Card (`215–249`: `SONGS 95`, `DIALOGUES 100`, `DIRECTORS 90`, `BOX OFFICE 85`, `+475 PTS PRABHAS`), Action Buttons (`252–268`: `SHARE RESULT` `#storyCard`, `Malli chuskundama?` → `04`, `PLAY AGAIN` → `02`, `LEADERBOARD` → `07`), Question Review (`271–310`: Q1 `+110`, Q2 `+118`, Q3 `MISS`, Q4 `+115`, Q5 `2X +232`), 9:16 Story Card (`#storyCard`, `313–340`), Bottom Nav (`345–368`).
- **Data / Sources**: **Hardcoded**; JS `states` (`374–459`) swaps `#resultMeme.src` to **external `lh3.googleusercontent.com/aida/...` URLs**. **Arithmetic bug**: Q1–Q5 sum = `575`, NOT `475`! **Partial-update bug**: preview buttons never update `POINTS ADDED TO HERO` (`+475` even on `loss`!), Report Card, Question Review, or Story Card.
- **Interactions / Handlers**: `.rstate-btn` (`474–503`) *UI-only preview*; `SHARE RESULT` is anchor scroll `#storyCard` only (no image export / Web Share); nav links for rematch/replay/leaderboard/practice.
- **State / Validation / Edge States**: No loading/error/offline/empty. Includes `threeLoss` warm-up banner preview.
- **Dependencies & Backend Ops**: Final battle settlement, category report card, atomic hero/user point crediting, loss-streak detection, rematch invitation, shareable 9:16 card image/link generation, review endpoint.

### 9. Rankings — Box Office
- **File**: `07_rankings_box_office/code.html` (331 lines) | Assets: `images/image_1.png`, `images/image_2.png` | Screenshot: `screen.png`
- **Route / Entry**: `VIEW LEADERBOARD` (`01:205`), `LEADERBOARD` (`06:265`), Bottom Nav `Rankings`.
- **Structural Blocks**: Header (`109–114`, `#toggleOfflineBtn` `NO INTERNET`), hidden `#offlineState` (`117–125`, `Signal interval teesukundi.`, `#retryBtn`), `#rankingsMain` (`127–282`: 4 tabs `Fan Knowledge` / `Fan Power` / `Weekly` / `Monthly` [note: **no "All-time" tab!**], Top-3 Podium `#2 JR. NTR 86.9%`, `#1 PRABHAS 88.4%`, `#3 ALLU ARJUN 85.2%`, Rank #1 chant `Jai Mahishmati!` / `Baahubali`, rows `04–07`: `MAHESH BABU` `84,120`, `RAM CHARAN` `81,950`, `NANI` `76,400`, `PAWAN KALYAN` `74,890`), Bottom Nav (`285–308`, `Rankings` active).
- **Data / Sources**: **Hardcoded**; **missing 3 heroes** from Hero Select (Chiranjeevi, Balakrishna, Ravi Teja). No individual-player tab.
- **Interactions / Handlers**: `#toggleOfflineBtn`/`#retryBtn` (`137–152`) *UI-only offline toggle*; `.rank-tab` (`313–327`) *UI-only highlight toggle* (**does NOT change data!**).
- **Edge States**: Only simulated `offline` state in the codebase; no loading/error/empty.
- **Dependencies & Backend Ops**: Aggregated hero rankings by metric/period (`knowledge`, `power`, `weekly`, `monthly` — clarify `all-time`), all 10 heroes, rank deltas, Rank #1 chant.

### 10. Profile & History
- **File**: `08_profile_history/code.html` (284 lines) | Asset: `images/image_1.png` | Screenshot: `screen.png`
- **Route / Entry**: Bottom Nav `Profile`.
- **Structural Blocks**: Header (`109–112`, `SEASON FAN PASS`, `2026 MATINEE`), Fan Pass Card (`117–146`: `LVL 14 • PRABHAS`, `KUKATPALLYKING`, `48` Battles, `34` Wins, `82%` Acc, `14.8K` Points), Hero Loyalty (`149–168`: `FAN 0+`, `DIE-HARD 10K+` active, `KATTAPPA 25K+`), Theatre Badges (`171–187`: `Interval Bang`, `Dialogue King`, `First Day First Show`), Old Ticket Stubs (`190–251`: `#toggleEmptyHistoryBtn`, hidden `#emptyHistoryBox` `Inka bomma padaledu.` + `PLAY NOW` → `02`, 3 stubs: `VIZAGTIGER 475-350 WON`, `GUNTURMASS 390-430 LOST`, `DILSUKHDON 445-380 WON` [note typo vs `DilsukhnagarDon` on `01:444`]), Bottom Nav (`256–279`, `Profile` active).
- **Data / Interactions / Edge States**: **Hardcoded**; `#toggleEmptyHistoryBtn` (`207–216`) *UI-only empty state*. Missing: edit profile, change hero, friends list, creations link, settings/logout, stub detail view.
- **Dependencies & Backend Ops**: Auth profile, level formula (undefined!), loyalty tier calc, badge awards, paginated battle history.
---

## Studio & Community Modes (Screens 11–18)

### 11. Studio Home — Director's Wall
- **File**: `09_studio_home_director_s_wall/code.html` (307 lines) | Assets: None | Screenshot: `screen.png`
- **Route / Entry**: Bottom Nav `Studio`, Back on `10`–`16`.
- **Structural Blocks**: Header (`109–115`: `FAN STUDIO`, `TFI YUVATHA`, `184 CREATIONS`), Headline (`120–127`), Release Clash Banner (`130–144`: `FRIDAY EVENT`, `04H 18M LEFT` → `16`), 6 Mode Tiles (`147–226` → `10`, `11`, `12`, `13`, `14`, `15`), My Creations Row (`229–274`: `MASS JATHARA 2026` `96/100 coins • 42 votes` + `"CHALLAN PETTAVU GAANI..."` `19 votes • Leading`, each with `SHARE` + Report flag), Bottom Nav (`279–302`, `Studio` active).
- **Data / Interactions / Edge States**: **Hardcoded**; **zero JS logic**; all 4 `SHARE`/`REPORT` buttons are **dead (*UI-only*)**; creation cards aren't clickable. No loading/error/empty/offline states.
- **Dependencies & Backend Ops**: Hub for `10`–`16`. Needs creations count, active Friday clash metadata/countdown, user's creations feed + status, share links, reporting.

### 12. Dream Cast — 100 Coin Budget
- **File**: `10_dream_cast_100_coin_budget/code.html` (340 lines) | Asset: `images/image_1.png` | Screenshot: `screen.png`
- **Route / Entry**: `DREAM CAST` tile (`09:155`).
- **Structural Blocks**: Header (`109–116`, `#budgetBadge` `95/100`), Meter (`121–129`, `#coinsLeft` `5 COINS LEFT`, `#budgetBar` `w-[95%]`), State Switcher (`132–142`: `OVER BUDGET`, `POSTER DONE`, `SHARE CARD`), `#dreamFeedback` (`145–151`, red `Budget daatipoyindi ra.`, producer meme, hidden `#dreamMovie` `Arya`), 5 **non-clickable `<div>`** Cast Cards (`154–185`: `HERO: PRABHAS 35`, `HEROINE: ANUSHKA 20`, `VILLAIN: RANA D. 15`, `DIRECTOR: RAJAMOULI 25`, `MUSIC: THAMAN S. +15 = 110!`), Auto-Made Poster (`188–228`: `#filmTitleInput` `SIMHASANAM REBORN`, `#posterTitlePreview`, static credits, `SHARE`, `REPORT`, 3 comment chips), Bottom Nav (`233–256`).
- **Data / Bugs**: **Hardcoded**. **Contradictory initial state**: meter shows `95/100` (`5 COINS LEFT`), yet banner starts in red **`OVER BUDGET`** state and poster credits `THAMAN`! No Save/Publish button, no `10a` creation form, no visibility toggle.
- **Interactions / Handlers**: `#filmTitleInput` (`303–305`) *fully implemented local DOM* preview (no `maxlength`/filter); `.dstate-btn` (`307–335`) *UI-only preview*; cast cards, `SHARE`, `REPORT`, 3 comment chips are **dead**.
- **Dependencies & Backend Ops**: Feeds saved films into `16a` (`SIMHASANAM REBORN`, `MASS JATHARA 2026`). Needs server talent catalog/prices, budget ≤ 100 check, save/publish API, comments, share, report.

### 13. Fanbase Draft — 1v1 Snake Pick
- **File**: `11_fanbase_draft_1v1_snake_pick/code.html` (288 lines) | Asset: `images/image_1.png` | Screenshot: `screen.png`
- **Route / Entry**: `FANBASE DRAFT` tile (`09:167`).
- **Structural Blocks**: Header (`109–116`, static `16s`), State Switcher (`121–131`: `YOUR TURN`, `TAKEN`, `BOTH READY`), `#draftBanner` (`134–137`, hidden `#draftMeme`, `#draftLine`), Draft Pool (`140–171`, `ROUND 2 / 4`, 4 `<button>` cards: `TRIVIKRAM TAKEN`, `ALLU ARJUN YOUR PICK`, `DSP AVAILABLE`, `FAHADH AVAILABLE`), Side-by-Side Films (`174–219`: `HIDDEN CREATOR`, `FILM A: PUSHPA STORM` [`Allu Arjun • DSP • Fahadh`] vs `FILM B: GUNTUR RAGE` [`Mahesh • Trivikram • Thaman`], `.draft-vote` buttons, hidden `#draftCreatorReveal`, `SHARE`, `REPORT`), Bottom Nav (`224–247`).
- **Data / Gaps**: **Hardcoded**. **Zero snake-pick turn logic** despite folder name `1v1_snake_pick`! Film B lists `Mahesh` & `Thaman` who aren't in the 4-card draft pool!
- **Interactions / Handlers**: `.fstate-btn` (`264–277`) *UI-only*; draft pool buttons **dead**; `.draft-vote` (`279–283`) *partially implemented* (reveals `@KukatpallyKing VS @VizagTiger` regardless of A/B, no vote storage/count/lock); `SHARE`/`REPORT` **dead**.
- **Dependencies & Backend Ops**: Needs real-time 1v1 draft room, atomic pick locking, snake turn order, 20s server pick timer + auto-pick, blind vote & reveal, share, report.

### 14. Dialogue Factory — Punch Writer
- **File**: `12_dialogue_factory_punch_writer/code.html` (291 lines) | Asset: `images/image_1.png` | Screenshot: `screen.png`
- **Route / Entry**: `DIALOGUE FACTORY` tile (`09:179`), Back on `12a` (`12a:109`).
- **Structural Blocks**: Header (`109–116`, `80 CHARS`), `CREATE YOUR OWN` → `12a` (`121–124`), Situation (`127–132`: `HERO'S BIKE GETS A CHALLAN`), State Switcher (`135–145`: `EMPTY`, `SUBMITTED`, `WINNER`), `#dfBanner` (`148–151`), Writer Box (`154–163`: `#charCount` `0 / 80`, `<textarea id="punchInput" maxlength="80">`, `#submitPunchBtn`), Blind Vote Pair (`166–209`: Entry A `data-creator="@KukatpallyKing"`, Entry B `data-creator="@MadhapuraMass"`, `SHARE`, `REPORT`, 2 comment chips), Bottom Nav (`214–237`).
- **Data / Security Note**: **Hardcoded**; creator handles exposed in DOM `data-creator` attributes before voting!
- **Interactions / Handlers**: `#punchInput` (`270–272`) *fully implemented local DOM* counter; `#submitPunchBtn` (`273–275`) *partially implemented* (toggles banner based on `.trim()`, never persists/appends/clears/moderates); `.dfstate-btn` (`276–278`) *UI-only*; `.df-vote` (`279–286`) *partially implemented* (reveals both creators, no tally/lock); `SHARE`/`REPORT`/chips **dead**.
- **Dependencies & Backend Ops**: Prompts from `12a`. Needs punchline submission (≤ 80 chars, moderated), blind pairing, vote + reveal API, winner calc, comments, share, report.

### 15. Multiverse Casting — Hero Swap
- **File**: `13_multiverse_casting_hero_swap/code.html` (251 lines) | Assets: None | Screenshot: `screen.png`
- **Route / Entry**: `MULTIVERSE CASTING` tile (`09:191`), Back on `13a` (`13a:109`).
- **Structural Blocks**: Header (`109–116`, `RECAST`), `CREATE YOUR OWN` → `13a` (`121–124`), Swap Card (`127–165`: `#mvCreator`, `POKIRI (2006)`, `ORIGINAL: MAHESH BABU` → `NEW PICK: JR. NTR`, `DEFENSE LINE`, `AGREE` / `NO CHANCE`), `#mvResultBox` (`168–171`, `Janam oppesukunnaru.`, `74% AGREE` — **shown pre-vote!**), `SHARE`, `REPORT`, 2 comment chips (`174–194`), Bottom Nav (`199–222`).
- **Data / CRITICAL Schema Mismatch**: **Hardcoded**. Screen `13` is a **1-to-1 hero swap + defense line + Agree/No Chance vote**, while `13a` creates a **2–3 actor poll with no defense line or original actor**!
- **Interactions / Handlers**: `.mv-vote` (`233–246`) *partially implemented* (reveals `BY @AmeerpetAce`; hardcodes `74% AGREE` on Agree and `12% AGREE` on Reject — mutates consensus from user's click!; no lock); `SHARE`/`REPORT`/chips **dead**.
- **Dependencies & Backend Ops**: Reconcile `13` vs `13a` schema; hide creator & tally pre-vote; record vote; comments, share, report.

### 16. Flop Doctor — Script Fix
- **File**: `14_flop_doctor_script_fix/code.html` (258 lines) | Asset: `images/image_1.png` | Screenshot: `screen.png`
- **Route / Entry**: `FLOP DOCTOR` tile (`09:203`), Back on `14a` (`14a:109`).
- **Structural Blocks**: Header (`109–116`, `CLINIC`), `CREATE YOUR OWN` → `14a` (`121–124`), Patient Card (`127–135`, `PATIENT: AGNYAATHAVAASI`), 4 `.fd-part` buttons (`138–154`: `SECOND HALF` default, `CLIMAX`, `VILLAIN`, `SONGS`), Prescription Box (`157–166`: `#fixInput`, `#submitFixBtn`, hidden `#fdSubmittedBanner`), Other Fan Fix (`169–200`: `#fdCreator`, 3 `.fd-rate` buttons `HIT`/`AVG`/`FLOP`, `SHARE`, `REPORT`; no comment chips), Bottom Nav (`205–228`).
- **Interactions / Bugs**: `.fd-part` (`234–243`) *local toggle only* (never read on submit); `#submitFixBtn` (`245–247`) *UI-only / broken* (shows success banner even on empty input, no `maxlength`/filter/persistence); `.fd-rate` (`249–253`) *partially implemented* (reveals `BY @DilsukhnagarDon`, ignores `HIT`/`AVG`/`FLOP` value); `SHARE`/`REPORT` **dead**.
- **Dependencies & Backend Ops**: Cases from `14a`. Needs moderated fix submission (`part` + `text`), blind rating (`HIT`/`AVG`/`FLOP`) + reveal, tallies, share, report.

### 17. Fan Court — Mass Entry Trial
- **File**: `15_fan_court_mass_entry_trial/code.html` (273 lines) | Asset: `images/image_1.png` | Screenshot: `screen.png`
- **Route / Entry**: `FAN COURT` tile (`09:215`), Back on `15a` (`15a:109`).
- **Structural Blocks**: Header (`109–116`, `CASE #42`), `CREATE YOUR OWN` → `15a` (`121–124`), Courtroom Poster (`127–136`, `BEST MASS ENTRY?`, Judge Aunty, `#fcDialogue`), State Switcher (`139–146`: `OPENING`, `VERDICT`), Side A (`INTERVAL`) & Side B (`INTRO`) arguments (`149–169`, `.fc-lawyer` hidden), Vote Bar (`172–202`: `SIDE A 58%` / `42% SIDE B` shown pre-vote, hidden `#verdictStamp`, `.fc-vote` buttons, `SHARE`, `REPORT`; no comment chips), Bottom Nav (`207–230`).
- **Interactions / Bugs**: `.fcstate-btn` (`258–260`) *UI-only*; `.fc-vote` (`262–268`) *partially implemented* (reveals `@KukatpallyKing` & `@GunturMass`, hardcodes `VERDICT: SIDE A` regardless of Side B click, bars never update, no lock); `SHARE`/`REPORT` **dead**.
- **Dependencies & Backend Ops**: Cases from `15a`. Needs debate argument assignment/submission, blind vote, verdict settlement, share, report.

### 18. Release Clash — Friday Box Office
- **File**: `16_release_clash_friday_box_office/code.html` (331 lines) | Asset: `images/image_1.png` | Screenshot: `screen.png`
- **Route / Entry**: `RELEASE CLASH` banner (`09:130`), Back on `16a` (`16a:109`).
- **Structural Blocks**: Header (`109–116`, `FRIDAY`), `CREATE YOUR OWN` → `16a` (`121–124`), State Switcher (`127–137`: `OPENING`, `HOUSEFULL`, `EMPTY HALL`), `#rcBanner` (`140–145`), Two Films (`148–202`: `MASS JATHARA` `1,420 VOTES / 68%` [note name drift vs `MASS JATHARA 2026` in `09:240`/`16a:126`!] vs `GUNTUR KAARAM 2` `670 VOTES / 32%`, each `.rc-creator` hidden + `BUY TICKET (VOTE)`), `SHARE`, `REPORT`, all 5 one-tap comment chips (`205–234`), Bottom Nav (`239–262`).
- **Data / Sources**: **Hardcoded**; `states` (`268–287`) swaps `#rcMeme.src` to **external `lh3.googleusercontent.com/aida/...` URLs** (`cartoon_housefull_manager.jpg` + external-only `cartoon_lonely_watchman.jpg`). Vote bar math is accurate (`1420/2090 = 67.9% ≈ 68%`).
- **Interactions / Bugs**: `.rcstate-btn` (`316–318`) *UI-only*; `.rc-vote` (`320–326`) *partially implemented* (reveals `@KukatpallyKing` & `@VizagTiger`, ALWAYS applies `'winner'` stamping `BLOCKBUSTER` on Film 1, never updates counts or locks vote); `SHARE`/`REPORT`/5 chips **dead**.
- **Dependencies & Backend Ops**: Clashes from `16a` + Dream Cast (`10`). Needs Friday window/countdown, 1-ticket vote per user, winner/loser resolution, comments, share, report.

---

## Creation Forms (Screens 19–23)

> **Shared Behavior**: Zero `<form>` elements, zero network calls, zero storage, zero redirect after `PUBLISH`. All 5 share a `Friends only` / `Everyone` toggle (default `vis = 'everyone'`), update `#reviewBadge` to `'In review'` or `'Friends only'`, contain a **dead `REPORT` button inside the preview card** (pre-publish!), and show `"Safety: Abusive words, personal lives, families, caste, or region topics are blocked."`. Screens `12a`–`15a` share the exact hardcoded client-side blocklist `['caste', 'family', 'personal', 'region', 'abuse']` via substring `.indexOf()`; **`16a` omits it entirely**.

| # | Screen & File | Lines | Inputs & Defaults | Live Preview Bindings | Validation Actually Present | Missing / Buggy |
| ---: | --- | ---: | --- | --- | --- | --- |
| 19 | **Create Dialogue Factory** (`12a_create_dialogue_factory/code.html`; note `screen.jpg`) | 237 | `#sitInput` (`textarea maxlength="90"`, `"Hero arrives late to an exam hall with a coffee cup."`), `.vis-btn` | `#sitPreview` (uppercased), `#reviewBadge`, `#safetyError` | `maxlength="90"`, blocklist on `#sitInput` (`224–226`) | No empty/min-length check; no persist/redirect; dead preview `REPORT` (`150`) |
| 20 | **Create Multiverse** (`13a_create_multiverse/code.html`) | 260 | `#mvFilm` (`"Magadheera with another hero. Who fits?"`), `#mvRole` (`HERO`/`VILLAIN`/`HEROINE`/`DIRECTOR`), `#mvOpt1..3` (`"Prabhas"`, `"Jr. NTR"`, `"Allu Arjun"`), `.vis-btn` | `#mvTitlePreview`, `#mvRolePreview`, `#mvOptsPreview` (**STATIC**), `#reviewBadge`, `#safetyError` | Blocklist on **`#mvFilm` ONLY** (`248–249`) | **`#mvOpt1..3` NOT validated** & NOT bound to preview; no 2-or-3 min check; no `maxlength`; **schema mismatch vs `13`**; dead preview `REPORT` (`166`) |
| 21 | **Create Flop Doctor** (`14a_create_flop_doctor/code.html`) | 248 | `#fdFilm` (`"Spyder (2017)"`), `#fdProb` (`textarea maxlength="120"`, `"Great first half, weak second half. Fix it."`), `.vis-btn` | `#fdCount` (`44 / 120`), `#fdFilmPreview`, `#fdProbPreview`, `#reviewBadge`, `#safetyError` | `maxlength="120"` on `#fdProb`, blocklist on `film + ' ' + prob` (`236–237`) | No empty/min-length check; no `maxlength` on `#fdFilm`; dead preview `REPORT` (`157`) |
| 22 | **Create Fan Court** (`15a_create_fan_court/code.html`) | 256 | `#fcQuestion` (`"Interval bang or climax twist, which matters more?"`), `#fcSideA` (`"Interval bang"`), `#fcSideB` (`"Climax twist"`), `.vis-btn` (`"INVITE A FRIEND OR OPEN TO EVERYONE"`) | `#fcQPreview`, `#fcAPreview`, `#fcBPreview`, `#reviewBadge`, `#safetyError` | Blocklist on `q + ' ' + a + ' ' + b` (`244–245`) | No `maxlength`, no empty check, no Side A ≠ B check; no friend-picker UI despite label (`137`); dead preview `REPORT` (`162`) |
| 23 | **Create Release Clash** (`16a_create_release_clash/code.html`) | 242 | `#rcFilmA` (`select`: `SIMHASANAM REBORN`, `MASS JATHARA 2026`), `#rcFilmB` (`select`: `GUNTUR KAARAM 2`, `CHALLENGE @VIZAGTIGER`), `.vis-btn` | `#rcPrevA`, `#rcPrevB`, `#reviewBadge` (**no `#safetyError`**) | **NONE** | Omits blocklist despite safety copy (`146`); mixes rival film & friend-challenge in one `<select>` (`131–132`); no `A !== B` or ownership check; dead preview `REPORT` (`160`) |

---

## Implied Screens Missing From the Prototype

1. **Auth & Onboarding** (login/signup/OTP/handle selection — literal `[username]` in `02:131`, `06:206`).
2. **Dream Cast Editor / Save Screen** (`10` has no editable picker or publish action; no `10a`).
3. **Friend Challenge Lobby / Join-by-Code** (`01:318` shows `tfiyuvatha.app/show/TFI-894`, no join/waiting room).
4. **Friends Graph & Invitations** (required by `"Friends only"` visibility on `12a`–`16a` and `16a:132`).
5. **Morning Show (`First Day First Show`) Dedicated Flow** (`01:281` jumps straight to `LiveQuiz.html`).
6. **Practice Round Dedicated Flow** (`06:179` jumps straight to `LiveQuiz.html`).
7. **Individual / Friend Leaderboard** (`07` covers Hero rankings only).
8. **Report Modal & Admin Moderation Queue** (`REPORT` buttons and `"In review"` badge have no backing UI).
9. **Notifications / Inbox** (challenge invites, rematches, draft turn pings, review verdicts).
10. **Settings / Account / Logout / Safety Rules Page**.