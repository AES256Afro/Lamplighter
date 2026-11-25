#!/bin/sh
# ARTEX supervisor start script (Linux / macOS / Docker ENTRYPOINT)
#
# Usage:
#   ./start.sh                       run in the foreground (Ctrl-C to stop)
#   nohup ./start.sh >artex.log 2>&1 &   run persistently in the background
#   ./start.sh -addr :9000           extra arguments are passed through to artex as-is
#
# It does exactly one thing: run artex and, once the process exits, decide by exit code whether to relaunch it.
#
#   0      user stopped normally  -> exit the loop
#   other  crash               -> rerun after backoff (1→2→4... up to 60 seconds)
set -u

cd "$(dirname "$0")" || exit 1

# Lamplighter: the program is ./lamplighter; ./artex is the name ARTEX builds.
BIN=./lamplighter
[ -x "$BIN" ] || BIN=./artex
[ -x "$BIN" ] || { echo "[lamplighter] executable $BIN not found" >&2; exit 1; }

MAX_DELAY=60

child=0
stopping=0

# Forward stop signals to artex itself.
#
# Under Docker this is required: docker stop sends SIGTERM only to PID 1 (this script),
# never to the child. Without forwarding, artex never sees the signal and cannot shut down gracefully; after 10 seconds it gets
# hard-killed by SIGKILL and any running task is cut off mid-flight.
forward() {
	stopping=1
	if [ "$child" -ne 0 ]; then
		kill -TERM "$child" 2>/dev/null || true
	fi
}
trap forward INT TERM

delay=1
while :; do
	# Lamplighter (audit B-11): a stop that arrived during the backoff sleep ends here.
	if [ "$stopping" -eq 1 ]; then
		echo "[lamplighter] stopped"
		exit 0
	fi
	started=$(date +%s)
	"$BIN" "$@" &
	child=$!

	# A signal interrupts wait and makes it return >128. At that point the child is still shutting down gracefully;
	# wait must be called once more to get its real exit code. A child that a signal killed has already
	# exited, and its >128 code is the real one (Lamplighter, audit B-11).
	wait "$child"
	code=$?
	if [ "$code" -gt 128 ] && kill -0 "$child" 2>/dev/null; then
		wait "$child"
		code=$?
	fi
	child=0
	# A run that stayed up a minute was healthy: start the backoff over.
	if [ $(($(date +%s) - started)) -ge 60 ]; then
		delay=1
	fi

	if [ "$stopping" -eq 1 ]; then
		echo "[lamplighter] stopped"
		exit 0
	fi

	case "$code" in
		0)
			echo "[lamplighter] exited normally"
			exit 0
			;;
		*)
			echo "[lamplighter] abnormal exit (code=$code), restarting in ${delay}s" >&2
			# In the background, so a stop signal ends the sleep instead of waiting it out.
			sleep "$delay" &
			child=$!
			wait "$child" || true
			child=0
			delay=$((delay * 2))
			[ "$delay" -gt "$MAX_DELAY" ] && delay=$MAX_DELAY
			;;
	esac
done
