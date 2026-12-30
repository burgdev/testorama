#!/usr/bin/env bash
# journey-shards.sh: JOURNEY FILES ON N SERVERS AND N WORLDS AT ONCE
# (openspec improve-lane-resources), the local form of ci.yaml's shards.
#
# Usage: just journey-shards <N> <file.e2e.ts>... [-- <playwright args>]
#
# Each shard has its own world (.journey/shards/<i>/, the applied snapshot
# of scripts/journey-world-seed.sh), its own port (JOURNEY_SHARD_PORT + i
# - 1; without it, a lane workspace's block from its second port, the first
# being the journey server's, and 8901 elsewhere), its own artifacts
# directory and ONE Playwright process with ONE filter. The artifacts go
# beside the logs, outside tests/journey: Playwright walks that whole tree to
# find the test files, and another shard removing its traces there ends a
# starting one with ENOENT.
#
# THE BOX. A lane shards only when the box has 8 GB available as a whole
# and no measurement lane runs; this script's own cap is 2 GB a shard: it
# lowers N to what `free -g` shows available, and says so. In a workspace
# (openspec lane-workspaces-workz) N is also no more than the ports the
# block holds from the base, and the line says so; JOURNEY_SHARD_PORT picks
# another range, then the block caps nothing.
#
# THE SPLIT. With at least N files, this script spreads whole files itself:
# largest first (by bytes, the estimate of a file's time), dealt
# round-robin, so every shard has a file. (Playwright's --shard cuts by
# cell ranges and can leave a shard with none.) With fewer files, the cells
# of a file are split (--shard=i/N --fully-parallel, still one worker per
# shard): a cell that relies on an earlier cell of its file can then red at
# a cut. JOURNEY_SHARDS_SPLIT=file|cell overrides.
#
# ONE RUN AT A TIME in a clone (.journey/shards.lock, held by this script
# and its Playwright runners, never by a server): a second run is refused
# and touches nothing. The next run first stops the servers a killed run
# left, by their recorded pid and executable.
#
# JOURNEY_SHARDS_FRESH=1 applies no snapshot: each shard seeds its own
# world (a lane with a migration or a fixture change).
#
# Evidence pairs are not shot here: the shards would share one shots
# directory and overwrite each other's manifest.
#
# The logs go to $TMPDIR/journey-shards/<run>/: one per shard, and
# summary.log, the counts of all shards added. The run fails when any
# shard fails, ends without a summary, or when no cell ran. A shard that
# Playwright had nothing to run in (exit 0, no output) is reported "no
# files" and is no failure.

set -uo pipefail

say() { echo "journey-shards: $*"; }
die() { echo "journey-shards: $*" >&2; exit 2; }

usage() {
    echo "journey-shards: usage: just journey-shards <N> <file.e2e.ts>... [-- <playwright args>]" >&2
    exit 2
}

here="$(cd "$(dirname "$0")" && pwd)"
root="$(cd "$here/.." && pwd)"
cd "$root" || exit 2

[ "$#" -ge 2 ] || usage
n=$1
shift
[[ "$n" =~ ^[1-9][0-9]*$ ]] || usage

files=()
while [ "$#" -gt 0 ] && [ "$1" != "--" ]; do
    name="${1##*/}"
    [ -f "web/tests/journey/$name" ] && [[ "$name" == *.e2e.ts ]] || die "no journey file web/tests/journey/$name"
    [ "$name" != scale.e2e.ts ] || die "scale.e2e.ts runs alone on a quiet box: just scale"
    [[ " ${files[*]-} " == *" $name "* ]] || files+=("$name")
    shift
done
[ "${#files[@]}" -gt 0 ] || usage
if [ "${1:-}" = "--" ]; then shift; fi
extra=("$@")

# ONE filter per process: a shard's files as one expression.
filter_of() {
    local f out=""
    for f in "$@"; do out="$out${out:+|}${f//./\\.}"; done
    printf '/(%s)$' "$out"
}

# The memory cap, from the "available" column of free's Mem line.
available="$(free -g | awk '/^Mem:/ { print $7 }')"
[[ "$available" =~ ^[0-9]+$ ]] || die "cannot read the available memory from free -g"
cap=$((available / 2))
[ "$cap" -ge 1 ] || cap=1
if [ "$n" -gt "$cap" ]; then
    say "lowering N from $n to $cap: ${available} GB available, about 2 GB a shard"
    n=$cap
fi

