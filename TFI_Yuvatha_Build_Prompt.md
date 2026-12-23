# TFI Yuvatha: build prompts

How to use this: create a project folder. Put your 23 Stitch screen folders in `/prototype` and the frontend audit in `/docs/FRONTEND_AUDIT.md`. Paste Prompt 0 into your coding agent. Send the next prompt only after the current phase works when you test it yourself.

---

## Prompt 0: master brief and foundation

```
You are building TFI Yuvatha with me: a mobile-first web app where fans of
rival Telugu film heroes play 1v1 quiz battles that score points for their
hero's fanbase.

INPUTS
- /prototype: 23 static HTML screens exported from Google Stitch. They are
  the visual reference. They have no backend and contain bugs.
- /docs/FRONTEND_AUDIT.md: audit of those screens. Read it fully first.

GOAL OF VERSION 1
Nickname and hero > find a rival or invite a friend > play 5 rounds >
result > fanbase ranking updates.
Also: profile, battle history, rankings, daily 5-question solo round, and
the full Studio: Dream Cast, Fanbase Draft, Dialogue Factory, Multiverse
Casting, Flop Doctor, Fan Court and Release Clash.

STACK
- Frontend: React, TypeScript, Vite, Tailwind, React Router, TanStack Query.
- Backend: Go, Gin, one modular service (auth, users, heroes, questions,
  matchmaking, battle, scoring, rankings, studio, voting, moderation).
- Real time: WebSockets in the same Go service (coder/websocket).
- Database: PostgreSQL with pgx, sqlc and goose migrations.
- Redis: matchmaking queue, presence, invite codes, rate limits.
- Local: Docker Compose. Deploy: one server or a simple container host.
- No Kubernetes, NATS, Envoy or microservices. Keep module boundaries clean
  so the battle engine can be split out later.

GAME RULES
- Server is the only authority for identity, timers, answers, scores and
  winner. Never send the correct option before the round closes.
- 5 rounds, 15 seconds each. One answer per player per round, no changes.
- Correct = 100 + floor(25 x time_left_ms / 15000). Wrong or no answer = 0.
- Round 5 doubles the total.
- Interval screen after round 3, then round 4, then climax intro, round 5.
- Equal score: lower total response time on correct answers wins; still
  equal = draw.
- Three correct in a row shows a line only, no bonus.
- Disconnect: 15 second reconnect window, then the other player may claim
  the win. The server checks before granting it.
- Rematch needs both players to accept.
- No rival after 30 seconds: offer invite link or a practice round. Practice
  and bots are clearly labelled and give no ranking points.

ACCOUNTS AND HEROES
- No login needed to play. On first visit ask only for a nickname and hero,
  and create a guest user with a secure HttpOnly session cookie.
- "Save my progress" links the guest to Google sign-in, keeping history.
- Only saved accounts count towards the Fanbase War and public rankings.
- Rate limit guest creation and filter abusive nicknames.
- 10 heroes. A user can change hero once in 7 days.
- Each battle stores both heroes as they were at the start. Old points never
  move when someone changes hero.

RANKINGS
- Every award is a row in an append-only score_ledger. Totals come from it.
- Fanbase War: points from finished ranked battles, weekly reset Monday
  00:00 Asia/Kolkata.
- Knowledge ranking: average accuracy per hero, shown only after 200 answers.
- Player ranking: total points.
- Only a user's first 10 ranked battles each day count, and only 3 against
  the same opponent.

STUDIO RULES
- All modes share one lifecycle: create > validate > review if public >
  participate > vote > result. Shared tables for creations, votes, comments
  and reports; typed data per mode.
- Guests can vote and create for friends. Publishing to Everyone needs a
  saved account and admin approval.
- One vote per user per creation, never on your own. Hide creator names and
  vote totals until the user has voted.
- Comments are only the fixed one-tap chips.
- Studio gives no Fanbase War points; it has its own ranking.
- Dream Cast: 100 coins, prices and total checked on the server.
- Fanbase Draft: 2 players pick hero, villain, director, music in A-B-B-A
  order, 20 seconds per pick, auto-pick on timeout, no shared picks.
- Dialogue Factory: 80 characters, two entries per vote.
- Multiverse: poll with 2 or 3 actor options (change screen 13 to match 13a).
- Flop Doctor: 120 characters, rated Hit, Average or Flop.
- Fan Court: two sides, voting open 48 hours.
- Release Clash: two Dream Casts, Friday 18:00 to Sunday 23:59 IST.
- Block abuse in every text field, including options and titles. No topics
  about actors' personal lives, families, caste or region. Three reports
  hide a creation until reviewed.

FRONTEND RULES
- Match the prototype's look. Build shared components and design tokens once.
- Install Tailwind properly (no CDN). Store images in the project.
- Keep every Tenglish dialogue in one file, dialogues.ts. Do not invent new
  ones. No Telugu script.
- Fix the prototype's bugs: correct answers exposed in HTML, round 4 being
  skipped, result totals that do not add up, broken links.
- Works at 360px wide with no sideways scrolling.

QUESTIONS
- Build an import script for a CSV: question, 4 options, correct option,
  film, category, difficulty, source link.
- Do NOT invent film facts. Seed only obvious test rows marked TEST. I will
  supply verified questions.

WORKING RULES
- Work in phases. After each phase, run the tests, tell me exactly how to
  check it myself, and stop.
- Never say something works unless you ran it. List what is unfinished.
- Keep secrets in environment variables.
- If a rule is unclear or conflicts with the audit, ask me.

FIRST TASK: PHASE 0 (no feature code yet)
Write ARCHITECTURE.md, DATABASE.md, API_CONTRACT.md, WEBSOCKET_PROTOCOL.md,
GAME_RULES.md and AGENTS.md. Set up the repo, Docker Compose, migrations and
a health check. Then list any open questions and stop.
```

