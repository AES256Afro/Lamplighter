#!/usr/bin/env bash
# Move a Docker install made with ARTEX's names to Lamplighter's.
#
# Usage:
#   scripts/lamplighter-rename.sh [--yes] [--no-build] [--backup-dir DIR]
#
#   --yes          do not ask for confirmation
#   --no-build     start lamplighter:local as it is, without rebuilding it
#   --backup-dir   where the backup goes (default backups/)
#
# What it does, in order:
#   1. stops the old app container (service artex); PostgreSQL keeps running;
#   2. backs up the database (pg_dump), data/ and keys/ into <backup-dir>, all
#      with one timestamp, readable only by their owner;
#   3. renames the database and its user to lamplighter in place, and sets the
#      user's password again from POSTGRES_PASSWORD;
#   4. renames the settings in .env (ARTEX_X= becomes LAMPLIGHTER_X=), sets
#      POSTGRES_USER and POSTGRES_DB to lamplighter where .env names them, and adds
#      COMPOSE_FILE=docker-compose.lamplighter.yml; the old .env is kept as
#      .env.before-rename-<time>;
#   5. removes the old app container and starts the lamplighter service, building
#      its image first (the old image does not read LAMPLIGHTER_ settings).
#
# The data volume, data/, keys/ and skills/ are not moved: the new service mounts
# the same ones. Run it from the checkout the install runs from. On Linux, run it
# as root so that the files the container wrote under data/ can be read.
set -euo pipefail
umask 077
cd "$(dirname "$0")/.."

usage() { sed -n '2,27p' "$0" | sed 's/^# \?//'; }

ASSUME_YES=0
BUILD=1
BACKUP_DIR="backups"
while [ $# -gt 0 ]; do
  case "$1" in
    --yes) ASSUME_YES=1; shift ;;
    --no-build) BUILD=0; shift ;;
    --backup-dir) BACKUP_DIR="${2:?}"; shift 2 ;;
    -h|--help) usage; exit 0 ;;
    *) echo "unknown option: $1" >&2; usage >&2; exit 2 ;;
  esac
done

# shellcheck source=scripts/lamplighter-compose.sh
. scripts/lamplighter-compose.sh
[ -f .env ] || { echo ".env not found: this script moves an existing Docker install" >&2; exit 1; }

OLD_USER=$(ll_env POSTGRES_USER artex)
OLD_DB=$(ll_env POSTGRES_DB artex)
PASSWORD=$(ll_env POSTGRES_PASSWORD "")
# Compose reads $$ in .env as one $; the app gets the password that way.
PASSWORD="${PASSWORD//\$\$/\$}"
NEW=lamplighter
[ -n "$PASSWORD" ] || { echo "POSTGRES_PASSWORD is not set in .env" >&2; exit 1; }
case "$OLD_USER$OLD_DB" in
  *[!A-Za-z0-9_]*) echo "POSTGRES_USER and POSTGRES_DB must be letters, digits and underscores" >&2; exit 1 ;;
esac
case "$PASSWORD" in
  *'$pw$'*) echo "POSTGRES_PASSWORD contains \$pw\$, which this script cannot quote; set the password by hand" >&2; exit 1 ;;
esac

project=$(docker compose config --format json 2>/dev/null | python3 -c 'import json,sys; print(json.load(sys.stdin)["name"])')
old_app=$(docker ps -aq --filter "label=com.docker.compose.project=$project" --filter "label=com.docker.compose.service=artex")
pg=$(docker ps -q --filter "label=com.docker.compose.project=$project" --filter "label=com.docker.compose.service=postgres")
[ -n "$pg" ] || { echo "the postgres container of project $project is not running; start it first (docker compose up -d postgres)" >&2; exit 1; }

psql_as() { # psql_as USER DB: SQL on stdin, inside the postgres container, over its local socket
  docker exec -i "$pg" psql -X -q -v ON_ERROR_STOP=1 -U "$1" -d "$2"
}
role_exists() { [ "$(docker exec "$pg" psql -X -Atq -U "$OLD_USER" -d postgres -c "SELECT 1 FROM pg_roles WHERE rolname='$1'" 2>/dev/null)" = 1 ]; }
db_exists() { [ "$(docker exec "$pg" psql -X -Atq -U "$OLD_USER" -d postgres -c "SELECT 1 FROM pg_database WHERE datname='$1'" 2>/dev/null)" = 1 ]; }

