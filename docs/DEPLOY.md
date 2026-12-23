# TFI Yuvatha — Single-Server Production Deploy Guide (HTTPS + Domain)

> **Do NOT deploy or spend money without explicit project-owner approval.** This guide documents the exact single-VPS deployment using Docker Compose and Caddy (automatic Let's Encrypt HTTPS).

## 1. Server Sizing & Firewall
- **Recommended VPS**: 2 vCPU, 4 GB RAM, 40 GB SSD, Ubuntu 24.04 LTS (single host handles the Go monolith, PostgreSQL 16, Redis 7, nginx, and Caddy).
- **Firewall (`ufw`)**: allow **only** `22/tcp` (SSH key-only), `80/tcp`, and `443/tcp`. PostgreSQL and Redis are **not** published on host ports in `deploy/docker-compose.prod.yml`.
- **DNS**: point `A` (and optional `AAAA`) record for `YOUR_DOMAIN` to the VPS IP before starting Caddy.

## 2. Production Secrets & Environment
1. Copy `deploy/.env.prod.example` to `.env.prod` on the server (`chmod 600 .env.prod`).
2. Generate strong secrets:
   - `POSTGRES_PASSWORD`: 32+ random chars (`openssl rand -hex 24`)
   - `METRICS_TOKEN`: 32+ random chars (`openssl rand -hex 24`)
3. Set `DOMAIN=YOUR_DOMAIN` (no `https://`), `APP_ENV=production`, `COOKIE_SECURE=true`, `CORS_ALLOWED_ORIGINS=https://YOUR_DOMAIN`.
   - The backend **refuses to start** in `APP_ENV=production` if `COOKIE_SECURE=false`, `DATABASE_URL` contains `change_me_local_only`, `REDIS_URL` is empty, or `CORS_ALLOWED_ORIGINS` contains `*` or `localhost`.
4. Set `GOOGLE_CLIENT_ID` and `VITE_GOOGLE_CLIENT_ID` to your Web OAuth Client ID (same public ID; **no client secret is needed** for ID-token verification).
5. Set `VITE_SUPPORT_EMAIL` to the public support email rendered on `/privacy` (baked at frontend build time).
6. Optional: set `ALERT_WEBHOOK_URL` (Slack/Discord/ntfy webhook) to receive throttled JSON error alerts on 5xx spikes or sweeper failures.

## 3. Google Sign-In Origins
In Google Cloud Console → Credentials → your **Web application** OAuth Client ID:
- **Authorized JavaScript origins**: add `https://YOUR_DOMAIN` (keep `http://localhost:5173` only if testing locally).
- **Authorized redirect URIs**: leave empty (ID-token verification happens directly in `backend/internal/auth/google.go`).
- Switch OAuth Consent Screen from **Testing** to **In production** once privacy policy & terms URLs are reviewed and published (`https://YOUR_DOMAIN/privacy`, `https://YOUR_DOMAIN/terms`).

## 4. First Deploy & Migrations
```bash
docker compose -f deploy/docker-compose.prod.yml --env-file .env.prod build
docker compose -f deploy/docker-compose.prod.yml --env-file .env.prod up -d postgres redis
# Run goose migrations 00001..00011 against the internal DB (or via one-off goose container)
goose -dir backend/db/migrations postgres "$DATABASE_URL" up
# Import verified talent & trivia CSVs before opening to users
docker compose -f deploy/docker-compose.prod.yml --env-file .env.prod up -d backend frontend caddy
```
Verify:
- `curl -fsS https://YOUR_DOMAIN/healthz`
- `curl -fsS https://YOUR_DOMAIN/readyz`
- `curl -fsS -H "X-Metrics-Token: $METRICS_TOKEN" https://YOUR_DOMAIN/api/v1/ops/metrics`
- Confirm `Set-Cookie: tfi_session=...; Path=/; HttpOnly; Secure; SameSite=Lax`

## 5. Daily Backups & Restore Drill
1. Install `deploy/backup.cron` (`crontab -e`) to run `scripts/backup_db.sh` daily at `03:30 IST`.
2. Configure off-host replication (S3/B2/R2 via `rclone`) so backups survive VPS loss.
3. Monthly restore test: `scripts/restore_db.sh backups/tfi_yuvatha_YYYYMMDD.dump tfi_restore_check` (then drop `tfi_restore_check`).

## 6. Rollback Procedure
1. **App rollback** (keep the previous `APP_TAG` image locally):
   ```bash
   APP_TAG=<previous-tag> docker compose -f deploy/docker-compose.prod.yml --env-file .env.prod up -d --no-deps backend frontend
   ```
2. **Database rollback** (only if a migration caused breakage; prefer roll-forward fixes):
   - Take a fresh backup first (`scripts/backup_db.sh`).
   - Either run `goose -dir backend/db/migrations postgres "$DATABASE_URL" down-to <prev-version>` or restore the pre-deploy dump using `scripts/restore_db.sh`.
3. Re-verify `/readyz`, Google sign-in, and one live 1v1 battle after rollback.