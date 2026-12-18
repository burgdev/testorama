#!/usr/bin/env bash
# scripts/ci/pg-skip-guard.sh — the docker-gated suites never skip silently
# (openspec add-ci-pg-s3-e2e, design 5, rulings R3, R10, R12, R14). Runs after
# a Go leg's test step (`if: always()`), reads the leg's verbose log, and
# under PG_SKIP_GUARD=1 fails the leg on a docker-skip, on a missing list or
# log, or on a leg that SHOULD have started a service container and started
# none. Without the flag it prints the counts and exits 0 (a local run learns).
#
# THE EXPECTATION, COMPUTED AT RUN TIME — never a committed shard set:
#   THE GATED TESTS of a package come from its _test.go sources: the roots
#   are the functions whose body calls postgres.Run, minio.Run or
#   testcontainers.GenericContainer; a function or test is gated when its
#   body calls a gated one, to a fixed point; the gated tests are its
#   `func Test` names so reached.
#   A SWEEP OR HEAVY LEG (--packages, no --test-list) is expected when a
#   package of its own list holds a gated test.
#   A SERVER LEG (--test-list) is expected when its SLICE of the battery's
#   partition holds one: the recipe's own `go test -list` order (the file),
#   the event's slow filter (--skip-slow 1: scripts/server-slow-it.txt
#   prefixes dropped, as justfile test-server does), and the round-robin
#   (--server-shard N of --server-shards M, `for ((j = N-1; j < count; j += M))`),
#   reproduced here. A shard whose slice holds none is GREEN at zero
#   containers (on the push event today the first matrix shard is such a
#   shard); one whose slice holds a gated test and started no container is RED.
# THE SKIP RULE: a `--- SKIP` whose logged message (the lines above it under
#   -v) carries `docker/<service> unavailable` is a docker-skip — red under
#   the flag, named with its test; any other skip is reported, never fatal.
# THE VOCABULARY IS THE CONTRACT: every gated site words its skip with it.
# THE COUNT: `Creating container for image postgres:…` or the Garage image
# are service containers; the reaper's (testcontainers/ryuk) is reported and
# never counted.
#
# Usage: pg-skip-guard.sh --repo <dir> --packages <list> --log <file> [--log <file>…] \
#            [--test-list <file> --server-shard N --server-shards M --skip-slow 0|1] \
#            [--slow-manifest <file>] [--leg <name>]
#   --packages   ONE argument: the leg's packages, whitespace-separated
#                across every line (the sweep step hands the shard script's
#                one-package-a-line output), module-prefixed or bare, read at
#                run time —
#                "$(bash scripts/go-sweep-shard.sh <shard> <total>)" for a sweep
#                leg (one package a line), the heavy row, `internal/server` for
#                a server leg
#   --log        the leg's verbose log (repeatable; the server legs name the
#                battery's shard log)
#   --leg        the name printed in the summary line (default: the log's name)
# Exit: 0 green (or unflagged), 1 red under the flag, 2 on a usage error.
set -euo pipefail

REPO=.; PKGS=(); LIST=''; SHARD=0; SHARDS=0; SKIP_SLOW=0; LEG=''; LOGS=()
SLOW_MANIFEST=''
usage() { sed -n '/^Usage:/,/^Exit:/p' "$0" | sed '$d' >&2; exit 2; }
while [ $# -gt 0 ]; do
	case "$1" in
		--repo) REPO=${2:?}; shift 2 ;;
		# Every whitespace-separated word of the argument, across its lines: the
		# sweep step hands "$(bash scripts/go-sweep-shard.sh …)" — one package
		# a LINE — and a read of the first line alone would evaluate one
		# package and pass on nothing (the code review's D2).
		--packages) mapfile -t _pkg_lines <<<"${2:?}"; read -r -a PKGS <<<"${_pkg_lines[*]}"; unset _pkg_lines; shift 2 ;;
		--log) LOGS+=("${2:?}"); shift 2 ;;
		--test-list) LIST=${2:?}; shift 2 ;;
		--server-shard) SHARD=${2:?}; shift 2 ;;
		--server-shards) SHARDS=${2:?}; shift 2 ;;
		--skip-slow) SKIP_SLOW=${2:?}; shift 2 ;;
		--slow-manifest) SLOW_MANIFEST=${2:?}; shift 2 ;;
		--leg) LEG=${2:?}; shift 2 ;;
		-*|--*) usage ;;
		*) usage ;;
	esac
