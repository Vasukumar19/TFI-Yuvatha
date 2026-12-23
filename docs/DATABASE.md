# TFI Yuvatha â€” Database Schema (PostgreSQL 16)

Managed exclusively via **goose** SQL migrations (`backend/db/migrations/`) and queried via **pgx/v5** (parameterized SQL; `sqlc` removed as unused). All timestamps are `TIMESTAMPTZ` (UTC). All PKs are `UUID` (`gen_random_uuid()` via `pgcrypto` or built-in PG16 `gen_random_uuid()`).

---

## Migration 1: `00001_init_core.sql`

| Table | Purpose | Key Columns & Constraints |
| --- | --- | --- |
| `heroes` | Master catalog of 10 Telugu film heroes | `id UUID PK`, `slug TEXT UNIQUE`, `name TEXT NOT NULL`, `monogram TEXT NOT NULL`, `epithet TEXT NOT NULL`, `display_order SMALLINT UNIQUE` (1â€“10), `cutout_url TEXT`, `oath_line TEXT`, `oath_movie TEXT`, `chant_line TEXT`, `chant_movie TEXT`, `active BOOL DEFAULT true` |
| `users` | Guests and Google-saved accounts | `id UUID PK`, `handle TEXT NOT NULL`, `handle_lower TEXT UNIQUE`, `avatar_key TEXT NOT NULL`, `selected_hero_id UUID FK -> heroes(id)`, `hero_changed_at TIMESTAMPTZ` (enforces 7-day switch cooldown), `account_type TEXT CHECK IN ('guest','saved')`, `role TEXT CHECK IN ('user','moderator','admin')`, `status TEXT CHECK IN ('active','suspended')`, `xp INT DEFAULT 0` (`LVL = 1 + floor(xp/100)`), `dialogue_correct_streak INT DEFAULT 0`, `daily_streak INT DEFAULT 0`, `loss_streak INT DEFAULT 0`, `last_played_at TIMESTAMPTZ`, `created_at TIMESTAMPTZ` |
| `oauth_accounts` | Google sign-in links for "Save my progress" | `id UUID PK`, `user_id UUID FK -> users(id)`, `provider TEXT` (`'google'`), `provider_subject TEXT`, `email TEXT`, `UNIQUE (provider, provider_subject)`, `UNIQUE (user_id, provider)` |
| `sessions` | Server-verified HttpOnly session tokens | `id UUID PK`, `user_id UUID FK -> users(id)`, `token_hash BYTEA UNIQUE` (SHA-256 of opaque cookie token), `user_agent TEXT`, `expires_at TIMESTAMPTZ`, `revoked_at TIMESTAMPTZ`, `created_at TIMESTAMPTZ` |
| `friendships` | Bidirectional friend graph & blocks | `user_low_id UUID FK -> users(id)`, `user_high_id UUID FK -> users(id)`, `requester_id UUID FK -> users(id)`, `status TEXT CHECK IN ('pending','accepted','blocked')`, `CHECK (user_low_id < user_high_id)`, `PK (user_low_id, user_high_id)` |
| `questions` | Verified trivia bank (CSV imported) | `id UUID PK`, `prompt TEXT NOT NULL`, `option_a..d TEXT NOT NULL`, `correct_option CHAR(1) CHECK IN ('A','B','C','D')`, `film TEXT NOT NULL`, `category TEXT CHECK IN ('SONGS','DIALOGUES','DIRECTORS','BOX_OFFICE')`, `difficulty SMALLINT CHECK BETWEEN 1 AND 3`, `source_link TEXT NOT NULL`, `is_test BOOL DEFAULT false`, `status TEXT CHECK IN ('active','disabled')`, `UNIQUE (prompt, film)` |

---

## Migration 2: `00002_battles_and_ledger.sql`