# The base: JOURNEY_SHARD_PORT, else the lane workspace's block from its
# second port (scripts/lane-port.sh reads the managed block of .env.local;
# the first port is the journey server's), else 8901. In a workspace N is
# no more than the ports the block holds from there. The script may be
# missing (a tree of an older change): then there is no block, as outside a
# workspace. block_end is empty when the base is the user's range.
port_base="${JOURNEY_SHARD_PORT:-}"
block_end=""
block_room=""
if [ -z "$port_base" ]; then
    block_first="$(bash scripts/lane-port.sh 2>/dev/null || true)"
    block_next="$(bash scripts/lane-port.sh --next 2>/dev/null || true)"
    block_end="$(bash scripts/lane-port.sh --end 2>/dev/null || true)"
    if [ -n "$block_first" ]; then
        block_room=$((block_end - block_next + 1))
        if [ -z "$block_next" ] || [ "$block_room" -lt 1 ]; then
            die "this workspace's block holds no port for a shard (PORT=$block_first, PORT_END=${block_end:-$block_first}): JOURNEY_SHARD_PORT picks another range"
        fi
        port_base=$block_next
    else
        port_base=8901
    fi
fi
if [ -n "$block_room" ] && [ "$n" -gt "$block_room" ]; then
    say "lowering N from $n to $block_room: the workspace's block holds $block_room ports from $port_base to $block_end"
    n=$block_room
fi

split="${JOURNEY_SHARDS_SPLIT:-}"
if [ -z "$split" ]; then
    if [ "${#files[@]}" -ge "$n" ]; then split=file; else split=cell; fi
fi
[ "$split" = file ] || [ "$split" = cell ] || die "JOURNEY_SHARDS_SPLIT is file or cell, not '$split'"

