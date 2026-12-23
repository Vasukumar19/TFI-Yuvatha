# TFI Yuvatha Frontend Audit — Project Overview

> **Audit Scope & Method**: Reverse-engineered directly from all 23 static HTML files, inline scripts, styles, and bundled assets in `c:\Users\kumar\OneDrive\Desktop\stitch_tfi_yuvatha_quiz_battle`. Zero source files were modified, and zero backend code was implemented.
>
> **Headline Finding**: The current "frontend" is **not** a framework-based web application (no React, Next.js, Vue, Flutter, React Native, TypeScript, bundler, `package.json`, or backend client). It is a **Google Stitch UI prototype export** consisting of **23 standalone static HTML5 pages** using Tailwind CSS Play CDN, Google Fonts, vanilla ES5-style inline JavaScript for local DOM state previews, and broken relative links targeting an earlier directory layout.

---

## 1. Repository & Directory Structure

Total workspace contents: **67 files** totaling **32,636,497 bytes (~31.1 MB)** (excluding this new `docs/frontend-audit/` directory).

| Asset Class | Count | Total Bytes | Share of Repo | Notes |
| --- | ---: | ---: | ---: | --- |
| `*/code.html` | 23 | 1,905,275 B | 5.8% | `05a_interval_half_time/code.html` alone is **1,502,422 B** due to an inline base64 PNG at line 176. The other 22 HTML files total 402,853 B (~18.3 KB avg). |
| `*/images/*.png` | 21 | 27,301,568 B | 83.7% | 11 unique 1024×1024 PNG cartoon illustrations duplicated across 15 folders (plus 12th unique image embedded as base64 in `05a`). |
| `*/screen.{png,jpg}` | 23 | 3,429,654 B | 10.5% | Static design preview screenshots (22 PNG + 1 JPG: `12a_create_dialogue_factory/screen.jpg`). |

```text
stitch_tfi_yuvatha_quiz_battle/
├── 01_home_poster_wall/                  (code.html [501 lines], screen.png, images/image_1.png)
├── 02_hero_select_cut_outs/              (code.html [371 lines], screen.png, images/image_1.png)
├── 03_matchmaking_waiting_room/          (code.html [218 lines], screen.png, images/image_1.png)
├── 04_face_off_title_card/               (code.html [217 lines], screen.png, images/image_1.png)
├── 05_live_quiz_the_film/                (code.html [447 lines], screen.png, images/image_1.png)
├── 05a_interval_half_time/               (code.html [206 lines, 1.50 MB], screen.png, images/image_1..5.png)
├── 05b_climax_round_5_intro/             (code.html [158 lines], screen.png, images/image_1.png)
├── 06_result_share_card/                 (code.html [508 lines], screen.png, images/image_1.png)
├── 07_rankings_box_office/               (code.html [331 lines], screen.png, images/image_1..2.png)
├── 08_profile_history/                   (code.html [284 lines], screen.png, images/image_1.png)
├── 09_studio_home_director_s_wall/       (code.html [307 lines], screen.png)
├── 10_dream_cast_100_coin_budget/        (code.html [340 lines], screen.png, images/image_1.png)
├── 11_fanbase_draft_1v1_snake_pick/      (code.html [288 lines], screen.png, images/image_1.png)
├── 12_dialogue_factory_punch_writer/     (code.html [291 lines], screen.png, images/image_1.png)
├── 12a_create_dialogue_factory/          (code.html [237 lines], screen.jpg)
├── 13_multiverse_casting_hero_swap/      (code.html [251 lines], screen.png)
├── 13a_create_multiverse/                (code.html [260 lines], screen.png)
├── 14_flop_doctor_script_fix/            (code.html [258 lines], screen.png, images/image_1.png)
├── 14a_create_flop_doctor/               (code.html [248 lines], screen.png)
├── 15_fan_court_mass_entry_trial/        (code.html [273 lines], screen.png, images/image_1.png)
├── 15a_create_fan_court/                 (code.html [256 lines], screen.png)
├── 16_release_clash_friday_box_office/   (code.html [331 lines], screen.png, images/image_1.png)
└── 16a_create_release_clash/             (code.html [242 lines], screen.png)
```

