#!/usr/bin/env bash
# web-types-seed.sh: A NEW CLONE STARTS FROM A SEEDED TYPE CHECK (openspec
# improve-build-time, R1). The web type check reuses its cache files
# (web/tsconfig.*.tsbuildinfo); a new clone has none and would check
# everything. The seed is one archive of those caches, made at a landing
# and copied into each new clone.
#
# Usage:
#   bash scripts/web-types-seed.sh make            (the lander, once per
#       landing train, in a clone at the landed commit)
#   bash scripts/web-types-seed.sh apply <clone>   (at clone creation,
#       after <clone>/web/node_modules is in place)
#   bash scripts/web-types-seed.sh apply <clone> <from>   (the lander,
#       before its type check: <from> is the implementer's clone)
#
# make refuses a tree with changes under web/, runs the forced check
# through the web gate, and only when that is green writes the archive, by
# a rename (a reader never sees half a file). A red check or a changed
# tree leaves the previous seed as it was.
#
# apply puts the caches in with their times at the EPOCH, so the clone's
# first check (web/scripts/type-check.mjs) compares contents with them: a
# stale seed is slower, never wrong. A cache the clone already has is
# never replaced. With no seed for the clone it says why and exits 0: the
# first check is a full one.
#
# apply <clone> <from> takes <from>'s caches instead (openspec
# incremental-landing-type-check), and the seed where <from> has none.
#
# THE RECORD (web/type-check.identity.tsbuildinfo) travels with the caches:
# it says which checker and configuration made them, and the clone's check
# refuses them when its own differ (web/scripts/type-check.mjs, which alone
# writes and judges it). This script only keeps a cache from landing beside
# caches another record covers.
#
# THE KEY. A seed is only good for a clone with the same TypeScript, the
# same vue-tsc and the same path from web/ to the real node_modules (the
# caches record it; from another path vue-tsc rejects them whole). So the
# archives are named by those three. They live under
# $TMPDIR/testorama-web-types-seed/ (TMPDIR unset: ~/.tmp-ci, the
# justfile's), or TESTORAMA_WEB_TYPES_SEED_DIR.

set -euo pipefail

usage() {
    echo "web-types-seed: usage: bash scripts/web-types-seed.sh make | apply <clone> [<from>]" >&2
    exit 2
}

here="$(cd "$(dirname "$0")" && pwd)"
seed_dir="${TESTORAMA_WEB_TYPES_SEED_DIR:-${TMPDIR:-$HOME/.tmp-ci}/testorama-web-types-seed}"
identity=type-check.identity.tsbuildinfo

# version <package>: the installed version, read from its package.json.
version() {
    sed -n 's/^[[:space:]]*"version":[[:space:]]*"\([^"]*\)".*/\1/p' "node_modules/$1/package.json" 2>/dev/null | head -n 1
}

# seed_key <web dir>: what a cache is only good for, or nothing when the
# directory has no installed type check.
seed_key() (
    cd "$1"
    [ -d node_modules ] || return 0
    ts="$(version typescript)" vt="$(version vue-tsc)"
    [ -n "$ts" ] && [ -n "$vt" ] || return 0
    echo "node_modules at $(realpath --relative-to="$(pwd -P)" "$(realpath node_modules)"), typescript $ts, vue-tsc $vt"
)

archive_of() {
    echo "$seed_dir/seed-$(printf '%s' "$1" | sha256sum | cut -c1-16).tar"
}

# The work directory of this run, removed by any exit.
work=""
cleanup() { if [ -n "$work" ]; then rm -rf "$work"; fi; }
trap cleanup EXIT