# lists[i-1] holds shard i's files.
lists=()
if [ "$split" = file ]; then
    if [ "${#files[@]}" -lt "$n" ]; then
        say "lowering N from $n to ${#files[@]}: whole files, at least one on every shard"
        n=${#files[@]}
    fi
    k=0
    while read -r _ name; do
        lists[k % n]="${lists[k % n]:-}${lists[k % n]:+ }$name"
        k=$((k + 1))
    done < <(for f in "${files[@]}"; do echo "$(wc -c <"web/tests/journey/$f") $f"; done | LC_ALL=C sort -k1,1nr -k2)
else
    for ((k = 0; k < n; k++)); do lists[k]="${files[*]}"; done
fi

holder_of() { ss -tlnp 2>/dev/null | grep ":$1 " | grep -oP 'pid=\K[0-9]+' | head -n 1 || true; }

# the stop by the recorded pid; the record goes only with its process
stop_shard() {
    bash scripts/stop-recorded-pid.sh "$1/serve.pid" "$root/$1/testorama" serve
    if [ -f "$1/serve.pid" ] && ! kill -0 "$(cat "$1/serve.pid")" 2>/dev/null; then rm -f "$1/serve.pid"; fi
}

dirs=()
runners=()
cleanup() {
    local d p
    for p in "${runners[@]}"; do kill "$p" 2>/dev/null || true; done
    for d in "${dirs[@]}"; do stop_shard "$d" >/dev/null 2>&1 || true; done
}
trap cleanup EXIT
trap 'exit 130' INT TERM

logs="${TMPDIR:-$HOME/.tmp-ci}/journey-shards/$(date -u +%Y%m%dT%H%M%SZ)-$$"
mkdir -p "$logs" || exit 2
say "$n shard(s), split by $split, ${#files[@]} file(s); logs $logs"

# Before anything is stopped, removed or started: no other run is going.
mkdir -p .journey
exec 9>>.journey/shards.lock || exit 2
flock -n 9 || die "a shard run is already going in this clone (.journey/shards.lock is held): wait for it to end"
# What is left is a killed run's: stop its servers, then look at the ports.
for d in .journey/shards/*/; do
    d="${d%/}"
    if [ -f "$d/serve.pid" ]; then stop_shard "$d"; fi
done

for i in $(seq 1 "$n"); do
    port=$((port_base + i - 1))
    holder="$(holder_of "$port")"
    [ -z "$holder" ] || die "port $port is held by pid $holder (JOURNEY_SHARD_PORT picks another range)"
done

t0=$(date +%s)
for i in $(seq 1 "$n"); do
    port=$((port_base + i - 1))
    dir=".journey/shards/$i"
    # this shard's own scratch, made anew each run
    rm -rf "$dir"
    mkdir -p "$dir"
    if [ "${JOURNEY_SHARDS_FRESH:-}" != 1 ]; then
        JOURNEY_DIR="$dir" bash scripts/journey-world-seed.sh apply "$root" || exit 2
    fi
    dirs+=("$dir")
    if ! JOURNEY_DIR="$dir" JOURNEY_PORT="$port" just _journey-serve >"$logs/shard-$i.serve.log" 2>&1 </dev/null 9>&-; then
        tail -n 20 "$logs/shard-$i.serve.log" >&2
        die "shard $i: the server did not come up (log $logs/shard-$i.serve.log)"
    fi
    holder="$(holder_of "$port")"
    [ -n "$holder" ] && [ "$holder" = "$(cat "$dir/serve.pid" 2>/dev/null)" ] ||
        die "shard $i: port $port is not held by this shard's server (holder: ${holder:-none})"
    say "shard $i: its own server (pid $holder) on port $port, world $dir"
done
t1=$(date +%s)
say "$n server(s) ready in $((t1 - t0))s"

# a symlinked node_modules is another tree's install: run on it, never
# install through it (as the journey recipe does)
if [ ! -L web/node_modules ]; then (cd web && pnpm install --frozen-lockfile) || exit 2; fi

for i in $(seq 1 "$n"); do
    port=$((port_base + i - 1))
    read -ra mine <<<"${lists[i - 1]}"
    split_args=()
    if [ "$split" = cell ]; then split_args=("--shard=$i/$n" --fully-parallel); fi
    say "shard $i runs: ${mine[*]}"
    (
        cd web || exit 2
        export TOR_JOURNEY_BASE="http://127.0.0.1:$port" TOR_JOURNEY_DIR=".journey/shards/$i"
        exec pnpm --config.verify-deps-before-run=false exec playwright test -c tests/journey/playwright.config.ts \
            --pass-with-no-tests "${split_args[@]}" "--output=$logs/artifacts-$i" "${extra[@]}" "$(filter_of "${mine[@]}")"
    ) >"$logs/shard-$i.log" 2>&1 </dev/null &
    runners+=("$!")
done

codes=()
for i in $(seq 1 "$n"); do
    wait "${runners[$((i - 1))]}"
    codes+=("$?")
done
runners=()
t2=$(date +%s)

# count <log> <word>: the figure of Playwright's closing line, 0 without one.
count() { sed -n "s/^  \([0-9][0-9]*\) $2\( (.*)\)\{0,1\}\$/\1/p" "$1" | tail -n 1 | grep . || echo 0; }

summarise() {
    local i word c log ran total failed=0 line
    local -a words=(passed failed flaky skipped "did not run" interrupted)
    local -a totals=(0 0 0 0 0 0)
    for i in $(seq 1 "$n"); do
        log="$logs/shard-$i.log"
        ran=0
        line=""
        for word in "${!words[@]}"; do
            c="$(count "$log" "${words[$word]}")"
            totals[word]=$((totals[word] + c))
            ran=$((ran + c))
            if [ "$c" -gt 0 ]; then line="$line${line:+, }$c ${words[$word]}"; fi
        done
        if [ "$ran" -eq 0 ]; then
            # Playwright with nothing to run ends 0 and prints nothing; a
            # shard that died says something or ends non-zero.
            if [ "${codes[$((i - 1))]}" -eq 0 ] && ! grep -q '[^[:space:]]' "$log"; then
                line="no files: nothing to run"
            else
                line="NO SUMMARY (see $log)"
                failed=1
            fi
        fi
        if [ "${codes[$((i - 1))]}" -ne 0 ]; then failed=1; fi
        echo "shard $i/$n: exit ${codes[$((i - 1))]}: $line [${lists[i - 1]}]"
        # the cells Playwright names under its failed, flaky and unrun counts
        sed -n '/^  [0-9][0-9]* \(failed\|flaky\|interrupted\)$/,/^  [0-9][0-9]* \(skipped\|passed\|did not run\)/{/^    /p}' "$log"
    done
    total=""
    for word in "${!words[@]}"; do
        if [ "${totals[$word]}" -gt 0 ]; then total="$total${total:+, }${totals[$word]} ${words[$word]}"; fi
    done
    echo "all $n shard(s): ${total:-no cell ran}"
    echo "wall: $((t1 - t0))s to serve, $((t2 - t1))s of cells"
    if [ "$failed" -ne 0 ] || [ -z "$total" ]; then
        echo "journey-shards: RED"
        return 1
    fi
    echo "journey-shards: GREEN"
}

summarise >"$logs/summary.log"
verdict=$?
cat "$logs/summary.log"
say "logs $logs"
exit "$verdict"