done
[ "${#PKGS[@]}" -gt 0 ] || usage
[ "${#LOGS[@]}" -gt 0 ] || usage
[ -f "$REPO/go.mod" ] || { echo "pg-suites: FAIL: $REPO/go.mod not found (--repo is the checkout)" >&2; exit 2; }
FLAG=${PG_SKIP_GUARD:-0}
MODULE=$(sed -n 's/^module[[:space:]]\{1,\}//p' "$REPO/go.mod" | head -1)
[ -n "$MODULE" ] || { echo "pg-suites: FAIL: no module line in $REPO/go.mod" >&2; exit 2; }
[ -n "$SLOW_MANIFEST" ] || SLOW_MANIFEST="$REPO/scripts/server-slow-it.txt"

# gated_tests <dir> — the package's `func Test` names whose body reaches a container start, to a fixed point.
gated_tests() {
	local dir=$1
	[ -d "$dir" ] || return 0
	compgen -G "$dir/*_test.go" >/dev/null || return 0 # a package without test files holds no gated test
	# A function body starts at the brace of its signature (gofmt keeps short
	# functions on one line: `func TestX(t *testing.T) { startPG(t) }`); a
	# signature that ends in a brace closes it. No apostrophe inside the
	# quoted program: one would end the shell string and mangle the rules.
	awk '
	function fname(line,    m) {
		if (match(line, /^func [A-Za-z_][A-Za-z0-9_]*\(/)) { m = substr(line, RSTART + 5, RLENGTH - 6); return m }
		if (match(line, /\) [A-Za-z_][A-Za-z0-9_]*\(/)) { m = substr(line, RSTART + 2, RLENGTH - 3); return m }
		return ""
	}
	/^func / {
		cur = fname($0)
		if (cur != "") {
			if (!(cur in seen)) { seen[cur] = 1; names[++k] = cur; body[cur] = "" }
			brace = index($0, "{"); body[cur] = body[cur] (brace ? substr($0, brace) : $0) "\n"
			inbody = ($0 !~ /\}[[:space:]]*$/)
		} else inbody = 0
		next
	}
	inbody && /^}$/ { inbody = 0; next }
	inbody { body[cur] = body[cur] $0 "\n" }
	END {
		for (i = 1; i <= k; i++) if (body[names[i]] ~ /postgres\.Run\(|minio\.Run\(|GenericContainer\(/) gated[names[i]] = 1
		changed = 1
		while (changed) {
			changed = 0
			for (i = 1; i <= k; i++) {
				f = names[i]; if (f in gated) continue
				for (j = 1; j <= k && !(f in gated); j++) {
					g = names[j]; if (g == f || !(g in gated)) continue
					if (body[f] ~ ("(^|[^A-Za-z0-9_])" g "\\(")) { gated[f] = 1; changed = 1 }
				}
			}
		}
		out = ""
		for (i = 1; i <= k; i++) if ((names[i] in gated) && names[i] ~ /^Test/) out = out (out == "" ? "" : " ") names[i]
		if (out != "") print out
	}' "$dir"/*_test.go 2>/dev/null || true
}

missing_list=0
# ── the gated tests per package, and the expectation ───────────────────────────
declare -A GATED
for p in "${PKGS[@]}"; do
	dir=${p#"$MODULE"/}; dir=${dir#./}
	g=$(gated_tests "$REPO/$dir")
	GATED[$p]=$g
	[ -n "$g" ] && echo "pg-suites: $p: gated tests ($(wc -w <<<"$g")): $g" || echo "pg-suites: $p: no gated test"
done
expected=0
if [ -n "$LIST" ]; then
	# a server leg: the slice of the battery's own partition
	[ "$SHARD" -ge 1 ] && [ "$SHARDS" -ge 1 ] || { echo "pg-suites: FAIL: --test-list needs --server-shard N (>= 1) and --server-shards M" >&2; exit 2; }
	missing_list=0
	if [ ! -s "$LIST" ]; then missing_list=1; echo "pg-suites: FAIL: the test list '$LIST' is missing or empty" >&2; else
		mapfile -t names < <(grep -E '^(Test|Fuzz|Example)' "$LIST")
		[ "${#names[@]}" -gt 0 ] || { missing_list=1; echo "pg-suites: FAIL: the test list '$LIST' names no test" >&2; }
		if [ "$SKIP_SLOW" = 1 ]; then
			mapfile -t slow < <(grep -vE '^(#|[[:space:]]*$)' "$SLOW_MANIFEST" 2>/dev/null || true)
			kept=(); for n in "${names[@]}"; do drop=0; for pre in "${slow[@]:-}"; do [ -n "$pre" ] && [[ "$n" == "$pre"* ]] && { drop=1; break; }; done; [ "$drop" = 0 ] && kept+=("$n"); done
			[ "${#kept[@]}" -gt 0 ] && names=("${kept[@]}") || names=()
			echo "pg-suites: slow filter on (${#slow[@]} prefixes): ${#names[@]} tests kept"
		else
			echo "pg-suites: slow filter off: ${#names[@]} tests"
		fi
		slice=(); for ((j = SHARD - 1; j < ${#names[@]}; j += SHARDS)); do slice+=("${names[j]}"); done
		slice_gated=()
		for n in "${slice[@]:-}"; do for p in "${PKGS[@]}"; do [[ " ${GATED[$p]} " == *" $n "* ]] && slice_gated+=("$n"); done; done
		echo "pg-suites: server shard $SHARD/$SHARDS: ${#slice[@]} tests in its slice, gated among them (${#slice_gated[@]}): ${slice_gated[*]:-none}"
		[ "${#slice_gated[@]}" -gt 0 ] && expected=1
	fi
else
	for p in "${PKGS[@]}"; do [ -n "${GATED[$p]}" ] && expected=1; done
fi

# ── the logs ───────────────────────────────────────────────────────────────────
tot_c=0; tot_d=0; tot_o=0; missing_log=0
for log in "${LOGS[@]}"; do
	leg=${LEG:-$(basename "$log")}
	if [ ! -s "$log" ]; then missing_log=1; echo "pg-suites: FAIL: the log '$log' is missing or empty" >&2; continue; fi
	read -r c d o r < <(awk '
		/Creating container for image/ { if ($0 ~ /image (postgres|dxflrs\/garage|minio)[:@]/) c++; else if ($0 ~ /testcontainers\/ryuk/) r++; next }
		/^[ \t]*(=== |--- )/ {
			if ($0 ~ /--- SKIP:/) { n++; name = $0; sub(/.*--- SKIP: /, "", name); sub(/ \(.*/, "", name)
				if (block ~ /docker\/[A-Za-z0-9_.-]+ unavailable/) { d++; msg = block; sub(/\n.*\n?$/, "", msg); print "pg-suites: docker-skip: " name ": " msg > "/dev/stderr" } else o++ }
			block = ""; next
		}
		{ block = block $0 "\n" }
		END { printf "%d %d %d %d\n", c + 0, d + 0, o + 0, r + 0 }' "$log")
	tot_c=$((tot_c + c)); tot_d=$((tot_d + d)); tot_o=$((tot_o + o))
	echo "pg-suites: $leg: service containers $c, docker-skips $d, other skips $o (reaper lines $r)"
done
leg=${LEG:-$(basename "${LOGS[0]}")}
if [ "$expected" = 1 ]; then
	echo "pg-suites: $leg: expected to start a service container; started $tot_c"
else
	echo "pg-suites: $leg: not expected to start a service container (its list holds no gated test)"
fi

# ── the verdict ────────────────────────────────────────────────────────────────
[ "$FLAG" = 1 ] || { echo "pg-suites: $leg: counts above; PG_SKIP_GUARD is not set, the verdict is the tests' alone"; exit 0; }
fail=0
[ "$missing_list" = 0 ] || { echo "pg-suites: FAIL: $leg: the test list was missing" >&2; fail=1; }
[ "$missing_log" = 0 ] || { echo "pg-suites: FAIL: $leg: a log was missing" >&2; fail=1; }
[ "$tot_d" = 0 ] || { echo "pg-suites: FAIL: $leg: $tot_d docker-skip(s) — Docker or the image was unavailable; a quiet environment never passes as green" >&2; fail=1; }
if [ "$expected" = 1 ] && [ "$tot_c" = 0 ]; then echo "pg-suites: FAIL: $leg: expected a service container and started none" >&2; fail=1; fi
[ "$fail" = 0 ] && echo "pg-suites: $leg: green" || exit 1
exit 0
