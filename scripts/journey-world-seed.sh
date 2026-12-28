#!/usr/bin/env bash
# journey-world-seed.sh: A NEW CLONE STARTS FROM A SEEDED JOURNEY WORLD
# (openspec improve-lane-resources). The journey recipes seed an empty
# .journey/ themselves: web/scripts/demo-seed.sh, then
# web/tests/journey/seed-journey.sh, through the public API. A snapshot is
# that world (the database and the blobs), made once and copied into each
# clone; the recipes' seeds then find every run present and skip it.
#
# Usage:
#   just journey-world-seed make           (once, on a quiet box, in a
#       clone with no .journey/ world yet)
#   just journey-world-seed apply <clone>  (at clone creation, or before
#       the clone's first journey run)
#
# A LANE THAT NEEDS A FRESH WORLD (a migration, a fixture change, a change
# to what ingest or triage STORES) applies nothing: it runs `just
# journey-clean`, and the next journey recipe seeds as it always did. The
# key below refuses the first two by itself; the third it cannot see.
#
# THE KEY names the snapshot's directory: a hash of the two seed scripts,
# the fixtures they upload, the migrations, the test plugin and the
# _journey-serve recipe (the server's environment). apply hashes the
# CLONE it writes into, so a snapshot of other inputs is never applied.
#
# THE CLOCK: the seed stamps its runs and milestones relative to the
# moment it ran, and the cells read those ages. apply refuses a snapshot
# older than TESTORAMA_JOURNEY_WORLD_MAX_AGE_HOURS (24). Within that
# bound the two live lanes of an older snapshot are finished, as on a
# journey server that has run that long.
#
# The snapshots live under $TMPDIR/testorama-journey-world-seed/ (TMPDIR
# unset: ~/.tmp-ci), or TESTORAMA_JOURNEY_WORLD_SEED_DIR. The world's
# directory in a clone is JOURNEY_DIR (.journey).

set -euo pipefail

say() { echo "journey-world-seed: $*"; }
die() { echo "journey-world-seed: $*" >&2; exit 1; }

usage() {
    echo "journey-world-seed: usage: just journey-world-seed make | apply <clone>" >&2
    exit 2
}

here="$(cd "$(dirname "$0")" && pwd)"
seed_dir="${TESTORAMA_JOURNEY_WORLD_SEED_DIR:-${TMPDIR:-$HOME/.tmp-ci}/testorama-journey-world-seed}"
world="${JOURNEY_DIR:-.journey}"
max_age="${TESTORAMA_JOURNEY_WORLD_MAX_AGE_HOURS:-24}"
port="${JOURNEY_PORT:-8891}"

# recipe_text <name>: the recipe's header and body in ./justfile.
recipe_text() {
    awk -v head="^$1:" '$0 ~ head { on = 1; print; next } on && /^[^[:space:]]/ { exit } on' justfile
}

# seed_key <tree>: the hash of everything the seeded world is made from.
seed_key() (
    cd "$1"
    recipe="$(recipe_text _journey-serve)"
    [ -n "$recipe" ] || die "no _journey-serve recipe in $1/justfile: not a Testorama tree"
    {
        sha256sum web/scripts/demo-seed.sh web/tests/journey/seed-journey.sh
        find internal/db/migrations internal/plugin/testplugin internal/ingest/testdata/allure2-container \
            -type f ! -name '*_test.go' -print0 | LC_ALL=C sort -z | xargs -0 sha256sum
        printf '%s\n' "$recipe"
    } | sha256sum | cut -c1-16
)

# info <seed-info> <field>
info() { sed -n "s/^$2 //p" "$1" | head -n 1; }

running() { [ -f "$1/serve.pid" ] && kill -0 "$(cat "$1/serve.pid")" 2>/dev/null; }

holder_of() { ss -tlnp 2>/dev/null | grep ":$1 " | grep -oP 'pid=\K[0-9]+' | head -n 1 || true; }

# The work directory of this run, removed by any exit. A server this run
# started is stopped by any exit too.
work=""
serving=""
cleanup() {
    if [ -n "$serving" ]; then JOURNEY_DIR="$world" JOURNEY_PORT="$port" just _journey-stop || true; fi
    if [ -n "$work" ]; then rm -rf "$work"; fi
}
trap cleanup EXIT

