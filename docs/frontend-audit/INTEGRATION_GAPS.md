# TFI Yuvatha Frontend Audit — Backend Integration Gap Analysis

> **Summary Status**: Across the entire codebase:
> - **Fully integrated**: **0** features
> - **Partially integrated**: **0** features
> - **Locally functional (DOM only, zero persistence)**: **~5** micro-interactions (hero card highlight, title/prompt live preview, char counters, `3-2-1` replay button, `?round=5` query check)
> - **Mocked**: **~20+** screens/widgets displaying static demo data
> - **UI only**: **~15+** dead buttons, preview switchers, and non-functional controls

---

## 1. Feature-by-Feature Gap Matrix

| Feature | Current frontend implementation | Classification | Backend required | Priority |
| --- | --- | --- | --- | --- |
| Auth / Login / Handle Onboarding | Missing; literal `[username]` placeholders (`02:131`, `06:206`) | Missing / UI only | OTP/OAuth auth, unique handle claim, session tokens, logout | **P0** |
| Actor / Hero Catalog (10 heroes) | Hardcoded HTML cards (`02:142-290`); `#04` before `#03`; monogram placeholders only | Mocked | `GET /heroes` with order, fan counts, cutouts, chants | **P0** |
| Hero Selection Persistence | Local DOM highlight + Balakrishna Easter egg (`02:338-366`); resets on nav | Locally functional (no persist) | `PUT /me/hero` + session snapshot | **P0** |
| User Profile & Season Fan Pass | Hardcoded `KUKATPALLYKING`, `LVL 14`, stats, loyalty, badges (`08:117-187`) | Mocked | `GET /me`, loyalty/level engine, badge awards | **P0** |
| Battle History (`Old Ticket Stubs`) | 3 hardcoded stubs + `#toggleEmptyHistoryBtn` (`08:190-251`) | Mocked | `GET /me/battles` paginated from `battles` | **P0** |
| 1v1 Matchmaking Queue | 3 manual preview buttons + `#TFI-042` (`03:145-213`); dead cancel | UI only / Mocked | Redis queue + WS `queue.status` / `match.found` / cancel | **P0** |
| Face-Off Countdown | Manual `3-2-1` `setInterval(650ms)` (`04:198-212`); hardcoded rivals | Locally functional (preview) | Server `startsAt` countdown + matched player payloads | **P0** |
| Live Quiz Core Engine (R1–R5) | 1 hardcoded question, `data-correct` leak, wrong-opt bug (`05:423`), no round progression, static timer/scores | Mocked / UI only | Full WS quiz FSM, question bank, server timer, grading, speed bonus, R5 2× | **P0** |
| Interval Half-Time & Stickers | Static `05s`, buggy score sum (`228` vs `315`), 6 dead sticker btns, **skips R4** (`05a:197`) | UI only / Mocked | Synchronized interval state, WS sticker relay, transition to **R4** | **P1** |
| Climax Round 5 Intro | Static scores (`415` vs `395`), `?round=5` query param (`05b:149`) | Mocked | Server R5 intro push + authoritative pre-R5 scores | **P0** |
| Disconnect & `CLAIM WIN` | Manual `MISSING` preview button + bare link to `06` (`05:169,318`) | UI only | WS heartbeats, reconnect grace timer, verified forfeit API | **P0** |
| Rival-Answered / Streak / Same-Answer Banter | Manual preview buttons (`05:213-224`) + static pools | UI only / Mocked | WS `round.rival_answered`, server streak & `sameChoice` flags | **P1** |
| Result Settlement, Report Card & Review | 6 manual preview buttons; Q1–Q5 sums to `575` ≠ `475`; static sub-cards (`06`) | Mocked | Atomic settlement, category scores, `score_ledger`, review API | **P0** |
| 9:16 Shareable Story Card & Breaking News | In-page `#storyCard` anchor scroll (`06:253`); literal `[username]` (`06:206`) | UI only / Mocked | Server PNG/OG generation or share link + dynamic data binding | **P2** |
| Home Poster Wall (`Pulse`, `War`, `Top 3`, `Recent`, `Top Fans`) | All hardcoded demo cards (`01:129-468`) | Mocked | `GET /home` cached composite feed + online presence | **P1** |
| Rankings (Box Office, 4 tabs) | Hardcoded **7/10 heroes**; tabs toggle style only (`07:313-327`); simulated offline | Mocked / UI only | `GET /rankings` for all 10 heroes across Knowledge/Power/Weekly/Monthly | **P1** |
| Challenge a Friend / Private Rooms | Static `tfiyuvatha.app/show/TFI-894` (`01:318`); dead `COPY LINK` (`01:320`) | Mocked / UI only | `POST/GET/DELETE /invites`, atomic join, TTL, lobby UI | **P1** |
| Rematch (`Malli chuskundama?`) | Bare link to `04` (`06:258`) | UI only | `POST /battles/:id/rematch` + WS invite handshake | **P1** |
| Daily Morning Show (`FDFS`) | Preview `STREAK`/`RETURN` toggle (`01:270-302`); jumps straight to `05` | UI only / Mocked | Daily 6:00 AM IST solo quiz API, daily streak tracking | **P1** |
| Practice Round (`3 Losses` CTA) | Shown only in `threeLoss` preview; jumps to `05` (`06:179`) | UI only | Loss-streak detection + solo/bot practice quiz mode | **P2** |
| Friends Graph (`Friends only` visibility) | No UI; toggle `vis='friends'` exists on `12a`–`16a` only | UI only | Friends table, requests, blocklist, visibility enforcement | **P1** |
| Studio Home (`Director's Wall`) | Hardcoded `184 CREATIONS`, `04H 18M LEFT`, 2 creations, dead Share/Report (`09`) | Mocked / UI only | `GET /studio/home`, unified creation status & feed APIs | **P1** |
| Dream Cast (100-Coin Budget) | Static `<div>` cast cards, contradictory initial state, title preview only, no Save (`10`) | Mocked / Locally functional | Talent catalog + server budget check + save/publish API | **P1** |
| Fanbase Draft (1v1 Snake Pick) | 4 dead pool btns, no snake logic, static timer `16s`, vote reveals creators (`11`) | Mocked / UI only | Real-time 1v1 draft WS room, atomic pick lock, blind vote | **P2** |
| Dialogue Factory + Create (`12`, `12a`) | `12` char counter & blank check (no persist/filter); `12a` 5-word filter & badge flip | Locally functional / Mocked | Situation + punchline APIs, safety filter, blind pair voting | **P1** |
| Multiverse Casting + Create (`13`, `13a`) | Schema mismatch (`13` swap vs `13a` poll); `13a` skips option filter; hardcoded 74%/12% | Mocked / UI only | Reconciled schema, full validation, blind vote & reveal API | **P2** |
| Flop Doctor + Create (`14`, `14a`) | `14` accepts empty input, ignores `HIT`/`AVG`/`FLOP`; `14a` badge flip | Mocked / UI only | Case + fix APIs, part/rating enums, blind rating & reveal | **P2** |
| Fan Court + Create (`15`, `15a`) | Hardcodes `VERDICT: SIDE A` (`15:266`); `15a` badge flip, no friend picker | Mocked / UI only | Debate case + lawyer assignment, blind vote, verdict engine | **P2** |
| Release Clash + Create (`16`, `16a`) | Hardcodes `BLOCKBUSTER` on Film 1; `16a` **omits safety filter** & mixes friend in film select | Mocked / UI only | Clash setup from owned Dream Casts, friend invite, 1-ticket vote | **P1** |
| Voting (All Studio Modes) | No vote persistence, count updates, self-vote block, or duplicate lock; leaks `data-creator` (`12`) | UI only | Unified `community_votes` table (UNIQUE constraint), blind reveal | **P1** |
| One-Tap Comment Chips (5 phrases) | Dead `<button>` chips (`10`, `12`, `13`, `16`) | UI only | `POST /studio/creations/:id/comments` (allowlisted enum) | **P2** |
| Safety Filter & Pre-Publish Moderation | Weak 5-word client blocklist (`12a`–`15a`), missing in `10`/`12`/`13a` opts/`14`/`16a` | Mocked / UI only | Server multi-script moderation + `in_review` workflow + Admin RBAC | **P0** |
| Reporting (`REPORT` / flag buttons) | Dead buttons on `09`–`16a` (even inside unpublished previews!) | UI only | `POST /reports` + report modal + dedupe + moderator queue | **P1** |
| Notifications / Push Alerts | Missing UI entirely | Missing | Persistent inbox + WS push + FCM/Web Push | **P2** |
| Offline Handling (`NO INTERNET`) | Simulated toggle on `07:111-152` only | UI only | Real network detection (`navigator.onLine` + fetch retry/WS backoff) | **P1** |

