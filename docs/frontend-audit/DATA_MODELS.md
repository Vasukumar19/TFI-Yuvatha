# TFI Yuvatha Frontend Audit — Data Model Discovery

> **Important Note**: There are **zero TypeScript interfaces, types, Zod/JSON schemas, GraphQL schemas, or API payloads** anywhere in the repository. All "data structures" below are reverse-engineered directly from hardcoded HTML elements, `data-*` attributes, DOM element IDs, and inline vanilla JS object literals.
>
> **Data Source Status Across ALL Entities**: **0 remotely fetched**, **few locally mutated (DOM only)**, **~100% hardcoded**. Fields not found in the code are explicitly marked **`[NOT IN CODE]`** rather than invented.

---

## 1. Identity

### 1.1 User / User Profile (Observed Implicitly)
| Field / Concept | Observed Representation & Type | Example Value | Defined At | Consumed At | Source |
| --- | --- | --- | --- | --- | --- |
| `handle` / `username` | Text string (sometimes `@`-prefixed, sometimes literal `[username]` placeholder) | `'KukatpallyKing'`, `'@KukatpallyKing'`, `'[username]'`, `'@VizagTiger'`, `'@AmeerpetAce'`, `'@MadhapuraMass'`, `'@DilsukhnagarDon'`, `'@GunturMass'` *(also typo `'DILSUKHDON'`)* | `01:437-463`, `02:131`, `04:132,162`, `05:113,122,319`, `06:206,327`, `08:123,221-243`, `11:205`, `12:175,183`, `13:235`, `14:251`, `15:264-265`, `16:322-323`, `16a:132` | Same files | Hardcoded |
| `avatar` | Static `<img>` cartoon PNG (no user-uploaded avatar exists) | `images/image_1.png` (`cartoon_popcorn_watcher.jpg`) | `08:120` | `08:120` | Hardcoded |
| `level` | Integer embedded in badge string | `14` (`LVL 14`), `12` (`LVL 12`) | `04:131,163`, `08:122` | `04`, `08` | Hardcoded |
| `selectedHero` | String (`data-hero` uppercase display name) | `'PRABHAS'`, `'JR. NTR'`, ..., `'RAVI TEJA'` | `02:142-278` (also shown on `04`, `05`, `06`, `08`) | `02:354-364` (DOM only) | Hardcoded / locally toggled |
| `loyaltyLevel` | String tier label + point threshold | `'FAN'` (`0+ PTS`), `'DIE-HARD'` (`10K+ PTS`), `'KATTAPPA'` (`25K+ PTS`) | `08:152-166` | `08:152-166` | Hardcoded |
| `seasonLabel` | Text label | `'2026 MATINEE'` | `08:111` | `08:111` | Hardcoded |
| `totalBattles` | Integer text | `48` | `08:130` | `08:130` | Hardcoded |
| `totalWins` | Integer text | `34` | `08:134` | `08:134` | Hardcoded |
| `accuracyPct` | Percentage text | `'82%'` | `08:138` | `08:138` | Hardcoded |
| `totalPoints` | Formatted number text | `'14.8K'` (profile), `'14,820 PTS'` (Home Top Fan #1 `AmeerpetAce`) | `08:142`, `01:460` | Same files | Hardcoded |
| `dailyStreak` | Zero-padded integer text | `'07'` | `01:260` | `01:260` | Hardcoded |
| `entryState` | Preview toggle enum (2 strings) | `'STREAK'` (`'Roju vasthunnav ga, super.'`) / `'RETURN'` (`'Boss is back!'` / `'Khaidi No. 150'`) | `01:266-302` | `01` | Hardcoded / local toggle |
| `badges[]` | Static DOM cards (icon + title) | `Interval Bang` (`bolt`), `Dialogue King` (`record_voice_over`), `First Day First Show` (`confirmation_number`) | `08:174-185` | `08` | Hardcoded |
| `userId` / `email` / `phone` / `authToken` / `role` / `lossStreakCount` | **`[NOT IN CODE]`** | — *(only implied `3 LOSSES IN A ROW` state exists at `06:138,448`)* | — | — | Missing |

### 1.2 Friend Relationship
| Field / Concept | Observed Representation | Example Value | Defined At | Consumed At | Source |
| --- | --- | --- | --- | --- | --- |
| Friend list / edges / status | **`[NOT IN CODE]`** — implied only by `data-vis="friends"` (`Friends only`) on `12a`–`16a`, `INVITE A FRIEND` (`15a:137`), `CHALLENGE A FRIEND` (`01:310`), and `"Challenge @VizagTiger's Film"` (`16a:132`). | `'friends'` vs `'everyone'` | `12a:127`, `13a:143`, `14a:134`, `15a:139`, `16a:137` | Same files | Hardcoded |

---

## 2. Actors and Fanbases

### 2.1 Actor / Hero Cut-Out Catalog (10 Heroes in `02`, 7 in `07`)
| Field | Observed Type | Example Value | Defined At | Consumed At | Source |
| --- | --- | --- | --- | --- | --- |
| `displayRank` | String (`#01`–`#10`) | `'#01'`, `'#02'`, `'#04'` *(before `#03`!)*, `'#03'`, `'#05'`–`'#10'` | `02:144-280`, `01:161,177` | `02`, `01` | Hardcoded |
| `name` (`data-hero`) | String | `'PRABHAS'`, `'JR. NTR'`, `'RAM CHARAN'`, `'ALLU ARJUN'`, `'MAHESH BABU'`, `'PAWAN KALYAN'`, `'CHIRANJEEVI'`, `'BALAKRISHNA'`, `'NANI'`, `'RAVI TEJA'` *(Home abbreviates to `'MAHESH'`, `'PAWAN'`)* | `02:142-290`, `01:169,186,357-367`, `07:181-269` | Same files | Hardcoded |
| `monogram` | String (short text placeholder for missing cutout image) | `'PRB'` (also `'P'` at `01:165`), `'NTR'`, `'RC'`, `'AA'`, `'MB'`, `'PK'`, `'CHIRU'`, `'NBK'`, `'NANI'`, `'RT'` | `01:165,182,384-400`, `02:148-283`, `04:136,158`, `07:179-199` | Same files | Hardcoded |
| `epithet` / `title` | String | `'REBEL STAR'`, `'MAN OF MASSES'`, `'MEGA POWER STAR'`, `'ICON STAR'`, `'SUPER STAR'`, `'POWER STAR'`, `'MEGA STAR'`, `'NATASIMHAM'`, `'NATURAL STAR'`, `'MASS MAHARAJA'` | `01:170,187`, `02:152-287`, `04:139,154` | Same files | Hardcoded |
| `fanCountLabel` | Abbreviated string | `'42.8K Fans'`, `'39.4K Fans'`, `'35.1K Fans'`, `'37.6K Fans'`, `'34.9K Fans'`, `'33.2K Fans'`, `'29.7K Fans'`, `'26.4K Fans'`, `'24.1K Fans'`, `'21.5K Fans'` | `02:153-288`, `07:222-270` | `02`, `07` | Hardcoded |
| `oathText` | String (hero-specific Easter egg only for Balakrishna) | `'[username] ane nenu...'` (`'Bharat Ane Nenu'`) vs `'Jai Balayya!'` | `02:131-135,357-363` | `02` | Hardcoded / local |
| `chantDialogue` / `movie` | String (only Rank #1 shown) | `'Jai Mahishmati!'`, `'Baahubali'` | `07:210-211` | `07` | Hardcoded |
| `cutoutImageUrl` / `slug` / `id` | **`[NOT IN CODE]`** (`"CUT-OUT SLOT"` text placeholder only at `01:166,183`) | — | — | — | Missing |

### 2.2 Fanbase War / Fanbase Points / Ranking Entry
| Field | Observed Type | Example Value | Defined At | Consumed At | Source |
| --- | --- | --- | --- | --- | --- |
| `heroA` / `heroB` | Text strings | `'PRABHAS'` vs `'JR. NTR'` | `01:226,230` | `01` | Hardcoded |
| `heroAPoints` / `heroBPoints` | Formatted integer strings | `'142,850 PTS'`, `'138,410 PTS'` | `01:227,231` | `01` | Hardcoded |
| `sharePct` | Integer `%` (CSS width) | `51%` vs `49%` | `01:236-244` | `01` | Hardcoded |
| `timeLeftLabel` | Duration string | `'18H 42M'` | `01:220` | `01` | Hardcoded |
| `accuracyPct` | Float `%` string | `'88.4%'`, `'86.9%'`, `'85.2%'`, `'84.1%'`, `'82.8%'`, `'81.9%'`, `'80.5%'` | `01:387-403`, `07:182-270` | `01`, `07` | Hardcoded |
| `rankScore` | Formatted integer string (rows 04–07 only) | `'84,120'`, `'81,950'`, `'76,400'`, `'74,890'` | `07:226-274` | `07` | Hardcoded |
| `rankDelta` | Signed integer string | `'+1'`, `'-1'`, `'+2'`, `'-1'` | `07:228-276` | `07` | Hardcoded |
| `rivalryBattlesCount` | Formatted integer string | `'412 BATTLES'` (Prabhas vs Mahesh), `'389 BATTLES'` (Pawan vs Allu Arjun) | `01:361,369` | `01` | Hardcoded |

---

## 3. Quiz

### 3.1 Question & Answer Options
| Field | Observed Type | Example Value | Defined At | Consumed At | Source |
| --- | --- | --- | --- | --- | --- |
| `roundTag` / `categoryLabel` | Text string | `'THE FILM • Q2'`, `'CLIMAX • Q5'`, categories `'SONGS'`, `'DIALOGUES'`, `'DIRECTORS'`, `'BOX OFFICE'` | `05:150,351,357`, `06:223-235` | `05`, `06` | Hardcoded |
| `questionText` | String | `'WHO DIRECTED SIMHADRI?'` (only playable question); review titles `'BAAHUBALI RELEASE YEAR'`, `'ATHADU MUSIC DIRECTOR'`, `'POKIRI LEAD VILLAIN'`, `'RRR OSCAR SONG'` | `05:156`, `06:276-304` | `05`, `06` | Hardcoded |
| `options[]` | 4 HTML `<button class="quiz-opt">` nodes | Label `'A'`–`'D'`, text `'S. S. Rajamouli'`, `'Trivikram'`, `'Sukumar'`, `'Puri Jagannadh'` | `05:176-206` | `05:413-442` | Hardcoded |
| `data-correct` | String boolean `'true'` / `'false'` on DOM button | `'true'` (on option A) | `05:176,184,192,200` | `05:418,440` | Hardcoded *(security leak!)* |
| `correctAnswerText` | Text string (review card only) | `'2015'`, `'S. S. Rajamouli'`, `'Mani Sharma'`, `'Prakash Raj'`, `'Naatu Naatu'` | `06:277-305` | `06` | Hardcoded |
| `questionId` / `difficulty` / `heroTag` / `language` | **`[NOT IN CODE]`** | — | — | — | Missing |

### 3.2 Live Quiz State Config & Banter Pools (`05_live_quiz_the_film/code.html:250-327`)
Actual JS object literals discovered:
```js
// Lines 250-259
correctPool = [{ text: 'Atluntadi manathoni!', movie: 'DJ Tillu' }, { text: 'Correct ga kottav.', movie: '' }, { text: 'Idi nee subject eh.', movie: '' }];
wrongPool   = [{ text: 'Ayyo, miss ayyindi.', movie: '' }, { text: 'Konchem lo poyindi.', movie: '' }, { text: 'Guess baagundi, answer kaadu.', movie: '' }];

// Lines 263-327 (keyed by 'rival' | 'correct' | 'streak' | 'same' | 'wrong' | 'timeout' | 'disconnect')
stateConfig[key] = {
  text: string,      // e.g. 'Vaadu already pettesadu.', 'MISSING: @VizagTiger. Last seen: Round 3.'
  movie: string,     // e.g. 'DJ Tillu', 'Gabbar Singh', 'F2', or ''
  bg: string,        // Tailwind class string
  timer: string,     // e.g. '09s', '07s', '00s'
  bar: string,       // Tailwind width class e.g. 'w-[60%]'
  img: string,       // External https://lh3.googleusercontent.com/aida/... URL
  disconnect: bool   // true only for 'disconnect'
};
```
Also local vars: `correctIdx: number`, `wrongIdx: number`, `isRound5: boolean` (`05:260-261,343`).

### 3.3 Battle, Battle Player, Round, Submitted Answer, Battle Result
| Entity | Fields Observed in Code | Example Values | Defined At | Source |
| --- | --- | --- | --- | --- |
| **Battle** | `roundLabel`, `totalRounds` (`5`), `isRound5` (`?round=5`), `doublePoints` (`2X`), `scoreA`, `scoreB`, `ruleText` | `'ROUND 02 / 05'`, `220`, `240`, `'100 PTS PER CORRECT ANSWER, UP TO 25 EXTRA FOR SPEED'` | `05:115-143,350-364`, `01:338,422` | Hardcoded / URL flag |
| **Battle Player** | `handle`, `heroName`, `heroMonogram`, `epithet`, `level`, `score` | `'KukatpallyKing'`, `'PRABHAS'`, `'PRB'`, `'REBEL STAR'`, `14`, `220`/`315`/`415`/`475` | `04:131-164`, `05:112-122`, `05a:127-132`, `05b:124-129` | Hardcoded |
| **Interval Round Strip** | `roundCode` (`R1`–`R5`), `statusText` | `R1: '+110'`, `R2: '+118'`, `R3: 'MISS'`, `R4: 'NEXT'`, `R5: '2X'` | `05a:140-159` | Hardcoded |
| **Interval Stickers** | 6 button items (`alt`, label, `src`) | `'SHOCKED'`, `'WHISTLE'`, `'CRYING'` (base64 PNG), `'SLOW CLAP'`, `'POPCORN'`, `'SLEEPING'` | `05a:167-190` | Hardcoded |
| **Submitted Answer** | **`[NOT IN CODE]`** (no object stored on click!) | — | — | Missing |
| **Battle Result (`06:374-459`)** | JS literal `states[key]` (`win` \| `narrowWin` \| `perfect` \| `loss` \| `narrowLoss` \| `threeLoss`): `{ banner, titleClass, title, banter, movie, sL, sR, img, confetti, stamp, breaking, practice }` | `sL: '475', sR: '350', title: 'VICTORY!', banter: 'Dimma thirigi mind block!', movie: 'Pokiri'` | `06:374-459` | Hardcoded |
| **Cinema Report Card** | 4 category scores `/ 100`, `remark`, `pointsAddedToHero` | `SONGS: 95`, `DIALOGUES: 100`, `DIRECTORS: 90`, `BOX OFFICE: 85`, `'Chaduvu lo ela unna, cinema lo topper.'`, `'+475 PTS PRABHAS'` | `06:222-248` | Hardcoded |
| **History Stub** | `opponentHandle`, `opponentHero`, `myScore`, `opponentScore`, `outcome` (`WON` \| `LOST`) | `'VIZAGTIGER'`, `'JR. NTR'`, `475`, `350`, `'WON'` | `08:219-249` | Hardcoded |
| **Breaking News & Story Card** | Headline template, ticker, card title, winner handle, team label, score string, challenge tagline | `'BREAKING: [username] ki cinema pichi confirm'`, `'Rival inka shock lone unnadu'`, `'Nenu gelicha. Nee hero sangathi enti?'` | `06:205-210,319-338` | Hardcoded |

---

## 4. Matchmaking

| Entity | Observed Representation / Fields | Example Value | Defined At | Source |
| --- | --- | --- | --- | --- |
| **Queue Entry / Ticket** | `ticketNumber` string, `heroSide` string, `showFormat` string | `'#TFI-042'`, `'PRABHAS SIDE'`, `'5 ROUNDS'` | `03:148-157` | Hardcoded |
| **Matchmaking State** (`03:191-195`) | JS literal `lines[key]` (`searching` \| `wait` \| `found`): `{ text: string, num: string, img: string }` | `searching`: `{ text: 'Nee range rival kosam chustunnam.', num: '08', img: 'https://lh3...' }` | `03:191-195` | Hardcoded |
| **Player Presence** | Header count string + quiz disconnect banter string | `'1,428 FANS ONLINE (DEMO)'`, `'MISSING: @VizagTiger. Last seen: Round 3.'` | `01:134`, `05:319` | Hardcoded |
| **Match Invitation** | Static URL string containing invite code | `'tfiyuvatha.app/show/TFI-894'` (code `'TFI-894'`) | `01:318` | Hardcoded |
| `expiresAt` / `roomId` / `status` / `inviterId` / `inviteeId` | **`[NOT IN CODE]`** | — | — | Missing |

---

## 5. Studio

### 5.1 Studio Summary & Creation Types (`09`)
- **Total Count**: `'184 CREATIONS'` (`09:114`).
- **Observed Creation Modes (7)**: `DREAM CAST`, `FANBASE DRAFT`, `DIALOGUE FACTORY`, `MULTIVERSE CASTING`, `FLOP DOCTOR`, `FAN COURT`, `RELEASE CLASH` (`09:130-225`).
- **My Creations Row Items (`09:236-272`)**: `{ typeLabel, title, summaryMeta }` — e.g. `'DREAM CAST' / 'MASS JATHARA 2026' / '96/100 coins • 42 votes'`, `'DIALOGUE FACTORY' / '"CHALLAN PETTAVU GAANI..."' / '19 votes • Leading'`.
- **Release Clash Event Countdown**: `'04H 18M LEFT'` (`09:133`).

### 5.2 Dream Cast (`10`)
- **Budget**: Max `100` coins; initial badge `'95/100'`, `'5 COINS LEFT'`, bar `'w-[95%]'`.
- **Preview State Object (`10:262-290`)**: `states[key]` (`over` \| `done` \| `share`): `{ bg, line, movie, showImg, badge, left, bar }`.
- **Hardcoded Cast/Crew Picks (`10:157-183`)**:
  - `HERO`: `'PRABHAS'` (`35 COINS`)
  - `HEROINE`: `'ANUSHKA'` (`20 COINS`)
  - `VILLAIN`: `'RANA D.'` (`15 COINS`)
  - `DIRECTOR`: `'RAJAMOULI'` (`25 COINS`)
  - `MUSIC`: `'THAMAN S.'` (`'+15 = 110!'`)
- **Film Title**: `#filmTitleInput.value` (`string`, default `'SIMHASANAM REBORN'`).
- **User's Dream Cast Films Referenced in `16a:125-126`**: `'SIMHASANAM REBORN'`, `'MASS JATHARA 2026'`.

### 5.3 Fanbase Draft (`11`)
- **Round / Timer**: `'ROUND 2 / 4'`, `'16s'` (`DRAFT POOL (20S PICK)`).
- **Preview State Object (`11:253-257`)**: `states[key]` (`turn` \| `taken` \| `ready`): `{ bg, line, meme: bool }`.
- **Draft Pool Items (`11:147-170`)**: `{ role, name, status }` — `('DIRECTOR','TRIVIKRAM','TAKEN')`, `('HERO','ALLU ARJUN','YOUR PICK')`, `('MUSIC','DSP','AVAILABLE')`, `('VILLAIN','FAHADH','AVAILABLE')`.
- **Completed Side-by-Side Films (`11:181-206`)**:
  - Film A: `'PUSHPA STORM'` (`'Allu Arjun • DSP • Fahadh'`), revealed creator `'@KukatpallyKing'`.
  - Film B: `'GUNTUR RAGE'` (`'Mahesh • Trivikram • Thaman'`), revealed creator `'@VizagTiger'`.

### 5.4 Dialogue Factory (`12` & `12a`)
- **Create Form (`12a`)**: `sitInput` (`string`, max `90`, default `"Hero arrives late to an exam hall with a coffee cup."`), `vis` (`'friends' | 'everyone'`).
- **Play Screen (`12`)**:
  - `situation`: `"HERO'S BIKE GETS A CHALLAN"` (`12:130`).
  - `punchInput`: `string`, max `80` (`12:159`).
  - `states[key]` (`empty` \| `submitted` \| `winner`): `{ bg, line, meme: bool }` (`12:243-247`).
  - Blind Entries (`12:172-186`): `{ text, creatorHandle (via data-creator) }`:
    - Entry A: `'"FINE KATTE TIME KI NENU CITY CROSS CHESTA!"'`, `'@KukatpallyKing'`
    - Entry B: `'"HELMET LEDU KAANI HELICOPTER ENTRY UNDI!"'`, `'@MadhapuraMass'`

### 5.5 Multiverse Casting (`13` & `13a`) — **Conflicting Shapes!**
- **View Screen (`13:133-171`)**: `{ film: 'POKIRI (2006)', originalActor: 'MAHESH BABU', newPick: 'JR. NTR', defenseLine: '"Pandu Gadu dialogue delivery..."', creator: '@AmeerpetAce', voteType: 'agree' | 'reject', agreePct: '74%' | '12%' }`.
- **Create Form (`13a:124-139`)**: `{ mvFilm: string ('Magadheera with another hero. Who fits?'), mvRole: 'HERO' | 'VILLAIN' | 'HEROINE' | 'DIRECTOR', mvOpt1: 'Prabhas', mvOpt2: 'Jr. NTR', mvOpt3: 'Allu Arjun', vis: 'friends' | 'everyone' }`.
- *(Requires product decision on single-swap-with-defense vs 2–3-option recast poll!)*

### 5.6 Flop Doctor (`14` & `14a`)
- **Create Form (`14a`)**: `fdFilm` (`string`, `'Spyder (2017)'`), `fdProb` (`string`, max `120`, `'Great first half, weak second half. Fix it.'`), `vis` (`'friends' | 'everyone'`).
- **Play Screen (`14`)**: `patientFilm` (`'AGNYAATHAVAASI'`), `fixPart` (`'SECOND HALF' | 'CLIMAX' | 'VILLAIN' | 'SONGS'`), `fixInput` (`string`, no maxlength!), `otherFix` (`'"Bring back interval twist before hero enters the office."'`, creator `'@DilsukhnagarDon'`), `ratingChoices` (`'HIT' | 'AVG' | 'FLOP'`).

### 5.7 Fan Court (`15` & `15a`)
- **Create Form (`15a`)**: `fcQuestion` (`'Interval bang or climax twist, which matters more?'`), `fcSideA` (`'Interval bang'`), `fcSideB` (`'Climax twist'`), `vis` (`'friends' | 'everyone'`).
- **View Screen (`15`)**: `caseNumber` (`'CASE #42'`), `title` (`'BEST MASS ENTRY?'`), `sideA` (`label: 'SIDE A • INTERVAL'`, text, lawyer `'@KukatpallyKing'`, pct `'58%'`), `sideB` (`label: 'SIDE B • INTRO'`, text, lawyer `'@GunturMass'`, pct `'42%'`), `mode` (`'open' | 'verdict'`), `verdictStamp` (`'VERDICT: SIDE A'`).

### 5.8 Release Clash (`16` & `16a`)
- **Create Form (`16a`)**: `rcFilmA` (`'SIMHASANAM REBORN' | 'MASS JATHARA 2026'`), `rcFilmB` (`'GUNTUR KAARAM 2' | 'CHALLENGE @VIZAGTIGER'`), `vis` (`'friends' | 'everyone'`).
- **View Screen (`16`)**:
  - `states[key]` (`before` \| `winner` \| `loser`): `{ bg, line, img, stamp: bool }` (`16:268-287`).
  - Film 1: `'MASS JATHARA'`, credits `'Prabhas • Rajamouli • Thaman'`, votes `'1,420 VOTES'` (`68%`), creator `'@KukatpallyKing'`.
  - Film 2: `'GUNTUR KAARAM 2'`, credits `'Mahesh Babu • Trivikram • DSP'`, votes `'670 VOTES'` (`32%`), creator `'@VizagTiger'`.

---

## 6. Community

| Concept | Observed Representation / Values | Defined At | Source |
| --- | --- | --- | --- |
| **Vote** | Binary (`A`/`B`, `AGREE`/`NO CHANCE`, `SIDE A`/`SIDE B`, `Ticket Film 1/2`) or 3-tier (`HIT`/`AVG`/`FLOP`). **No vote object/ID/timestamp exists.** | `11:187,198`, `12:175,183`, `13:158,161`, `14:178-184`, `15:183,186`, `16:171,198` | Hardcoded |
| **One-Tap Comment Chips** | 5 fixed Tenglish strings (no free-text comment input exists anywhere!):<br>1. `'Idi theesthe nenu FDFS.'`<br>2. `'Producer pareshan avuthadu.'`<br>3. `'Idea bagundi, budget evadisthadu?'`<br>4. `'Trailer eppudu vadultunnav?'`<br>5. `'Naaku oka ticket pakkana pettu.'` | `10:219-225` (1–3), `12:203-206` (4–5), `13:189-192` (1–2), `16:220-232` (1–5) | Hardcoded (dead buttons) |
| **Report** | Dead `REPORT` / flag buttons; **no reason enum, target ID, or notes field in code**. | `09`–`16a` (all Studio + Creation screens) | UI-only |
| **Client Blocklist** | `var blocked = ['caste', 'family', 'personal', 'region', 'abuse'];` | `12a:205`, `13a:228`, `14a:215`, `15a:225` (missing in `16a`!) | Hardcoded |
| **Visibility** | `vis: 'friends' | 'everyone'` (default `'everyone'`) | `12a:200`, `13a:221`, `14a:207`, `15a:216`, `16a:213` | Hardcoded / local |
| **Review / Publication Status** | Badge text: `'PREVIEW'` → `'In review'` (when `everyone`) or `'Friends only'` (when `friends`); also `'Leading'` (`09:260`). | `12a:231`, `13a:254`, `14a:242`, `15a:250`, `16a:236`, `09:260` | Hardcoded / local |

---

## 7. Rankings

| Concept | Observed Representation / Values | Defined At | Source |
| --- | --- | --- | --- |
| **Score** | Integer points (`100` base + `0..25` speed, `2×` on R5) added to both user & hero (`'+475 PTS PRABHAS'`). | `01:422`, `05:143,421`, `06:247` | Hardcoded |
| **Score Source** | Only **1v1 quiz battle** is explicitly shown contributing points (`06:247`). Whether Morning Show, Practice Round, or Studio activity add points is **`[NOT IN CODE]`**. | `06:247` | Hardcoded / ambiguous |
| **Ranking Tabs / Periods** | `data-tab`: `'knowledge'` (`Fan Knowledge`), `'power'` (`Fan Power`), `'weekly'` (`Weekly`), `'monthly'` (`Monthly`). | `07:158-169` | Hardcoded (tabs don't swap data) |
| **Weekly Aggregate** | `01:215-244` shows weekly tug-of-war (`142,850` vs `138,410`); `07:164` has `Weekly` tab with no backing dataset. | `01`, `07` | Hardcoded |
| **All-Time Aggregate** | **`[NOT IN CODE]`** — `07` uses `Monthly` instead of `All-time`. `08` shows cumulative season pass `2026 MATINEE` (`14.8K POINTS`). | `07:167`, `08:111,142` | Missing / ambiguous |
| **Individual Top Fans** | `{ rank, handle, hero, points }`: `1. AmeerpetAce • Prabhas — 14,820 PTS`, `2. MadhapuraMass • Jr. NTR — 14,190 PTS`. | `01:459-464` | Hardcoded |