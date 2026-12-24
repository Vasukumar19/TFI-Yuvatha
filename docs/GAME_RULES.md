# TFI Yuvatha — Canonical Game & Studio Rules (Locked after Phase 0 Review)

All open questions from Phase 0 are resolved below per product-owner sign-off.

---

## 1. Accounts & Hero Rules
1. **Guest-first**: No login required to play. First visit asks only for **nickname** + **hero**, creating a guest user with a secure `HttpOnly` session cookie.
2. **Saving progress**: `"Save my progress"` links the guest account to Google sign-in while preserving all history, hero, XP, stats, and badges.
3. **Guest restrictions (confirmed)**:
   - Guests **cannot** publish Studio creations to **`Everyone`** (only `Friends only`).
   - Guests **earn no public ranking points** and do **not** count toward the **Fanbase War**, **Knowledge Ranking**, or **Player Ranking**.
   - Guests **can** play battles, play First Day First Show (streak/badge tracking), vote in Studio, and create `Friends only` Studio items.
4. **Nicknames**: `3–20` characters (`[a-zA-Z0-9_]`), unique case-insensitively, rate-limited guest creation, server-side safety filter.
5. **10 Heroes** (ordered `#01–#10`, fixing prototype `#04`-before-`#03` bug):
   1. `#01` Prabhas (`PRB`, Rebel Star)
   2. `#02` Jr. NTR (`NTR`, Man of Masses)
   3. `#03` Allu Arjun (`AA`, Icon Star)
   4. `#04` Ram Charan (`RC`, Mega Power Star)
   5. `#05` Mahesh Babu (`MB`, Super Star)
   6. `#06` Pawan Kalyan (`PK`, Power Star)
   7. `#07` Chiranjeevi (`CHIRU`, Mega Star)
   8. `#08` Balakrishna (`NBK`, Natasimham)
   9. `#09` Nani (`NANI`, Natural Star)
   10. `#10` Ravi Teja (`RT`, Mass Maharaja)
6. **7-day hero change lock**: A user can change hero **once every 7 days** (`now() - hero_changed_at >= 7 days`). Initial signup sets `hero_changed_at = NOW()`. Switching to the already-selected hero is an idempotent no-op.
7. **Hero snapshot immutability**: Each battle records both players' heroes at match start (`battle_players.hero_id`). Switching hero never moves old points.

---

## 2. 1v1 Quiz Battle & Solo Rules
1. **Format**: **5 rounds**, **10 seconds** (`10,000 ms`) each.
2. **Round sequence (fixes prototype R4 skip bug)**:
   `Face-Off (3-2-1-GO!) → R1 → R2 → R3 → Interval (5s + 6 reaction stickers) → R4 → Climax Intro → R5 (2×) → Result`
3. **Answer submission**: Strictly **one immutable answer per player per round** (no changes). Server never sends `correct_option` before the round closes.
4. **Scoring formula (confirmed)**:
   - Wrong or timeout: `0`
   - Correct (Rounds 1–4): `100 + floor(25 × time_left_ms / 10000)` → `100..125`
   - **Round 5 doubles Round 5 ONLY**: `2 × (100 + floor(25 × time_left_ms / 10000))` → `200..250`
   - **Max possible match score = `4 × 125 + 250 = 750`.**
5. **Tie-breaker**: Equal score → **lower total response time (`correct_response_ms`) on correct answers wins**. Still equal → **draw**.
6. **Three correct in a row**: Displays the streak dialogue line only — **no bonus points**.
7. **Disconnect & `CLAIM WIN`**: **15-second reconnect window** after socket loss. If still disconnected after 15s, the opponent may press `CLAIM WIN`; the **server verifies** grace expiration before granting the forfeit.
8. **Rematch**: Requires **both players to accept**.
9. **Matchmaking 30-second timeout & Bots (confirmed)**: After **30 seconds**, offer an **invite link** (8 random chars, 10-minute expiry), **Practice Round**, or an **opt-in bot match**. Bots are **never** silently auto-paired, are clearly labeled as bots, and award **zero ranking points**.
10. **Question selection**: No repeats for a player for **30 days** where the bank allows (fallback to least-recently-seen when exhausted). Only verified CSV-imported rows (or `TEST`-marked rows during dev) are used.
11. **First Day First Show (Daily 5-question solo round — confirmed)**: Resets at **`06:00` IST**. Awards **streak and badge only — NO points of any kind** (not Fanbase War, not Knowledge, not Player Ranking, not XP).

---