rename_db=1
if [ "$OLD_USER" = "$NEW" ] && [ "$OLD_DB" = "$NEW" ]; then
  rename_db=0
elif db_exists "$NEW" || role_exists "$NEW"; then
  echo "a database or user named $NEW exists already in project $project; nothing was changed" >&2
  exit 1
fi

echo "Project: $project"
echo "  app container (service artex): ${old_app:-none}"
if [ "$rename_db" -eq 1 ]; then echo "  database $OLD_DB and user $OLD_USER: renamed to $NEW"
else echo "  database and user: already $NEW"; fi
echo "  .env: ARTEX_* settings renamed to LAMPLIGHTER_*, COMPOSE_FILE added"
echo "  then: the lamplighter service starts$( [ "$BUILD" -eq 1 ] && echo ", after building lamplighter:local (this can take several minutes)")"
if [ "$ASSUME_YES" -eq 0 ]; then
  read -rp "Go ahead? (yes/no) " answer
  [ "$answer" = yes ] || { echo "nothing was changed" >&2; exit 1; }
fi

NOW=$(date -u +%Y%m%dT%H%M%SZ)

# 1. Stop the app, so the database and data/ hold still.
if [ -n "$old_app" ]; then
  docker stop "$old_app" >/dev/null
  echo "stopped the artex container"
fi

# 2. Back up.
mkdir -p "$BACKUP_DIR"
DB_OUT="$BACKUP_DIR/artex-db-$NOW.sql.gz"
docker exec "$pg" pg_dump -U "$OLD_USER" "$OLD_DB" | gzip > "$DB_OUT"
gzip -t "$DB_OUT"
tar -czf "$BACKUP_DIR/artex-data-$NOW.tar.gz" data
tar -czf "$BACKUP_DIR/lamplighter-keys-$NOW.tar.gz" keys
echo "backed up to $BACKUP_DIR (timestamp $NOW): restore with scripts/lamplighter-restore.sh $NOW"

# 3. Rename the database and its user. A session cannot rename its own user, so
#    a temporary superuser does it and is dropped afterwards.
if [ "$rename_db" -eq 1 ]; then
  tmp="${NEW}_rename_$$"
  psql_as "$OLD_USER" postgres <<SQL
CREATE ROLE "$tmp" SUPERUSER LOGIN;
SQL
  psql_as "$tmp" postgres <<SQL
SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = '$OLD_DB' AND pid <> pg_backend_pid();
ALTER DATABASE "$OLD_DB" RENAME TO "$NEW";
ALTER ROLE "$OLD_USER" RENAME TO "$NEW";
ALTER ROLE "$NEW" PASSWORD \$pw\$$PASSWORD\$pw\$;
SQL
  psql_as "$NEW" postgres <<SQL
DROP ROLE "$tmp";
SQL
  echo "renamed database $OLD_DB and user $OLD_USER to $NEW"
fi

# 4. .env.
cp -p .env ".env.before-rename-$NOW"
python3 - "$NEW" <<'PY'
import re, sys
new = sys.argv[1]
keep = {"ARTEX_IMAGE_TAG", "ARTEX_VERSION"}
lines = open(".env").read().split("\n")
out, has_compose = [], False
for line in lines:
    m = re.match(r"^(\s*)(ARTEX_[A-Z0-9_]+)(\s*=.*)$", line)
    if m and m.group(2) not in keep:
        line = m.group(1) + "LAMPLIGHTER_" + m.group(2)[len("ARTEX_"):] + m.group(3)
    m = re.match(r"^(\s*)(POSTGRES_USER|POSTGRES_DB)\s*=.*$", line)
    if m:
        line = f"{m.group(1)}{m.group(2)}={new}"
    if re.match(r"^\s*COMPOSE_FILE\s*=", line):
        has_compose = True
    out.append(line)
if not has_compose:
    out.insert(0, "COMPOSE_FILE=docker-compose.lamplighter.yml")
open(".env", "w").write("\n".join(out))
PY
echo "renamed the settings in .env (the old file is .env.before-rename-$NOW)"

# 5. Start the lamplighter service.
if [ -n "$old_app" ]; then
  docker rm "$old_app" >/dev/null
fi
unset COMPOSE_FILE
if [ "$BUILD" -eq 1 ]; then
  docker compose up -d --build --remove-orphans
else
  docker compose up -d --remove-orphans
fi
echo "done: the lamplighter service is starting (docker compose logs -f lamplighter)"