---

## 2. Mock Data Replacement Map (Where Every Hardcoded Block Lives)

| File | Lines to Replace with Live API / WS Data |
| --- | --- |
| `01_home_poster_wall/code.html` | `134` (online count), `158–189` (featured heroes), `220–244` (Fanbase War), `260–302` (FDFS streak/return), `318` (invite URL), `334–343` (Pulse), `355–370` (rivalries), `381–404` (Top 3), `435–466` (recent battles & top fans) |
| `02_hero_select_cut_outs/code.html` | `131` (`[username]`), `142–290` (10 heroes + fan counts + `#04`/`#03` order), `357–363` (oath text) |
| `03_matchmaking_waiting_room/code.html` | `127` (queue timer), `137–140` (banter/img), `148,153` (hero side, `#TFI-042`), `191–195` (`lines` external URLs) |
| `04_face_off_title_card/code.html` | `131–164` (players, heroes, levels), `172–173` (quote), `179,198–212` (countdown) |
| `05_live_quiz_the_film/code.html` | `112–122` (players/scores), `131–136` (round/timer), `150–206` (question, options, remove `data-correct`!), `250–327` (banter pools & `stateConfig` external URLs) |
| `05a_interval_half_time/code.html` | `109` (timer), `127–132` (scores), `140–159` (R1–R5 strip), `176` (extract 1.49 MB inline base64 PNG!) |
| `05b_climax_round_5_intro/code.html` | `124–129` (scores), `138–141` (dialogue) |
| `06_result_share_card/code.html` | `160–194` (result/scores), `206–210` (Breaking News `[username]`), `222–247` (Report Card + `+475`), `274–308` (Q1–Q5 review), `319–338` (Story Card), `374–459` (`states` external URLs) |
| `07_rankings_box_office/code.html` | `176–203` (podium), `210–211` (chant), `217–279` (rows 04–07; add 08–10!) |
| `08_profile_history/code.html` | `111` (season), `122–143` (user card & stats), `152–166` (loyalty), `174–185` (badges), `219–249` (stubs) |
| `09_studio_home_director_s_wall/code.html` | `114` (count), `133` (clash countdown), `236–272` (My Creations) |
| `10_dream_cast_100_coin_budget/code.html` | `115–127` (budget), `148–149` (feedback), `157–183` (talent & prices), `195–200` (title & credits), `218–226` (chips) |
| `11_fanbase_draft_1v1_snake_pick/code.html` | `115` (timer), `143` (round), `147–170` (draft pool), `181–206` (films & creators) |
| `12_dialogue_factory_punch_writer/code.html` | `130` (situation), `172–186` (entries; **remove `data-creator`!**), `202–207` (chips) |
| `13_multiverse_casting_hero_swap/code.html` | `134–153` (swap & defense), `169–170` (result pct), `188–193` (chips), `235–243` (reveal/pct) |
| `14_flop_doctor_script_fix/code.html` | `130–133` (patient), `174–176` (other fix), `251` (creator handle) |
| `15_fan_court_mass_entry_trial/code.html` | `115` (case #), `130–134` (title/dialogue), `152–167` (arguments), `174–180` (bars), `264–265` (lawyers) |
| `16_release_clash_friday_box_office/code.html` | `155–199` (films & vote counts), `219–233` (chips), `268–287` (`states` external URLs), `322–323` (creators) |
| `12a`–`16a` creation forms | Default input values, `16a:125-132` hardcoded `<select>` options, `12a`–`15a` hardcoded `blocked` array |

---

## 3. Required Frontend Engineering Changes (Do NOT Implement Yet)

1. **Bootstrap a real app runtime** (e.g., Next.js App Router or React + Vite + TypeScript) porting the shared Tailwind config (`tailwind.config` MD5 `1612706C`) **once** into a real compiled stylesheet — drop Tailwind Play CDN.
2. **Extract shared UI components** (MobileShell, BottomNav, Header variants, HeroCutoutCard, BanterBanner, PosterCard, ShareReportRow, CommentChipBar, VisibilityToggle, StoryCard, Error/Loading/Empty/Offline states).
3. **Fix routing & introduce dynamic routes**: `/`, `/battle/select`, `/battle/matchmaking`, `/battle/:id/face-off`, `/battle/:id/live`, `/battle/:id/interval`, `/battle/:id/climax`, `/battle/:id/result`, `/show/:code`, `/rankings`, `/profile`, `/studio`, `/studio/dream-cast`, `/studio/draft/:roomId?`, `/studio/dialogue`, `/studio/dialogue/new`, `/studio/multiverse`, `/studio/multiverse/new`, `/studio/flop-doctor`, `/studio/flop-doctor/new`, `/studio/fan-court`, `/studio/fan-court/new`, `/studio/release-clash`, `/studio/release-clash/new`.
4. **Optimize & self-host assets**: Deduplicate the 21 PNGs (~27.3 MB) + 1.49 MB inline base64 PNG (`05a:176`) into **13 small WebP/AVIF assets** (≤ 256×256px for `48–96px` avatars → >95% byte reduction!) and replace all `lh3.googleusercontent.com/aida/...` URLs (including fetching/re-creating `cartoon_lonely_watchman`). Add actual hero cutout portraits.
5. **Fix prototype bugs during port**:
   - `02`: Reorder `#03 ALLU ARJUN` before `#04 RAM CHARAN`.
   - `05`: Highlight actually clicked wrong option (not always `opts[1]`); remove `data-correct`; replace dev state switcher with real WS hooks; gate dev controls behind dev flag.
   - `05a`: Advance from Interval to **Round 4** (not straight to `05b`/R5!); wire 6 sticker buttons.
   - `06`: Bind Report Card, `POINTS ADDED TO HERO`, Question Review, and 9:16 Story Card dynamically to result payload; handle `loss`/`draw`/`forfeit`; wire `html-to-image`/server PNG download + Web Share API.
   - `07`: Render all 10 heroes; wire tabs to refetch; hook offline banner to real network state.
   - `08`: Fix `DILSUKHDON` typo consistency; add edit profile / change hero / logout / stub click-through.
   - `10`: Make cast cards clickable pickers; fix initial `95/100` vs red `OVER BUDGET` contradiction; add Save/Publish + visibility.
   - `11`: Implement snake-pick pool grid matching final film slots & wire WS turns.
   - `12`: Remove `data-creator` DOM leak; add safety error display & clear input on submit.
   - `13`/`13a`: Reconcile schema; bind `#mvOptsPreview`; hide pre-vote percentage; fix hardcoded `74%`/`12%`.
   - `14`: Validate non-empty fix, add `maxlength` + counter, send selected `.fd-part` and chosen rating (`HIT`/`AVG`/`FLOP`).
   - `15`: Compute dynamic verdict/bars instead of hardcoded Side A; hide pre-vote bars if blind.
   - `16`/`16a`: Fix Film 1 name (`MASS JATHARA` vs `2026`); remove hardcoded Film 1 `BLOCKBUSTER`; separate rival film pick from friend-challenge invite; add validation/error box.
   - `12a`–`16a`: Remove `REPORT` button from unpublished poster previews; add loading/disabled state on `PUBLISH` + redirect to My Creations.
   - `01`: Wire `#copyInviteBtn` to `navigator.clipboard.writeText` + live invite API.
6. **Build the missing screens** listed in [SCREEN_INVENTORY.md](SCREEN_INVENTORY.md#implied-screens-missing-from-the-prototype) (Auth/Handle Onboarding, Invite Join Lobby, Friends List, Report Modal, Moderation Admin Queue, Notifications Inbox, Morning Show/Practice dedicated views, Settings/Logout).