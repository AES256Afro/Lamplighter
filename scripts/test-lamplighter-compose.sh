#!/usr/bin/env bash
# Tests of scripts/lamplighter-compose.sh. Run from anywhere: bash scripts/test-lamplighter-compose.sh
set -euo pipefail
lib="$(cd "$(dirname "$0")" && pwd)/lamplighter-compose.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fails=0
check() { # check <name> <got> <want>
  if [ "$2" = "$3" ]; then printf 'ok    %s\n' "$1"; else printf 'FAIL  %s: got "%s", want "%s"\n' "$1" "$2" "$3"; fails=1; fi
}
# run <dir> <command...>: runs the command in dir with a clean environment and the library sourced.
run() { local dir="$1"; shift; (cd "$dir" && env -i PATH="$PATH" bash -c ". '$lib'; $*"); }

mkdir "$tmp/plain" "$tmp/overlay" "$tmp/set"
touch "$tmp/overlay/docker-compose.lamplighter.yml" "$tmp/set/docker-compose.lamplighter.yml"
# A .env only Compose can read: an unquoted value with spaces and brackets.
cat > "$tmp/overlay/.env" <<'ENV'
POSTGRES_USER=amy
POSTGRES_DB="lamp"
ARTEX_TARGET_USER_AGENT=Mozilla/5.0 (X11; Linux x86_64)
EMPTY=
ENV
echo 'COMPOSE_FILE=custom.yml' > "$tmp/set/.env"

check "value from .env" "$(run "$tmp/overlay" 'll_env POSTGRES_USER artex')" amy
check "quotes removed" "$(run "$tmp/overlay" 'll_env POSTGRES_DB artex')" lamp
check "missing key gives the default" "$(run "$tmp/overlay" 'll_env POSTGRES_PORT 5432')" 5432
check "empty value gives the default" "$(run "$tmp/overlay" 'll_env EMPTY fallback')" fallback
check "environment wins over .env" "$(run "$tmp/overlay" 'POSTGRES_USER=bo; ll_env POSTGRES_USER artex')" bo
check "no .env gives the default" "$(run "$tmp/plain" 'll_env POSTGRES_USER artex')" artex
check "overlay present: both compose files" "$(run "$tmp/overlay" 'echo "${COMPOSE_FILE:-}"')" "docker-compose.yml:docker-compose.lamplighter.yml"
check "no overlay: COMPOSE_FILE left unset" "$(run "$tmp/plain" 'echo "${COMPOSE_FILE:-unset}"')" unset
check "COMPOSE_FILE in .env is left to Compose" "$(run "$tmp/set" 'echo "${COMPOSE_FILE:-unset}"')" unset
check "COMPOSE_FILE in the environment is kept" \
  "$(cd "$tmp/overlay" && env -i PATH="$PATH" COMPOSE_FILE=mine.yml bash -c ". '$lib'; echo \"\$COMPOSE_FILE\"")" mine.yml

if [ "$fails" -ne 0 ]; then echo "lamplighter-compose tests FAILED"; exit 1; fi
echo "lamplighter-compose tests passed"