| Table | Purpose | Key Columns & Constraints |
| --- | --- | --- |
| `match_invites` | Private 8-char invite links (10-min expiry) & rematches | `id UUID PK`, `code CHAR(8) UNIQUE NOT NULL`, `mode TEXT CHECK IN ('quiz_1v1','draft_1v1','rematch')`, `host_user_id UUID FK -> users(id)`, `host_hero_id UUID FK -> heroes(id)`, `target_user_id UUID FK -> users(id) NULL`, `source_battle_id UUID NULL`, `status TEXT CHECK IN ('pending','accepted','cancelled','expired')`, `battle_id UUID NULL`, `expires_at TIMESTAMPTZ NOT NULL` |
| `battles` | Persistent authoritative battle FSM | `id UUID PK`, `mode TEXT CHECK IN ('quiz_1v1','private_1v1','rematch','daily_solo','practice','bot')`, `is_ranked BOOL NOT NULL`, `is_bot BOOL NOT NULL DEFAULT false`, `state TEXT CHECK IN ('countdown','round_active','round_reveal','interval','climax_intro','finished','forfeited','cancelled')`, `current_round SMALLINT DEFAULT 0` (1â€“5), `total_rounds SMALLINT DEFAULT 5`, `round_started_at TIMESTAMPTZ`, `round_expires_at TIMESTAMPTZ`, `phase_ends_at TIMESTAMPTZ`, `winner_user_id UUID FK NULL`, `forfeited_by_user_id UUID FK NULL`, `finish_reason TEXT NULL` (`completed`/`tie_time`/`draw`/`forfeit`/`cancelled`), `settled_at TIMESTAMPTZ NULL`, `daily_ist_date DATE NULL`, `created_at TIMESTAMPTZ`, `finished_at TIMESTAMPTZ NULL` |
| `battle_players` | Players + **snapshotted hero at start** | `battle_id UUID FK`, `user_id UUID FK`, `side CHAR(1) CHECK IN ('A','B')`, `hero_id UUID FK -> heroes(id)` (**immutable after insert!**), `account_type_snapshot TEXT`, `score INT DEFAULT 0`, `correct_count SMALLINT DEFAULT 0`, `correct_response_ms INT DEFAULT 0`, `current_streak SMALLINT DEFAULT 0`, `disconnected_at TIMESTAMPTZ NULL`, `grace_expires_at TIMESTAMPTZ NULL`, `rematch_accepted BOOL DEFAULT false`, `PK (battle_id, user_id)`, `UNIQUE (battle_id, side)` |
| `battle_rounds` | Frozen 5 questions selected for a battle | `battle_id UUID FK`, `round_no SMALLINT CHECK BETWEEN 1 AND 5`, `question_id UUID FK -> questions(id)`, `multiplier SMALLINT NOT NULL` (`1` for R1â€“R4, `2` for R5), `started_at TIMESTAMPTZ`, `expires_at TIMESTAMPTZ`, `revealed_at TIMESTAMPTZ NULL`, `PK (battle_id, round_no)`, `UNIQUE (battle_id, question_id)` |
| `battle_answers` | Immutable single answer per player/round | `battle_id UUID FK`, `round_no SMALLINT`, `user_id UUID FK`, `chosen_option CHAR(1) CHECK IN ('A','B','C','D')`, `is_correct BOOL NOT NULL`, `response_ms INT NOT NULL`, `time_left_ms INT NOT NULL`, `base_points INT NOT NULL`, `speed_bonus INT NOT NULL`, `points_awarded INT NOT NULL`, `received_at TIMESTAMPTZ NOT NULL`, `PK (battle_id, round_no, user_id)` |
| `player_question_history` | Enables 30-day no-repeat selection | `user_id UUID FK`, `question_id UUID FK`, `seen_at TIMESTAMPTZ NOT NULL`, `PK (user_id, question_id)` (indexed on `(user_id, seen_at DESC)`) |
| `score_ledger` | **Append-only source of truth for ALL points** | `id UUID PK`, `idempotency_key TEXT UNIQUE NOT NULL`, `user_id UUID FK`, `hero_id UUID FK` (**from battle snapshot!**), `battle_id UUID FK NULL`, `source_type TEXT CHECK IN ('ranked_battle','daily_solo','studio_award','admin_adjustment')`, `points INT NOT NULL`, `correct_count SMALLINT DEFAULT 0`, `answered_count SMALLINT DEFAULT 0`, `counts_for_war BOOL NOT NULL`, `counts_for_knowledge BOOL NOT NULL`, `counts_for_player_rank BOOL NOT NULL`, `counts_for_studio_rank BOOL NOT NULL`, `ist_week_start DATE NOT NULL`, `ist_day DATE NOT NULL`, `created_at TIMESTAMPTZ NOT NULL` |
| `badges` / `user_badges` | Theatre Badges (`Interval Bang`, `Dialogue King`, `FDFS`) | `badges(code PK, label, icon)`, `user_badges(user_id FK, badge_code FK, earned_at, PK)` |
| `rivalry_weeks` | Featured weekly Fanbase War matchup | `ist_week_start DATE PK`, `hero_a_id UUID FK`, `hero_b_id UUID FK`, `ends_at TIMESTAMPTZ NOT NULL` |

