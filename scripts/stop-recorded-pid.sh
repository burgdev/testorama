#!/usr/bin/env bash
# stop-recorded-pid.sh: end the process a pidfile names, and ONLY when
# the pid is provably the caller's own (openspec add-test-strategy,
# design 6.4, RULING R11; law L2: a kill is preceded by a check that the
# process is the test's, here a recorded pid and a verified executable).
#
# Usage: scripts/stop-recorded-pid.sh <pidfile> <expected-exe> [<argv-marker>]
#        scripts/stop-recorded-pid.sh --pid <pid> <expected-exe> [<argv-marker>]
#   <pidfile>       the file the site wrote the pid into ($! at the start)
#   --pid <pid>     the second form, for a pid the caller holds without a
#                   file (a port-holder branch, which reads the pid from
#                   `ss`); the same check and the same stop
#   <expected-exe>  the executable that site starts, made absolute with
#                   readlink -m here: a server site passes its own
#                   binary, $(pwd)/<dir>/testorama; the SSE capture
#                   passes "$(readlink -f "$(command -v curl)")" (curl is
#                   installed, so -f is exact there)
#
# WHY -m AND NOT -f FOR THE EXPECTATION: `readlink -f` needs every
# component but the last to EXIST, and a fresh checkout has none of
# `.journey/`, `.demo/` or `bin/` until its recipe has run, so -f failed
# there, the script printed its usage and exited 2, and `just
# journey-clean`, `just dogfood-clean` and `just demo clean` all exited 2
# on a fresh clone (the final review's F1, a regression of c02d500f; at
# 54d967f0 the recipes exited 0). `readlink -m` only canonicalises: it
# needs no existing component, and its result is exactly what
# /proc/<pid>/exe would name the day the binary stands there (the same
# absolute, symlink-resolved path), so the comparison at the heart of the
# check is unchanged; a path that does not exist simply matches no live
# executable, and the pidfile of a site that never ran is absent anyway
# (the no-such-file line).
#   <argv-marker>   optional: a string that must appear in the pid's
#                   command line (/proc/<pid>/cmdline) once the
#                   executable matched: the watcher is the demo binary
#                   with `watch`, a server with `serve`, the SSE capture
#                   is curl with `/api/v1/events`
#
# THE CHECK is the process's EXECUTABLE, never its command line alone.
# `readlink /proc/<pid>/exe` names the file the kernel loaded, with a
# trailing " (deleted)" when the binary was rebuilt over its path (the
# recipe rebuilds .journey/testorama while a stale server of the
# previous build still runs: that server is the site's, so the suffix is
# stripped before the comparison). The command line is NOT the identity:
# the server runs as `./.journey/testorama`, a relative path that names
# no worktree, so a substring of it is true of every worktree's server
# (the old port-holder branch's grep). It is only the argv marker's
# check, and only after the executable matched.
#
# NO /proc/<pid>/cwd FALLBACK: a cwd match is true of every process
# started from the worktree root (the user's shell, an editor, go test,
# another lane's recipe), so a stale pidfile naming a reused pid would
# justify a signal, the very failure this script exists to prevent. It
# is never needed: the user's own processes have a readable executable,
# and an UNREADABLE one is another user's (whose cwd is unreadable
# too): left alone.
#
# WHAT HAPPENS ON A MATCH: TERM, a bounded wait for the pid to end (not
# a zombie: /proc/<pid>/stat's state), then KILL for a process that
# outlives the bound. Nothing else is signalled: no process group, no
# pattern, no pid the file did not name, never pid 0 or 1 (the file's
# content is read as one number, and anything else is refused).
#
# THE BOUND (law L3): 15 s. What it proves: the site's own process acted
# on the TERM. The quiet time, measured on this box (2026-11-28): the
# demo server without a client, the journey server, the dogfood server,
# the demo watcher and the SSE capture were each gone within one 0.1 s
# poll of the TERM. The one measured case that takes longer: a server
# with an open SSE stream (a browser tab on the demo, or the 300 s
# capture `just demo live` leaves running when it runs without
# `_demo-all`). Its shutdown drains the stream up to the server's OWN
# stated deadline, 10 s (internal/commands/full/serve.go: the
# context.WithTimeout around http.Server.Shutdown), then closes its
# database and exits by itself. 15 s is that deadline plus half again,
# so a draining server always finishes its own clean stop, and the
# KILL meets only a process that ignored the TERM altogether. The poll
# reads /proc, so a loaded box stretches the polling, never the
# bound's meaning.
#
# EXIT: 0 whatever was found, so a recipe with `set -e` continues to its
# port-holder check where one has one (that check gives its own
# verdict); 2 on a usage error (the pidfile, or --pid and the pid, and
# the expected executable are required; the marker is not). The line
# printed says what the file named and what was done about it.
#
# THE SITES (design 6.4, the eight; each names its own expectation):
#   justfile _demo-live, the stale watcher of a previous run:
#           .demo/agent.pid, $(pwd)/.demo/testorama, argv `watch`
#   justfile _demo-live, the watcher after its cycle: the same
#   justfile _demo-all, the SSE capture: .demo/sse.pid,
#           readlink -f "$(command -v curl)", argv `/api/v1/events`
#   justfile _demo-stop: .demo/serve.pid, $(pwd)/.demo/testorama,
#           argv `serve`; its port-holder branch passes the holder's
#           pid through --pid with the same expectation
#   justfile _demo-clean: the three above, one expectation per file
#   justfile dogfood-clean: .dogfood/serve.pid, $(pwd)/bin/testorama,
#           argv `serve`
#   justfile _journey-stop: .journey/serve.pid,
#           $(pwd)/.journey/testorama, argv `serve`; its port-holder
#           branch as _demo-stop's
#   web/scripts/demo-seed.sh, the reset mode: .demo/serve.pid,
#           $(pwd)/.demo/testorama, argv `serve`
# THE EXEMPT SITE (ruled, design 6.4): justfile `_sec-dast`'s trap. Its
# $work directory is removed and recreated at the start of the recipe,
# the pid is the $! of the recipe's own subshell, and the trap runs in
# the shell that started it, so no earlier run's pidfile can be read
# there. It stays a plain kill by design, and this is the statement.
set -u

