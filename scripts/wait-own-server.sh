#!/usr/bin/env bash
# wait-own-server.sh: "ready" means OUR server answers, not just A server
# (openspec fix-small-2026-12-28-test-infra). A healthz that answers proves a
# listener on the port; with another lane's server there, the recipe's own
# one fails to bind and ends, and the seed that follows writes into theirs.
#
# Usage: scripts/wait-own-server.sh <pidfile> <expected-exe> <port>
#   <pidfile>       the file the recipe wrote $! into
#   <expected-exe>  the binary that recipe starts
#   <port>          the server's port on 127.0.0.1
#
# THE CHECK: the pidfile's pid holds the listening socket a connection to
# 127.0.0.1:<port> reaches (read from `ss`), that pid runs <expected-exe>
# (the same identity stop-recorded-pid.sh reads, a rebuilt binary's
# " (deleted)" stripped), and /healthz answers 200. `ss` can list a
# just-bound socket before it has matched it to a pid: a listener that names
# no pid is read again for up to two seconds before the refusal. A build
# stamp would not do: two clones at one commit carry the same stamp.
#
# Nothing is signalled and nothing is written. EXIT: 0 ready; 1 refused (a
# stranger on the port, the server ended, or not ready within 15 s); 2 usage.
set -u

[ $# -eq 3 ] || {
	echo "usage: scripts/wait-own-server.sh <pidfile> <expected-exe> <port>" >&2
	exit 2
}
pidfile=$1
expected=$(readlink -m -- "$2") || exit 2
port=$3

refuse() {
	echo "wait-own-server: NOT ready on 127.0.0.1:$port: $*" >&2
	exit 1
}

command -v ss >/dev/null 2>&1 || refuse "'ss' (iproute2) is not installed, so the port's holder cannot be verified"
read -r pid _ <"$pidfile" 2>/dev/null || pid=""
[[ "$pid" =~ ^[0-9]+$ ]] || refuse "$pidfile holds no pid"

# the listeners a connection to 127.0.0.1:<port> can reach, one `ss` line each
listeners() {
	ss -Htlnp "sport = :$port" 2>/dev/null |
		awk -v p="$port" '$4 == "127.0.0.1:" p || $4 == "0.0.0.0:" p || $4 == "*:" p'
}

# who holds the port, for the message (another user's process names no pid)
holder() {
	local other
	other=$(grep -oE 'pid=[0-9]+' <<<"$1" | head -1)
	other=${other#pid=}
	if [ -z "$other" ]; then
		echo "another user's process"
	else
		echo "pid $other ($(readlink "/proc/$other/exe" 2>/dev/null || echo 'executable unreadable'), cwd $(readlink "/proc/$other/cwd" 2>/dev/null || echo unreadable))"
	fi
}

stranger="It is left alone: stop it from its own checkout, or pick another port (JOURNEY_PORT)."

unmatched=0 # reads that found a listener with no pid
for _ in $(seq 1 60); do
	found=$(listeners)
	if grep -qE "pid=$pid," <<<"$found"; then
		exe=$(readlink "/proc/$pid/exe" 2>/dev/null) || exe=""
		[ "${exe% (deleted)}" = "$expected" ] ||
			refuse "the port is held by $(holder "$found"), not $expected ($pidfile names a reused pid). $stranger"
		curl -sf --max-time 2 "http://127.0.0.1:$port/healthz" >/dev/null 2>&1 && exit 0
	elif [ -n "$found" ]; then
		# a named stranger, or still no pid after eight more reads (2 s)
		if grep -q 'pid=' <<<"$found" || [ "$unmatched" -ge 8 ]; then
			refuse "the port is held by $(holder "$found"), not by this recipe's server (pid $pid). $stranger"
		fi
		unmatched=$((unmatched + 1))
	elif ! kill -0 "$pid" 2>/dev/null; then
		refuse "this recipe's server (pid $pid) has ended and nothing listens: read its log"
	fi
	sleep 0.25
done
refuse "this recipe's server (pid $pid) did not become ready within 15 s: read its log"