---

## 2. Technology Stack & Tooling Audit

| Dimension | Actual Finding | Evidence / Absence |
| --- | --- | --- |
| **Framework** | **None** — Pure static HTML5 documents | No `package.json`, `src/`, `app/`, `pages/`, `index.html`, or JS framework imports exist. |
| **Language** | HTML5, CSS3, inline vanilla JavaScript (ES5 `var`/IIFE syntax) | Zero TypeScript (`.ts`/`.tsx`), zero JSX, zero ES modules (`import`/`export`). |
| **Package Manager** | **None** | No `package-lock.json`, `pnpm-lock.yaml`, `yarn.lock`, or `bun.lockb`. |
| **Build Tool / Bundler** | **None** | No Vite, Webpack, Next.js, or Tailwind CLI config file (note line 90 of each HTML has a CommonJS snippet `if (typeof module !== 'undefined') module.exports = globalThis.tailwind.config;` from Stitch export). |
| **Styling System** | **Tailwind CSS Play CDN** with `forms,container-queries` plugins + inline `<style>` | `<script src="https://cdn.tailwindcss.com?plugins=forms,container-queries"></script>` in all 23 files (line 5). |
| **Icons** | **Google Material Symbols Outlined** variable font (CDN) | Line 94 in all 23 files; 23 unique icon glyphs used across the app (see Section 5). |
| **Web Fonts** | **Anton** (display/headline) & **Hind Guntur** 500/700 (body/title/label) via Google Fonts CDN | Lines 92–93 in all 23 files. (Note: Hind Guntur supports Telugu + Latin scripts, though all copy in the HTML is English or romanized "Tenglish".) |
| **Entry Point** | No root `index.html`; logical entry is `01_home_poster_wall/code.html` | Bottom nav marks `Home` as `aria-current="page"` on `01_home_poster_wall/code.html:475`. |
| **Routing** | **Broken static relative `<a href>` links** | Every link targets paths like `../02-hero-select/HeroSelect.html` instead of actual folders `../02_hero_select_cut_outs/code.html` (see Section 4). |
| **Global State / Providers / Hooks** | **None** | Every screen is an isolated document with self-invoking `(function () { ... })()` scripts; zero cross-page state sharing. |
| **Local Component State** | DOM-mutation-based vanilla JS | Class toggling, `textContent` updates, `img.src` swaps, hidden toggling, simple closure variables (`isRound5`, `vis`, `correctIdx`, `wrongIdx`). |
| **Browser Storage** | **None** | Zero matches for `localStorage`, `sessionStorage`, `indexedDB`, or `document.cookie` across all 23 files. |
| **API Client / Networking** | **None** | Zero matches for `fetch(`, `XMLHttpRequest`, `WebSocket`, `EventSource`, or API URLs across all 23 files. |
| **Environment Variables / Config** | **None** | No `.env`, `.env.local`, `config.js`, or runtime configuration files exist. |
| **Mock Data / Fixtures** | Inline hardcoded HTML text & JS object literals | No JSON fixture files or centralized mock data modules; all data is duplicated inline inside each HTML page. |
| **Authentication / Onboarding** | **None** | No login, signup, OTP, OAuth, guest session, token handling, logout, or profile editing screens exist. Literal `[username]` placeholders appear in `02_hero_select_cut_outs/code.html:131` and `06_result_share_card/code.html:206`. |
| **Accessibility Annotations** | Partial ARIA & reduced-motion support | Uses `aria-label`, `aria-current="page"`, `role="tablist"`/`role="tab"`/`aria-selected`, `role="status"`, `role="alert"`, `aria-hidden="true"` on icons, and `@media (prefers-reduced-motion: reduce)` on screens with keyframe animations (`01`, `03`, `04`, `06`). Touch targets generally target `min-h-[48px]` (except `#toggleRound5Btn` in `05:151` at `min-h-[32px]`). |
| **Tests / CI / Linting** | **None** | No tests, ESLint, Prettier, or CI config. |

