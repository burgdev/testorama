#!/usr/bin/env bash
# check-design-zones.sh — the zone map's machine check
# (fix-followup-misc task 2; zones.md rule 6 named this script — built
# here, the CI lane can adopt it later).
#
# THE LAW (zones.md rule 3, the orphan rule): every git-tracked file
# under web/src/ matches at least one fenced `zone` bucket of the
# design-system zone map. A file matching NO bucket is an ORPHAN —
# "no file is silently ownerless" — and fails this run, listed with the
# map's path. The FIX for an orphan is a spec update placing the file
# in a bucket of the map (the precedent: SETTINGS, REPORT-OVERVIEW),
# never an ignore list here.
#
# The glob grammar is zones.md rule 5's:
#   **  matches any depth, including none
#   *   matches within one path segment
#   !   a leading bang removes matches from its OWN bucket only (a file
#       negated out of one bucket may still be owned by another — see
#       S6's !ResultsTreeSidebar.vue, owned by SCALE)
#   #   starts a comment (inline comments are precedented in the map)
#
# Multi-bucket matches are LEGAL and expected (rule 4, sequential
# hand-over: a foundation slice's files also sit in DONE after it
# commits) — this check does NOT fail on them.
#
# Usage:  scripts/check-design-zones.sh [path/to/zones.md]
#         (or: just check-design-zones)   — ZONES_MD env works too.
# Exit:   0 = every web/src file is zoned; 1 = orphans (or a broken
#         setup — a missing map or a zero-bucket parse FAILS, never
#         reads clean: an honest error is not a green run).
set -euo pipefail

DEFAULT_ZONES_MD="openspec/changes/archive/2026-11-24-add-design-system/zones.md"
ZONES_MD="${1:-${ZONES_MD:-$DEFAULT_ZONES_MD}}"

fail() { echo "check-design-zones: $*" >&2; exit 1; }

[ -f "$ZONES_MD" ] || fail "zone map not found: $ZONES_MD (pass a path: scripts/check-design-zones.sh <zones.md>)"
git rev-parse --is-inside-work-tree >/dev/null 2>&1 || fail "not a git work tree — the check walks git-tracked web/src files"

# ── parse the fenced zone blocks ─────────────────────────────────────
# Emits one TSV line per glob: <bucket><TAB><glob> (a leading ! on the
# glob marks a negation). Fence lines are exactly ```zone <name>…;
# the bucket name is the first token (SETTINGS carries a parenthetical).
FENCE_OPEN='```zone'
FENCE_CLOSE='```'
PARSED=$(awk -v fence_open="$FENCE_OPEN" -v fence_close="$FENCE_CLOSE" '
    index($0, fence_open) == 1 {
        bucket = $0
        sub(/^```zone[ \t]+/, "", bucket)
        sub(/[ \t].*$/, "", bucket)
        if (bucket == "") bucket = "UNNAMED"
        inblock = 1
        next
    }
    index($0, fence_close) == 1 { inblock = 0; next }
    inblock {
        line = $0
        sub(/[ \t]*#.*$/, "", line)          # strip comments
        gsub(/^[ \t]+|[ \t]+$/, "", line)    # trim
        if (line == "") next
        neg = 0
        if (substr(line, 1, 1) == "!") { neg = 1; line = substr(line, 2); gsub(/^[ \t]+|[ \t]+$/, "", line) }
        if (line == "") next
        printf "%s\t%s%s\n", bucket, (neg ? "!" : ""), line
    }
' "$ZONES_MD") || fail "zone map parse failed: $ZONES_MD"

[ -n "$PARSED" ] || fail "no zone blocks parsed from $ZONES_MD — a broken parse never reads clean"

# ere_escape <glob> — backslash every ERE metacharacter, as literal
# string replacements (a sed bracket-class dance proved fragile, and
# this must be boring). Stars are NOT escaped — the two glob passes
# below own them alone.
ere_escape() {
    local e=$1
    # NB: the PATTERN side of ${var//pat/rep} is itself a glob — every
    # metacharacter there must be backslash-escaped to stay literal
    # (a bare ? would match every character and corrupt the string).
    e=${e//\\/\\\\}
    e=${e//\./\\.}
    e=${e//\[/\\[}
    e=${e//\]/\\]}
    e=${e//\^/\\^}
    e=${e//\$/\\$}
    e=${e//\(/\\(}
    e=${e//\)/\\)}
    e=${e//\{/"\\{"}
    e=${e//\}/"\\}"}
    e=${e//\?/\\?}
    e=${e//\+/\\+}
    e=${e//\|/\\|}
    printf '%s' "$e"
}

# glob_to_ere <glob> — one zones.md glob to an anchored ERE line.
# ** becomes a sentinel before * expands, or the single-star pass
# would re-match the double-star output (.* → .[^/]* — the classic
# corruption).
glob_to_ere() {
    local g
    g=$(ere_escape "$1")
    g=${g//\*\*/"$DS"}
    g=${g//\*/[^/]*}
    g=${g//$DS/.*}
    printf '^%s$\n' "$g"
}
DS=$'\x01' # the ** sentinel — never a path character

TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT

# ── one pattern file per bucket (positive + negation) ────────────────
declare -A BUCKETS=()
while IFS=$'\t' read -r bucket spec; do
    BUCKETS[$bucket]=1
    if [[ $spec == !* ]]; then
        glob_to_ere "${spec#!}" >>"$TMP/neg.$bucket"
    else
        glob_to_ere "$spec" >>"$TMP/pos.$bucket"
    fi
done <<<"$PARSED"

# ── the tracked web/src files ─────────────────────────────────────────
mapfile -t FILES < <(git ls-files -- web/src | sort -u)
[ "${#FILES[@]}" -gt 0 ] || fail "git ls-files found no web/src files — checking nothing is not a green run"
printf '%s\n' "${FILES[@]}" >"$TMP/files"

# ── owned = union over buckets of (positive matches − own negations) ─
: >"$TMP/owned"
for bucket in "${!BUCKETS[@]}"; do
    pos="$TMP/pos.$bucket"; neg="$TMP/neg.$bucket"
    [ -s "$pos" ] || continue
    if [ -s "$neg" ]; then
        grep -E -f "$pos" "$TMP/files" | grep -E -v -f "$neg" >>"$TMP/owned" || true
    else
        grep -E -f "$pos" "$TMP/files" >>"$TMP/owned" || true
    fi
done
sort -u "$TMP/owned" -o "$TMP/owned"

# ── the verdict ───────────────────────────────────────────────────────
mapfile -t ORPHANS < <(comm -23 "$TMP/files" "$TMP/owned")

if [ "${#ORPHANS[@]}" -gt 0 ]; then
    echo "check-design-zones: ${#ORPHANS[@]} orphaned web/src file(s) — matching no zone bucket:" >&2
    for f in "${ORPHANS[@]}"; do
        echo "  $f" >&2
    done
    echo "  zone map: $ZONES_MD" >&2
    echo "  the orphan rule (zones.md rule 3): no file is silently ownerless —" >&2
    echo "  place each file in a bucket by a spec update to the map (the" >&2
    echo "  SETTINGS / REPORT-OVERVIEW precedent), never an ignore list here." >&2
    exit 1
fi

echo "check-design-zones: ${#FILES[@]} web/src file(s) all zoned across ${#BUCKETS[@]} buckets of $ZONES_MD"