usage() {
	echo "usage: scripts/stop-recorded-pid.sh <pidfile> <expected-exe> [<argv-marker>]" >&2
	echo "       scripts/stop-recorded-pid.sh --pid <pid> <expected-exe> [<argv-marker>]" >&2
	exit 2
}

BOUND=15 # seconds; the header says what it proves (the server's own 10 s drain deadline, plus half again)

if [ "${1:-}" = "--pid" ]; then
	[ $# -ge 3 ] && [ $# -le 4 ] || usage
	subject="pid $2 (no pidfile: a port holder)"
	who=it
	pid=$2
	expected=$(readlink -m -- "$3") || usage
	marker=${4:-}
else
	[ $# -ge 2 ] && [ $# -le 3 ] || usage
	subject="$1"
	who=""
	pidfile=$1
	expected=$(readlink -m -- "$2") || usage
	marker=${3:-}
fi

say() { echo "stop-recorded-pid: $subject: $*"; }

# /proc/<pid>/stat read with the builtin: the state is the field after
# the last ") " (the command name may hold spaces and brackets).
# Returns 1 when the pid is gone. STATE is set otherwise.
state_of() {
	local line rest
	STATE=''
	read -r line 2>/dev/null <"/proc/$1/stat" || return 1
	rest=${line##*) }
	STATE=${rest%% *}
	return 0
}

# alive: the pid exists and is not a zombie awaiting its parent's reap
alive() {
	state_of "$1" && [ "$STATE" != Z ]
}

# wait_end <pid>: polls /proc for up to BOUND seconds. WAITED gets the
# tenths it took. Returns 0 when the pid ended, 1 at the end of the bound.
wait_end() {
	WAITED=0
	while alive "$1"; do
		[ "$WAITED" -lt $((BOUND * 10)) ] || return 1
		sleep 0.1
		WAITED=$((WAITED + 1))
	done
	return 0
}

tenths() { echo "$((WAITED / 10)).$((WAITED % 10))"; }

# the command line with its NULs as blanks, cut for the message
cmdline_of() { tr '\0' ' ' <"/proc/$1/cmdline" 2>/dev/null | cut -c1-120; }

if [ -z "${pidfile:-}" ]; then
	if ! [[ "$pid" =~ ^[0-9]+$ ]] || [ "$pid" -lt 2 ]; then
		say "not a pid: nothing to stop"
		exit 0
	fi
else
	if [ ! -e "$pidfile" ]; then
		say "no such file (nothing was recorded): nothing to stop"
		exit 0
	fi
	read -r pid _ <"$pidfile" || pid=""
	if ! [[ "$pid" =~ ^[0-9]+$ ]] || [ "$pid" -lt 2 ]; then
		say "holds '${pid}', not a pid: nothing to stop"
		exit 0
	fi
	who="pid $pid"
fi

if ! alive "$pid"; then
	if state_of "$pid"; then
		say "$who already ended (a zombie awaiting its parent's reap): nothing to stop"
	else
		say "$who is gone: nothing to stop"
	fi
	exit 0
fi

exe=$(readlink "/proc/$pid/exe" 2>/dev/null) || exe=""
if [ -z "$exe" ]; then
	say "$who is alive but its executable is unreadable (another user's process): left alone"
	exit 0
fi
exe=${exe% (deleted)}
if [ "$exe" != "$expected" ]; then
	say "$who runs $exe, not $expected (a reused pid, or another run's file): left alone"
	exit 0
fi
if [ -n "$marker" ] && ! tr '\0' ' ' <"/proc/$pid/cmdline" 2>/dev/null | grep -qF -- "$marker"; then
	say "$who is $expected, but '$marker' is not in its command line ($(cmdline_of "$pid")): left alone"
	exit 0
fi

kill -TERM "$pid" 2>/dev/null || { say "$who ($expected): TERM not delivered: it ended meanwhile"; exit 0; }
if wait_end "$pid"; then
	say "$who ($expected${marker:+, argv '$marker'}): TERM sent, ended $(tenths)s later"
	exit 0
fi
kill -KILL "$pid" 2>/dev/null
if wait_end "$pid"; then
	say "$who ($expected): outlived ${BOUND}s after TERM, KILL sent, ended $(tenths)s later"
else
	say "$who ($expected): outlived ${BOUND}s after TERM and after KILL (uninterruptible, inside a system call): still alive, nothing more to do"
fi
exit 0
