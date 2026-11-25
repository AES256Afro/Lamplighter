#!/usr/bin/env bash
# Back up everything a restore needs: the database, data/ and keys/.
#
# Usage:
#   scripts/lamplighter-backup.sh [--keep N] [--output-dir DIR]
#
#   --keep N       how many backups of each kind to keep (default 14)
#   --output-dir   where to write (default backups/, relative to the repo root)
#
# Writes three files that share one timestamp:
#   artex-db-<ts>.sql.gz           the database (ARTEX's scripts/backup.sh)
#   artex-data-<ts>.tar.gz         data/, with the traffic index as a snapshot
#   lamplighter-keys-<ts>.tar.gz   keys/: secret.key opens the stored secrets
#
# The traffic index is a SQLite database the server writes while tasks run.
# Copying its files as they change gives an archive that may not open, so the
# snapshot is taken inside the lamplighter container with SQLite's own backup call
# and the live files are left out.
#
# Restore with scripts/lamplighter-restore.sh <ts>.
# Run it as the user that can read data/ (root on Linux: the container writes it).
#
# Anyone holding the keys archive and the other two can read every stored
# secret. Copy the backups off this computer, and keep the keys archive apart
# from the rest.
set -euo pipefail
umask 077
cd "$(dirname "$0")/.."

usage() { sed -n '2,25p' "$0" | sed 's/^# \?//'; }

KEEP=14
OUTPUT_DIR="backups"
while [ $# -gt 0 ]; do
  case "$1" in
    --keep) KEEP="${2:?}"; shift 2 ;;
    --output-dir) OUTPUT_DIR="${2:?}"; shift 2 ;;
    -h|--help) usage; exit 0 ;;
    *) echo "unknown option: $1" >&2; usage >&2; exit 2 ;;
  esac
done
case "$KEEP" in (*[!0-9]*|''|0*) echo "--keep must be a positive integer" >&2; exit 2 ;; esac

# shellcheck source=scripts/lamplighter-compose.sh
. scripts/lamplighter-compose.sh

[ -d data ] || { echo "data/ not found: run this from a Lamplighter checkout that has been started" >&2; exit 1; }
[ -f keys/secret.key ] || { echo "keys/secret.key not found: without it a restored database cannot be opened" >&2; exit 1; }

# 1. The database. backup.sh names the dump by the time it runs; the other two
#    archives take the same timestamp from it.
scripts/backup.sh --keep "$KEEP" --output-dir "$OUTPUT_DIR"
DB_OUT=$(ls -1t "$OUTPUT_DIR"/artex-db-*.sql.gz | head -n 1)
TS="${DB_OUT##*/artex-db-}"
TS="${TS%.sql.gz}"

# 2. data/, with a snapshot of the traffic index.
INDEX_DIR="data/traffic/_index"
SNAPSHOT=".lamplighter-snapshot.sqlite"
cleanup() { rm -f "$INDEX_DIR/$SNAPSHOT" "$OUTPUT_DIR/.tar.err"; }
trap cleanup EXIT
if [ -f "$INDEX_DIR/index.sqlite" ]; then
  if ! docker compose exec -T lamplighter python3 - "/app/$INDEX_DIR" "$SNAPSHOT" <<'PY'
import os, sqlite3, sys
index_dir, name = sys.argv[1], sys.argv[2]
out = os.path.join(index_dir, name)
if os.path.exists(out):
    os.remove(out)
src = sqlite3.connect("file:" + os.path.join(index_dir, "index.sqlite") + "?mode=ro", uri=True)
dst = sqlite3.connect(out)
with dst:
    src.backup(dst)
dst.close()
src.close()
os.chmod(out, 0o600)
PY
  then
    echo "the traffic index snapshot failed (is the lamplighter container running?)" >&2
    exit 1
  fi
fi

DATA_OUT="$OUTPUT_DIR/artex-data-$TS.tar.gz"
rc=0
tar -czf "$DATA_OUT" \
  --exclude "$INDEX_DIR/index.sqlite" \
  --exclude "$INDEX_DIR/index.sqlite-wal" \
  --exclude "$INDEX_DIR/index.sqlite-shm" \
  data 2>"$OUTPUT_DIR/.tar.err" || rc=$?
# GNU tar exits 1 when a file changed or went away while it was read: a task
# was writing its own files. The archive is complete apart from that file's
# newest bytes. Anything else is a failed archive.
if [ "$rc" -ne 0 ]; then
  if [ "$rc" -eq 1 ] && ! grep -Ev 'file changed as we read it|[Ff]ile removed before we read it' "$OUTPUT_DIR/.tar.err" | grep -q .; then
    echo "note: $(wc -l < "$OUTPUT_DIR/.tar.err" | tr -d ' ') file(s) changed while they were archived (a task was running)" >&2
  else
    rm -f "$DATA_OUT"
    echo "data archive failed (run as root on Linux so container-written files are readable):" >&2
    head -n 5 "$OUTPUT_DIR/.tar.err" >&2
    exit 1
  fi
fi
echo "wrote $DATA_OUT ($(du -h "$DATA_OUT" | cut -f1))"

# 3. keys/.
KEYS_OUT="$OUTPUT_DIR/lamplighter-keys-$TS.tar.gz"
tar -czf "$KEYS_OUT" keys
echo "wrote $KEYS_OUT"

prune() {
  # shellcheck disable=SC2012,SC2086
  ls -1t "$OUTPUT_DIR"/$1 2>/dev/null | tail -n +$((KEEP + 1)) | while IFS= read -r old; do
    echo "pruning $old"
    rm -f "$old"
  done
}
prune 'artex-data-*.tar.gz'
prune 'lamplighter-keys-*.tar.gz'
echo "backup $TS complete: restore it with scripts/lamplighter-restore.sh $TS"
echo "copy $OUTPUT_DIR/ off this computer, and keep the keys archive apart from the rest"