> **Important Stitch Export Artifacts**:
> - Every file carries `data-stitch-vh="min-h-[884px]===min-h-screen"` on the root `390px` mobile shell `<div>`.
> - 4 files (`03`, `05`, `06`, `16`) carry `data-stitch-original-script="..."` attributes on their `<script>` tag recording original local image filenames (e.g., `../../images/cartoon_whistling_fan.jpg`), while the JS bodies were rewritten by Stitch to load expiring/external **`https://lh3.googleusercontent.com/aida/...`** URLs instead of local `images/image_1.png` files.
> - Only 2 files contain `data-component-id` attributes: `01_home_poster_wall/code.html` (`badge-dot`, `button-primary`, `button-secondary`) and `02_hero_select_cut_outs/code.html` (`button-primary`).

---

## 3. Architecture & Major Component Taxonomy

Because there is no component runtime (no React/Vue/Web Components), "components" exist only as **repeated copy-pasted HTML/Tailwind markup blocks** across the 23 files. Every page follows the same mobile viewport shell:

- **Mobile Container Shell**: `min-h-[884px] max-w-[390px] mx-auto` with `border-x-2 border-ink-brown` (poster-cutout brutalist card aesthetic; `paper-grain` SVG noise overlay on all screens except `03`, `04`, `05a`, `05b`).
- **Headers** (3 variants):
  - *Branded Top Strip* (`01`, `07`, `08`, `09`): Full-width strip with status label/badge (red on `01`/`07`/`09`, ink-brown on `08`).
  - *Contextual Back Header* (`02`, `10`–`16a`): Back button (`arrow_back`) + centered screen title + right badge/meter (`PICK YOUR CUT-OUT`, `95/100`, `16s`, `80 CHARS`, `RECAST`, `CLINIC`, `CASE #42`, `FRIDAY`, `CREATE`).
  - *Full-Bleed Arena / Game Header* (`03`, `04`, `05`, `05a`, `05b`, `06`): Cancel/score/countdown/preview-toggle header specific to the quiz flow.
- **Persistent 5-Tab Bottom Navigation Bar** (present on **18 of 23** screens; intentionally omitted on immersive quiz screens `03`, `04`, `05`, `05a`, `05b`):
  1. `Home` → `../01-home/Home.html` (active on `01`)
  2. `Battle` → `../02-hero-select/HeroSelect.html` (active on `02`, `06`)
  3. `Studio` → `../09-studio-home/StudioHome.html` (active on `09`, `10`, `11`, `12`, `12a`, `13`, `13a`, `14`, `14a`, `15`, `15a`, `16`, `16a`)
  4. `Rankings` → `../07-rankings/Rankings.html` (active on `07`)
  5. `Profile` → `../08-profile-history/ProfileAndHistory.html` (active on `08`)
- **Repeated UI Patterns** (prime candidates for shared components when migrated to a real framework):
  - Ticket / Poster Cards (`bg-light-card border-2 border-ink-brown ink-shadow[-sm]`)
  - Arched Hero Cut-Out Slot (`rounded-t-full border-2 border-ink-brown`)
  - Dialogue/Meme Banter Banner (`role="status"` + cartoon reaction `<img>` + Tenglish quote + optional movie title)
  - Preview State Switcher bars (dev/design-only toggles on `01`, `03`, `05`, `06`, `07`, `08`, `10`, `11`, `12`, `15`, `16`)
  - Share + Report Action Row + `"Banter ok. Abuse no."` tagline (`09`, `10`, `11`, `12`, `13`, `14`, `15`, `16`)
  - One-Tap Comment Chip Bar (5 distinct Telugu/Tenglish quick-reply phrases across `10`, `12`, `13`, `16`)
  - Visibility Toggle (`Friends only` / `Everyone`) + Poster Preview + `#safetyError` + `PUBLISH` (`12a`–`16a`)
  - 9:16 Shareable Story Card (`06_result_share_card/code.html:319-339`)
