#!/usr/bin/env bash
# Restore a backup made by scripts/lamplighter-backup.sh (or a database dump
# made by scripts/backup.sh). This REPLACES the database, and data/ and keys/
# when the backup has them.
#
# Usage:
#   scripts/lamplighter-restore.sh <timestamp|latest> [options]
#
#   --backup-dir DIR  where the backups are (default backups/)
#   --db-only         restore the database and leave data/ and keys/ alone
#   --no-start        leave the lamplighter service stopped afterwards
#   --yes             do not ask for confirmation
#
# What it does, in order:
#   1. checks that each archive of that timestamp can be read;
#   2. stops the lamplighter service (the database service keeps running);
#   3. dumps the current database to <backup-dir>/before-restore-<now>-db.sql.gz;
#   4. drops the database, creates it empty and loads the dump, stopping at
#      the first error;
#   5. moves keys/ and data/ aside as keys.before-restore-<now> and
#      data.before-restore-<now>, and unpacks the archived ones;
#   6. starts the lamplighter service.
#
# Loading a dump into a database that is already set up, as ARTEX's README
# describes, skips every table that has rows and still reports success. That
# is why step 4 starts from an empty database.
#
# Nothing moved aside is deleted. Once the restored program works, remove
# the before-restore copies yourself.
set -euo pipefail
umask 077
cd "$(dirname "$0")/.."

usage() { sed -n '2,31p' "$0" | sed 's/^# \?//'; }

TS=""
BACKUP_DIR="backups"
DB_ONLY=0
START=1
ASSUME_YES=0
while [ $# -gt 0 ]; do
  case "$1" in
    --backup-dir) BACKUP_DIR="${2:?}"; shift 2 ;;
    --db-only) DB_ONLY=1; shift ;;
    --no-start) START=0; shift ;;
    --yes) ASSUME_YES=1; shift ;;
    -h|--help) usage; exit 0 ;;
    -*) echo "unknown option: $1" >&2; usage >&2; exit 2 ;;
    *) if [ -n "$TS" ]; then echo "one timestamp only" >&2; exit 2; fi; TS="$1"; shift ;;
  esac
done
[ -n "$TS" ] || { usage >&2; exit 2; }

# shellcheck source=scripts/lamplighter-compose.sh
. scripts/lamplighter-compose.sh
PGUSER_NAME=$(ll_env POSTGRES_USER lamplighter)
PGDATABASE_NAME=$(ll_env POSTGRES_DB lamplighter)
case "$PGUSER_NAME$PGDATABASE_NAME" in
  *[!A-Za-z0-9_]*) echo "POSTGRES_USER and POSTGRES_DB must be letters, digits and underscores" >&2; exit 1 ;;
esac

if [ "$TS" = latest ]; then
  newest=$(ls -1t "$BACKUP_DIR"/artex-db-*.sql.gz 2>/dev/null | head -n 1 || true)
  [ -n "$newest" ] || { echo "no artex-db-*.sql.gz in $BACKUP_DIR" >&2; exit 1; }
  TS="${newest##*/artex-db-}"
  TS="${TS%.sql.gz}"
fi
DB_IN="$BACKUP_DIR/artex-db-$TS.sql.gz"
DATA_IN="$BACKUP_DIR/artex-data-$TS.tar.gz"
KEYS_IN="$BACKUP_DIR/lamplighter-keys-$TS.tar.gz"
[ -f "$DB_IN" ] || { echo "$DB_IN not found" >&2; exit 1; }

# 1. Read every archive through before anything is changed.
echo "checking $DB_IN"
gzip -t "$DB_IN"
HAVE_DATA=0
HAVE_KEYS=0
if [ "$DB_ONLY" -eq 0 ]; then
  if [ -f "$DATA_IN" ]; then
    echo "checking $DATA_IN"
    tar -tzf "$DATA_IN" >/dev/null
    HAVE_DATA=1
  fi
  if [ -f "$KEYS_IN" ]; then
    echo "checking $KEYS_IN"
    tar -tzf "$KEYS_IN" >/dev/null
    HAVE_KEYS=1
  fi
