#!/usr/bin/env bash
# journey-shards.sh: JOURNEY FILES ON N SERVERS AND N WORLDS AT ONCE
# (openspec improve-lane-resources), the local form of ci.yaml's shards.
#
# Usage: just journey-shards <N> <file.e2e.ts>... [-- <playwright args>]
#
# Each shard has its own world (.journey/shards/<i>/, the applied snapshot
# of scripts/journey-world-seed.sh), its own port (JOURNEY_SHARD_PORT + i
# - 1, default 8901), its own artifacts directory and ONE Playwright
# process with ONE filter and --shard=i/N. Each needs about 2 GB: N is
# lowered to what `free -g` shows available.
#
# THE SPLIT. With at least N files, whole files are spread over the shards
# (as in CI). With fewer, the cells of a file are split (--fully-parallel,
# still one worker per shard): a cell that relies on an earlier cell of its
# file can then red at a cut. JOURNEY_SHARDS_SPLIT=file|cell overrides.
#
# JOURNEY_SHARDS_FRESH=1 applies no snapshot: each shard seeds its own
# world (a lane with a migration or a fixture change).
#
# Evidence pairs are not shot here: the shards would share one shots
# directory and overwrite each other's manifest.
#
# The logs go to $TMPDIR/journey-shards/<run>/: one per shard, and
# summary.log, the counts of all shards added. The run fails when any
# shard fails, ends without a summary, or when no cell ran.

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
    files+=("$name")
    shift
done
[ "${#files[@]}" -gt 0 ] || usage
if [ "${1:-}" = "--" ]; then shift; fi
extra=("$@")

# ONE filter per process: the files as one expression.
filter=""
for f in "${files[@]}"; do filter="$filter${filter:+|}${f//./\\.}"; done
filter="/($filter)\$"

# The memory cap, from the "available" column of free's Mem line.
available="$(free -g | awk '/^Mem:/ { print $7 }')"
[[ "$available" =~ ^[0-9]+$ ]] || die "cannot read the available memory from free -g"
cap=$((available / 2))
[ "$cap" -ge 1 ] || cap=1
if [ "$n" -gt "$cap" ]; then
    say "lowering N from $n to $cap: ${available} GB available, about 2 GB a shard"
    n=$cap
fi

split="${JOURNEY_SHARDS_SPLIT:-}"
if [ -z "$split" ]; then
    if [ "${#files[@]}" -ge "$n" ]; then split=file; else split=cell; fi
fi
case "$split" in
    file) split_args=() ;;
    cell) split_args=(--fully-parallel) ;;
    *) die "JOURNEY_SHARDS_SPLIT is file or cell, not '$split'" ;;
esac

port_base="${JOURNEY_SHARD_PORT:-8901}"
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

for i in $(seq 1 "$n"); do
    port=$((port_base + i - 1))
    holder="$(holder_of "$port")"
    [ -z "$holder" ] || die "port $port is held by pid $holder (JOURNEY_SHARD_PORT picks another range)"
done

t0=$(date +%s)
for i in $(seq 1 "$n"); do
    port=$((port_base + i - 1))
    dir=".journey/shards/$i"
    # this runner's own scratch, made anew each run; a server a killed
    # run left is stopped first, by its recorded pid
    if [ -f "$dir/serve.pid" ]; then stop_shard "$dir"; fi
    rm -rf "$dir"
    mkdir -p "$dir"
    if [ "${JOURNEY_SHARDS_FRESH:-}" != 1 ]; then
        JOURNEY_DIR="$dir" bash scripts/journey-world-seed.sh apply "$root" || exit 2
    fi
    dirs+=("$dir")
    if ! JOURNEY_DIR="$dir" JOURNEY_PORT="$port" just _journey-serve >"$logs/shard-$i.serve.log" 2>&1 </dev/null; then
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
    (
        cd web || exit 2
        export TOR_JOURNEY_BASE="http://127.0.0.1:$port" TOR_JOURNEY_DIR=".journey/shards/$i"
        exec pnpm --config.verify-deps-before-run=false exec playwright test -c tests/journey/playwright.config.ts \
            "--shard=$i/$n" "${split_args[@]}" "--output=tests/journey/.artifacts/shard-$i" "${extra[@]}" "$filter"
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
        if [ "$ran" -eq 0 ]; then line="NO SUMMARY (see $log)"; failed=1; fi
        if [ "${codes[$((i - 1))]}" -ne 0 ]; then failed=1; fi
        echo "shard $i/$n: exit ${codes[$((i - 1))]}: $line"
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
