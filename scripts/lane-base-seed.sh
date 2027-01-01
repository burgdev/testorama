#!/usr/bin/env bash
# lane-base-seed.sh — A LANE WORKSPACE STARTS FROM ITS BASE'S BUILD
# (openspec add-pr-workflow, R18), so a cell can run red at the base in the
# lane's first minute.
#
# Usage:
#   bash scripts/lane-base-seed.sh make
#       `just lane-seeds`' step, in a clean tree at the commit to store: it
#       builds the devtool (just dev-build) and the binary with the web app
#       in it (just web bundle), and stores the devtool, the binary, the web
#       bundle and its embed file under the commit's name.
#   bash scripts/lane-base-seed.sh apply <workspace>
#       At a workspace's provisioning: it copies a stored build in when no
#       path outside openspec/, _work/, docs/ and the root's *.md differs
#       between that build's commit and the workspace's HEAD. Else it copies
#       nothing, says so in one line and ends zero: the lane builds. A build
#       that is there is never replaced.
#
# The builds live under $TMPDIR/testorama-base-seed/<commit>/ (TMPDIR unset:
# ~/.tmp-ci), or TESTORAMA_BASE_SEED_DIR; the newest three are kept.

set -euo pipefail

say() { echo "lane-base-seed: $*"; }
die() { echo "lane-base-seed: $*" >&2; exit 1; }

usage() {
    echo "lane-base-seed: usage: bash scripts/lane-base-seed.sh make | apply <workspace>" >&2
    exit 2
}

here="$(cd "$(dirname "$0")" && pwd)"
seed_dir="${TESTORAMA_BASE_SEED_DIR:-${TMPDIR:-$HOME/.tmp-ci}/testorama-base-seed}"
keep=3
# what a build is made of in a tree
built=(devtool bin/testorama web/dist web/distembed_gen.go)

# The work directory of this run, removed by any exit.
work=""
cleanup() { if [ -n "$work" ]; then rm -rf "$work"; fi; }
trap cleanup EXIT

# stored: the commits that have a build, the newest first.
stored() {
    local d
    for d in "$seed_dir"/*/; do
        d="${d%/}"
        [[ "${d##*/}" =~ ^[0-9a-f]{40}$ ]] && [ -f "$d/made" ] || continue
        printf '%s %s\n' "$(cat "$d/made")" "${d##*/}"
    done | sort -rn | cut -d' ' -f2
}

# changes <tree>: what git sees in the tree that is no ignored file.
changes() { git -C "$1" status --porcelain --untracked-files=all; }

make_seed() {
    local root commit dirty out old n=0
    root="$(cd "$here/.." && pwd)"
    cd "$root"
    dirty="$(changes "$root")"
    if [ -n "$dirty" ]; then
        printf '%s\n' "$dirty" >&2
        die "refused: the tree has changes, a build is stored of one clean commit"
    fi
    commit="$(git rev-parse HEAD)"
    out="$seed_dir/$commit"
    if [ -f "$out/made" ]; then
        say "the build of ${commit:0:12} is stored already: $out"
        return 0
    fi
    just dev-build >&2 || die "just dev-build is red: nothing stored"
    just web bundle >&2 || die "just web bundle is red: nothing stored"
    dirty="$(changes "$root")"
    if [ -n "$dirty" ]; then
        printf '%s\n' "$dirty" >&2
        die "the build changed the tree (above): it is not the commit's, nothing stored"
    fi
    mkdir -p "$seed_dir"
    work="$(mktemp -d "$seed_dir/.make.XXXXXX")"
    cp devtool "$work/devtool"
    cp bin/testorama "$work/testorama"
    cp -a web/dist "$work/dist"
    cp web/distembed_gen.go "$work/distembed_gen.go"
    date +%s.%N >"$work/made"
    rm -rf "$out"
    mv "$work" "$out"
    work=""
    while IFS= read -r old; do
        n=$((n + 1))
        if [ "$n" -gt "$keep" ]; then rm -rf "${seed_dir:?}/$old"; fi
    done < <(stored)
    say "stored the build of ${commit:0:12}: $out"
}

# light_only <tree> <from> <to>: no path outside openspec/, _work/, docs/
# and the root's *.md differs between the two commits; a rename counts on
# both sides. A diff that cannot be read is not light.
light_only() {
    local path list="$work/diff"
    git -C "$1" diff --name-only --no-renames -z "$2" "$3" -- >"$list" 2>/dev/null || return 1
    while IFS= read -r -d '' path; do
        case "$path" in
            openspec/* | _work/* | docs/*) ;;
            */*) return 1 ;;
            *.md) ;;
            *) return 1 ;;
        esac
    done <"$list"
}

apply_seed() {
    local ws="$1" name head commit found="" snap
    [ -d "$ws/web" ] || die "apply: no web directory in $ws: not a Testorama tree"
    ws="$(cd "$ws" && pwd)"
    for name in "${built[@]}"; do
        if [ -e "$ws/$name" ]; then
            say "a build is there already ($ws/$name): nothing copied"
            return 0
        fi
    done
    head="$(git -C "$ws" rev-parse HEAD)" || die "apply: $ws has no HEAD"
    work="$(mktemp -d "${TMPDIR:-/tmp}/lane-base-seed.XXXXXX")"
    while IFS= read -r commit; do
        if light_only "$ws" "$commit" "$head"; then
            found="$commit"
            break
        fi
    done < <(stored)
    if [ -z "$found" ]; then
        say "no stored build has this tree's product files (${head:0:12}): nothing copied; build here (just dev-build, dev web bundle), and for the next lane run just lane-seeds"
        return 0
    fi
    snap="$seed_dir/$found"
    mkdir -p "$ws/bin"
    cp -a "$snap/dist" "$ws/web/dist"
    cp "$snap/distembed_gen.go" "$ws/web/distembed_gen.go"
    cp -p "$snap/testorama" "$ws/bin/testorama"
    cp -p "$snap/devtool" "$ws/devtool"
    say "copied the base build of ${found:0:12} into $ws: ./devtool, bin/testorama and the web bundle"
}

case "${1:-}" in
    make) [ "$#" -eq 1 ] || usage; make_seed ;;
    apply) [ "$#" -eq 2 ] || usage; apply_seed "$2" ;;
    *) usage ;;
esac