fi

echo
echo "About to restore backup $TS:"
echo "  database \"$PGDATABASE_NAME\": REPLACED from $DB_IN"
if [ "$HAVE_DATA" -eq 1 ]; then echo "  data/: REPLACED from $DATA_IN (the current one is moved aside)"
else echo "  data/: left as it is"; fi
if [ "$HAVE_KEYS" -eq 1 ]; then echo "  keys/: REPLACED from $KEYS_IN (the current one is moved aside)"
else
  echo "  keys/: left as it is"
  [ "$DB_ONLY" -eq 1 ] || echo "  note: no keys archive for $TS. The dump's stored secrets open only with the keys/secret.key that sealed them."
fi
if [ "$ASSUME_YES" -eq 0 ]; then
  read -rp "Type the timestamp ($TS) to go ahead: " answer
  [ "$answer" = "$TS" ] || { echo "not restored" >&2; exit 1; }
fi

psql_in() { docker compose exec -T postgres psql -X -q -v ON_ERROR_STOP=1 -U "$PGUSER_NAME" "$@"; }

# 2. Stop the program; keep the database service up.
docker compose up -d postgres
for _ in $(seq 1 30); do
  if docker compose exec -T postgres pg_isready -q -U "$PGUSER_NAME" -d postgres; then break; fi
  sleep 2
done
docker compose exec -T postgres pg_isready -q -U "$PGUSER_NAME" -d postgres \
  || { echo "the postgres service did not become ready" >&2; exit 1; }
docker compose stop lamplighter

NOW=$(date -u +%Y%m%dT%H%M%SZ)

# 3. Keep what is there now.
if psql_in -d postgres -Atc "SELECT 1 FROM pg_database WHERE datname='$PGDATABASE_NAME'" | grep -q 1; then
  SAFETY="$BACKUP_DIR/before-restore-$NOW-db.sql.gz"
  echo "dumping the current database to $SAFETY"
  docker compose exec -T postgres pg_dump -U "$PGUSER_NAME" "$PGDATABASE_NAME" | gzip > "$SAFETY"
  gzip -t "$SAFETY"
fi

# 4. An empty database, then the dump, stopping at the first error.
echo "loading $DB_IN"
psql_in -d postgres -c "DROP DATABASE IF EXISTS \"$PGDATABASE_NAME\" WITH (FORCE)"
psql_in -d postgres -c "CREATE DATABASE \"$PGDATABASE_NAME\" OWNER \"$PGUSER_NAME\""
if ! gunzip -c "$DB_IN" | psql_in -d "$PGDATABASE_NAME" >/dev/null; then
  echo "the dump did not load. The database is incomplete; the one from before is in ${SAFETY:-no safety dump}." >&2
  echo "the lamplighter service is stopped." >&2
  exit 1
fi

# 5. keys/ and data/.
if [ "$HAVE_KEYS" -eq 1 ]; then
  if [ -e keys ]; then mv keys "keys.before-restore-$NOW"; fi
  tar -xpzf "$KEYS_IN"
  echo "restored keys/"
fi
if [ "$HAVE_DATA" -eq 1 ]; then
  if [ -e data ]; then mv data "data.before-restore-$NOW"; fi
  tar -xpzf "$DATA_IN"
  # The archive carries the traffic index as a snapshot; put it where the
  # server opens it.
  if [ -f data/traffic/_index/.lamplighter-snapshot.sqlite ]; then
    mv data/traffic/_index/.lamplighter-snapshot.sqlite data/traffic/_index/index.sqlite
  fi
  echo "restored data/"
fi

# 6. Start the program.
if [ "$START" -eq 1 ]; then
  docker compose up -d lamplighter
  echo "restore of $TS complete; the lamplighter service is starting (docker compose logs -f lamplighter)"
else
  echo "restore of $TS complete; the lamplighter service is stopped (--no-start)"
fi
if [ "$HAVE_KEYS" -eq 1 ] || [ "$HAVE_DATA" -eq 1 ]; then
  echo "the previous data/ and keys/ are in *.before-restore-$NOW: remove them once the restored program works"
fi
