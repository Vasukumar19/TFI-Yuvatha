# TFI Yuvatha — Single-Server Production Deploy Guide (HTTPS + Free/Paid Domain)

> **Do NOT deploy or spend money without explicit project-owner approval.** This guide covers the free-start path (**Oracle Cloud Always Free + DuckDNS**, \$0/mo) and works identically on any paid Ubuntu 24.04 VPS later.

## 1. Server Sizing & Firewall
- **Free start**: **Oracle Cloud Always Free** Ampere A1 (`VM.Standard.A1.Flex`, up to **2 OCPUs / 12 GB RAM**, Ubuntu 24.04 LTS) + free subdomain from [DuckDNS](https://www.duckdns.org) (e.g., `tfiyuvatha.duckdns.org`).
- **Paid upgrade later**: Any 2 vCPU / 4 GB RAM / 40 GB SSD Ubuntu 24.04 VPS (Hetzner, DigitalOcean, Lightsail) — migrate with `pg_dump` + `.env.prod`.
- **Firewall**: Allow **only** `22/tcp` (SSH key-only), `80/tcp`, and `443/tcp` in both your cloud Security List/Firewall and `ufw`. PostgreSQL and Redis are **not** published to the host.
- **DNS**: Point your domain or DuckDNS subdomain (`A` record) to the VPS public IP before starting Caddy.

## 2. Production Secrets & Environment
1. Copy `deploy/.env.prod.example` to `.env.prod` at the **repo root** (`chmod 600 .env.prod`). **Never commit `.env.prod`.**
2. Generate strong secrets:
   - `POSTGRES_PASSWORD`: `openssl rand -hex 24`
   - `METRICS_TOKEN`: `openssl rand -hex 24`
3. Set `DOMAIN=YOUR_DOMAIN` (no `https://`), `APP_ENV=production`, `COOKIE_SECURE=true`, `CORS_ALLOWED_ORIGINS=https://YOUR_DOMAIN`.
   - Backend refuses to start in `production` if `COOKIE_SECURE=false`, `DATABASE_URL` contains `change_me_local_only`, `REDIS_URL` is empty, or `CORS_ALLOWED_ORIGINS` contains `*` or `localhost`.
4. Set `GOOGLE_CLIENT_ID` and `VITE_GOOGLE_CLIENT_ID` to your Web OAuth Client ID (**no client secret is needed** for ID-token verification).
5. Set `VITE_SUPPORT_EMAIL` to your public contact email (baked into `/privacy` at frontend build time).
6. Optional: set `ALERT_WEBHOOK_URL` (Slack/Discord/ntfy webhook) for throttled JSON alerts on 5xx spikes or sweeper errors.

## 3. Google Sign-In Origins
In Google Cloud Console → Credentials → your **Web application** OAuth Client ID:
- **Authorized JavaScript origins**: add `https://YOUR_DOMAIN`.
- **Authorized redirect URIs**: leave empty (`backend/internal/auth/google.go` verifies ID tokens directly).
- Switch OAuth Consent Screen from **Testing → In production** after reviewing `/privacy`, `/terms`, and `/rules`.

## 4. First Deploy, Migrations (`00001..00012`) & Seed Data
Run from the **repo root** on the VPS:
```bash
docker compose -f deploy/docker-compose.prod.yml --env-file .env.prod build
docker compose -f deploy/docker-compose.prod.yml --env-file .env.prod up -d postgres redis

# Apply migrations 00001..00012 (using goose binary or one-off container on the compose network)
source .env.prod
DATABASE_URL="postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@127.0.0.1:5432/${POSTGRES_DB}?sslmode=disable"
# Or run goose inside a container attached to the project network:
docker run --rm --network $(docker compose -f deploy/docker-compose.prod.yml --env-file .env.prod ps -q postgres | xargs docker inspect -f '{{range $k,$v := .NetworkSettings.Networks}}{{$k}}{{end}}') \
  -v "$PWD/backend/db/migrations:/migrations:ro" alpine:3.21 sh -c \
  "apk add --no-cache curl >/dev/null && curl -fsSL https://github.com/pressly/goose/releases/download/v3.30.2/goose_linux_$(uname -m | sed 's/aarch64/arm64/') -o /tmp/goose && chmod +x /tmp/goose && /tmp/goose -dir /migrations postgres 'postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@postgres:5432/${POSTGRES_DB}?sslmode=disable' up"

# Seed the 789 approved trivia questions + 23 categories (no TEST rows, no PII)
docker compose -f deploy/docker-compose.prod.yml --env-file .env.prod exec -T postgres \
  psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -v ON_ERROR_STOP=1 < backend/db/seed/approved_questions.sql

# Start backend, frontend, and Caddy HTTPS
docker compose -f deploy/docker-compose.prod.yml --env-file .env.prod up -d backend frontend caddy

# Import talent catalog (203 rows) via one-off Go container or /admin Talent CSV import tab
```

Verify:
- `curl -fsS https://YOUR_DOMAIN/healthz`
- `curl -fsS https://YOUR_DOMAIN/readyz`
- `curl -fsS -H "X-Metrics-Token: $METRICS_TOKEN" https://YOUR_DOMAIN/api/v1/ops/metrics`
- `curl -fsS https://YOUR_DOMAIN/api/v1/question-categories` (returns 23 categories)
- Confirm `Set-Cookie: tfi_session=...; Path=/; HttpOnly; Secure; SameSite=Lax`

## 5. Promote Your Own Account to Admin
Sign in once on `https://YOUR_DOMAIN` with Google, then run on the VPS (admin role can **only** be granted in PostgreSQL):
```bash
docker compose -f deploy/docker-compose.prod.yml --env-file .env.prod exec postgres \
  psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" \
  -c "UPDATE users SET role = 'admin' WHERE handle_lower = LOWER('YOUR_HANDLE');"
```

## 6. Daily Backups & Restore Drill
1. Install `deploy/backup.cron` (`crontab -e`) to run `scripts/backup_db.sh` daily at `03:30 IST`.
2. Replicate dumps off-host (`rclone` to free Cloudflare R2 / Backblaze B2 tier) so backups survive VPS loss.
3. Monthly restore drill: `scripts/restore_db.sh backups/tfi_yuvatha_YYYYMMDD.dump tfi_restore_check` (then drop `tfi_restore_check`).

## 7. Rollback Procedure
1. **App rollback**:
   ```bash
   APP_TAG=<previous-tag> docker compose -f deploy/docker-compose.prod.yml --env-file .env.prod up -d --no-deps backend frontend
   ```
2. **Database rollback** (prefer roll-forward fixes; back up first):
   - `goose -dir backend/db/migrations postgres "$DATABASE_URL" down-to <prev-version>`, or restore with `scripts/restore_db.sh`.
3. Re-verify `/readyz`, Google Sign-In, and one live 1v1 battle after rollback.