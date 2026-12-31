#!/usr/bin/env bash
# restore-backup.sh — verified disaster recovery for AetherDrive DB snapshots.
# Usage: bash scripts/restore-backup.sh [--force] <backup.db.gz> [data_dir]
# Defaults: data_dir = ./data
# Safety: validates gzip + SQLite header + PRAGMA integrity_check BEFORE any
# live file is touched; refuses to run under a live server unless --force.
set -uo pipefail

FORCE=0
ARGS=()
for a in "$@"; do
  case "$a" in
    --force) FORCE=1 ;;
    -h|--help)
      echo "Usage: bash scripts/restore-backup.sh [--force] <backup.db.gz> [data_dir]"
      exit 0 ;;
    *) ARGS+=("$a") ;;
  esac
done

die() { echo "ERROR: $*" >&2; exit 1; }
[ "${#ARGS[@]}" -ge 1 ] || die "usage: bash scripts/restore-backup.sh [--force] <backup.db.gz> [data_dir]"

SNAP="${ARGS[0]}"
DATA_DIR="${ARGS[1]:-./data}"
TS="$(date -u +%Y%m%d-%H%M%S)"
TMP=""

cleanup() { [ -n "$TMP" ] && rm -f "$TMP"; }
trap cleanup EXIT

[ -f "$SNAP" ] || die "backup snapshot not found: $SNAP"
[ -r "$SNAP" ] || die "backup snapshot not readable: $SNAP"

# 1. gzip integrity check
gzip -t "$SNAP" 2>/dev/null || die "gzip integrity check FAILED — snapshot is corrupt: $SNAP"

# 2. Stage + validate the snapshot BEFORE touching any live data.
mkdir -p "$DATA_DIR" || die "cannot create data dir: $DATA_DIR"
TMP="$DATA_DIR/.restore-tmp-$$.db"
rm -f "$TMP"
gzip -dc "$SNAP" > "$TMP" || die "decompression failed: $SNAP"

MAGIC="$(head -c 16 "$TMP" | tr -d '\0')"
[ "$MAGIC" = "SQLite format 3" ] || die "not a SQLite database (bad header) — live data untouched"

if command -v sqlite3 >/dev/null 2>&1; then
  INTEG="$(sqlite3 "$TMP" 'PRAGMA integrity_check;' 2>&1 | head -n1)"
else
  INTEG="$(python3 - "$TMP" <<'PY' 2>&1 | head -n1
import sqlite3, sys
try:
    con = sqlite3.connect(f"file:{sys.argv[1]}?mode=ro", uri=True)
    rows = con.execute("PRAGMA integrity_check;").fetchall()
    print("ok" if rows == [("ok",)] else "; ".join(str(r[0]) for r in rows))
except Exception as e:
    print(f"error: {e}")
PY
)"
fi
[ "$INTEG" = "ok" ] || die "SQLite PRAGMA integrity_check FAILED ($INTEG) — live data untouched"
echo "integrity: OK (SQLite format 3 + PRAGMA integrity_check = ok)"

# 3. Refuse to overwrite under a running server unless --force.
server_pid_using_dir() {
  local target rd d pid cmd cwd envf
  target="$(cd "$DATA_DIR" 2>/dev/null && pwd -P || echo "$DATA_DIR")"
  for envf in /proc/[0-9]*/environ; do
    [ -r "$envf" ] || continue
    pid="${envf#/proc/}"
    pid="${pid%/environ}"
    cmd="$(tr '\0' ' ' < "/proc/$pid/cmdline" 2>/dev/null || true)"
    case "$cmd" in *aetherdrive-server*) ;; *) continue ;; esac
    d="$(tr '\0' '\n' < "$envf" 2>/dev/null | sed -n 's/^DATA_DIR=//p' | head -n1 || true)"
    [ -n "$d" ] || d="./data"
    case "$d" in
      /*) ;;
      *) cwd="$(readlink "/proc/$pid/cwd" 2>/dev/null || echo .)"; d="$cwd/$d" ;;
    esac
    rd="$(cd "$d" 2>/dev/null && pwd -P || true)"
    if [ -n "$rd" ] && [ "$rd" = "$target" ]; then echo "$pid"; return 0; fi
  done
  return 1
}

if PID="$(server_pid_using_dir)"; then
  if [ "$FORCE" -ne 1 ]; then
    echo "ERROR: aetherdrive-server (PID $PID) is running and uses DATA_DIR=$DATA_DIR" >&2
    echo "Stop the server first, then run this restore again:" >&2
    echo "  sudo systemctl stop aetherdrive    # or: pkill -f aetherdrive-server" >&2
    exit 1
  fi
  echo "WARNING: --force used while aetherdrive-server (PID $PID) is running." >&2
fi

# 4. Automatic pre-restore safety copy + atomic swap.
LIVE="$DATA_DIR/aether.db"
if [ -f "$LIVE" ]; then
  cp -p "$LIVE" "$LIVE.pre-restore-$TS" || die "could not write pre-restore safety copy"
  echo "pre-restore copy: $LIVE.pre-restore-$TS"
fi
rm -f "$LIVE-wal" "$LIVE-shm"
mv -f "$TMP" "$LIVE" || die "atomic move failed"
TMP=""
chmod 640 "$LIVE" || die "chmod 640 failed"
echo "RESTORE OK: $LIVE replaced from $SNAP"

cat <<EOF

Next steps:
  1. Confirm data/.master.key (or AETHER_MASTER_KEY) matches the backup.
     Encrypted blobs cannot be read without the original key.
  2. Ensure $DATA_DIR/storage/ holds the matching encrypted file blobs.
  3. Start AetherDrive (e.g. systemctl start aetherdrive); migrations run on boot.
  4. Check /api/v1/health and sign in to confirm your data is back.
EOF