- **Communication Between Components/Pages**: **None.** No shared module, event bus, URL payload (except `?round=5` read by `05_live_quiz_the_film/code.html:362`), or storage exists. Opening a linked page resets all selections, scores, drafts, and visibility choices to hardcoded defaults.

---

## 4. Routing & Broken Link Audit

All 24 distinct non-font `href` targets in the codebase were extracted and checked against actual workspace paths. **100% of cross-screen `<a href>` links are broken** in the current folder layout (only `#storyCard` on `06:253` resolves locally).

| `href` Found in Code | Actual Existing File | Status |
| --- | --- | --- |
| `#storyCard` | Same-page anchor in `06_result_share_card/code.html:313` | Valid (in-page scroll) |
| `../01-home/Home.html` | `01_home_poster_wall/code.html` | Broken path |
| `../02-hero-select/HeroSelect.html` | `02_hero_select_cut_outs/code.html` | Broken path |
| `../03-matchmaking/Matchmaking.html` | `03_matchmaking_waiting_room/code.html` | Broken path |
| `../04-face-off/FaceOff.html` | `04_face_off_title_card/code.html` | Broken path |
| `../05-live-quiz/LiveQuiz.html` | `05_live_quiz_the_film/code.html` | Broken path |
| `../05-live-quiz/LiveQuiz.html?round=5` | `05_live_quiz_the_film/code.html?round=5` | Broken path (only query param in repo) |
| `../05a-interval/Interval.html` | `05a_interval_half_time/code.html` | Broken path |
| `../05b-climax/Climax.html` | `05b_climax_round_5_intro/code.html` | Broken path |
| `../06-result-share/ResultAndShareCard.html` | `06_result_share_card/code.html` | Broken path |
| `../07-rankings/Rankings.html` | `07_rankings_box_office/code.html` | Broken path |
| `../08-profile-history/ProfileAndHistory.html` | `08_profile_history/code.html` | Broken path |
| `../09-studio-home/StudioHome.html` | `09_studio_home_director_s_wall/code.html` | Broken path |
| `../10-dream-cast/DreamCast.html` | `10_dream_cast_100_coin_budget/code.html` | Broken path |
| `../11-fanbase-draft/FanbaseDraft.html` | `11_fanbase_draft_1v1_snake_pick/code.html` | Broken path |
| `../12-dialogue-factory/DialogueFactory.html` | `12_dialogue_factory_punch_writer/code.html` | Broken path |
| `../12a-create-dialogue-factory/CreateDialogueFactory.html` | `12a_create_dialogue_factory/code.html` | Broken path |
| `../13-multiverse-casting/MultiverseCasting.html` | `13_multiverse_casting_hero_swap/code.html` | Broken path |
| `../13a-create-multiverse/CreateMultiverse.html` | `13a_create_multiverse/code.html` | Broken path |
| `../14-flop-doctor/FlopDoctor.html` | `14_flop_doctor_script_fix/code.html` | Broken path |
| `../14a-create-flop-doctor/CreateFlopDoctor.html` | `14a_create_flop_doctor/code.html` | Broken path |
| `../15-fan-court/FanCourt.html` | `15_fan_court_mass_entry_trial/code.html` | Broken path |
| `../15a-create-fan-court/CreateFanCourt.html` | `15a_create_fan_court/code.html` | Broken path |
| `../16-release-clash/ReleaseClash.html` | `16_release_clash_friday_box_office/code.html` | Broken path |
| `../16a-create-release-clash/CreateReleaseClash.html` | `16a_create_release_clash/code.html` | Broken path |

> Notice also: **There are no dynamic route parameters** (e.g., `/battle/:id`, `/studio/dialogue/:id`, `/invite/:code`, `/users/:handle`) anywhere in the HTML, though the invite card in `01_home_poster_wall/code.html:318` displays the URL pattern `tfiyuvatha.app/show/TFI-894`.

---

## 5. Design Tokens & Styling System

