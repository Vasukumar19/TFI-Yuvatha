#!/usr/bin/env bash
set -euo pipefail
# Daily PostgreSQL custom-format backup with SHA-256 checksum & retention cleanup.
BACKUP_DIR="${BACKUP_DIR:-./backups}"
RETENTION_DAYS="${RETENTION_DAYS:-14}"
PG_CONTAINER="${PG_CONTAINER:-stitch_tfi_yuvatha_quiz_battle-postgres-1}"
PG_USER="${PG_USER:-tfi}"
PG_DB="${PG_DB:-tfi_yuvatha}"

mkdir -p "$BACKUP_DIR"
STAMP="$(date -u +%Y%m%dT%H%M%SZ)"
OUT_FILE="$BACKUP_DIR/${PG_DB}_${STAMP}.dump"

echo "Backing up $PG_DB from $PG_CONTAINER -> $OUT_FILE"
docker exec "$PG_CONTAINER" pg_dump -U "$PG_USER" -d "$PG_DB" -Fc --no-owner --no-acl > "$OUT_FILE"
sha256sum "$OUT_FILE" > "$OUT_FILE.sha256"

# Verify archive table-of-contents is readable before keeping.
docker exec -i "$PG_CONTAINER" pg_restore -l < "$OUT_FILE" > /dev/null
echo "Backup verified: $(ls -lh "$OUT_FILE" | awk '{print $5}') ($OUT_FILE)"

# Retention prune (local). Add off-host copy (e.g. rclone/aws s3 cp) before launch.
find "$BACKUP_DIR" -name "${PG_DB}_*.dump*" -mtime +"$RETENTION_DAYS" -delete