---

## Prompt 1: accounts and heroes

```
Build Phase 1: guest sessions, nickname, optional Google linking, hero list, hero selection
with the 7 day rule, profile. Connect the Hero Select and Profile screens to
the real API. Add tests. Stop and tell me how to check it.
```

## Prompt 2: the battle engine

```
Build Phase 2: the battle state machine in Go, with no UI yet. Question
selection (no repeats for a player for 30 days where possible), timers,
grading, scoring, winner. Test: late answer, double answer, tie, disconnect,
server restart mid battle. Stop and show the test results.
```

## Prompt 3: real-time play

```
Build Phase 3: matchmaking, invite links (8 random characters, 10 minute
expiry), WebSocket protocol, reconnect, claim win, rematch. Connect the
Matchmaking, Face-off, Quiz, Interval and Climax screens. Test with two
browser windows. Stop and tell me how to check it.
```

## Prompt 4: results and rankings

```
Build Phase 4: score ledger, result screen with answer review, share image,
Fanbase War, rankings, battle history, daily 5-question round. Make sure a
battle can never award points twice. Stop and tell me how to check it.
```

## Prompt 5: Studio, part one

```
Build Phase 5: the shared creation, voting, report and admin review system,
then Fan Court, Dialogue Factory, Flop Doctor and Multiverse Casting on top
of it. Test self-voting, double voting, friends-only access and hidden
creator names. Stop and tell me how to check it.
```

## Prompt 6: Studio, part two

```
Build Phase 6: Dream Cast, Release Clash and the live Fanbase Draft. Reuse
the Phase 5 system and the battle WebSocket service. I will supply talent
names and prices as a CSV. Stop and tell me how to check it.
```

## Prompt 7: get ready for launch

```
Build Phase 7: rate limits, abuse protection, admin pages for questions,
reports and review queue, error and empty states, logging, database backups,
deploy guide, and a k6 test of 500 simultaneous battles. Report the real
numbers and what broke first.
```
