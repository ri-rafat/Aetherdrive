#!/usr/bin/env bash
# Lightweight SQLite online backup: VACUUM INTO a gzip snapshot, 7-day retention.
# NEVER duplicates data/storage/ — see backup/README.md.
set -euo pipefail

DATA_DIR="${DATA_DIR:-./data}"
SNAP_DIR="${SNAP_DIR:-./backup/snapshots}"
RETENTION_DAYS="${RETENTION_DAYS:-7}"

DB="$DATA_DIR/aether.db"
STAMP="$(date +%Y%m%d-%H%M%S)"
TMP_SNAP="$SNAP_DIR/.aether-tmp-$STAMP.db"
OUT_SNAP="$SNAP_DIR/aether-$STAMP.db.gz"

if [ ! -f "$DB" ]; then
  echo "snapshot: no database at $DB — nothing to do"
  exit 0
fi

mkdir -p "$SNAP_DIR"

# Online backup: VACUUM INTO is safe while the server runs (WAL-aware,
# produces a compact, consistent copy). Falls back to sqlite3 .backup if
# the running SQLite build lacks VACUUM INTO.
if command -v sqlite3 >/dev/null 2>&1; then
  sqlite3 "$DB" "VACUUM INTO '$TMP_SNAP';" 2>/dev/null \
    || sqlite3 "$DB" ".backup '$TMP_SNAP'"
else
  echo "snapshot: sqlite3 CLI not found — install sqlite3 or run this on the server" >&2
  exit 1
fi

gzip -c "$TMP_SNAP" > "$OUT_SNAP"
rm -f "$TMP_SNAP"

echo "snapshot: wrote $OUT_SNAP ($(du -h "$OUT_SNAP" | cut -f1))"

# Retention: delete snapshots older than RETENTION_DAYS.
find "$SNAP_DIR" -name 'aether-*.db.gz' -mtime "+$RETENTION_DAYS" -delete -print \
  | sed 's/^/pruned: /' || true

echo "snapshot: done"
