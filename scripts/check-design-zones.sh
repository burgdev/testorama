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
# THE WAVE RULE (add-ui-page-anatomy task 1.6; the map's anatomy section:
# "lanes of one wave share no file"): `--wave A,B,C` intersects the
# named zones' globs over the same tracked web/src files and fails on a
# file that two or more of them name, listing the file and its zones.
# The mode reads web/src globs only, so a spec under web/tests/ that
# names two lanes' files is invisible to it: those straddlers are
# assigned BY NAME in the map, and the master reads them by eye at each
# wave's opening. The orphan rule runs in every mode (a wave check
# never replaces it).
#
# Usage:  scripts/check-design-zones.sh [--wave <zone,zone,...>] [path/to/zones.md]
#         (or: just check-design-zones [--wave A1,A1b,B]; the ZONES_MD env
#         works too)
# Exit:   0 = every web/src file is zoned (and, under --wave, no file is
#         shared inside the wave); 1 = orphans or a shared file (or a
#         broken setup: a missing map or a zero-bucket parse FAILS, never
#         reads clean: an honest error is not a green run).
set -euo pipefail

DEFAULT_ZONES_MD="openspec/changes/archive/2026-11-24-add-design-system/zones.md"

fail() { echo "check-design-zones: $*" >&2; exit 1; }

# ── the arguments ────────────────────────────────────────────────────
# `--wave <zones>` (or --wave=<zones>) selects the wave mode; the one
# positional is the map; `--` ends the options.
WAVE=""
MAP_ARG=""
while [ $# -gt 0 ]; do
    case "$1" in
        --wave)
            [ $# -ge 2 ] || fail "--wave needs its zones (--wave A1,A1b,B)"
            WAVE="$2"
            shift 2
            ;;
        --wave=*)
            WAVE="${1#--wave=}"
            shift
            ;;
        --)
            shift
            ;;
        -*)
            fail "unknown option: $1 (usage: check-design-zones.sh [--wave <zone,zone,...>] [path/to/zones.md])"
            ;;
        *)
            [ -z "$MAP_ARG" ] || fail "one map path only (got $MAP_ARG and $1)"
            MAP_ARG="$1"
            shift
            ;;
    esac
done
ZONES_MD="${MAP_ARG:-${ZONES_MD:-$DEFAULT_ZONES_MD}}"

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
# Each bucket's own set is kept too (own.<bucket>): the wave rule
# intersects named zones, the orphan rule their union.
: >"$TMP/owned"
for bucket in "${!BUCKETS[@]}"; do
    pos="$TMP/pos.$bucket"; neg="$TMP/neg.$bucket"
    [ -s "$pos" ] || continue
    if [ -s "$neg" ]; then
        grep -E -f "$pos" "$TMP/files" | grep -E -v -f "$neg" >"$TMP/own.$bucket" || true
    else
        grep -E -f "$pos" "$TMP/files" >"$TMP/own.$bucket" || true
    fi
    cat "$TMP/own.$bucket" >>"$TMP/owned"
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

# ── the wave rule (--wave <zones>): lanes of one wave share no file ───
# Every named zone must be a block of the map (a typo is an honest
# error, never a clean run); a file in two or more of their own sets is
# the violation, listed with the zones that hold it.
if [ -n "$WAVE" ]; then
    IFS=',' read -r -a WAVE_ZONES <<<"$WAVE"
    [ "${#WAVE_ZONES[@]}" -gt 0 ] || fail "--wave names no zone (--wave A1,A1b,B)"
    : >"$TMP/wave.all"
    for z in "${WAVE_ZONES[@]}"; do
        [ -n "$z" ] || fail "--wave holds an empty zone name (write A1,A1b,B)"
        [ -n "${BUCKETS[$z]:-}" ] || fail "--wave: no zone block named '$z' in $ZONES_MD (its blocks: ${!BUCKETS[*]})"
        if [ -s "$TMP/own.$z" ]; then cat "$TMP/own.$z" >>"$TMP/wave.all"; fi
    done
    mapfile -t SHARED < <(sort "$TMP/wave.all" | uniq -d)
    if [ "${#SHARED[@]}" -gt 0 ]; then
        echo "check-design-zones: ${#SHARED[@]} web/src file(s) shared by the zones of wave '$WAVE': lanes of one wave share no file" >&2
        for f in "${SHARED[@]}"; do
            holders=""
            for z in "${WAVE_ZONES[@]}"; do
                if [ -s "$TMP/own.$z" ] && grep -qxF -- "$f" "$TMP/own.$z"; then holders="$holders $z"; fi
            done
            echo "  $f  (zones:$holders )" >&2
        done
        echo "  zone map: $ZONES_MD" >&2
        echo "  the wave rule (the map's anatomy section): a file two lanes of one wave both name has ONE owner, or the lanes run in sequence; it moves to one zone of the wave by a spec update to the map, never an ignore list here." >&2
        exit 1
    fi
    total=0
    if [ -s "$TMP/wave.all" ]; then total=$(sort -u "$TMP/wave.all" | wc -l); fi
    echo "check-design-zones: wave '$WAVE': no file shared ($total web/src file(s) across its ${#WAVE_ZONES[@]} zone(s))"
fi