An **identical** `<script id="tailwind-config">` block (MD5 hash `1612706C`) is copy-pasted across **all 23 HTML files** (lines 6–91).

### Colors
| Token | Hex | Semantic Usage |
| --- | --- | --- |
| `cream` / `light-surface` | `#F6EBD4` | App background canvas |
| `light-card` / `light-surface-container` | `#FFF8EA` | Card surfaces, inputs, bottom nav |
| `ink-brown` / `light-outline` / `light-on-surface` | `#2A1410` | Primary text, borders (`2px`/`3px`), hard offset shadows |
| `muted-ink` | `#5C403A` | Secondary captions and labels |
| `poster-red` / `light-secondary` / `error` | `#B3261E` | Side A / Player A, primary errors, alerts, header accents |
| `deep-teal` / `light-tertiary` / `success` | `#0E5E5C` | Side B / Player B, correct answers, wins, verified states |
| `mustard` / `light-primary` | `#F2B11F` | Primary CTAs, active nav tab, selected hero, 2X Round 5 highlight |
| `on-poster-red` / `on-deep-teal` / `on-success` / `on-error` | `#FFF8EA` | Text on red/teal |
| `on-mustard` | `#2A1410` | Text on mustard |

### Typography, Spacing, Radius, Motion & Utility Classes
- **Fonts**: `display`/`headline` → `"Anton", sans-serif`; `title`/`body`/`label` → `"Hind Guntur", sans-serif`.
- **Type Scale**: `display-xl` (56/58), `display-lg` (44/46), `headline-lg` (36/38), `headline-md` (28/32), `headline-sm` (22/26), `title-lg` (18/24, 700), `body-lg` (15/22, 500), `body-md` (13/19, 500), `label-lg` (14/18, 700), `label-sm` (12/14, 700).
- **Spacing**: `gutter-xs` (4px), `gutter-sm` (8px), `gutter-md` (12px), `gutter-lg` (16px), `gutter-xl` (24px), `section` (32px), `page-margin` (16px).
- **Border Radius**: `none`/`DEFAULT` = `0px`, `full` = `9999px` (used for arched cut-outs & VS badges).
- **Transitions**: `state-change` (100ms ease-out), `poster-slam` (280ms `cubic-bezier(0.2, 0, 0, 1)`), `stamp-impact` (200ms `cubic-bezier(0.25, 1, 0.5, 1)`).
- **Custom CSS Classes** (inline `<style>`): `.ink-shadow` (`4px 4px 0 #2A1410`), `.ink-shadow-sm` (`3px 3px 0 #2A1410`), `.paper-grain` (inline SVG `feTurbulence` fractal noise at 0.04 opacity), `.split-teal` (`04` only, `clip-path: polygon(0 46%, 100% 34%, 100% 100%, 0 100%)`), keyframe animations (`slamLeft`, `slamRight`, `stampShake` in `01`; `reelPulse` in `03`; `slamTop`, `slamBottom`, `stampDrop` in `04`; `confettiFall` in `06`).
- **Dark Mode**: Configured (`darkMode: 'class'`), but **no `dark:` utility classes or toggle exist anywhere** in the HTML.
- **Material Symbols Icons Used (23)**: `add_box`, `arrow_back`, `arrow_drop_down`, `arrow_drop_up`, `arrow_forward`, `bolt`, `close`, `confirmation_number`, `edit_note`, `flag`, `gavel`, `home`, `leaderboard`, `medical_services`, `movie_filter`, `record_voice_over`, `share`, `style`, `swap_horiz`, `swords`, `theaters`, `timer`, `wb_sunny`.

---

## 6. Asset Organization & Inventory

All 21 disk images under `*/images/*.png` are **1024×1024 PNGs** ranging from **1.14 MB to 1.61 MB** each, yet rendered at `48×48px` to `96×96px` (`w-12` to `w-24`). MD5 deduplication reveals **12 distinct local illustrations** plus **1 external-only illustration**:

