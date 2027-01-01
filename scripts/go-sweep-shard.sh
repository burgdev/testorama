#!/usr/bin/env bash
# go-sweep-shard.sh — deterministic sharding and heavy-manifest query
# helper for the Tier-2 / Tier-3 Go race battery (openspec
# fix-ci-gates-alpha FF-R2-1).
#
# Single source of truth for partitioning the non-server Go packages
# across parallel CI runners without hardcoding package names in
# workflow YAML:
#   - Validates scripts/test-heavy.txt with the exact same guards as
#     justfile's _test-tier2 / _test-full (format, adjacent reason,
#     no duplicates, single <int>(s|m|h) ceiling > 1200s, existing
#     directory, sweep membership).
#   - Packs the remaining non-server packages across N shards using
#     deterministic Longest-Processing-Time (LPT) bin-packing weighted
#     by each package's *_test.go line count (tie-break: import path).
#     Every package in `go list ./...` (excluding internal/server and
#     scripts/test-heavy.txt) lands in EXACTLY ONE shard 1..N.
#
# Usage:
#   bash scripts/go-sweep-shard.sh <shard_index> <total_shards>
#       Print the module-prefixed packages for 1-based shard_index/total_shards.
#   SWEEP_PACKAGES="<pkg>..." (either form, space or newline separated) narrows
#       a shard to those of its packages that are named; the deal itself does
#       not move. Unset or empty, the shard is whole. A pull request's plan
#       sets it (scripts/pr-plan.sh), and the sweep step and the docker guard
#       read the same list through it.
#   bash scripts/go-sweep-shard.sh --shards-json <total_shards>
#       Print a JSON array of the shards that hold a named package.
#   bash scripts/go-sweep-shard.sh --heavy-json
#       Print a JSON array of package paths from scripts/test-heavy.txt.
#   bash scripts/go-sweep-shard.sh --heavy-ceiling <pkg>
#       Print the validated ceiling for <pkg> from scripts/test-heavy.txt
#       (exit 2 if <pkg> is not in the manifest).
set -euo pipefail
cd "$(dirname "$0")/.."

validate_heavy() {
    awk '
        BEGIN { header = 1 }
        /^#/ { if (!header) reason = ($0 !~ /^#[[:space:]]*$/); next }
        /^[[:space:]]*$/ { header = 0; reason = 0; next }
        { entry = $0; gsub(/[ \t\r]+$/, "", entry)
          if (split(entry, f, /[[:space:]]+/) != 2) { printf "go-sweep-shard: scripts/test-heavy.txt: entry \"%s\" is not <package path> <ceiling>\n", entry > "/dev/stderr"; bad = 1; header = 0; reason = 0; next }
          if (!reason) { printf "go-sweep-shard: scripts/test-heavy.txt: entry \"%s\" has no reason directly above it\n", entry > "/dev/stderr"; bad = 1 }
          if (f[1] in seen) { printf "go-sweep-shard: scripts/test-heavy.txt: entry \"%s\" is named twice\n", entry > "/dev/stderr"; bad = 1 }
          seen[f[1]] = 1
          if (f[2] !~ /^[0-9]+(s|m|h)$/) { printf "go-sweep-shard: scripts/test-heavy.txt: entry \"%s\": ceiling \"%s\" is not a single <integer><unit> (s|m|h)\n", entry, f[2] > "/dev/stderr"; bad = 1 }
          else { n = f[2]; sub(/[smh]$/, "", n); u = substr(f[2], length(f[2]), 1)
                 secs = n * (u == "s" ? 1 : (u == "m" ? 60 : 3600))
                 if (secs <= 1200) { printf "go-sweep-shard: scripts/test-heavy.txt: entry \"%s\": ceiling \"%s\" is %d s, at or under 20m (1200s)\n", entry, f[2], secs > "/dev/stderr"; bad = 1 } }
          header = 0; reason = 0; print f[1], f[2] }
        END { exit bad }' scripts/test-heavy.txt
}

module=$(go list -m)
all=$(go list ./... | grep -v '/internal/server$')
heavy=$(validate_heavy)

