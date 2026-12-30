#!/usr/bin/env bash
# lane-port.sh — THE LANE WORKSPACE'S PORT BLOCK (openspec
# lane-workspaces-workz).
#
# Usage: bash scripts/lane-port.sh [--end | --next]
#   (no flag)  the block's first port, on one line
#   --end      its last
#   --next     its second
#
# A lane workspace owns a block of ten ports that workz allocated
# (`workz sync --isolated --no-install`, run by scripts/lane-workspace.sh):
# the block is recorded in the managed block of the workspace's .env.local,
# `PORT=` and `PORT_END=` between two markers, and NOTHING ELSE is read
# here. A `PORT=` line outside the markers is a copy's or the owner's and is
# not trusted; a `PORT_<NAME>=`, `VITE_PORT=` or `SERVER_PORT=` line inside
# the block is a service's or a framework's (workz writes those for other
# repositories), not the block's first port.
#
# Outside a workspace (no .env.local, no block, no PORT in it) the script
# prints nothing, on either stream, and ends 1: the justfile's journey_port
# and scripts/journey-shards.sh take their defaults there (8891 and 8901),
# and nothing may fail for it, since just evaluates journey_port as the
# justfile loads, for EVERY recipe.
#
# The file read is the one in the tree THIS SCRIPT lives in (its directory's
# parent), whatever the working directory: a workspace's recipes run the
# workspace's own copy. The markers and the keys are workz 0.15.0's
# (src/isolation.rs, MANAGED_BEGIN and MANAGED_END): a marker is a whole
# line, compared after a trim, as workz compares it.

set -uo pipefail

usage() {
    echo "lane-port: usage: bash scripts/lane-port.sh [--end | --next]" >&2
    exit 2
}

what=first
case "${1:-}" in
    "") ;;
    --end) what=end ;;
    --next) what=next ;;
    *) usage ;;
esac
[ "$#" -le 1 ] || usage

root="$(cd "$(dirname "$0")/.." && pwd)"

# block_value <key>: the value of the block's `<key>=` line, or nothing (no
# file, no block, no such line; the last one wins, as the last line does
# under dotenv semantics).
block_value() {
    local file="$root/.env.local" line in_block=0 value=""
    [ -f "$file" ] || return 0
    while IFS= read -r line || [ -n "$line" ]; do
        line="${line#"${line%%[![:space:]]*}"}"
        line="${line%"${line##*[![:space:]]}"}"
        case "$line" in
            '# >>> workz managed — do not edit between these markers >>>') in_block=1; continue ;;
            '# <<< workz managed <<<') in_block=0; continue ;;
        esac
        if [ "$in_block" = 1 ] && [ "${line#"$1="}" != "$line" ]; then value="${line#"$1="}"; fi
    done <"$file"
    printf '%s' "$value"
}

port="$(block_value PORT)"
case "$port" in
    '' | *[!0-9]*) exit 1 ;;
esac
end="$(block_value PORT_END)"
case "$end" in
    '' | *[!0-9]*) end=$port ;;
esac

case "$what" in
    first) echo "$port" ;;
    end) echo "$end" ;;
    next)
        [ "$end" -gt "$port" ] || exit 1
        echo "$((port + 1))"
        ;;
esac