| # | MD5 Prefix | Size (Bytes) | Original Stitch Name (if known) | Alt / Description | Where Stored / Used |
| ---: | --- | ---: | --- | --- | --- |
| 1 | `4182E7DC7D3B` | 1,139,755 | `cartoon_whistling_fan.jpg` | Whistling front-bencher cartoon fan | `01/image_1`, `04/image_1`, `05a/image_2`, `05b/image_1`, `06/image_1`, `07/image_2` |
| 2 | `3D4252FE217A` | 1,139,481 | `cartoon_shocked_uncle.jpg` | Shocked uncle cartoon fan | `02/image_1`, `05/image_1`, `05a/image_1` |
| 3 | `C404D93C9B6B` | 1,316,484 | `cartoon_popcorn_watcher.jpg` | Popcorn watcher cartoon fan | `03/image_1`, `05a/image_4`, `08/image_1` |
| 4 | `88ABE3F61C90` | 1,117,784 (decoded) | `cartoon_crying_fan.jpg` | Crying fan | **Inline base64 data URI** in `05a_interval_half_time/code.html:176` |
| 5 | `93AD310A36B1` | 1,158,934 | `cartoon_slow_clap_aunty.jpg` | Slow clap aunty | `05a/image_3` |
| 6 | `684C47B31EE9` | 1,400,596 | `cartoon_sleeping_rival.jpg` | Sleeping rival cartoon fan | `05a/image_5`, `07/image_1` |
| 7 | `057219399415` | 1,513,803 | *(not in script tag)* | Producer showing empty pockets | `10/image_1` |
| 8 | `77DA9DCA244D` | 1,611,621 | *(not in script tag)* | Kid crying over a torn ticket | `11/image_1` |
| 9 | `974E744E47B6` | 1,575,742 | *(not in script tag)* | Cartoon fan beating a dappu drum | `12/image_1` |
| 10 | `3CB6025E5623` | 1,573,388 | *(not in script tag)* | Cartoon doctor examining a film reel | `14/image_1` |
| 11 | `533C70EDDABF` | 1,451,115 | *(not in script tag)* | Cartoon judge aunty with wooden hammer | `15/image_1` |
| 12 | `48769BFC93E8` | 1,409,348 | `cartoon_housefull_manager.jpg` | Theatre manager hanging Housefull board | `16/image_1` |
| 13 | *(external only)* | — | `cartoon_lonely_watchman.jpg` | Lonely watchman (EMPTY HALL state) | Referenced only via `https://lh3.googleusercontent.com/aida/...` in `16:284` |

> **Critical Asset Issue**: 4 screens (`03:192-194`, `05:270-324`, `06:383-453`, `16:278-284`) dynamically swap `<img>.src` to hardcoded **`lh3.googleusercontent.com/aida/...`** URLs when state buttons are clicked. These are external Stitch-generated asset URLs that are unauthenticated/ephemeral and will fail offline or once expired. No actor cutout portraits exist anywhere — hero cards display only arched text monograms (`PRB`, `NTR`, `AA`, `RC`, `MB`, `PK`, `CHIRU`, `NBK`, `NANI`, `RT`) and `"CUT-OUT SLOT"` placeholders (`01:166,183`).

---

## 7. High-Level Audit Summary Across All 23 Screens

- **Backend Integrations Present**: **0 / 23**
- **Persisted Client State Present**: **0 / 23**
- **Real-Time / WebSocket / Polling Logic**: **0 / 23**
- **Real Form Submissions (`<form>`)**: **0 / 23**
- **Auth / Onboarding / Settings / Friends / Notifications / Admin Screens**: **None exist**
- **Interactive Vanilla JS Blocks**: Present in **20 of 23** screens (absent in `05a`, `05b`, `09`). Most JS exists strictly for **manual design-state previewing** rather than real application logic.
- **Unwired Buttons**: Copy Link (`01:320`), all 6 Interval reaction stickers (`05a:167-190`), all 4 Draft Pool cards (`11:147-170`), all Share buttons (`09`–`16`), all Report buttons (`09`–`16a`), and all One-Tap Comment Chips (`10`, `12`, `13`, `16`).