make_seed() {
    local root key commit dirty holder runs files t0 out
    root="$(cd "$here/.." && pwd)"
    cd "$root"
    # The key cannot see the product code, so a snapshot is made of a
    # commit's product code.
    dirty="$(git status --porcelain --untracked-files=all -- cmd internal go.mod go.sum)"
    if [ -n "$dirty" ]; then
        printf '%s\n' "$dirty" >&2
        die "refused: the product code has changes, a snapshot is made of a commit"
    fi
    if [ -e "$world/testorama.db" ] || running "$world"; then
        die "refused: $world/ already holds a world (journeys may have written to it): run 'just journey-clean' first"
    fi
    holder="$(holder_of "$port")"
    [ -z "$holder" ] || die "refused: port $port is held by pid $holder: the seed would land on that server (JOURNEY_PORT picks another)"
    commit="$(git rev-parse HEAD)"
    key="$(seed_key "$root")"
    t0=$(date +%s)
    serving=1
    JOURNEY_DIR="$world" JOURNEY_PORT="$port" just _journey-serve
    holder="$(holder_of "$port")"
    [ -n "$holder" ] && [ "$holder" = "$(cat "$world/serve.pid")" ] ||
        die "port $port is not held by the server this run started (holder: ${holder:-none}): no snapshot written"
    # A clean stop checkpoints the database.
    JOURNEY_DIR="$world" JOURNEY_PORT="$port" just _journey-stop
    serving=""

    mkdir -p "$seed_dir"
    work="$(mktemp -d "$seed_dir/.make.XXXXXX")"
    runs="$(python3 - "$world/testorama.db" "$work/testorama.db" <<'PY'
import sqlite3, sys
src = sqlite3.connect(sys.argv[1])
dst = sqlite3.connect(sys.argv[2])
src.backup(dst)
print(dst.execute("select count(*) from testruns").fetchone()[0])
PY
)"
    [ "$runs" -gt 0 ] || die "the seeded database holds no testrun: no snapshot written"
    mkdir -p "$work/data"
    if [ -d "$world/data" ]; then cp -a "$world/data/." "$work/data/"; fi
    files="$(find "$work" -type f | wc -l)"
    printf 'commit %s\nkey %s\nmade %s\nmade-at %s\ntestruns %s\nfiles %s\n' \
        "$commit" "$key" "$(date +%s)" "$(date -u +%Y-%m-%dT%H:%M:%SZ)" "$runs" "$files" >"$work/seed-info"
    out="$seed_dir/$key"
    if [ -e "$out" ]; then mv "$out" "$work.old"; fi
    mv "$work" "$out"
    rm -rf "$work.old"
    work=""
    say "wrote $out (commit $commit; $runs testruns, $files files; $(($(date +%s) - t0))s)"
}

apply_seed() {
    local clone="$1" key snap made age target info_file
    [ -f "$clone/justfile" ] || die "no justfile in $clone: not a Testorama tree"
    clone="$(cd "$clone" && pwd)"
    key="$(seed_key "$clone")"
    snap="$seed_dir/$key"
    info_file="$snap/seed-info"
    local cure="make one in a clone of these inputs ('just journey-world-seed make'), or seed fresh ('just journey-clean'; the journey recipes seed themselves)"
    if [ ! -f "$info_file" ]; then
        if compgen -G "$seed_dir/*/seed-info" >/dev/null; then
            die "refused: stale snapshot: none under $seed_dir has this tree's key $key (a seed script, a fixture, a migration or the serve recipe differs): $cure"
        fi
        die "refused: no snapshot under $seed_dir: $cure"
    fi
    made="$(info "$info_file" made)"
    age=$((($(date +%s) - made) / 3600))
    [ "$age" -lt "$max_age" ] ||
        die "refused: stale snapshot: it was seeded ${age}h ago and the bound is ${max_age}h (the seed's runs and milestones age with it): $cure"
    case "$world" in /*) target="$world" ;; *) target="$clone/$world" ;; esac
    if [ -e "$target/testorama.db" ] || running "$target"; then
        die "refused: $target/ already holds a world: run 'just journey-clean' there first"
    fi
    mkdir -p "$target"
    work="$(mktemp -d "$target/.seed.XXXXXX")"
    cp "$snap/testorama.db" "$work/testorama.db"
    cp -a "$snap/data" "$work/data"
    rm -rf "$target/data" "$target/testorama.db-wal" "$target/testorama.db-shm"
    mv "$work/data" "$target/data"
    # the database last: a world with a database is a whole one
    mv "$work/testorama.db" "$target/testorama.db"
    say "seeded $target from $(info "$info_file" commit) (made $(info "$info_file" made-at), key $key, $(info "$info_file" testruns) testruns, $(info "$info_file" files) files)"
}

case "${1:-}" in
    make) [ "$#" -eq 1 ] || usage; make_seed ;;
    apply) [ "$#" -eq 2 ] || usage; apply_seed "$2" ;;
    *) usage ;;
esac