> **Why `counts_for_war`, `counts_for_knowledge`, `counts_for_player_rank` flags?**
> They cleanly enforce:
> - Guest accounts â†’ `false` (only **saved** Google-linked accounts count toward Fanbase War & public rankings).
> - Practice / Bot matches â†’ no ledger row (or `false`).
> - Daily cap (10 ranked battles/day IST) & same-opponent cap (3/day IST) â†’ enforced transactionally before setting `counts_for_war = true`.
> - Studio awards â†’ `counts_for_studio_rank = true`, `counts_for_war = false`.
>
> **Append-only enforcement**: Application DB role should only `INSERT`/`SELECT` on `score_ledger` (no `UPDATE`/`DELETE`). Totals are always derived via `SUM(points)`.

---

## Migration 3: `00003_studio_and_moderation.sql`

| Table | Purpose | Key Columns & Constraints |
| --- | --- | --- |
| `studio_creations` | Shared lifecycle table for ALL 7 Studio modes | `id UUID PK`, `type TEXT CHECK IN ('dream_cast','fanbase_draft','dialogue_situation','multiverse','flop_doctor','fan_court','release_clash')`, `creator_id UUID FK -> users(id)`, `title TEXT NOT NULL`, `visibility TEXT CHECK IN ('friends','everyone')`, `status TEXT CHECK IN ('draft','awaiting_opponent','in_review','published','rejected','hidden_by_reports','closed')`, `vote_count INT DEFAULT 0`, `comment_count INT DEFAULT 0`, `report_count INT DEFAULT 0`, `opens_at TIMESTAMPTZ NULL`, `closes_at TIMESTAMPTZ NULL`, `published_at TIMESTAMPTZ NULL`, `created_at TIMESTAMPTZ NOT NULL` |
| `dream_cast_talent` | CSV-imported actors/directors/music with coin prices | `id UUID PK`, `name TEXT NOT NULL`, `role TEXT CHECK IN ('HERO','HEROINE','VILLAIN','DIRECTOR','MUSIC')`, `coin_cost SMALLINT CHECK (coin_cost > 0 AND coin_cost <= 100)`, `active BOOL DEFAULT true`, `UNIQUE (name, role)` |
| `dream_casts` | Typed Dream Cast record (â‰¤ 100 coins) | `creation_id UUID PK FK -> studio_creations(id)`, `film_title TEXT NOT NULL`, `total_coins SMALLINT CHECK (total_coins BETWEEN 1 AND 100)` |
| `dream_cast_picks` | Normalized selected cast/crew rows | `creation_id UUID FK -> dream_casts(creation_id)`, `role TEXT`, `talent_id UUID FK -> dream_cast_talent(id)`, `coin_cost_snapshot SMALLINT`, `PK (creation_id, role)` |
| `draft_rooms` | Live 1v1 Fanbase Draft (A-B-B-A) | `id UUID PK`, `creation_id UUID NULL FK -> studio_creations(id)`, `player_a_id UUID FK`, `player_b_id UUID FK`, `state TEXT CHECK IN ('waiting','picking','ready','closed','cancelled')`, `turn_index SMALLINT DEFAULT 0` (0â€“7), `turn_expires_at TIMESTAMPTZ`, `film_a_title TEXT`, `film_b_title TEXT`, `created_at TIMESTAMPTZ` |
| `draft_picks` | Locked unique talent picks per room | `room_id UUID FK`, `pick_order SMALLINT CHECK BETWEEN 0 AND 7`, `user_id UUID FK`, `role TEXT CHECK IN ('HERO','VILLAIN','DIRECTOR','MUSIC')`, `talent_id UUID FK -> dream_cast_talent(id)`, `auto_picked BOOL DEFAULT false`, `picked_at TIMESTAMPTZ`, `PK (room_id, pick_order)`, `UNIQUE (room_id, talent_id)`, `UNIQUE (room_id, user_id, role)` |
| `dialogue_situations` | Typed Dialogue Factory prompt (â‰¤ 90 chars) | `creation_id UUID PK FK`, `prompt_text TEXT CHECK (char_length(prompt_text) BETWEEN 1 AND 90)` |
| `dialogue_entries` | â‰¤ 80-char punchlines per situation | `id UUID PK`, `situation_id UUID FK -> dialogue_situations(creation_id)`, `author_id UUID FK`, `punch_text TEXT CHECK (char_length(punch_text) BETWEEN 1 AND 80)`, `status TEXT CHECK IN ('in_review','published','rejected','hidden_by_reports')`, `vote_count INT DEFAULT 0`, `UNIQUE (situation_id, author_id)` |
| `dialogue_pairs` | Two entries paired for blind A/B vote | `id UUID PK`, `situation_id UUID FK`, `entry_a_id UUID FK`, `entry_b_id UUID FK`, `CHECK (entry_a_id <> entry_b_id)` |
| `multiverse_polls` | Updated to match `13a`: 2â€“3 actor option poll | `creation_id UUID PK FK`, `film_prompt TEXT NOT NULL`, `role_to_swap TEXT CHECK IN ('HERO','VILLAIN','HEROINE','DIRECTOR')`, `option_1 TEXT NOT NULL`, `option_2 TEXT NOT NULL`, `option_3 TEXT NULL`, `defense_line TEXT NULL CHECK (char_length(defense_line) <= 80)` |
| `flop_doctor_cases` | Bombed-film script fix case (â‰¤ 120 chars problem) | `creation_id UUID PK FK`, `film_title TEXT NOT NULL`, `problem_text TEXT CHECK (char_length(problem_text) BETWEEN 1 AND 120)` |
| `flop_doctor_fixes` | Categorized fixes rated `HIT`/`AVG`/`FLOP` | `id UUID PK`, `case_id UUID FK -> flop_doctor_cases(creation_id)`, `author_id UUID FK`, `part TEXT CHECK IN ('SECOND_HALF','CLIMAX','VILLAIN','SONGS')`, `fix_text TEXT CHECK (char_length(fix_text) BETWEEN 1 AND 120)`, `status TEXT`, `hit_count INT DEFAULT 0`, `avg_count INT DEFAULT 0`, `flop_count INT DEFAULT 0` |
| `fan_court_cases` | Two-side debate (open 48 hours) | `creation_id UUID PK FK`, `case_number BIGSERIAL UNIQUE`, `question TEXT NOT NULL`, `side_a_label TEXT NOT NULL`, `side_b_label TEXT NOT NULL`, `side_a_argument TEXT NULL`, `side_b_argument TEXT NULL`, `side_a_lawyer_id UUID FK NULL`, `side_b_lawyer_id UUID FK NULL`, `verdict TEXT NULL CHECK IN ('SIDE_A','SIDE_B','TIE')` |
| `release_clashes` | Two Dream Casts (Fri 18:00â€“Sun 23:59 IST) | `creation_id UUID PK FK`, `film_a_id UUID FK -> dream_casts(creation_id)`, `film_b_id UUID FK -> dream_casts(creation_id)`, `opponent_user_id UUID FK NULL`, `is_featured BOOL DEFAULT false`, `opponent_status TEXT CHECK IN ('accepted','pending','declined')`, `winner_side CHAR(1) NULL CHECK IN ('A','B','T')`, `CHECK (film_a_id <> film_b_id)` |
| `community_votes` | Shared unique vote table across ALL modes | `id UUID PK`, `target_type TEXT CHECK IN ('creation','dialogue_pair','flop_fix')`, `target_id UUID NOT NULL`, `user_id UUID FK -> users(id)`, `choice TEXT NOT NULL`, `created_at TIMESTAMPTZ NOT NULL`, `UNIQUE (target_type, target_id, user_id)` |
| `one_tap_comments` | Fixed Tenglish chip comments only | `id UUID PK`, `creation_id UUID FK -> studio_creations(id)`, `user_id UUID FK`, `chip_key TEXT CHECK IN ('fdfs','producer_pareshan','trailer_when','ticket_save','budget_who')`, `created_at TIMESTAMPTZ NOT NULL` |
| `moderation_reports` | 3 unique reports auto-hide creation | `id UUID PK`, `reporter_id UUID FK`, `target_type TEXT`, `target_id UUID`, `reason TEXT CHECK IN ('abuse','personal_life','family','caste_region','spam','other')`, `notes TEXT NULL`, `status TEXT CHECK IN ('open','actioned','dismissed')`, `resolved_by UUID FK NULL`, `resolved_at TIMESTAMPTZ NULL`, `created_at TIMESTAMPTZ`, `UNIQUE (reporter_id, target_type, target_id)` |
| `blocklist_terms` | Server safety dictionary | `id UUID PK`, `term TEXT UNIQUE`, `category TEXT` (`abuse`/`personal`/`family`/`caste`/`region`), `match_mode TEXT CHECK IN ('word','substring','regex')`, `active BOOL DEFAULT true` |
| `moderation_actions` | Immutable audit log for admin decisions | `id UUID PK`, `admin_id UUID FK`, `target_type TEXT`, `target_id UUID`, `decision TEXT`, `reason TEXT`, `created_at TIMESTAMPTZ` |
| `notifications` | Inbox for invites, rematches, approvals | `id UUID PK`, `user_id UUID FK`, `type TEXT`, `payload JSONB`, `read_at TIMESTAMPTZ NULL`, `created_at TIMESTAMPTZ` |

---

## Key Indexes (Included in Migrations)
- `score_ledger (ist_week_start, hero_id) WHERE counts_for_war = true`
- `score_ledger (user_id, ist_day) WHERE counts_for_war = true`
- `score_ledger (hero_id) WHERE counts_for_knowledge = true`
- `battle_players (user_id, battle_id)`
- `player_question_history (user_id, seen_at DESC)`
- `studio_creations (type, status, visibility, created_at DESC)`
- `moderation_reports (target_type, target_id) WHERE status = 'open'`

## Migration 4: `00004_seed_heroes_and_badges.sql`
Seeds the 10 canonical heroes (`#01` Prabhas through `#10` Ravi Teja with `#03` Allu Arjun before `#04` Ram Charan, Balakrishna oath `'Jai Balayya!'`, Prabhas chant `'Jai Mahishmati!'`) and the 3 Theatre Badges (`interval_bang`, `dialogue_king`, `first_day_first_show`).