if [ -n "$heavy" ]; then
    while read -r pkg _; do
        [ -d "$pkg" ] || { echo "go-sweep-shard: scripts/test-heavy.txt: entry '$pkg' names no directory" >&2; exit 1; }
    done <<<"$heavy"
    paths=$(printf '%s\n' "$heavy" | awk '{print $1}')
    full=$(printf '%s\n' "$paths" | sed "s|^|$module/|")
    while IFS= read -r f; do
        grep -qxF "$f" <<<"$all" || { echo "go-sweep-shard: scripts/test-heavy.txt: entry '${f#$module/}' is not a package of the parallel sweep" >&2; exit 1; }
    done <<<"$full"
    all=$(printf '%s\n' "$all" | grep -vxF "$full")
fi

case "${1:-}" in
--heavy-json)
    python3 - "$heavy" <<'PY'
import json, sys
rows = [line.split()[0] for line in sys.argv[1].splitlines() if line.strip()]
print(json.dumps(rows, separators=(",", ":")))
PY
    exit 0
    ;;
--heavy-ceiling)
    want="${2:-}"
    if [ -z "$want" ]; then
        echo "usage: bash scripts/go-sweep-shard.sh --heavy-ceiling <pkg>" >&2
        exit 2
    fi
    got=$(printf '%s\n' "$heavy" | awk -v p="$want" '$1 == p { print $2; exit }')
    if [ -z "$got" ]; then
        echo "go-sweep-shard: '$want' is not listed in scripts/test-heavy.txt" >&2
        exit 2
    fi
    printf '%s\n' "$got"
    exit 0
    ;;
esac

if [ "$#" -ne 2 ]; then
    echo "usage: bash scripts/go-sweep-shard.sh <shard_index> <total_shards>" >&2
    exit 2
fi

idx_raw=$1
tot_raw=$2
# --shards-json is shard 0: which shards hold a named package
if [ "$idx_raw" = "--shards-json" ]; then idx_raw=0; fi
case "$idx_raw" in ''|*[!0-9]*) echo "go-sweep-shard: shard_index must be a positive integer (got '$idx_raw')" >&2; exit 2 ;; esac
case "$tot_raw" in ''|*[!0-9]*) echo "go-sweep-shard: total_shards must be a positive integer (got '$tot_raw')" >&2; exit 2 ;; esac
idx=$((10#$idx_raw))
tot=$((10#$tot_raw))
if [ "$1" = "--shards-json" ]; then lowest=0; else lowest=1; fi
if [ "$tot" -lt 1 ] || [ "$idx" -lt "$lowest" ] || [ "$idx" -gt "$tot" ]; then
    echo "go-sweep-shard: require 1 <= shard_index <= total_shards (got $idx/$tot)" >&2
    exit 2
fi

python3 - "$module" "$idx" "$tot" "$all" <<'PY'
import json, os, pathlib, sys

module = sys.argv[1]
idx = int(sys.argv[2])
tot = int(sys.argv[3])
pkgs = [line.strip() for line in sys.argv[4].splitlines() if line.strip()]

def test_loc(full_pkg: str) -> int:
    rel = full_pkg[len(module) + 1:] if full_pkg.startswith(module + "/") else "."
    d = pathlib.Path(rel)
    if not d.is_dir():
        return 0
    return sum(len(f.read_text(errors="replace").splitlines()) for f in sorted(d.glob("*_test.go")))

ordered = sorted(pkgs, key=lambda p: (-test_loc(p), p))
buckets = [[] for _ in range(tot)]
loads = [0] * tot
for p in ordered:
    k = min(range(tot), key=lambda i: (loads[i], i))
    buckets[k].append(p)
    loads[k] += test_loc(p)

want = {
    p if p == module or p.startswith(module + "/") else f"{module}/{p}"
    for p in os.environ.get("SWEEP_PACKAGES", "").split()
}


def named(bucket):
    return sorted(p for p in bucket if not want or p in want)


if idx == 0:
    print(json.dumps([i + 1 for i in range(tot) if named(buckets[i])], separators=(",", ":")))
else:
    for p in named(buckets[idx - 1]):
        print(p)
PY