make_seed() {
    local root web key commit archive dirty f
    root="$(cd "$here/.." && pwd)"
    web="$root/web"
    # A linked node_modules shows as untracked: it is no change to web/.
    dirty="$(git -C "$root" status --porcelain --untracked-files=all -- web ':(exclude)web/node_modules')"
    if [ -n "$dirty" ]; then
        echo "web-types-seed: refused: web/ has changes, a seed is made of a commit:" >&2
        printf '%s\n' "$dirty" >&2
        exit 1
    fi
    commit="$(git -C "$root" rev-parse HEAD)"
    key="$(seed_key "$web")"
    [ -n "$key" ] || { echo "web-types-seed: no installed type check under $web/node_modules" >&2; exit 1; }
    # Forced: a seed carries no older state. The gate's slot files are the
    # ones the justfiles use.
    mkdir -p "$HOME/.tmp-ci"
    (cd "$web" && TMPDIR="$HOME/.tmp-ci" bash "$here/compile-slot.sh" --web pnpm run check --force) || {
        echo "web-types-seed: the check is red: no seed written, the previous one stays" >&2
        exit 1
    }
    mkdir -p "$seed_dir"
    work="$(mktemp -d "$seed_dir/.make.XXXXXX")"
    for f in "$web"/tsconfig.*.tsbuildinfo "$web/$identity"; do
        cp "$f" "$work/"
    done
    printf 'commit %s\n%s\n' "$commit" "$key" >"$work/seed-info"
    tar -cf "$work/seed.tar" -C "$work" seed-info "$identity" $(cd "$work" && echo tsconfig.*.tsbuildinfo)
    archive="$(archive_of "$key")"
    mv -f "$work/seed.tar" "$archive"
    echo "web-types-seed: wrote $archive (commit $commit; $key)"
}

# has_cache <web dir>
has_cache() {
    compgen -G "$1/tsconfig.*.tsbuildinfo" >/dev/null
}

apply_seed() {
    local clone="$1" from="$2" web key archive source f name seeded=0 kept=0 had=""
    web="$clone/web"
    [ -d "$web" ] || { echo "web-types-seed: no web directory in $clone" >&2; exit 2; }
    [ -z "$from" ] || [ -d "$from/web" ] || { echo "web-types-seed: no web directory in $from" >&2; exit 2; }
    key="$(seed_key "$web")"
    if [ -z "$key" ]; then
        echo "web-types-seed: no seed applied: $web/node_modules holds no type check yet (the first check is a full one)"
        return 0
    fi
    if [ -n "$from" ] && has_cache "$from/web"; then
        work="$(mktemp -d "$web/.seed.XXXXXX")"
        cp "$from"/web/tsconfig.*.tsbuildinfo "$work/"
        if [ -e "$from/web/$identity" ]; then cp "$from/web/$identity" "$work/"; fi
        source="the clone $from"
    else
        if [ -n "$from" ]; then echo "web-types-seed: no cache in $from: taking the seed"; fi
        archive="$(archive_of "$key")"
        if [ ! -f "$archive" ]; then
            echo "web-types-seed: no seed for this clone ($key) under $seed_dir: the first check is a full one"
            return 0
        fi
        work="$(mktemp -d "$web/.seed.XXXXXX")"
        tar -xf "$archive" -C "$work"
        source="$(head -n 1 "$work/seed-info")"
    fi
    if has_cache "$web"; then had=1; fi
    if [ -n "$had" ] && [ -e "$web/$identity" ] && ! cmp -s "$web/$identity" "$work/$identity"; then
        echo "web-types-seed: nothing added: another check made the caches of $clone than those of $source"
        return 0
    fi
    for f in "$work"/tsconfig.*.tsbuildinfo; do
        name="${f##*/}"
        if [ -e "$web/$name" ]; then
            kept=$((kept + 1))
            continue
        fi
        # The epoch BEFORE the move: the cache is never there with another
        # time.
        TZ=UTC0 touch -t 197001010000 "$f"
        mv "$f" "$web/$name"
        seeded=$((seeded + 1))
    done
    # The record comes only with a clone's every cache: it never vouches for
    # one that was there.
    # Not atomic: a stale record is removed only after the caches moved in.
    # Killed between the two, in a clone that held a record and no caches, the
    # new caches stand under the old record. Very narrow, and the train's
    # forced check covers it. The cure, when it is taken: remove the
    # record before the loop.
    if [ -z "$had" ]; then
        rm -f "$web/$identity"
        if [ -e "$work/$identity" ]; then mv "$work/$identity" "$web/"; fi
    fi
    echo "web-types-seed: seeded $seeded cache(s) from $source, kept $kept already there"
}

case "${1:-}" in
    make) [ "$#" -eq 1 ] || usage; make_seed ;;
    apply) [ "$#" -eq 2 ] || [ "$#" -eq 3 ] || usage; apply_seed "$2" "${3:-}" ;;
    *) usage ;;
esac