## 3. Rankings, XP, Levels & Badges (Confirmed)
1. **Append-only `score_ledger`**: Every point award is a row in `score_ledger`; totals derive from it. Battle settlement is idempotent (cannot award points twice).
2. **Daily & opponent caps**: Only a user's **first 10 ranked battles per day** count, and at most **3 against the same opponent per day**. Both reset at **`00:00` IST**.
3. **Rankings tabs (exact 4 tabs — NO separate All-time tab)**:
   - **`Fan Knowledge`**: All-time average accuracy per hero across all saved fans, **shown only after `>= 200` total answers for that hero**.
   - **`Fan Power`**: All-time total points per hero from saved fans.
   - **`Weekly`**: Fanbase War points from finished ranked battles; resets **Monday `00:00` IST**.
   - **`Monthly`**: Calendar-month points (IST) from finished ranked battles.
   *(Plus Player Ranking: total points across saved accounts; Studio Ranking: separate from Fanbase War.)*
4. **XP & Level formula (same daily 10-battle / 3-opponent caps apply)**:
   - `+20 XP` per finished ranked battle
   - `+10 XP` bonus for a win
   - `+2 XP` per correct answer
   - **`LVL = 1 + floor(XP / 100)`**
5. **Loyalty tiers** (from prototype `08`): `FAN` (`0+ PTS`), `DIE-HARD` (`10,000+ PTS`), `KATTAPPA` (`25,000+ PTS`).
6. **Theatre Badges (confirmed unlock rules)**:
   - **`Interval Bang`**: Behind on score after Round 3, and still win the battle.
   - **`Dialogue King`**: `10` `DIALOGUES`-category answers correct in a row.
   - **`First Day First Show`**: Complete the daily solo round on `7` consecutive days.

---

## 4. Studio & Moderation Rules (Confirmed)
1. **Shared lifecycle**: `create → validate → review (if Everyone) → participate → vote → result`.
2. **Visibility & publishing**:
   - Guests can **vote** and create **`Friends only`** items.
   - Publishing to **`Everyone`** requires a **saved (Google-linked) account** AND **admin approval** (`in_review → published`).
3. **Blind voting**: **1 vote per user per creation** (`UNIQUE` in DB), **never on your own**, and **hide creator names AND vote totals** until after the user votes.
4. **Studio points (separate from Fanbase War)**:
   - `+10` per approved (`Everyone`) or `Friends only` creation (**max 3 rewarded creations per day**, reset `00:00` IST).
   - `+2` per vote received (**max 100 points per creation**, i.e., capped at 50 rewarded votes per creation).
   - `+50` for winning with **at least 10 total votes**.
   - **Voting itself gives 0 points.**
5. **Comments**: Strictly the **5 fixed one-tap Tenglish chips** verbatim from the prototype.
6. **Safety & 3-report auto-hide**: Server filters **every** text field (nicknames, titles, options, defense lines, prompts, punchlines, script fixes, court sides) blocking abuse, personal lives, families, caste, and region topics. **3 unique reports** automatically hide a creation until admin review.
7. **Mode-specific rules**:
   - **Dream Cast (`10`)**: Requires **all 5 roles** (`HERO`, `HEROINE`, `VILLAIN`, `DIRECTOR`, `MUSIC`), server-checked total **≤ 100 coins**.
   - **Fanbase Draft (`11`)**: 2 players pick `HERO`, `VILLAIN`, `DIRECTOR`, `MUSIC` in **`A-B-B-A`** snake order (`A-B-B-A-A-B-B-A`, 8 picks), **20s per pick**, auto-pick on timeout, **no shared picks**.
   - **Dialogue Factory (`12`/`12a`)**: Prompt ≤ `90` chars; punchline ≤ `80` chars; 2 entries per blind vote pair.
   - **Multiverse Casting (`13`/`13a`)**: Poll with **2 or 3 actor options** (screen `13` updated to match `13a`) + optional **`defense_line` ≤ `80` characters**, filtered.
   - **Flop Doctor (`14`/`14a`)**: Problem ≤ `120` chars; fix ≤ `120` chars; rated `HIT`, `AVG`, or `FLOP`.
   - **Fan Court (`15`/`15a`)**: Creator writes **both sides**, OR **invites a friend to write Side B** (an invited debate opens only after Side B is submitted!). Voting open **48 hours**.
   - **Release Clash (`16`/`16a`)**: Two Dream Casts. Challenging a friend's Dream Cast **requires their approval**. **`Friends only`** clashes start immediately and close after **48 hours**. **Public (`Everyone`)** clashes run **Friday `18:00` IST to Sunday `23:59` IST**.

---

## 5. Prototype Dialogue & Asset Rules
- All Tenglish UI dialogues live exclusively in **`frontend/src/data/dialogues.ts`** (extracted verbatim from `prototype/`). **Do not invent new Tenglish lines. No Telugu script.**
- Store optimized images inside `frontend/src/assets/` (no `cdn.tailwindcss.com`, no `lh3.googleusercontent.com/aida/...`, no inline base64 PNGs).