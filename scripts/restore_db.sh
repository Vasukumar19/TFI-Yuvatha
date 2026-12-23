#!/usr/bin/env bash
set -euo pipefail
DUMP_FILE="${1:?Usage: restore_db.sh <path-to-dump> [target-db]}"
TARGET_DB="${2:-tfi_restore_check}"
PG_CONTAINER="${PG_CONTAINER:-stitch_tfi_yuvatha_quiz_battle-postgres-1}"
PG_USER="${PG_USER:-tfi}"

if [ -f "${DUMP_FILE}.sha256" ]; then
  sha256sum -c "${DUMP_FILE}.sha256"
fi

echo "Recreating target DB $TARGET_DB inside $PG_CONTAINER..."
docker exec "$PG_CONTAINER" psql -U "$PG_USER" -d postgres -v ON_ERROR_STOP=1 \
  -c "DROP DATABASE IF EXISTS \"$TARGET_DB\";" \
  -c "CREATE DATABASE \"$TARGET_DB\";"

echo "Restoring $DUMP_FILE -> $TARGET_DB"
docker exec -i "$PG_CONTAINER" pg_restore -U "$PG_USER" -d "$TARGET_DB" --no-owner --no-acl --exit-on-error < "$DUMP_FILE"
docker exec "$PG_CONTAINER" psql -U "$PG_USER" -d "$TARGET_DB" -c "SELECT 'users' AS tbl, COUNT(*) FROM users UNION ALL SELECT 'dream_cast_talent', COUNT(*) FROM dream_cast_talent UNION ALL SELECT 'app_dialogues', COUNT(*) FROM app_dialogues UNION ALL SELECT 'goose_version', MAX(version_id) FROM goose_db_version;"
echo "Restore succeeded into $TARGET_DB"