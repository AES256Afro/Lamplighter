# shellcheck shell=bash
# Sourced by Lamplighter's scripts and by update.sh. Run from the repository root.
#
# ll_env KEY DEFAULT prints KEY's value from the environment, else from .env,
# else DEFAULT. It reads the one line and never sources .env: that file is
# written for Compose, and a value Compose accepts (an unquoted space, "$$")
# can be a syntax error or a different value in bash.
ll_env() {
  local key="$1" default="${2:-}" line value
  if [ -n "${!key:-}" ]; then
    printf '%s\n' "${!key}"
    return
  fi
  if [ -f .env ]; then
    line=$(grep -E "^[[:space:]]*${key}=" .env | tail -n 1 || true)
    if [ -n "$line" ]; then
      value="${line#*=}"
      value="${value%$'\r'}"
      case "$value" in
        \"*\") value="${value#\"}"; value="${value%\"}" ;;
        \'*\') value="${value#\'}"; value="${value%\'}" ;;
      esac
      if [ -n "$value" ]; then
        printf '%s\n' "$value"
        return
      fi
    fi
  fi
  printf '%s\n' "$default"
}

# Lamplighter runs from docker-compose.lamplighter.yml, which stands on its own
# (service lamplighter). ARTEX's docker-compose.yml starts plain ARTEX as service
# artex, without the tools Dockerfile.lamplighter adds. A COMPOSE_FILE already
# set, here or in .env, wins.
if [ -z "${COMPOSE_FILE:-}" ] && [ -f docker-compose.lamplighter.yml ] \
  && ! { [ -f .env ] && grep -Eq '^[[:space:]]*COMPOSE_FILE=' .env; }; then
  export COMPOSE_FILE="docker-compose.lamplighter.yml"
fi
