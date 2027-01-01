# testorama — canonical developer entry point (openspec change: bootstrap-project)

# Every recipe runs with TMPDIR on /home — the root fs sits under a ~90%
# disk cap and go test's default /tmp usage trips it (ingest 507s).
# Lanes NEVER set or override this per-command (AGENTS.md).
export TMPDIR := env_var_or_default("HOME", "/tmp") / ".tmp-ci"

default: help

# Lane/dev environment setup — run once per worktree (agents: FIRST)
[group('setup')]
setup:
    @mkdir -p "$TMPDIR"
    @go version
    @node --version 2>/dev/null || echo "node missing — web lanes need it"
    @command -v pnpm >/dev/null && pnpm --version || echo "pnpm missing — web lanes need it (corepack enable)"
    @echo "TMPDIR=$TMPDIR"
    @# Security scanners (openspec add-security-gates task 1.2): report
    @# every missing / wrong-version scanner with its install command —
    @# never fatal here (`just security-setup` installs; `just security`
    @# fails on a missing gate). _sec-verify-tools prints one
    @# "run: just security-setup" line per problem.
    @just _sec-verify-tools || true

# ── dispatchers ── subcommand UX (just help shows the grouped menu).
# Every legacy recipe name stays invocable; dispatchers are sugar.

# Verify tiers: the three-tier ladder (openspec add-ci-speed, owner
# ruling: "Ideally all tests together take max a few minutes. Maybe a
# longer full check on release."):
#   just test    = TIER 1 (<5 min): pure unit tests + web vitest + the
#                  ~20 smoke ITs — NO race
#   just check   = TIER 2 (~15-20 min): everything at -race + coverage
#                  (the slowest wall-clock IT families carved out —
#                  scripts/server-slow-it.txt, the tier's tunable valve)
#                  + fmt/lint/build; the PR gate
#   just release = TIER 3 (hours): everything — full IT battery, e2e,
#                  journeys, dogfood, web, docs; the merge-to-main gate
#                  (`just release cut [major|minor|patch] [--pre X]` is
#                  the VERSION CUT — it never ran tests, it tags)
# Legacy subcommands keep working: just check fast|full|committed|
# committed-full|fmt|lint|vet|test|e2e|web|docs.
[group('verify')]
check what="" *rest:
    #!/usr/bin/env bash
    case "{{ what }}" in
        "")        exec just _ci ;;
        fast)      exec just _fast {{ rest }} ;;
        full)      exec just _ci-full ;;
        committed) exec just _check-committed ;;
        committed-full) exec just _check-committed-full ;;
        fmt)       exec just fmt ;;
        lint)      exec just lint ;;
        vet)       exec just vet ;;
        test)      exec just test ;;
        e2e)       exec just e2e ;;
        web)       exec just _web-test ;;
        docs)      exec just _docs-build ;;
        *) echo "usage: just check [fast PKG|full|committed|committed-full|fmt|lint|vet|test|e2e|web|docs]" >&2; exit 2 ;;
    esac

# Build flavors: just build [dev|release|thin|srv] (default dev — fast,
# same binary path). thin = the CI client, release flags + nostyle tag;
# srv = the serverless flavor (openspec add-serverless-deploy): the
# testo-server binary — PG-only, no UI embed, no TUI/client commands.
# (No srv-upx variant: measured in openspec reduce-srv-binary — upx
# quarters the size but the cold-start decompression cost (741ms NRV /
# 3.1s lzma to readyz vs the 500ms budget) breaks the fast-start law.)
[group('build')]
build what="":
    #!/usr/bin/env bash
    # THE COMPILE SLOT (openspec add-compile-slot, R-C1): each build
    # takes a machine-wide slot of two before it compiles, through
    # scripts/compile-slot.sh, and holds it for the build's whole life.
    # The _build-* recipes stay unslotted, so _ci's _build-thin
    # dependency takes none.
    case "{{ what }}" in
        ""|dev)     exec bash scripts/compile-slot.sh just _build-dev ;;
        release)    exec bash scripts/compile-slot.sh just _build-release ;;
        thin)       exec bash scripts/compile-slot.sh just _build-thin ;;
        srv)        exec bash scripts/compile-slot.sh just _build-srv ;;
        *) echo "usage: just build [dev|release|thin|srv]" >&2; exit 2 ;;
    esac

# (internal) dev build — no strip flags, fastest iteration
[group('build')]
_build-dev:
    @mkdir -p "$TMPDIR"
    go build -o bin/testorama ./cmd/testorama

# Web workspace: just web [install|build|bundle|test|types|dev|seed] (default build)
[group('web')]
web what="" *rest:
    #!/usr/bin/env bash
    case "{{ what }}" in
        ""|build)  exec just _web-build ;;
        bundle)    exec just _web-bundle ;;
        install)   exec just _web-install ;;
        test)      exec just _web-test ;;
        types)     exec just _web-types ;;
        dev)       exec just _web-dev ;;
        seed)      exec just _web-demo-seed ;;
        *) echo "usage: just web [install|build|bundle|test|types|dev|seed]" >&2; exit 2 ;;
    esac

# Docs site: just docs [serve [port]|build|mobile-check|hit-check|screenshots|changelogs|schemas|api|cli] (default serve)
[group('docs')]
docs what="" *rest:
    #!/usr/bin/env bash
    case "{{ what }}" in
        ""|serve)   exec just _docs-serve {{ rest }} ;;
        serve-prod) exec just _docs-serve-prod {{ rest }} ;;
        build)      exec just _docs-build ;;
        mobile-check) exec just _docs-mobile-check {{ rest }} ;;
        hit-check)    exec just _docs-hit-check {{ rest }} ;;
        screenshots) exec just _docs-screenshots ;;
        changelogs) exec just _docs-changelogs ;;
        schemas)    exec just _docs-schemas ;;
        api)        exec just _docs-api ;;
        cli)        exec just _docs-cli ;;
        *) echo "usage: just docs [serve [port]|serve-prod [port]|build|mobile-check|hit-check|screenshots|changelogs|schemas|api|cli]" >&2; exit 2 ;;
    esac

# Demo tour: just demo [serve|tests|live|all|clean] [runs=N] (default all, one run)
[group('demo')]
demo what="" runs="1" non_clean="":
    #!/usr/bin/env bash
    case "{{ what }}" in
        ""|all)   exec just _demo-all {{ runs }} {{ non_clean }} ;;
        serve)    exec just _demo-serve ;;
        tests)    exec just _demo-tests ;;
        live)     exec just _demo-live {{ runs }} {{ non_clean }} ;;
        clean)    exec just _demo-clean ;;
        stop)     exec just _demo-stop ;;
        restart)  exec just _demo-restart ;;
        rebuild)  exec just _demo-rebuild ;;
        *) echo "usage: just demo [serve|tests|live|all|stop|restart|rebuild|clean] [runs] [non-clean]" >&2; exit 2 ;;
    esac

# The menu: every recipe, grouped. This is what a cold contributor reads.
[group('setup')]
help:
    @just --list

# The lane workspaces (openspec lane-workspaces-workz, add-pr-workflow): the
# master alone makes them, through scripts/lane-workspace.sh, the only caller
# of workz and of the Paseo CLI in the repository; scripts/lane-pr.sh is the
# only caller of GitHub's merge and status calls. `dev lane <new | provision |
# box | seeds | release | show | pr>` reaches these. Each is one line to its
# script: nothing of them is evaluated as the justfile loads, so they load and
# run outside a workspace like every other recipe.
[group('setup')]
lane-new change base="origin/main" box="60":
    @bash scripts/lane-workspace.sh new "{{ change }}" "{{ base }}" "{{ box }}"

# the next lane's time box in a change's workspace, in minutes (180 at most)
[group('setup')]
lane-box change minutes:
    @bash scripts/lane-workspace.sh box "{{ change }}" "{{ minutes }}"

# the base workspace to origin/main, then its build and the two seeds
[group('setup')]
lane-seeds:
    @bash scripts/lane-workspace.sh seeds

# open <change> | approve <change> <commit> [--folds <path>...] |
# merge <change> [--cure <red>] | disarm <change>: the master's. The words
# reach the script as they are (a --cure's name holds spaces).
[group('setup')]
[positional-arguments]
lane-pr *args:
    @bash scripts/lane-pr.sh "$@"

[group('setup')]
lane-provision path:
    @bash scripts/lane-workspace.sh provision "{{ path }}"

[group('setup')]
lane-release change:
    @bash scripts/lane-workspace.sh release "{{ change }}"

[group('setup')]
lane-show change:
    @bash scripts/lane-workspace.sh show "{{ change }}"

# (internal) release-flavor build — dispatcher: just build [dev|release]
[group('build')]
_build-release:
    @mkdir -p "$TMPDIR"
    go build -trimpath -ldflags="-s -w" -o bin/testorama ./cmd/testorama

# (internal) thin client — release flags + the nostyle build tag
# (openspec: add-thin-client). Prints the measured size + dependency
# count: the gate is <10MB (target ~5MB) and zero charm/server/db
# packages in the closure. The fat testorama stays the default binary
# everywhere; testo-client is the CI artifact (run/watch/upload only).
[group('build')]
_build-thin:
    #!/usr/bin/env bash
    set -euo pipefail
    mkdir -p "$TMPDIR" bin
    CGO_ENABLED=0 go build -trimpath -tags nostyle -ldflags="-s -w" \
        -o bin/testo-client ./cmd/testo-client
    size=$(stat -c%s bin/testo-client)
    deps=$(go list -deps -tags nostyle ./cmd/testo-client | wc -l)
    heavy=$(go list -deps -tags nostyle ./cmd/testo-client | grep -cE 'charmbracelet|bubbletea|lipgloss|modernc.org/sqlite|internal/server|internal/db|internal/mcp|internal/importfmt|internal/commands/full|aws-sdk|prometheus|tusd' || true)
    printf 'thin: testo-client %.2f MB / %d packages (charm/server/db hits: %s)\n' \
        "$(echo "scale=2; $size/1048576" | bc)" "$deps" "${heavy:-0}"
    if [ "$size" -ge 10485760 ]; then
        echo "thin: SIZE GATE FAILED (>= 10MB) — inspect with: go tool nm / bloaty" >&2
        exit 1
    fi
    if [ "${heavy:-0}" != "0" ]; then
        echo "thin: DEP GATE FAILED — charm/server/db packages in the closure" >&2
        exit 1
    fi

# (internal) serverless flavor — the testo-server binary (openspec:
# add-serverless-deploy): build tag srv (PG-only driver split, no
# scheduler) + nostyle (no charm stack), release flags, and a build
# OVERLAY that replaces the generated SPA embed bridge
# (web/distembed_gen.go) with an empty package — the flavor must not
# embed the web UI even on machines that ran `just web build` (the
# distembed file is gitignored and untagged; overlaying beats editing
# the generator, which belongs to the web lane). Prints the measured
# size + package count: the dep gate bans the dropped families from the
# closure (TUI/charm, the client command surface, the sqlite driver,
# and — openspec reduce-srv-binary — the AWS ambient credential chain
# config/imds/sts/sso/signin that the env-key S3 construction sheds);
# the size gate is 70MB (the owner's rulings: 50MB on 2026-11-26 for the
# JS detector runtime's goja baggage, 70MB on 2026-11-28 for the detector
# plugin protocol; cmd/testorama-srv/srv_test.go is the twin). The
# measured keep-list baseline is ~41MB
# after reduce-srv-binary (the s3 client itself is ~16MB; the
# proposal's original ≤20MB arithmetic predated the keep-list) and any
# single dropped-family relink adds 8-15MB and trips it. The EMBED
# gate (web embeds 0 files under the
# overlay) catches an SPA-embed regression the size gate alone would
# miss (the dist adds only ~4MB against the headroom). cmd/testorama-srv/srv_test.go is the in-repo
# twin of both gates.
[group('build')]
_build-srv:
    #!/usr/bin/env bash
    set -euo pipefail
    mkdir -p "$TMPDIR" bin
    mkdir -p cmd/testorama-srv/_overlay
    printf 'package web\n' > cmd/testorama-srv/_overlay/dist_none.go
    printf '{"Replace":{"web/distembed_gen.go":"cmd/testorama-srv/_overlay/dist_none.go"}}' > "$TMPDIR/srv-overlay.json"
    CGO_ENABLED=0 go build -overlay "$TMPDIR/srv-overlay.json" -trimpath \
        -tags "srv nostyle" -ldflags="-s -w" \
        -o bin/testo-server ./cmd/testorama-srv
    size=$(stat -c%s bin/testo-server)
    deps=$(go list -deps -tags "srv nostyle" ./cmd/testorama-srv | wc -l)
    heavy=$(go list -deps -tags "srv nostyle" ./cmd/testorama-srv | grep -cE 'charmbracelet|bubbletea|lipgloss|modernc.org/sqlite|internal/tui|internal/commands/full|aws-sdk-go-v2/config|feature/ec2/imds|service/sts|service/sso|service/signin' || true)
    emb=$(go list -overlay "$TMPDIR/srv-overlay.json" -tags "srv nostyle" -f '{{ "{{" }}len .EmbedFiles{{ "}}" }}' ./web)
    printf 'srv: testo-server %.2f MB / %d packages (tui/client/sqlite hits: %s; web embeds: %s)\n' \
        "$(echo "scale=2; $size/1048576" | bc)" "$deps" "${heavy:-0}" "$emb"
    if [ "$size" -ge 73400320 ]; then
        echo "srv: SIZE GATE FAILED (>= 70MB); inspect with: go tool nm / bloaty; a dropped family (TUI, sqlite driver, UI embed) relinked?" >&2
        exit 1
    fi
    if [ "${heavy:-0}" != "0" ]; then
        echo "srv: DEP GATE FAILED — tui/client-surface/sqlite/aws-credential-chain packages in the closure" >&2
        exit 1
    fi
    if [ "$emb" != "0" ]; then
        echo "srv: EMBED GATE FAILED — package web embeds $emb file(s) under the overlay (the SPA embed crept back in: overlay broken, or a new //go:embed in web/)" >&2
        exit 1
    fi

# ── TIER 1 ── `just test` (<5 min, NO race — openspec add-ci-speed,
# the owner's "all tests together take max a few minutes" tier):
#   (1) every package's pure unit suite (no race), then the serial
#       manifest's packages one at a time (scripts/test-serial.txt;
#       openspec add-test-strategy, design 4.3),
#   (2) the server package's unit tests (non-it_ files) + the curated
#       ~20 smoke IT manifest (scripts/server-smoke-it.txt: login,
#       upload, report, tree, defects CRUD) — drift-guarded: a manifest
#       name that no longer exists fails the tier,
#   (3) web vitest.
# NO tests are deleted by the tier ladder — every test runs in Tier 2
# (race) or Tier 3; this tier is the smoke-fast feedback loop.
[group('verify')]
test:
    #!/usr/bin/env bash
    set -euo pipefail
    mkdir -p "$TMPDIR"

    # The serial manifest (openspec add-test-strategy, design 4.3): its
    # guards run before the sweep, so the sweep's list can drop every
    # entry by an exact match on the whole path (a row runs once). An
    # entry without its reason directly above it fails the tier; the
    # file's header is never a reason (the header ends at the file's
    # first blank line; the reason is the block of comment lines directly
    # above the entry). An entry named twice fails the tier: a row would
    # run twice. An entry is compared, and passed on, without its
    # trailing blanks and carriage return (task 2.3's owed nit, the
    # review's: a trailing space or a CRLF hid a duplicate from an exact
    # string match, and a CRLF would reach `go test` inside the path).
    module=$(go list -m)
    serial=$(awk '
        BEGIN { header = 1 }
        /^#/ { if (!header) reason = ($0 !~ /^#[[:space:]]*$/); next }
        /^[[:space:]]*$/ { header = 0; reason = 0; next }
        { entry = $0; gsub(/[ \t\r]+$/, "", entry)
          if (!reason) { printf "test(T1): scripts/test-serial.txt: entry \"%s\" has no reason directly above it\n", entry > "/dev/stderr"; bad = 1 }
          if (entry in seen) { printf "test(T1): scripts/test-serial.txt: entry \"%s\" is named twice (a row would run twice; entries compare without their trailing blanks and carriage return)\n", entry > "/dev/stderr"; bad = 1 }
          seen[entry] = 1; header = 0; reason = 0; print entry }
        END { exit bad }' scripts/test-serial.txt)
    for pkg in $serial; do
        [ -d "$pkg" ] || { echo "test(T1): scripts/test-serial.txt: entry '$pkg' names no directory" >&2; exit 1; }
    done

    all=$(go list ./... | grep -v '/internal/server$')
    held=0
    if [ -n "$serial" ]; then
        full=$(printf '%s\n' "$serial" | sed "s|^|$module/|")
        while IFS= read -r f; do
            grep -qxF "$f" <<<"$all" || { echo "test(T1): scripts/test-serial.txt: entry '${f#$module/}' is not a package of the parallel sweep" >&2; exit 1; }
        done <<<"$full"
        all=$(printf '%s\n' "$all" | grep -vxF "$full")
        held=$(printf '%s\n' "$full" | wc -l)
    fi
    echo "test(T1): unit suites (no race)$( [ "$held" -gt 0 ] && echo ", $held serial package(s) held for the serial step")"
    go test $(printf '%s\n' "$all" | tr '\n' ' ') -count=1 -timeout 10m

    # The serial step (design 4.4): each manifest package ALONE, after the
    # sweep: go test -count=1 -timeout 10m per package. No -p 1 (a no-op
    # for one package) and no -parallel 1 (an in-package race is not a
    # manifest row's to hide). "Alone" means no other package runs with it.
    if [ -n "$serial" ]; then
        echo "test(T1): serial packages: $held, one at a time"
        while IFS= read -r pkg; do
            echo "test(T1): serial: $module/$pkg"
            go test -count=1 -timeout 10m "$module/$pkg"
        done <<<"$serial"
    else
        echo "test(T1): serial packages: none"
    fi

    smoke=$(grep -vE '^(#|[[:space:]]*$)' scripts/server-smoke-it.txt)
    [ -n "$smoke" ] || { echo "test(T1): scripts/server-smoke-it.txt is empty" >&2; exit 1; }
    # server-package unit tests = Test funcs in files NOT named it_*
    unit=$(cd internal/server && ls *_test.go | grep -v '^it_' | xargs grep -h '^func Test' | sed -E 's/^func (Test[A-Za-z0-9_]+)\(.*/\1/' || true)
    [ -n "$unit" ] || { echo "test(T1): no unit tests found in internal/server (it_ glob wrong?)" >&2; exit 1; }

    # drift guard: every smoke name must exist in the package RIGHT NOW
    listed=$(go test -list '^(Test|Fuzz|Example)' ./internal/server | grep -E '^(Test|Fuzz|Example)' || true)
    while IFS= read -r n; do
        grep -qx "$n" <<<"$listed" || { echo "test(T1): smoke IT '$n' no longer exists — replace it in scripts/server-smoke-it.txt" >&2; exit 1; }
    done <<<"$smoke"

    re=$(printf '%s\n%s\n' "$unit" "$smoke" | sort -u | paste -sd'|' -)
    n_unit=$(printf '%s\n' "$unit" | wc -l); n_smoke=$(printf '%s\n' "$smoke" | wc -l)
    echo "test(T1): server package — $n_unit unit + $n_smoke smoke ITs (no race)"
    go test ./internal/server -count=1 -run "^($re)$" -timeout 10m

    echo "test(T1): web vitest"
    cd web && pnpm run test --maxWorkers={{ web_workers }}

# TIER 1 UNDER THE RIG (openspec add-test-strategy, design 4.1 and 4.2,
# law L6): `just test` with one busy-loop CPU hog per core for the whole
# run. Tier 2 is out of the promise until a `check-saturated` rig run
# exists (a later change). Correctness is what is promised here: a test
# red under the rig is a load-class defect of the test, never "the box
# was busy". The rig runs on the shared box only (a CI runner's few
# cores make one hog per core a different load): it is not a CI leg.
# A refused run prints no report line and exits nonzero.
# The rig's report line (stress: cpu-busy=... peak-runnable=... rc=...)
# is the last line the rig prints; on a red run just adds its one-line
# trailer after it: the proof it ran under the rig.
[group('verify')]
test-saturated:
    #!/usr/bin/env bash
    set -euo pipefail
    bash scripts/stress-run.sh "$(nproc)" just test

# THE RACE SLOTS (openspec add-test-strategy, design 17.2, RULING R14;
# task 2.6): the count of machine-wide slots the heavy race batteries
# (_test-tier2, _test-full) take, ONE variable so the ruling is a
# one-line change. The owner adopted the advice, so the recipes ship
# with TWO slots until the owner rules otherwise (the one measurement
# says two heavy race suites beside each other already thrash: five
# minutes became fifteen; a case for one, put to the owner as a
# question). The count stays two, CONDITIONAL on the rule the recipes
# check before the slot (openspec fix-race-battery-shape, design 3:
# RACE_P x race_slots <= ncpu/2): the failure of 2026-11-29, six
# packages cut at 20 m in one sweep, was the unbounded -p, not the
# second slot. The slot block itself, with its law, is in _test-tier2.
race_slots := env_var_or_default("RACE_SLOTS", "2")

# THE BATTERIES' PARALLELISM (openspec fix-race-battery-shape, design 2,
# RULING R-S1): the -p of the race batteries' sweeps (_test-tier2 and
# _test-full), ONE variable like the
# slot count, env-overridable and printed by every run, so an override
# is auditable. It bounds how many race binaries build and run at once,
# the multiplier behind the six cuts of 2026-11-29: the sweep ran at
# go test's default -p, GOMAXPROCS (20 here), in each of two slots,
# every binary fanning out inside through t.Parallel. -parallel is NOT
# touched: a smaller one would starve t.Parallel inside a package and
# hide an in-package race (the serial manifest's reasoning, R2). The
# default is chosen by measurement on a quiet box, the two-slot
# candidates 2, 4 and 5 quiet and with the second slot held (task 2 of
# the change, scheduled by the master); the knee is written here with
# its readings. THE READING of 2026-11-29 (eleven runs, their logs under
# $TMPDIR/rbsm-*.log): the sweep's wall at 2, 4 and 5 was 83, 52 and 44
# minutes quiet and 100, 69 and 57 beside a second battery; the knee is 5,
# the only candidate within a tenth of the fastest in both series (design
# 2). A run with RACE_P set above the rule is refused; the default is
# never an unmeasured parallelism.
race_p := env_var_or_default("RACE_P", "5")

# TIER 2's Go battery (openspec add-ci-speed): everything at -race with
# coverage (owner ruling: "Do we have coverage measurements?" — wired)
# — the full non-server packages plus the server battery minus the
# slowest wall-clock IT families (scripts/server-slow-it.txt via
# TESTORAMA_SKIP_SLOW=1; the tier's tunable valve: empty the file to
# run the FULL battery in Tier 2). Merged coverage lands in
# $TMPDIR/cover-total.out with the total printed.
[group('verify')]
_test-tier2:
    #!/usr/bin/env bash
    set -euo pipefail
    mkdir -p "$TMPDIR"

    # THE SLOT (openspec add-test-strategy, design 17.2, RULING R14): a
    # heavy race battery takes a machine-wide slot BEFORE any of its work
    # runs, so two of them never thrash the box. The slot is an exclusive
    # flock on $TMPDIR/testorama-race-slot.<n>, one directory for every
    # worktree of the machine (the /home law, AGENTS.md), held on a
    # descriptor opened WITHOUT truncation (<>: the inode IS the slot; no
    # recipe ever removes a slot file, because a deleted file gives the
    # next opener a new inode and two batteries would share one slot).
    # The descriptor is inherited by the children on purpose: the slot
    # frees only when the holder's whole process tree has ended, by any
    # path. flock reports no holder, so the holder writes its pid into
    # the slot file right after it acquires it: a waiter prints that pid,
    # and says when that pid has ended while its tree still holds the
    # slot. Tier 1 and `just testf` take no race slot (law L6: a
    # saturated box is the promise, not a thing to clear away); the
    # focused run takes a COMPILE slot instead (openspec
    # add-compile-slot, R-C1: scripts/compile-slot.sh, two slots,
    # held for the command's whole life). The race batteries take no
    # compile slot: the two lock families never order against each other.
    slots="{{ race_slots }}"
    case "$slots" in ''|*[!0-9]*) echo "race-slot: RACE_SLOTS must be a positive integer (got '$slots')" >&2; exit 2 ;; esac
    [ "$slots" -ge 1 ] || { echo "race-slot: RACE_SLOTS must be >= 1" >&2; exit 2; }
    # Base ten: a leading zero (08) would read as an invalid octal in the
    # arithmetic below, the error swallowed as false (the code review's item).
    slots=$((10#$slots))

    # THE RULE (openspec fix-race-battery-shape, design 3, RULING
    # R-S2): RACE_P x race_slots <= ncpu/2, integer arithmetic, the
    # division floored, CHECKED BEFORE THE SLOT IS TAKEN, with the slot
    # count's own validation: a refused run opens no slot file, so it
    # never holds a slot and never waits. An empty, non-numeric, zero or
    # negative RACE_P is a usage error, refused the same way (exit 2).
    # Why half the cores and not all: a race binary's own t.Parallel
    # fans out at GOMAXPROCS, so the box saturates well before ncpu
    # binaries; Tier-1 lanes take no slot and share the box by law (L6);
    # the server battery runs inside the same slot. Why a rule and not
    # a fixed -p: the slot count is one variable the owner may change,
    # and the rule ties the two, so a change of slots cannot
    # oversubscribe the box silently. The rule's line prints right after
    # the take line: the proof, in every log, that it was applied.
    p="{{ race_p }}"
    case "$p" in ''|*[!0-9]*) echo "race-slot: RACE_P must be a positive integer (got '$p')" >&2; exit 2 ;; esac
    [ "$p" -ge 1 ] || { echo "race-slot: RACE_P must be >= 1" >&2; exit 2; }
    p=$((10#$p))
    ncpu=$(nproc)
    half=$((ncpu / 2))
    if [ $((p * slots)) -gt "$half" ]; then
        echo "race-slot: RACE_P $p x $slots slot(s) = $((p * slots)) > ncpu/2 = $half (ncpu $ncpu): lower RACE_P or RACE_SLOTS" >&2
        exit 2
    fi

    # THE HEAVY-PACKAGE MANIFEST (openspec fix-race-battery-shape, design
    # 4, RULING R-S3): scripts/test-heavy.txt names the packages whose
    # cost is a known fixture, a dated debt with its owner change; each
    # runs ALONE after the sweep, in its own go test under its own
    # ceiling, never in a wider sweep. The guards run before the slot,
    # like the serial manifest's in Tier 1, so a broken manifest fails
    # the battery before any test runs and before a slot is held: an
    # entry not of the shape <package path> <ceiling>; an entry without
    # its reason directly above it (the file's header, everything before
    # its first blank line, is never a reason, and a bare # is not one);
    # an entry named twice (the path is compared: a row would run twice,
    # with or without a second ceiling); a ceiling not a single
    # <integer><unit> with the unit s, m or h (a compound Go duration
    # such as 1h30m or 20m0s is refused: valid for go test, but a second
    # shape for a review to parse, and one the conversion cannot read);
    # a ceiling at or under the sweep's 20 m, 1200 s (such a package is
    # not heavy: the row is removed, not kept); an entry naming no
    # directory; an entry the sweep does not run (internal/server, which
    # has its own slice), since the sweep could not drop it and the row
    # would run beside another leg. Each names the entry, and a ceiling
    # names the ceiling.
    heavy=$(awk '
        BEGIN { header = 1 }
        /^#/ { if (!header) reason = ($0 !~ /^#[[:space:]]*$/); next }
        /^[[:space:]]*$/ { header = 0; reason = 0; next }
        { entry = $0; gsub(/[ \t\r]+$/, "", entry)
          if (split(entry, f, /[[:space:]]+/) != 2) { printf "test(T2): scripts/test-heavy.txt: entry \"%s\" is not <package path> <ceiling>\n", entry > "/dev/stderr"; bad = 1; header = 0; reason = 0; next }
          if (!reason) { printf "test(T2): scripts/test-heavy.txt: entry \"%s\" has no reason directly above it\n", entry > "/dev/stderr"; bad = 1 }
          if (f[1] in seen) { printf "test(T2): scripts/test-heavy.txt: entry \"%s\" is named twice (a row would run twice; entries compare without their trailing blanks and carriage return)\n", entry > "/dev/stderr"; bad = 1 }
          seen[f[1]] = 1
          if (f[2] !~ /^[0-9]+(s|m|h)$/) { printf "test(T2): scripts/test-heavy.txt: entry \"%s\": ceiling \"%s\" is not a single <integer><unit> with the unit s, m or h\n", entry, f[2] > "/dev/stderr"; bad = 1 }
          else { n = f[2]; sub(/[smh]$/, "", n); u = substr(f[2], length(f[2]), 1)
                 secs = n * (u == "s" ? 1 : (u == "m" ? 60 : 3600))
                 if (secs <= 1200) { printf "test(T2): scripts/test-heavy.txt: entry \"%s\": ceiling \"%s\" is %d s, at or under the sweep ceiling, 20 m (1200 s): the row is removed, not kept\n", entry, f[2], secs > "/dev/stderr"; bad = 1 } }
          header = 0; reason = 0; print f[1], f[2] }
        END { exit bad }' scripts/test-heavy.txt)
    module=$(go list -m)
    all=$(go list ./... | grep -v '/internal/server$')
    heavy_n=0
    if [ -n "$heavy" ]; then
        while read -r pkg _; do
            [ -d "$pkg" ] || { echo "test(T2): scripts/test-heavy.txt: entry '$pkg' names no directory" >&2; exit 1; }
        done <<<"$heavy"
        # The pattern file carries the MODULE-PREFIXED paths alone (the
        # entries are the path from the repo root while go list ./...
        # prints the import path, and a ceiling in the pattern would
        # never match): with bare entries -x matches nothing, every row
        # runs twice, once cut in the sweep, and no guard sees it (the
        # sweep-membership guard checks presence, not the drop). An
        # unanchored grep -v on internal/query would drop its
        # subpackages too; -x drops the package alone.
        paths=$(printf '%s\n' "$heavy" | awk '{print $1}')
        full=$(printf '%s\n' "$paths" | sed "s|^|$module/|")
        while IFS= read -r f; do
            grep -qxF "$f" <<<"$all" || { echo "test(T2): scripts/test-heavy.txt: entry '${f#$module/}' is not a package of the parallel sweep" >&2; exit 1; }
        done <<<"$full"
        all=$(printf '%s\n' "$all" | grep -vxF "$full")
        heavy_n=$(printf '%s\n' "$full" | wc -l)
    fi
    slot_fds=()
    for ((n = 1; n <= slots; n++)); do
        exec {fd}<>"$TMPDIR/testorama-race-slot.$n"
        slot_fds+=("$fd")
    done
    # WHICHEVER IS RELEASED FIRST: a non-blocking flock over every slot,
    # asked again once a second. The wait ENDS ON A FACT (the lock is
    # ours; law L2): the clock only paces the asking, it bounds nothing.
    # A blocking flock on one descriptor would park the waiter on that
    # slot alone and miss the other's release. The holders' state is
    # printed when it changes, never per round. (The same block stands in
    # _test-full: a held descriptor cannot cross a recipe boundary.)
    rounds=0
    declare -a shown=()
    while :; do
        for i in "${!slot_fds[@]}"; do
            n=$((i + 1))
            if flock -n "${slot_fds[$i]}"; then
                echo "$$" >"$TMPDIR/testorama-race-slot.$n"
                held="${slot_fds[$i]}"
                break 2
            fi
        done
        changed=0; state=""
        for i in "${!slot_fds[@]}"; do
            n=$((i + 1))
            pid=$(head -n1 "$TMPDIR/testorama-race-slot.$n" 2>/dev/null | tr -d '[:blank:]')
            if [ -z "$pid" ]; then d="slot $n: its holder has not written its pid yet"
            elif [ -d "/proc/$pid" ] && ! grep -q '^State:[[:space:]]*Z' "/proc/$pid/status" 2>/dev/null; then d="slot $n: holder $pid"
            else d="slot $n: holder $pid has ended; its process tree still holds the slot"
            fi
            state="$state$d; "
            if [ "${shown[$i]:-}" != "$d" ]; then shown[$i]="$d"; changed=1; fi
        done
        if [ "$changed" -eq 1 ]; then
            if [ "$rounds" -eq 0 ]; then
                echo "race-slot: waiting: all $slots slot(s) taken (${state%; }); taking whichever is released first"
            else
                echo "race-slot: still waiting: ${state%; }"
            fi
        fi
        rounds=$((rounds + 1))
        sleep 1
    done
    for fd in "${slot_fds[@]}"; do [ "$fd" -eq "$held" ] || exec {fd}>&-; done
    echo "race-slot: took slot $n of $slots (holder pid $$; $TMPDIR/testorama-race-slot.$n)"
    # The rule's line, right after the take: the proof, in every log,
    # that the bound was applied.
    echo "race-slot: RACE_P $p x $slots slot(s) = $((p * slots)) <= ncpu/2 = $half (ncpu $ncpu)"

    echo "test(T2): non-server packages at -race + coverage (p $p$( [ "$heavy_n" -gt 0 ] && echo "; $heavy_n heavy package(s) held for the heavy step"))"
    go test $(printf '%s\n' "$all" | tr '\n' ' ') -p "$p" \
        -race -count=1 -coverprofile="$TMPDIR/cover-rest.out" -covermode=atomic -timeout 20m
    # THE HEAVY STEP (design 4.3): each row ALONE, in the manifest's
    # order, after the sweep (a red sweep fails fast before the long
    # rows), inside the slot the battery holds: go test -race -count=1
    # -timeout <ceiling> per package, its own line before it and its own
    # result line after. No -p 1 (a no-op for one package) and no
    # -parallel 1 (an in-package race is not a manifest row's to hide).
    # Tier 2 gives each row a cover profile under $TMPDIR, the path's
    # slashes as underscores (a slash would make a directory the merge's
    # glob cannot cross), never the server battery's btmp, which is the
    # shards' and is read after this step. The none line tells an empty
    # manifest from a broken one.
    if [ -n "$heavy" ]; then
        echo "test(T2): heavy packages: $heavy_n, one at a time"
        while read -r pkg ceiling; do
            echo "test(T2): heavy: $pkg at -race, ceiling $ceiling"
            go test -race -count=1 -timeout "$ceiling" \
                -coverprofile="$TMPDIR/heavy-${pkg//\//_}.cover" -covermode=atomic "$module/$pkg"
        done <<<"$heavy"
    else
        echo "test(T2): heavy packages: none"
    fi
    echo "test(T2): server battery at -race (slow families carved out) + coverage"
    TESTORAMA_SKIP_SLOW=1 just test-server
    # merge: rest + every shard profile (concatenated, one mode header).
    # The battery writes shard covers into ITS btmp — honor the
    # TESTORAMA_BATTERY_TMPDIR override when merging, or the merge would
    # silently miss every shard when the battery moved off the /home law
    # (the disk-cap valve).
    btmp="${TESTORAMA_BATTERY_TMPDIR:-$TMPDIR}"
    # The heavy rows' profiles join the total after the shards' (design
    # 4.3): each heavy row's profile under $TMPDIR, taken BY THE ROWS THIS
    # RUN HELD (never a glob over $TMPDIR: a removed row's stale profile
    # would stay in the total forever, the code review's item), its mode
    # header skipped as the shards', a missing profile skipped when the
    # manifest is empty, so a row dropped from the sweep never drops
    # from the total.
    { head -1 "$TMPDIR/cover-rest.out"; tail -n +2 "$TMPDIR/cover-rest.out"; \
      for f in "$btmp"/server-shard-*.cover; do tail -n +2 "$f"; done; \
      while read -r pkg _; do f="$TMPDIR/heavy-${pkg//\//_}.cover"; [ -e "$f" ] || continue; tail -n +2 "$f"; done <<<"$heavy"; } > "$TMPDIR/cover-total.out"
    pct=$(go tool cover -func="$TMPDIR/cover-total.out" | tail -1 | awk '{print $3}')
    echo "test(T2): coverage: $pct total — profile: $TMPDIR/cover-total.out"

# TIER 3's Go battery: the FULL race suite, the sharded server battery
# (all ITs) + every other package. This is what the old `just test`
# ran; now the Tier-3 (`just release`) and catchup (`just check
# committed-full`) core. The server battery runs INSIDE the body, after
# the slot is taken (openspec add-test-strategy, design 17.2, task 2.6:
# it was a dependency, and just runs a dependency before the body, so
# the heaviest part, the sharded server battery at -race, would have run
# unslotted). `just test-server` by itself stays unslotted, because
# _test-tier2 calls it nested from inside its own slot: a recipe cannot
# lock itself twice.
[group('verify')]
_test-full:
    #!/usr/bin/env bash
    set -euo pipefail
    mkdir -p "$TMPDIR"

    # THE SLOT: the same block as _test-tier2 (its law is written there),
    # inline because a held descriptor cannot cross a recipe boundary.
    slots="{{ race_slots }}"
    case "$slots" in ''|*[!0-9]*) echo "race-slot: RACE_SLOTS must be a positive integer (got '$slots')" >&2; exit 2 ;; esac
    [ "$slots" -ge 1 ] || { echo "race-slot: RACE_SLOTS must be >= 1" >&2; exit 2; }
    # Base ten: a leading zero (08) would read as an invalid octal in the
    # arithmetic below, the error swallowed as false (the code review's item).
    slots=$((10#$slots))

    # THE RULE and THE HEAVY-PACKAGE MANIFEST's guards: the same blocks
    # as _test-tier2 (their law is written there), inline because the
    # recipes share no state. Checked before the slot is taken, so a
    # refused run or a broken manifest opens no slot file and runs
    # nothing. The prefixes are Tier 3's.
    p="{{ race_p }}"
    case "$p" in ''|*[!0-9]*) echo "race-slot: RACE_P must be a positive integer (got '$p')" >&2; exit 2 ;; esac
    [ "$p" -ge 1 ] || { echo "race-slot: RACE_P must be >= 1" >&2; exit 2; }
    p=$((10#$p))
    ncpu=$(nproc)
    half=$((ncpu / 2))
    if [ $((p * slots)) -gt "$half" ]; then
        echo "race-slot: RACE_P $p x $slots slot(s) = $((p * slots)) > ncpu/2 = $half (ncpu $ncpu): lower RACE_P or RACE_SLOTS" >&2
        exit 2
    fi
    heavy=$(awk '
        BEGIN { header = 1 }
        /^#/ { if (!header) reason = ($0 !~ /^#[[:space:]]*$/); next }
        /^[[:space:]]*$/ { header = 0; reason = 0; next }
        { entry = $0; gsub(/[ \t\r]+$/, "", entry)
          if (split(entry, f, /[[:space:]]+/) != 2) { printf "test(T3): scripts/test-heavy.txt: entry \"%s\" is not <package path> <ceiling>\n", entry > "/dev/stderr"; bad = 1; header = 0; reason = 0; next }
          if (!reason) { printf "test(T3): scripts/test-heavy.txt: entry \"%s\" has no reason directly above it\n", entry > "/dev/stderr"; bad = 1 }
          if (f[1] in seen) { printf "test(T3): scripts/test-heavy.txt: entry \"%s\" is named twice (a row would run twice; entries compare without their trailing blanks and carriage return)\n", entry > "/dev/stderr"; bad = 1 }
          seen[f[1]] = 1
          if (f[2] !~ /^[0-9]+(s|m|h)$/) { printf "test(T3): scripts/test-heavy.txt: entry \"%s\": ceiling \"%s\" is not a single <integer><unit> with the unit s, m or h\n", entry, f[2] > "/dev/stderr"; bad = 1 }
          else { n = f[2]; sub(/[smh]$/, "", n); u = substr(f[2], length(f[2]), 1)
                 secs = n * (u == "s" ? 1 : (u == "m" ? 60 : 3600))
                 if (secs <= 1200) { printf "test(T3): scripts/test-heavy.txt: entry \"%s\": ceiling \"%s\" is %d s, at or under the sweep ceiling, 20 m (1200 s): the row is removed, not kept\n", entry, f[2], secs > "/dev/stderr"; bad = 1 } }
          header = 0; reason = 0; print f[1], f[2] }
        END { exit bad }' scripts/test-heavy.txt)
    module=$(go list -m)
    all=$(go list ./... | grep -v '/internal/server$')
    heavy_n=0
    if [ -n "$heavy" ]; then
        while read -r pkg _; do
            [ -d "$pkg" ] || { echo "test(T3): scripts/test-heavy.txt: entry '$pkg' names no directory" >&2; exit 1; }
        done <<<"$heavy"
        paths=$(printf '%s\n' "$heavy" | awk '{print $1}')
        full=$(printf '%s\n' "$paths" | sed "s|^|$module/|")
        while IFS= read -r f; do
            grep -qxF "$f" <<<"$all" || { echo "test(T3): scripts/test-heavy.txt: entry '${f#$module/}' is not a package of the parallel sweep" >&2; exit 1; }
        done <<<"$full"
        all=$(printf '%s\n' "$all" | grep -vxF "$full")
        heavy_n=$(printf '%s\n' "$full" | wc -l)
    fi
    slot_fds=()
    for ((n = 1; n <= slots; n++)); do
        exec {fd}<>"$TMPDIR/testorama-race-slot.$n"
        slot_fds+=("$fd")
    done
    rounds=0
    declare -a shown=()
    while :; do
        for i in "${!slot_fds[@]}"; do
            n=$((i + 1))
            if flock -n "${slot_fds[$i]}"; then
                echo "$$" >"$TMPDIR/testorama-race-slot.$n"
                held="${slot_fds[$i]}"
                break 2
            fi
        done
        changed=0; state=""
        for i in "${!slot_fds[@]}"; do
            n=$((i + 1))
            pid=$(head -n1 "$TMPDIR/testorama-race-slot.$n" 2>/dev/null | tr -d '[:blank:]')
            if [ -z "$pid" ]; then d="slot $n: its holder has not written its pid yet"
            elif [ -d "/proc/$pid" ] && ! grep -q '^State:[[:space:]]*Z' "/proc/$pid/status" 2>/dev/null; then d="slot $n: holder $pid"
            else d="slot $n: holder $pid has ended; its process tree still holds the slot"
            fi
            state="$state$d; "
            if [ "${shown[$i]:-}" != "$d" ]; then shown[$i]="$d"; changed=1; fi
        done
        if [ "$changed" -eq 1 ]; then
            if [ "$rounds" -eq 0 ]; then
                echo "race-slot: waiting: all $slots slot(s) taken (${state%; }); taking whichever is released first"
            else
                echo "race-slot: still waiting: ${state%; }"
            fi
        fi
        rounds=$((rounds + 1))
        sleep 1
    done
    for fd in "${slot_fds[@]}"; do [ "$fd" -eq "$held" ] || exec {fd}>&-; done
    echo "race-slot: took slot $n of $slots (holder pid $$; $TMPDIR/testorama-race-slot.$n)"
    # The rule's line, right after the take (design 3).
    echo "race-slot: RACE_P $p x $slots slot(s) = $((p * slots)) <= ncpu/2 = $half (ncpu $ncpu)"

    # THE ORDER (design 4.3): the server battery, the sweep, the heavy
    # step. The heavy step runs after the sweep, so a
    # red sweep fails fast before the long rows; each row ALONE, no
    # -p 1 and no -parallel 1 (the serial manifest's reasoning). Tier 3
    # has no coverage, so a row runs without a profile.
    just test-server
    echo "test(T3): non-server packages at -race (p $p$( [ "$heavy_n" -gt 0 ] && echo "; $heavy_n heavy package(s) held for the heavy step"))"
    go test $(printf '%s\n' "$all" | tr '\n' ' ') -p "$p" -race -count=1 -timeout 20m
    if [ -n "$heavy" ]; then
        echo "test(T3): heavy packages: $heavy_n, one at a time"
        while read -r pkg ceiling; do
            echo "test(T3): heavy: $pkg at -race, ceiling $ceiling"
            go test -race -count=1 -timeout "$ceiling" "$module/$pkg"
        done <<<"$heavy"
    else
        echo "test(T3): heavy packages: none"
    fi

# Server IT battery (openspec add-ci-speed): the internal/server suite
# split into parallel-safe groups. The package's ITs boot their own
# httptest server (ephemeral ports) on their own t.TempDir() SQLite +
# fs storage (it_test.go newEnv), so parallelism comes from TWO axes:
# PROCESSES (go test -list deals every test round-robin into N shard
# processes) and, since the owner's parallel ruling, GOROUTINES — the
# ITs that own their state carry t.Parallel() (the env-mutating and
# lease/limiter-sharing families stay serial by design). Per shard
# -parallel bounds the concurrent envs; SERVER_SHARDS ×
# SERVER_SHARD_PARALLEL ≈ the box's env budget (default 4×6 on 20
# cores ≈ 24 live servers, ~1.5-2GB).
#
# Round-robin over the SORTED test list is self-maintaining: new tests
# land in exactly one shard automatically (the list is the source of
# truth at run time), and name-adjacent IT families interleave across
# shards, so a heavy family cannot cluster in one shard.
#
# TIER 2 VALVE: TESTORAMA_SKIP_SLOW=1 drops the slowest wall-clock IT
# families (scripts/server-slow-it.txt, exact Test-name prefixes) from
# the deal — Tier 2's carve-out. Tier 3 (`just release`) and the plain
# `just test-server` always run the FULL list; a slow-family prefix
# that matches nothing fails the run (the manifest must stay honest).
#
# COVERAGE (owner ruling): every shard writes a cover profile; the
# Tier-2 recipe merges them with the rest-packages profile into
# $TMPDIR/cover-total.out.
#
# -timeout per shard keeps CI's failure semantics (panic + dump, not a
# silent hang). Tune with SERVER_SHARDS / SERVER_SHARD_TIMEOUT /
# SERVER_SHARD_PARALLEL.
#
# DISK HEADROOM GUARD: the ITs' ingest disk cap (90%, newEnv's
# DiskCapRatio via statfs on the storage root — same filesystem as the
# battery TMPDIR) turns a ≥90%-full filesystem into 507s on every
# upload IT, and one 507 in an SSE IT deadlocks the whole binary in
# cleanup (httptest Close waits forever on the still-open stream —
# observed on the dev box, /home at 91%). The guard fails fast with the
# fix; TESTORAMA_BATTERY_TMPDIR points the battery at a healthy
# filesystem when the TMPDIR default (the /home law, AGENTS.md) is the
# one over the cap.
server_shards := env_var_or_default("SERVER_SHARDS", "4")
server_shard_index := env_var_or_default("SERVER_SHARD_INDEX", "")
server_shard_timeout := env_var_or_default("SERVER_SHARD_TIMEOUT", "20m")
server_shard_parallel := env_var_or_default("SERVER_SHARD_PARALLEL", "6")

# (internal) THE SERVER BATTERY'S BUNDLE PREAMBLE (openspec
# fix-server-red-set-2, section 6; the ci-release requirement "The
# committed tree is the last gate"): one line saying whether the web
# bundle is EMBEDDED in the tree the server battery is about to compile
# from — read from the BRIDGE FILE `just web build` generates
# (web/distembed_gen.go, gitignored: the go:embed of web/dist), never
# from web/dist alone (a dist without its bridge embeds nothing:
# web.Built() stays false and the shell-reading tests skip). ABSENT, the
# line names the skip's reason and the recipe that builds the bundle.
# The recipe builds nothing itself: `_test-tier2` calls the battery
# nested inside its held race slot, and the bundle is the caller's to
# build (the committed-tree battery builds it first:
# _check-committed-full). A lane runs it alone to read its tree's state.
[group('verify')]
_server-bundle-state:
    #!/usr/bin/env bash
    set -euo pipefail
    if [ -f web/distembed_gen.go ]; then
        echo "server battery: web bundle embedded"
    else
        echo "server battery: web bundle ABSENT — the shell-reading tests skip (web-dist-not-embedded); run just web build before the battery to pin the committed product"
    fi

[group('verify')]
test-server:
    #!/usr/bin/env bash
    set -euo pipefail
    shards="{{ server_shards }}"
    case "$shards" in ''|*[!0-9]*) echo "server battery: SERVER_SHARDS must be a positive integer (got '$shards')" >&2; exit 2 ;; esac
    [ "$shards" -ge 1 ] || { echo "server battery: SERVER_SHARDS must be >= 1" >&2; exit 2; }
    shards=$((10#$shards))
    # Optional 1-based single-shard selector for CI matrix legs
    # (openspec fix-ci-gates-alpha FF-R2-1): unset runs all shards
    # locally as before; 1..SERVER_SHARDS runs only that deterministic
    # slice on this runner, keeping the exact same partition and slow-
    # family guard.
    only_shard="{{ server_shard_index }}"
    if [ -n "$only_shard" ]; then
        case "$only_shard" in ''|*[!0-9]*) echo "server battery: SERVER_SHARD_INDEX must be an integer in 1..$shards (got '$only_shard')" >&2; exit 2 ;; esac
        only_shard=$((10#$only_shard))
        if [ "$only_shard" -lt 1 ] || [ "$only_shard" -gt "$shards" ]; then
            echo "server battery: SERVER_SHARD_INDEX must be in 1..$shards (got '$only_shard')" >&2
            exit 2
        fi
    fi

    btmp="${TESTORAMA_BATTERY_TMPDIR:-$TMPDIR}"
    mkdir -p "$btmp"
    # used/(used+avail) mirroring diskcap_unix.go's statfs math (blocks
    # vs bavail; df's 1K-blocks/Available columns are the same pair)
    pct=$(df -k "$btmp" | awk 'NR==2{printf "%.1f", 100*($2-$4)/$2}')
    if awk -v p="$pct" 'BEGIN{exit !(p >= 90)}'; then
        echo "server battery: $btmp sits on a filesystem ${pct}% full — the ingest disk cap (90%) would 507 every upload IT." >&2
        echo "  free space on that filesystem, or point the battery at a healthy one:" >&2
        echo "  TESTORAMA_BATTERY_TMPDIR=<dir-on-a-fs-under-90%> just test-server" >&2
        exit 1
    fi

    # THE BUNDLE'S STATE before the first shard compiles (openspec
    # fix-server-red-set-2, section 6): the embed is a compile-time input,
    # so this line says whether the battery reads the built product or
    # skips its shell-reading tests. It never builds the bundle.
    just _server-bundle-state

    mapfile -t names < <(go test -list '^(Test|Fuzz|Example)' ./internal/server | grep -E '^(Test|Fuzz|Example)')
    if [ "${#names[@]}" -eq 0 ]; then
        echo "server battery: go test -list returned no tests — broken package?" >&2
        exit 1
    fi

    # Tier-2 valve: drop the slow families, fail on a stale prefix
    if [ "${TESTORAMA_SKIP_SLOW:-0}" = "1" ]; then
        slow_pats=$(grep -vE '^(#|[[:space:]]*$)' scripts/server-slow-it.txt || true)
        if [ -n "$slow_pats" ]; then
            filtered=(); skipped=0
            for n in "${names[@]}"; do
                drop=0
                while IFS= read -r p; do
                    case "$n" in "$p"*) drop=1; break ;; esac
                done <<<"$slow_pats"
                if [ "$drop" -eq 1 ]; then skipped=$((skipped+1)); else filtered+=("$n"); fi
            done
            # the manifest must match SOMETHING (a renamed family would
            # silently widen Tier 2 back to the full battery)
            dropped_families=$(printf '%s\n' "$slow_pats" | while IFS= read -r p; do
                for n in "${names[@]}"; do case "$n" in "$p"*) echo "$p"; break ;; esac; done; done | sort -u)
            n_pats=$(printf '%s\n' "$slow_pats" | wc -l)
            [ "$(printf '%s\n' "$dropped_families" | grep -c . || true)" -eq "$n_pats" ] || {
                echo "server battery: scripts/server-slow-it.txt has a prefix matching no test — keep the manifest honest" >&2; exit 1; }
            names=("${filtered[@]}")
            echo "server battery: TESTORAMA_SKIP_SLOW=1 — carved $skipped slow-family ITs ($(echo "$slow_pats" | paste -sd' ' -))"
        fi
    fi

    echo "server battery: ${#names[@]} tests → $shards shard(s)$( [ -n "$only_shard" ] && echo " [running shard $only_shard/$shards only]" ) (TMPDIR=$btmp, fs ${pct}%, parallel={{ server_shard_parallel }})"

    pids=() logs=() shard_nums=()
    for ((i = 0; i < shards; i++)); do
        if [ -n "$only_shard" ] && [ $((i + 1)) -ne "$only_shard" ]; then continue; fi
        parts=()
        for ((j = i; j < ${#names[@]}; j += shards)); do parts+=("${names[j]}"); done
        [ "${#parts[@]}" -gt 0 ] || continue
        re=$(printf '|%s' "${parts[@]}"); re="^(${re:1})$"
        log="$btmp/server-shard-$i.log"
        : > "$log"
        TMPDIR="$btmp" go test ./internal/server -race -count=1 \
            -run "$re" -timeout "{{ server_shard_timeout }}" \
            -parallel "{{ server_shard_parallel }}" -cover \
            -coverprofile="$btmp/server-shard-$i.cover" >"$log" 2>&1 &
        pids+=("$!"); logs+=("$log"); shard_nums+=("$((i + 1))")
        echo "server battery: shard $((i+1))/$shards — ${#parts[@]} tests (pid $!, log $log)"
    done

    fail=0
    for i in "${!pids[@]}"; do
        snum="${shard_nums[$i]}"
        if wait "${pids[$i]}"; then
            echo "server battery: shard ${snum}/${shards} PASS — $(grep -m1 '^ok' "${logs[$i]}" | tr -s ' ')"
        else
            echo "server battery: shard ${snum}/${shards} FAIL — failing tests + tail of ${logs[$i]}:" >&2
            grep -E '(^--- FAIL:|FAIL\t)' "${logs[$i]}" | head -n 40 >&2 || true
            tail -25 "${logs[$i]}" >&2
            fail=1
        fi
    done
    if [ "$fail" -eq 0 ]; then
        echo "server battery: all ${#pids[@]} shard(s) green"
    else
        echo "server battery: shard failure(s) — full logs under $btmp/server-shard-*.log" >&2
    fi
    exit "$fail"

# THE GOFLAGS GUARD on the focused run (the amendment's review): the
# recipe sets -count, -run and -timeout itself, and a flag on the
# command line wins over the same flag in GOFLAGS, so GOFLAGS=-count=3
# through here is silently VOID: one iteration, and a reading that
# looks like a pass. The guard refuses such a GOFLAGS before anything
# runs. It does not honour it instead: that would mean dropping
# -count=1, which re-admits the test cache, the worse trap. A repeat
# count travels in the package argument (a test binary flag, passed
# through after the package, the later one winning):
# just testf '^TestX' './internal/x -count=3'. `just _fast` keeps
# honouring GOFLAGS (it sets none of these flags). The timeout is the
# lane's own run, not a gate: a lane may widen it, a gate may not
# (_test-tier2 and _test-full keep their fixed timeout; design 17.3).
#
# The lane's focused run: just testf '<focus>' <pkg> [timeout] (positional; default 20m).
# It takes a compile slot of two, machine-wide (openspec
# add-compile-slot, R-C1: scripts/compile-slot.sh around the go test,
# held for the tests' whole run; TESTORAMA_COMPILE_SLOTS=0 turns it
# off, the master's quiet window) and no race slot.
[group('verify')]
testf RUN PKG="./..." TIMEOUT="20m":
    @mkdir -p "$TMPDIR"
    @case " ${GOFLAGS:-} " in \
        *" -count"*|*" --count"*|*" -test.count"*|*" -run"*|*" --run"*|*" -test.run"*|*" -timeout"*|*" --timeout"*|*" -test.timeout"*) \
        echo "testf: refused: GOFLAGS='$GOFLAGS' carries -count, -run or -timeout (in any of their spellings: --count, -test.count and the like), a flag this recipe sets itself, so the setting would be silently void (its own flag wins; -count=N would run one iteration and read as a pass). Unset GOFLAGS for a focused run; a repeat count travels in the package argument: just testf '{{ RUN }}' '{{ PKG }} -count=N' {{ TIMEOUT }}" >&2; exit 2 ;; \
    esac
    bash scripts/compile-slot.sh go test -race -count=1 -run '{{ RUN }}' -timeout {{ TIMEOUT }} {{ PKG }}

# Fast iteration gate (lane inner loop): cached tests on what you
# touched — no -count=1 (let the cache work), no forced race (use testf
# for focused race runs). ~30-90s warm.
[group('verify')]
_fast PKG="./...":
    @mkdir -p "$TMPDIR"
    go test {{ PKG }}

# Full gate — catch-up reviews, releases, nightly: everything + web +
# docs + the committed-tree check.
[group('verify')]
_ci-full: _ci
    just _web-test
    just _web-build
    just _check-committed

[group('verify')]
vet:
    @mkdir -p "$TMPDIR"
    go vet ./...

# Build + vet the COMMITTED tree (post-pathspec-commit gate): the
# working tree has masked missed files twice — history must always build.
[group('verify')]
_check-committed:
    #!/usr/bin/env bash
    set -euo pipefail
    mkdir -p "$TMPDIR"
    d="$(mktemp -d "$TMPDIR/commitcheck.XXXXXX")"
    git archive HEAD | tar -x -C "$d"
    (cd "$d" && go build ./... && go vet ./internal/... ./cmd/...)
    echo "committed tree OK"

# Lint: the void-directive guard, then the plain `golangci-lint run
# ./...` when the linter is installed, `go vet` (the reduced leg,
# printed as such) only when it is not; any finding fails the recipe,
# with no baseline, ratchet or path-wide exclude in between (openspec
# fix-lint-gosec, design 9, R-LG-10: the dated debt list
# scripts/lint-baseline.txt and its script were deleted with the last
# key paid). The guard and the run are TWO statements under
# `set -e`, so a guard failure exits the recipe wherever it sits.
# The run reads a FRESH, PRIVATE cache: GOLANGCI_LINT_CACHE is pointed
# at an empty directory the recipe creates for this one run and
# removes afterwards (the caller's own setting is never read), because
# a reused cache reuses per-package results after a callee's body
# changed, so the interprocedural linters read stale (openspec
# fix-lint-gate-fresh-cache, R-C1: a reused cache is never evidence).
# FAIL_ON_WARNINGS=1 keeps a linter warning red (a dead exclusion rule,
# an unknown linter name in a directive: the config's `warn-unused`
# names it and the recipe fails on it). An exit other than 0 or 1 is
# the linter's own failure (a timeout, a typecheck failure, a refused
# configuration): passed through, its diagnosis on the output.
# The shebang form: this justfile has no `set shell`, so a recipe
# without a shebang runs line by line, and the multi-line `if` would
# not parse.
# Both legs take a compile slot of two, machine-wide (openspec
# add-compile-slot, R-C1: scripts/compile-slot.sh around each); the
# guard compiles nothing and runs before the slot is taken.
[group('verify')]
lint:
    #!/usr/bin/env bash
    set -euo pipefail
    mkdir -p "$TMPDIR"
    if command -v golangci-lint >/dev/null; then
        bash scripts/lint-directives.sh
        cache="$(mktemp -d "$TMPDIR/lint-cache.XXXXXX")"
        trap 'rm -rf "$cache"' EXIT
        GOLANGCI_LINT_CACHE="$cache" FAIL_ON_WARNINGS=1 \
            bash scripts/compile-slot.sh golangci-lint run ./...
    else
        echo "lint: golangci-lint is not installed, running go vet (the reduced leg)"
        bash scripts/compile-slot.sh go vet ./...
    fi

# The spelling count gate (openspec fix-micro-2026-12-05-tools, R1; the
# dictionary's law: fix-typos-dictionary, R-TD7): the engine the coding
# agent's advisory runs (typos-lsp, spawned as pi-lens spawns it — no
# arguments, the repo root its one workspace folder, no config injected)
# over every tracked and every untracked, unignored text file, counted
# by scripts/typos-count.mjs; the gate fails when the count is over the
# dictionary's RECORDED count, pinned HERE and moved only with the
# dictionary, in the same commit. WHY: one unknown key or table name in
# _typos.toml makes the server discard the WHOLE file and serve its
# defaults in silence — the count (2 today: the two verbatim records the
# dictionary's design names; 3,453 under the defaults on 2026-12-05) is the only
# proof that the file is live. Absent binary: skipped (loud), and a
# failure under CI (the _sqlc-check precedent). `dev typos` delegates here.
typos_max := "2"

[group('verify')]
typos:
    @node scripts/typos-count.mjs --max {{ typos_max }}

# The design-system zone map check (fix-followup-misc task 2; zones.md
# rule 6 named the script): every git-tracked web/src file must sit in
# a zone bucket of the archived add-design-system map — an unowned file
# is an orphan ("no file silently ownerless") and fails the run with
# the map's path. Args pass through (a custom map: just check-design-zones path/to/zones.md).
# With --wave <zones> (add-ui-page-anatomy task 1.6) the same run also
# intersects the named zones' globs and fails on a file two of them
# share, naming it: just check-design-zones --wave A1,A1b,B.
[group('verify')]
check-design-zones *args:
    @bash scripts/check-design-zones.sh {{ args }}

# Format every Go file we own (the root module: cmd, internal, the shipped
# plugins and the examples — one home for examples, openspec
# fix-repo-layout R-RL4)
[group('verify')]
fmt:
    @find cmd internal plugins examples -type f -name '*.go' -print0 2>/dev/null | xargs -0 -r gofmt -w

# Run server locally (once implemented)
[group('tools')]
run *args: build
    ./bin/testorama {{ args }}

# Live watch CLI: watch a results dir and stream batches (the advanced Go
# lane; scripts/ci-upload.sh is the zero-dependency default CI path)
[group('tools')]
watch *args: build
    ./bin/testorama watch {{ args }}

# Batch upload: zip a results dir, upload once, print counters, exit
[group('tools')]
upload *args: build
    ./bin/testorama upload {{ args }}

# Zero-dependency CI uploader (bash+curl+zip) — flags pass through
[group('tools')]
ci-upload *args:
    ./scripts/ci-upload.sh {{ args }}

# Agent/publish/CI-script integration tests only (spawn a real server)
[group('verify')]
e2e: build
    @mkdir -p "$TMPDIR"
    go test ./cmd/testorama -run '^TestE2E' -count=1 -v -timeout 5m

# Build the container image
[group('build')]
docker tag="testorama:dev":
    docker build -t {{ tag }} .

# Materialize docs-site/docs/changelog/*.md pages from the per-domain
# changelogs/ (openspec: add-ci-release). Pages are generated
# (gitignored) and regenerated by `just docs serve` / `just docs build`,
# but ONLY for domains whose changelogs/<DOMAIN>.md exists: no source,
# no page (empty placeholder pages were dropped from the sidebar in
# fix-docs-quality; the nav links the GitHub CHANGELOG directly, and a
# domain page returns by adding it to the sidebar alongside its
# changelogs/ file). The include itself must never point at a missing
# file (the strict build fails on missing includes), so a stale page is
# removed when its source disappears. The include rides the MDX-comment
# carrier (a bare --8<-- line outside a fence cannot survive the MDX
# parser; see docs-site/remark/snippets.mjs).
[group('docs')]
_docs-changelogs:
    #!/usr/bin/env bash
    set -euo pipefail
    mkdir -p docs-site/docs/changelog
    wrote=""
    for pair in API:api CLI:cli PLUGIN:plugin WEB:web; do
        name=${pair%%:*}; dom=${pair##*:}
        src="changelogs/$name.md"; page="docs-site/docs/changelog/$dom.md"
        if [ -f "$src" ]; then
            printf '<!-- Generated by just _docs-changelogs - do not edit; source: %s -->\n\n{/* --8<-- "../../../changelogs/%s.md" */}\n' "$src" "$name" > "$page"
            wrote="$wrote $dom"
        else
            rm -f "$page"
        fi
    done
    rmdir docs-site/docs/changelog 2>/dev/null || true
    if [ -n "$wrote" ]; then
        echo "docs-changelogs: wrote docs-site/docs/changelog/{$wrote }"
    else
        echo "docs-changelogs: no per-domain changelogs yet (the sidebar links the GitHub CHANGELOG)"
    fi

# Copy the committed schema artifacts into the docs site's static tree
# — Docusaurus serves them at /schemas/ (no nav entry; openspec:
# add-config-schema). docs-site/static/schemas/ is gitignored, like the
# changelog pages: schemas/ at the repo root is the source of truth.
[group('docs')]
_docs-schemas:
    #!/usr/bin/env bash
    set -euo pipefail
    mkdir -p docs-site/static/schemas
    cp schemas/config.*.json docs-site/static/schemas/
    echo "docs-schemas: served at /schemas/ (config.v*.json + config.latest.json)"

# Refresh the spec copies: the Scalar standalone (static/api-reference/)
# renders the committed api/openapi-v1.json through the vendored bundle
# (static/assets/explorer/, gitignored copy — fix-api-ref), and the
# Docusaurus OpenAPI plugin reads the rolling-edge copy
# (static/openapi-specs/current.json) — the versioned dated artifacts
# next to it are committed snapshots (see scripts/docs-versions-check.mjs).
[group('docs')]
_docs-api:
    #!/usr/bin/env bash
    set -euo pipefail
    cp api/openapi-v1.json docs-site/static/assets/explorer/openapi-v1.json
    cp api/openapi-v1.json docs-site/static/openapi-specs/current.json

# Generate the two static reference pages: reference/cli.md (every
# command's help captured from a freshly built binary — the pflag
# FlagSets rendered through the usage plumbing, no registry exists to
# walk) and reference/config.md (the testorama.toml key table from
# schemas/config.latest.json). Staged into the gitignored
# docs-site/.generated/docs-cli/ (one docs home: openspec fix-repo-layout,
# R-RL3); the committed HAND-WRITTEN docs-site wrappers embed it through
# the snippet plugin. The generator writes no wrapper.
[group('docs')]
_docs-cli:
    #!/usr/bin/env bash
    set -euo pipefail
    mkdir -p "$TMPDIR/gendocs"
    go build -o "$TMPDIR/gendocs/testorama" ./cmd/testorama
    go run ./cmd/gendocs-cli -root . -bin "$TMPDIR/gendocs/testorama"

# (internal) the OpenAPI-plugin reference: regenerate the internal API
# docs from the spec copies (330 operations + tag/info pages, the
# version set from static/openapi-specs/) — the strict-build input.
# Bootstrap: api/ + api/sidebars.ts are gitignored and generated BY this
# step, but the docs instance refuses to initialize without its content
# dir (and the config's sidebarPath) — on a clean checkout neither
# exists yet, so seed empty ones when missing; gen:api overwrites them.
[group('docs')]
_docs-api-gen:
    #!/usr/bin/env bash
    set -euo pipefail
    mkdir -p docs-site/api
    [ -f docs-site/api/sidebars.ts ] || printf '// bootstrap stub — overwritten by pnpm gen:api (docs-site/scripts/gen-api-sidebars.mjs)\nconst sidebars = { api: [] }\nexport default sidebars\n' > docs-site/api/sidebars.ts
    cd docs-site && pnpm run gen:api

# (internal) Docusaurus preview server — dispatcher: just docs [serve [port]|screenshots|changelogs|schemas|api|cli]
[group('docs')]
_docs-serve port="": _docs-install _docs-changelogs _docs-schemas _docs-api _docs-api-gen _docs-cli _docs-screenshots-ensure
    @port="{{ port }}";     if [ -z "$port" ]; then port=$(node -e 'const s=require("node:net").createServer(); s.listen(0,"127.0.0.1",()=>{console.log(s.address().port); s.close()})'); fi;     echo "docs: serving on http://127.0.0.1:$port/testorama/";     cd docs-site && pnpm exec docusaurus start --host 127.0.0.1 --port "$port"

# Docs: serve the PRODUCTION build (the dev server's API pages hit the
# upstream theme's CJS dev bug; the built site serves them clean — use
# this to browse what actually ships). Builds first if build/ is stale
# or missing, then docusaurus serve (binds every interface so the
# home-network hosts reach it).
[group('docs')]
_docs-serve-prod port="3000":
    @port="{{ port }}";     if [ ! -f docs-site/build/index.html ] || [ docs-site/docusaurus.config.ts -nt docs-site/build/index.html ] || [ docs-site/sidebars.ts -nt docs-site/build/index.html ] || find docs-site/docs docs-site/src api examples scripts -newer docs-site/build/index.html -print -quit 2>/dev/null | grep -q .; then \
        echo "docs: build/ stale or missing — building first"; just docs build; \
    fi;     echo "docs: serving the production build on http://0.0.0.0:$port/testorama/";     cd docs-site && pnpm exec docusaurus serve --host 0.0.0.0 --port "$port"

# Docs: strict build (CI gate, add-documentation-site). Broken links,
# broken markdown links, and duplicate routes throw (the zensical
# --strict equivalent); the screenshot registry + generated pages are
# ensured first so a fresh clone builds green; the versions gate keeps
# the docs' version surfaces in lockstep with the apiversion registry.
#
# THE LOCK (openspec add-test-strategy, design 9.1, RULING R12): this
# recipe takes an exclusive, descriptor-held flock on
# $TMPDIR/testorama-docs-build.lock BEFORE its first step, whichever
# recipe or lane invoked it (not only under a gate: a by-hand `just docs
# build` writes the same files). The generators regenerate the tracked
# reference pages and Docusaurus writes docs-site/.docusaurus and
# docs-site/build, and the lanes share the working tree (and one TMPDIR
# per machine), so two builds at once clobber each other. Hence the
# steps are CALLED from this one shell instead of listed as
# prerequisites: prerequisites run before the body, each in its own
# process, and a held descriptor cannot cross a recipe boundary (the
# _test-tier2 note). The descriptor is opened WITHOUT truncation (<>:
# the inode IS the lock, and no recipe ever removes the lock file, since
# a deleted file is a new inode and two builds would run under one lock;
# a truncating open by a waiter would also erase the holder's pid before
# the waiter reads it). The descriptor is inherited by the children on
# purpose: the lock frees when the holder's whole process tree has
# ended, by any exit path, SIGKILL included. flock reports no holder, so
# the holder writes its pid into the lock file right after it takes it
# and a waiter prints that pid. The wait ENDS ON A FACT (the lock is
# ours; law L2): the clock bounds nothing.
#
# THE BUILD IS COLD ON EVERY RUN (openspec fix-docs-build-stale-include,
# R1): the site's production build runs with the docs framework's own
# persistent-cache switch, DOCUSAURUS_NO_PERSISTENT_CACHE=1, prefixed to
# the one build line (a command prefix, no export: the generators, and no
# child that outlives the recipe, never see it), so the bundler's cache
# is neither read nor written, whatever directory an earlier build left
# under docs-site/node_modules/.cache. WHY: a page's snippet include is
# read by a plain file read inside the bundler (docs-site/remark/
# snippets.mjs), and the bundler's persistent cache keys the compiled
# page on its markdown alone, so a warm build showed an include as it
# was, not as the tree had it (the change's design 2). The recipe removes
# no directory: the two production packs an earlier build left are dead
# weight (about 1 GB a clone) until a developer removes them by hand, and
# `just docs serve` keeps its own pack under the same parent, outside the
# cold law. The price is the cold compile on every run: about 80 s to
# 100 s a build on this box against 27 s to 42 s warm (the readings of
# 2026-12-22), paid twice by the committed-tree battery's docs leg
# (battery-docs, whose second build is the proof the switch holds).
# cmd/devtool's static pin reads the build line.
[group('docs')]
_docs-build:
    #!/usr/bin/env bash
    set -euo pipefail
    mkdir -p "$TMPDIR"
    lock="$TMPDIR/testorama-docs-build.lock"
    exec 9<>"$lock"
    if ! flock -n 9; then
        holder=$(head -n1 "$lock" 2>/dev/null | tr -d '[:blank:]')
        if [ -n "$holder" ]; then
            echo "docs build: waiting for the lock (holder $holder; $lock)"
        else
            echo "docs build: waiting for the lock (its holder has not written its pid yet; $lock)"
        fi
        flock -x 9
    fi
    echo "$$" >"$lock"
    echo "docs build: lock taken (holder $$; $lock)"
    just _docs-install
    just _docs-changelogs
    just _docs-schemas
    just _docs-api
    just _docs-api-gen
    just _docs-cli
    just _docs-screenshots-ensure
    node scripts/docs-versions-check.mjs
    cd docs-site && DOCUSAURUS_NO_PERSISTENT_CACHE=1 pnpm run build
    node scripts/check-explorer-assets.mjs

# (internal) pnpm install for the docs site (self-heals a fresh clone;
# CI installs explicitly — this is the local no-op fast path). Refuses a
# symlinked docs-site/node_modules (openspec fix-micro-2026-12-12, item
# 2: a clone that runs the docs gate carries a real, private install).
[group('docs')]
_docs-install:
    #!/usr/bin/env bash
    set -euo pipefail
    if [ -L docs-site/node_modules ]; then
        target=$(readlink docs-site/node_modules 2>/dev/null || true)
        echo "docs-modules-guard: refused: docs-site/node_modules is a symlink${target:+ (-> $target)}; pnpm install through a symlink can remove or rewrite the shared modules directory. Law: a clone that runs the gate carries a real, private install — remove the symlink (rm docs-site/node_modules) and install privately (cd docs-site && CI=true pnpm install --frozen-lockfile --prefer-offline)." >&2
        exit 2
    fi
    if [ ! -d docs-site/node_modules ]; then cd docs-site && pnpm install --frozen-lockfile; fi

### docs screenshots ### — the guide-page screenshot pairs (openspec
# add-doc-screenshots, add-docs-screenshots-ci): light + dark captures of
# the product, COMMITTED under docs-site/static/screenshots/ with stable
# names (the deployed docs show real pairs); the pages embed them through
# the <Shot/> component reading the generated registry. THE CAPTURE
# SHOOTS A SCRATCH DEMO OF ITS OWN (the design's R3, the _journey-serve
# precedent): the web and the binary built from the tree under the
# compile slot (the stale-bundle lesson), a fresh state directory
# (DOCS_SHOTS_HOME, or the run's temp, removed on exit), a port of its
# own (DOCS_SHOTS_PORT, or a free one) — the owner's .demo/ and the demo
# port are never read, so the seed's guard cannot fire. The seed is the
# product seed plus web/scripts/docs-seed.sh (the space, the board, the
# generated large suite, a known defect). The capture reds when any kind
# fails or is skipped (the gate on the manifest: the honest per-kind
# record is written regardless), records the web's content address
# (webHash) and runs --ensure. CI runs this recipe
# (.github/workflows/docs-screenshots.yml) and publishes the pairs as ONE
# pull request the master lands.

# Regenerate every guide screenshot pair from a scratch demo of this
# recipe's own: build, serve, seed fresh and complete, capture both
# themes, write the manifest and the registry, stop the server by its
# recorded pid (the exe-checked script), remove the scratch. The exit is
# the capture's: non-zero on any failed or skipped kind.
[group('docs')]
_docs-screenshots: _web-build
    #!/usr/bin/env bash
    set -euo pipefail
    # THE SCRATCH HOME: a directory to keep when DOCS_SHOTS_HOME names
    # one (it must be absent or empty — always fresh by construction),
    # else the run's own temp, removed by the trap below.
    made_home=0
    if [ -n "${DOCS_SHOTS_HOME:-}" ]; then
        if [ -e "$DOCS_SHOTS_HOME" ] && [ -n "$(ls -A "$DOCS_SHOTS_HOME" 2>/dev/null)" ]; then
            echo "docs shots: DOCS_SHOTS_HOME=$DOCS_SHOTS_HOME is not empty — the capture's scratch must be fresh (remove it, or unset the knob for the run's temp)" >&2
            exit 2
        fi
        mkdir -p "$DOCS_SHOTS_HOME"
        home="$(cd "$DOCS_SHOTS_HOME" && pwd)"
    else
        mkdir -p "${TMPDIR:-$HOME/.tmp-ci}"
        home="$(mktemp -d "${TMPDIR:-$HOME/.tmp-ci}/docs-shots.XXXXXX")"
        made_home=1
    fi
    exe="$home/testorama"
    pidfile="$home/serve.pid"
    cleanup() {
        if [ -f "$pidfile" ]; then bash scripts/stop-recorded-pid.sh "$pidfile" "$exe" serve || true; fi
        if [ "$made_home" = 1 ]; then rm -rf "$home"; else rm -f "$pidfile"; fi
    }
    trap cleanup EXIT
    # THE PORT: DOCS_SHOTS_PORT when set, else a free one from the OS —
    # never DEMO_PORT, which may be the owner's running demo.
    if [ -n "${DOCS_SHOTS_PORT:-}" ]; then port="$DOCS_SHOTS_PORT"; else port=$(node -e 'const s=require("node:net").createServer();s.listen(0,"127.0.0.1",()=>{console.log(s.address().port);s.close()})'); fi
    base="http://127.0.0.1:$port"
    # THE BINARY: the tree's cmd/testorama, embedding the dist that
    # _web-build-steps generated a moment ago (unslotted: the slot was
    # _web-build's, never nested).
    go build -ldflags="-X github.com/burgdev/testorama/internal/version.Version=edge-$(git rev-parse --short HEAD)" -o "$exe" ./cmd/testorama
    echo "docs shots: scratch demo at $base (sqlite+fs under $home${DOCS_SHOTS_HOME:+, kept}; log $home/serve.log)"
    # STARTED IN THE BACKGROUND, THE PID RECORDED, THE STREAMS CLOSED
    ( TESTORAMA_ADDR="127.0.0.1:$port"         TESTORAMA_DB="sqlite://$home/testorama.db"         TESTORAMA_STORAGE="fs://$home/data"         TESTORAMA_AUTH=none         setsid nohup "$exe" serve --insecure >> "$home/serve.log" 2>&1 < /dev/null & echo $! > "$pidfile" )
    # THE WINDOW: the wait ends on the FACT, /healthz answering; the
    # clock bounds it (the _demo-serve window: 60 s; a server whose
    # recorded pid ended fails at once, its log saying why).
    bound=60; started=$SECONDS; pid=$(cat "$pidfile")
    echo "docs shots: waiting for $base/healthz (up to ${bound}s)"
    while :; do
        if curl -sf "$base/healthz" >/dev/null 2>&1; then echo "docs shots: server ready ($((SECONDS - started))s)"; break; fi
        if ! kill -0 "$pid" 2>/dev/null; then echo "docs shots: the server (pid $pid) ended before it answered: check $home/serve.log" >&2; exit 1; fi
        if [ $((SECONDS - started)) -ge "$bound" ]; then echo "docs shots: the server did not answer $base/healthz within ${bound}s" >&2; exit 1; fi
        sleep 0.25
    done
    # THE SEEDS: the product seed (the guard passes on the fresh
    # directory — no force), then the complete seed.
    DEMO_BASE="$base" DEMO_DB="$home/testorama.db" DEMO_DIR="$home" bash web/scripts/demo-seed.sh
    DEMO_BASE="$base" DOCS_SEED_BIN="$exe" bash web/scripts/docs-seed.sh "$base"
    # THE CAPTURE, THE MANIFEST, THE REGISTRY, THE GATE (its exit is the
    # recipe's).
    node scripts/docs-screenshots.mjs "$base"

# (internal) the registry only, no browser, no demo: real captures where
# the PNGs exist, the committed placeholder pair elsewhere, plus the
# freshness note's data (per kind; the web verdict by content address).
# Runs as a _docs-build/_docs-serve dependency — the changelog pattern.
[group('docs')]
_docs-screenshots-ensure:
    @node scripts/docs-screenshots.mjs --ensure

# The docs mobile check (openspec fix-docs-mobile-overflow): the BUILT
# site at the phone widths 412, 390, 360 and 320 — the document never
# scrolls sideways (`scrollWidth === window.innerWidth === the screen's
# width` on every page; a phone's layout viewport grows to a page's
# overflow, so innerWidth alone reads "fits" on the very page that pans).
# scripts/docs-mobile-check.mjs serves docs-site/build on a free loopback
# port (its own static server, closed on every exit path), judges every
# route the build writes plus the API reference's per-version sample
# (`--all` sweeps every API page), names the element at the end of the
# overflow chain when a page pans, and exits 1 — the docs workflow runs
# it between its build and its upload. A missing or stale build exits 2
# (run `just docs build` first). Flags pass through: `just docs
# mobile-check --all`, `--pages /,/guides/`, `--widths`, `--base <url>`
# (an already-served site: nothing is started), `--json <file>`,
# `--shots <dir> --themes light,dark` (the evidence pair), `--quiet`.
# With `--shots`, a code block that scrolls sideways is also clipped across
# its whole scrolled width (one clip per visible width, the last at the
# end), each listed with its sha256 in the `--json` manifest.
# Playwright is READ from web/node_modules (the docs-screenshots pattern);
# the check installs nothing.
[group('docs')]
_docs-mobile-check *rest:
    @node scripts/docs-mobile-check.mjs {{ rest }}

# (internal) the docs hit-area check (openspec fix-docs-copy-button-floor,
# design 3-4): every Copy button's hit area is 44 by 44 under a coarse
# pointer — the landing's band, a handbook page's code blocks and the
# first API operation page, at 390 and 1440, at the default root font
# size and (a second browser, Blink's own setting) at 14 px; a fine
# pointer gets nothing. scripts/docs-hit-check.mjs serves docs-site/build
# on a free loopback port (its own static server, closed on every exit
# path), judges each rendered button by sweeps from its centre (the reach
# read to the first miss) with real taps as witnesses, names the page,
# the width, the button and the measured hit area on a red, and exits 1 —
# the docs workflow runs it right after the mobile check, between its
# build and its upload. A missing or stale build, a false tier or root, a
# page without a rendered button exit 2. Flags pass through: `just docs
# hit-check --pages /,/quick-start/`, `--widths`, `--base <url>` (an
# already-served site: nothing is started), `--json <file>` (the
# manifest), `--quiet`. Playwright is READ from web/node_modules (the
# docs-mobile-check pattern); the check installs nothing.
[group('docs')]
_docs-hit-check *rest:
    @node scripts/docs-hit-check.mjs {{ rest }}

# TIER 2 — `just check` (the lane gate, ~15-20 min): fmt + lint + the
# Tier-2 race battery (everything at -race with coverage; the slowest
# wall-clock IT families carved out — the tier's valve) + web vitest +
# build + thin + the strict docs build (design 9.1 of add-test-strategy:
# the gate a lane runs must compile what the generators emit now) + the
# three cheap checks after it: the skill links, the layout pin (openspec
# fix-repo-layout, R-RL7) and the quarantine checker
# (design 7.4 and the journey-battery spec, which place it in Tier 2;
# the final review's F3 found it in `_web-test` alone, 0.15 s). CI's PR
# gate (ci.yaml maps PRs here).
[group('verify')]
_ci: fmt lint _sqlc-check _test-tier2 _web-vitest build _build-thin _docs-build
    @bash scripts/check-skill-links.sh
    @bash scripts/check-layout.sh
    @bash scripts/check-quarantine.sh

# ── Sharded CI matrix legs of Tier 2 / Tier 3 (openspec fix-ci-gates-alpha
# FF-R2-1): GitHub Actions runs each leg on its own 2-vCPU runner under
# RACE_P=1 RACE_SLOTS=1 so the PR gate finishes in ~18-25 min wall rather
# than timing out serializing ~140-240 min onto one runner. Local single-box
# `just check` (_ci) and `just release` (_ci-release) stay unchanged.
[group('verify')]
_ci-checks: fmt lint _sqlc-check build _build-thin _docs-build
    @bash scripts/check-skill-links.sh
    @bash scripts/check-layout.sh
    @bash scripts/check-quarantine.sh

[group('verify')]
_ci-race-guard:
    #!/usr/bin/env bash
    set -euo pipefail
    slots="{{ race_slots }}"
    case "$slots" in ''|*[!0-9]*) echo "race-slot: RACE_SLOTS must be a positive integer (got '$slots')" >&2; exit 2 ;; esac
    [ "$slots" -ge 1 ] || { echo "race-slot: RACE_SLOTS must be >= 1" >&2; exit 2; }
    slots=$((10#$slots))
    p="{{ race_p }}"
    case "$p" in ''|*[!0-9]*) echo "race-slot: RACE_P must be a positive integer (got '$p')" >&2; exit 2 ;; esac
    [ "$p" -ge 1 ] || { echo "race-slot: RACE_P must be >= 1" >&2; exit 2; }
    p=$((10#$p))
    ncpu=$(nproc)
    half=$((ncpu / 2))
    if [ $((p * slots)) -gt "$half" ]; then
        echo "race-slot: RACE_P $p x $slots slot(s) = $((p * slots)) > ncpu/2 = $half (ncpu $ncpu): lower RACE_P or RACE_SLOTS" >&2
        exit 2
    fi
    echo "race-slot: RACE_P $p x $slots slot(s) = $((p * slots)) <= ncpu/2 = $half (ncpu $ncpu)"

[group('verify')]
_test-tier2-sweep SHARD TOTAL: _ci-race-guard
    #!/usr/bin/env bash
    set -euo pipefail
    mkdir -p "$TMPDIR"
    p=$((10#{{ race_p }}))
    mapfile -t pkgs < <(bash scripts/go-sweep-shard.sh "{{ SHARD }}" "{{ TOTAL }}")
    if [ "${#pkgs[@]}" -eq 0 ]; then
        echo "test(T2): sweep shard {{ SHARD }}/{{ TOTAL }}: 0 packages" >&2
        exit 2
    fi
    echo "test(T2): sweep shard {{ SHARD }}/{{ TOTAL }}: ${#pkgs[@]} package(s) at -race + coverage (p $p)"
    go test "${pkgs[@]}" -p "$p" \
        -race -count=1 -coverprofile="$TMPDIR/cover-sweep-{{ SHARD }}.out" -covermode=atomic -timeout 20m

[group('verify')]
_test-tier2-heavy PKG: _ci-race-guard
    #!/usr/bin/env bash
    set -euo pipefail
    mkdir -p "$TMPDIR"
    module=$(go list -m)
    ceiling=$(bash scripts/go-sweep-shard.sh --heavy-ceiling "{{ PKG }}")
    slug="{{ PKG }}"
    slug="${slug//\//_}"
    echo "test(T2): heavy: {{ PKG }} at -race + coverage, ceiling $ceiling"
    go test -race -count=1 -timeout "$ceiling" \
        -coverprofile="$TMPDIR/heavy-${slug}.cover" -covermode=atomic "$module/{{ PKG }}"

[group('verify')]
_test-tier2-server SHARD TOTAL: _ci-race-guard
    #!/usr/bin/env bash
    set -euo pipefail
    mkdir -p "$TMPDIR"
    SERVER_SHARDS="{{ TOTAL }}" SERVER_SHARD_INDEX="{{ SHARD }}" just test-server

[group('verify')]
_ci-merge-cover DIR EXPECT="":
    #!/usr/bin/env bash
    set -euo pipefail
    mkdir -p "$TMPDIR"
    mapfile -t files < <(find "{{ DIR }}" -type f \( -name '*.cover' -o -name 'cover-*.out' \) | sort)
    if [ "${#files[@]}" -eq 0 ]; then
        echo "test(T2): merge-cover: no coverage profiles found under {{ DIR }}" >&2
        exit 1
    fi
    if [ -n "{{ EXPECT }}" ] && [ "${#files[@]}" -ne "{{ EXPECT }}" ]; then
        echo "test(T2): merge-cover: found ${#files[@]} profile(s) under {{ DIR }}, expected {{ EXPECT }}" >&2
        exit 1
    fi
    hdr=$(head -1 "${files[0]}")
    case "$hdr" in mode:*) ;; *) echo "test(T2): merge-cover: bad header '$hdr' in ${files[0]}" >&2; exit 1 ;; esac
    {
        printf '%s\n' "$hdr"
        for f in "${files[@]}"; do
            fh=$(head -1 "$f")
            if [ "$fh" != "$hdr" ]; then
                echo "test(T2): merge-cover: header mismatch in $f (got '$fh', want '$hdr')" >&2
                exit 1
            fi
            tail -n +2 "$f"
        done
    } > "$TMPDIR/cover-total.out"
    pct=$(go tool cover -func="$TMPDIR/cover-total.out" | tail -1 | awk '{print $3}')
    echo "test(T2): merged ${#files[@]} profile(s) — coverage: $pct total — profile: $TMPDIR/cover-total.out"

# The Tier-3 non-Go-race tail in ONE serial sequence (web build + e2e +
# journeys + dogfood + web gates + docs), for a box of your own. CI runs
# the same content as parallel jobs on pushes to main (ci.yaml:
# `journeys`, `e2e-dogfood`, `web`, `ci-checks`; openspec
# fix-ci-split-release-tail). `_web-build` runs before `journey` so
# `_journey-serve`'s scratch binary embeds the built SPA.
[group('release')]
_ci-release-tail:
    #!/usr/bin/env bash
    set -euo pipefail
    just _web-build
    just e2e
    just journey
    just journey-clean
    just dogfood-loop
    just dogfood-clean
    just _web-test
    just _docs-build
    bash scripts/check-skill-links.sh
    echo "release(T3): tail green — web build + e2e + journeys + dogfood + web gates + docs"

# (internal) the committed-tree pin: orphans, then the version and sqlc diff.
# Absent binary: SKIPPED locally, FAILS when CI is set.
[group('verify')]
_sqlc-check:
    #!/usr/bin/env bash
    set -uo pipefail
    rc=0
    for f in internal/db/queries/*.sql.go; do
        [ -e "$f" ] || continue
        [ -f "${f%.go}" ] || { echo "sqlc: orphan $f (no ${f%.go}); delete it or restore its query file" >&2; rc=1; }
    done
    if ! command -v sqlc >/dev/null 2>&1; then
        if [ -n "${CI:-}" ]; then
            echo "sqlc: FAIL (sqlc {{ sqlc_version }} not installed; CI must install it)" >&2; exit 1
        fi
        echo "sqlc: SKIPPED (sqlc {{ sqlc_version }} not installed; install: go install github.com/sqlc-dev/sqlc/cmd/sqlc@{{ sqlc_version }})"
        exit $rc
    fi
    just _sqlc-version || exit 1
    sqlc diff || { echo "sqlc: generated code is stale or hand-edited: change the query or the schema, then just sqlc" >&2; rc=1; }
    exit $rc

# The vitest pool's width for every recipe that runs the web unit suite
# (openspec fix-micro-2026-12-05-tools, R2; the master's ruling of 2026-12-04:
# "the web lanes' last gate must cap its workers"): one script,
# scripts/web-workers.sh — TESTORAMA_WEB_WORKERS when set (a positive
# integer; anything else exits 2 before any test runs), else half the
# cores on a shared box (four when its one-minute load is above 12:
# openspec improve-build-time, R3), the engine's own default (the cores
# less one) under CI. Read once per just invocation (just evaluates every assignment
# when the justfile loads), so a refused value refuses EVERY recipe before its first
# line, not the web gates alone. The Go cap binds Node by nothing:
# this is the web gate's own. The flag rides WITHOUT a `--`: pnpm hands
# the rest to the script either way, and vitest reads everything after a
# `--` as a file filter.
web_workers := shell("bash scripts/web-workers.sh")

# Web vitest only — the Tier-1/2 web slice (the FULL web gates stay in
# _web-test / Tier 3).
[group('web')]
_web-vitest:
    cd web && pnpm run test --maxWorkers={{ web_workers }}

# TIER 3 — `just release` (hours, the merge-to-main gate): EVERYTHING —
# fmt, lint, builds, the full race battery (all ITs, no carve-outs),
# e2e, journeys, dogfood, the full web gates, docs. `just release cut
# [major|minor|patch] [--pre X]` is the version cut (_release-cut) —
# that flow TAGS a release and never ran tests; the tier battery does.
[group('release')]
release what="" *rest:
    #!/usr/bin/env bash
    case "{{ what }}" in
        "")   exec just _ci-release ;;
        cut)  exec just _release-cut {{ rest }} ;;
        *) echo "usage: just release            # the Tier-3 verify battery (everything)" >&2;
            echo "       just release cut [major|minor|patch] [--pre rc|beta|alpha]  # the version cut" >&2; exit 2 ;;
    esac

# The Tier-3 battery itself: cheap gates first (fail fast), then the
# long poles. dogfood-loop leaves a browsable server by design — the
# tier cleans up after itself (a gate leaves no state behind).
[group('release')]
_ci-release:
    #!/usr/bin/env bash
    set -euo pipefail
    just fmt
    just lint
    just _sqlc-check
    just build
    just _build-thin
    just _test-full
    just e2e
    just journey
    just dogfood-loop
    just dogfood-clean
    just _web-test
    just _web-build
    just _docs-build
    bash scripts/check-skill-links.sh
    echo "release(T3): everything green — full battery + e2e + journeys + dogfood + web + docs"

# Regenerate api/openapi-v1.json (the committed OpenAPI artifact, spec 10).
# The golden test (internal/server/openapi_test.go) fails CI on drift.
[group('generate')]
openapi:
    @mkdir -p "$TMPDIR"
    go run ./cmd/testorama openapi > api/openapi-v1.json

# Regenerate schemas/config.v1.json + config.latest.json — the two
# committed JSON Schema artifacts for testorama.toml (alpha policy: only
# the major float and latest are published), generated FROM the loader's
# mirror struct (openspec: add-config-schema; single source of truth).
# The golden test (internal/config/schema_test.go) fails CI on drift —
# same discipline as `just openapi`.
[group('generate')]
config-schema:
    @mkdir -p "$TMPDIR"
    go test ./internal/config -run TestSchemaGolden -update-golden

# Regenerate internal/db/queries from sqlc.yaml (the only way; never by hand)
[group('generate')]
sqlc: _sqlc-version
    sqlc generate

# (internal) the pin's version check: absent or another version fails, naming the install line
_sqlc-version:
    #!/usr/bin/env bash
    set -euo pipefail
    install="go install github.com/sqlc-dev/sqlc/cmd/sqlc@{{ sqlc_version }}"
    command -v sqlc >/dev/null 2>&1 || { echo "sqlc: sqlc {{ sqlc_version }} not installed; install: $install" >&2; exit 1; }
    have=$(sqlc version)
    [ "$have" = "{{ sqlc_version }}" ] || { echo "sqlc: found $have, the pin is {{ sqlc_version }}; install: $install" >&2; exit 1; }

### demo ### — runnable example suite + live agent lane (openspec: add-demo-examples)
#
# One command from clean clone to a finished, queryable test run: `just demo all`
# (DEVELOPMENT.md). Auth story: TESTORAMA_AUTH=none on a loopback bind
# (spec 08 dev mode — the server refuses that mode on non-loopback binds),
# so the agent needs no key. 8670 (not the crowded 8080); override with DEMO_PORT.

demo_port := env_var_or_default("DEMO_PORT", "8670")
demo_base := env_var_or_default("DEMO_BASE", "http://127.0.0.1") + ":" + demo_port

# Build + start the demo server in the background (sqlite + fs storage under
# .demo/, auth-free loopback). Idempotent: re-runs reuse a live server.
[group('demo')]
_demo-serve:
    #!/usr/bin/env bash
    set -euo pipefail
    mkdir -p .demo
    # ONE shell for the whole recipe: the early return must end the
    # RECIPE, not one recipe line's shell (the both-messages bug).
    if [ -f .demo/serve.pid ] && kill -0 "$(cat .demo/serve.pid)" 2>/dev/null \
        && curl -sf {{ demo_base }}/healthz >/dev/null 2>&1; then
        echo "demo: server already running (pid $(cat .demo/serve.pid)) at {{ demo_base }}"
        exit 0
    fi
    go build -ldflags="-X github.com/burgdev/testorama/internal/version.Version=edge-$(git rev-parse --short HEAD)" \
        -o .demo/testorama ./cmd/testorama
    # .demo/bind (optional, gitignored): the host's persistent demo bind
    # (e.g. "0.0.0.0:8670" for LAN access) + allowed hosts — survives
    # rebuilds so `just demo rebuild` never silently drops to loopback.
    BIND=${DEMO_ADDR:-127.0.0.1:{{ demo_port }}}
    [ -f .demo/bind ] && BIND=$(cat .demo/bind)
    HOSTS=""
    case "$BIND" in 127.0.0.1*|localhost*|\[::1\]*) ;; *) HOSTS=$(cat .demo/bind-hosts 2>/dev/null || echo "home,home.*,localhost,127.0.0.1") ;; esac
    echo "demo: starting server at $BIND — auth=none, sqlite+fs under .demo/, log .demo/serve.log${HOSTS:+ (hosts: $HOSTS)}"
    ( TESTORAMA_ADDR="$BIND" \
        TESTORAMA_AUTH_ALLOWED_HOSTS="$HOSTS" \
        TESTORAMA_DB=sqlite://.demo/testorama.db \
        TESTORAMA_STORAGE=fs://.demo/data \
        TESTORAMA_AUTH=none \
        ./.demo/testorama serve --insecure >> .demo/serve.log 2>&1 & echo $! > .demo/serve.pid )
    # THE WINDOW (openspec add-test-strategy task 4.7, laws L2 and L3): the
    # wait ends on the FACT, /healthz answering, and the clock only bounds
    # it. What the bound proves: a start on a FRESH database (the
    # migrations run before the server answers) reaches /healthz on a
    # saturated box. Measured quiet: 0.3 s (0.27, 0.27 and 0.53 s for three
    # fresh databases at load 7, 2026-11-29; 2.7 s for the first start of a
    # freshly built binary at load 17). Saturated: about 15 s, the stage-3
    # lane's finding (/healthz held about 15 s after "serving on"), where
    # the old window (60 polls x 0.25 s, a 15 s clock) lost the race. The
    # bound is 60 s: 4x the saturated start, 200x the quiet one (sized by
    # the saturated observation, since the quiet time says nothing about a
    # starved start). A server that never answers still fails inside the
    # bound, and the line names it; a server whose recorded pid has ended
    # fails at once (its log says why) instead of waiting the bound out.
    bound=60
    started=$SECONDS
    pid=$(cat .demo/serve.pid)
    echo "demo: waiting for {{ demo_base }}/healthz (up to ${bound}s)"
    while :; do
        if curl -sf {{ demo_base }}/healthz >/dev/null 2>&1; then
            echo "demo: server ready ({{ demo_base }}/healthz, $((SECONDS - started))s)"
            exit 0
        fi
        if ! kill -0 "$pid" 2>/dev/null; then
            echo "demo: server (pid $pid) ended before it answered {{ demo_base }}/healthz: check .demo/serve.log" >&2
            exit 1
        fi
        if [ $((SECONDS - started)) -ge "$bound" ]; then
            echo "demo: server did not answer {{ demo_base }}/healthz within ${bound}s: check .demo/serve.log" >&2
            exit 1
        fi
        sleep 0.25
    done

# Run the example suite once, local only (no server, no upload). Fails by
# design: the suite ships a deterministic failure palette (DEVELOPMENT.md).
[group('demo')]
_demo-tests:
    @cd examples/demo/tests/python && uv sync && uv run pytest

# Live lane, N cycles: each pytest run is its OWN test run (fresh ref +
# fresh watcher per cycle) — `runs=3` yields three history entries. SSE
# runs once across all cycles. DEMO_SEED, when unset, varies per cycle
# (2+cycle: cycle 1 = seed 3, the old deterministic default) so larger
# histories are deterministic yet varied. The agent.log holds the LAST
# cycle (what _demo-all's counter check inspects).
[group('demo')]
_demo-live runs="1" non_clean="": _demo-serve
    #!/usr/bin/env bash
    set -euo pipefail
    NONCLEAN="{{ non_clean }}"
    # A previous run's watcher pidfile: the pid is verified against THIS
    # worktree's demo binary (argv watch) before any signal (design 6.4,
    # RULING R11; a stale file naming a reused pid must never kill a
    # stranger). The script's line says what it found.
    bash scripts/stop-recorded-pid.sh .demo/agent.pid "$(pwd)/.demo/testorama" watch
    echo "demo: fresh results dir + deps"
    rm -rf examples/demo/tests/python/.allure-results && mkdir -p examples/demo/tests/python/.allure-results
    (cd examples/demo/tests/python && uv sync)
    curl -sN --max-time 300 {{ demo_base }}/api/v1/events > .demo/sse.log 2>&1 & echo $! > .demo/sse.pid
    # Default: the dir is wiped before EACH pytest run — one cycle = one clean
    # run of its own. non-clean (Allure parity, the dir is the launch): never
    # wipe between cycles AND all cycles share ONE testrun ref — the
    # accumulated attempts land as retries of that single run, exactly like
    # allure's Retries tab on an uncleaned results dir.
    SHARED_REF="${DEMO_TESTRUN_REF:-demo-$(date +%Y%m%d%H%M%S)}"
    for cycle in $(seq 1 {{ runs }}); do
        if [ -z "$NONCLEAN" ]; then
            rm -rf examples/demo/tests/python/.allure-results && mkdir -p examples/demo/tests/python/.allure-results
            echo "demo: cycle $cycle/{{ runs }} — clean dir, own testrun ref + watcher"
            echo "$SHARED_REF-$cycle" > .demo/testrun-ref
            TITLE="Python demo suite #$cycle"
        else
            echo "demo: cycle $cycle/{{ runs }} — non-clean (dir keeps accumulating), ONE shared run"
            echo "$SHARED_REF" > .demo/testrun-ref
            TITLE="Python demo suite (non-clean, one run)"
        fi
        ./.demo/testorama watch --api-url {{ demo_base }} --project demo \
            --testrun-ref $(cat .demo/testrun-ref) --title "$TITLE" \
            --results-dir examples/demo/tests/python/.allure-results > .demo/agent.log 2>&1 \
            & echo $! > .demo/agent.pid
        (cd examples/demo/tests/python && DEMO_SEED="${DEMO_SEED:-$((2+cycle))}" uv run pytest) || echo "demo: pytest reported failures (the demo suite ships them on purpose)"
        echo "demo: letting the watcher batch-upload everything (settle 0.3s + debounce 0.5s + rerun delay)…"
        # Wait for the watcher to boot AND UPLOAD: poll for a counters=
        # line (the batch/finish lines — testrunId= alone matches the
        # watcher's own create line at boot, and matching that kills the
        # watcher before its debounce ever fires, finishing every cycle
        # with zero counters — the 03089cf regression, seen 3/3 on a
        # loaded box). A loaded box can take longer than any fixed sleep
        # — the old blind `sleep 3` raced the grep under pipefail and
        # killed the recipe at a random cycle, orphaning the watcher.
        # 30s ceiling, then fall through gracefully: the LID extract
        # below is failure-tolerant either way. The watcher is then
        # ended through the one verified script (TERM, a stated bound,
        # KILL): its pidfile names THIS worktree's binary or it is left
        # alone.
        for i in $(seq 1 120); do
            grep -q 'lifecycle=finished\|counters=' .demo/agent.log 2>/dev/null && break
            sleep 0.25
        done
        bash scripts/stop-recorded-pid.sh .demo/agent.pid "$(pwd)/.demo/testorama" watch
        # || true: an unbooted watcher must degrade this cycle's echo, not
        # kill the tour (pipefail + empty grep = exit 1)
        LID=$(grep -o 'testrunId=[^ ]*' .demo/agent.log 2>/dev/null | head -1 | cut -d= -f2 || true)
        state=$(curl -sf {{ demo_base }}/api/v1/projects/demo/testruns/$LID) || state=""
        if [ -n "$state" ]; then
            echo "demo: cycle $cycle test run $LID → $(echo "$state" | uv run --project examples/demo/tests/python python -c 'import json,sys; d=json.load(sys.stdin)["data"]; print(d["lifecycle"], d.get("verdict",""))')"
        fi
        echo "demo: report viewer → {{ demo_base }}/testruns/$LID/report/"
    done

# Full tour: live run + SSE evidence + counter check + viewer URL.
# Expected: passed=12 failed=3 broken=2 skipped=1 total=18 (+flaky=1 when the
# seeded strike hits and a rerun passes; DEMO_SEED defaults to 3 in _demo-live
# so the default run is deterministic) — 13 palette items (test_demo.py) + 5
# steps-view generator items (test_step_tree.py: deep hierarchies, large
# shared stages). pytest prints "4 failed" = these failed+broken;
# allure-pytest separates the vocabularies.
# NOTE: this just version does not interpolate placeholder braces in
# parenthesized dependencies — pass the arg positionally via subprocess.
[group('demo')]
_demo-all runs="1" non_clean="":
    @just _demo-live {{ runs }} {{ non_clean }}
    @LID=$(grep -o 'testrunId=[^ ]*' .demo/agent.log | head -1 | cut -d= -f2); \
        curl -sf {{ demo_base }}/api/v1/projects/demo/testruns/$LID \
        | uv run --project examples/demo/tests/python python -c 'import json,sys; d=json.load(sys.stdin)["data"]; c=d["counters"]; print("demo: counters  passed=%d failed=%d broken=%d skipped=%d flaky=%d total=%d (verdict: %s)" % (c["passed"],c["failed"],c["broken"],c["skipped"],c["flaky"],c["total"],d.get("verdict","?")))'
    # the SSE capture ends through the verified script too: the pid must be
    # curl with /api/v1/events on its command line (any curl on the shared
    # box is not enough)
    @bash scripts/stop-recorded-pid.sh .demo/sse.pid "$(readlink -f "$(command -v curl)")" /api/v1/events
    @echo "demo: SSE sample (first frames, .demo/sse.log):"; head -6 .demo/sse.log 2>/dev/null || echo "  (no frames captured — see DEVELOPMENT.md > troubleshooting)"
    @echo "demo: done — browse the viewer URL above or stop everything with: just demo clean"

# Stop the demo server (keeps .demo data — `just demo clean` wipes it).
_demo-stop:
    #!/usr/bin/env bash
    # Stop by PID FILE first, then by PORT. Every signal goes through
    # scripts/stop-recorded-pid.sh, which verifies that the pid's
    # EXECUTABLE is THIS worktree's demo binary (argv serve) before any
    # TERM (design 6.4, RULING R11: a stale pidfile naming a reused pid
    # must never kill a stranger, and a command line naming
    # .demo/testorama is true of every worktree's server). A pid that is
    # not ours is left alone and said so. The port check that follows
    # is the fact: a port still held is either OUR server under a stale
    # pidfile (the holder is checked the same way, through --pid, and
    # stopped) or a foreign process, which is NEVER killed (honest
    # error, exit 1).
    bash scripts/stop-recorded-pid.sh .demo/serve.pid "$(pwd)/.demo/testorama" serve
    holder=$(ss -tlnp 2>/dev/null | grep ':{{ demo_port }} ' | grep -oP 'pid=\K[0-9]+' | head -1 || true)
    if [ -n "$holder" ]; then
        echo "demo: port {{ demo_port }} is still held by pid $holder after the pidfile's verdict: checking the holder the same way"
        bash scripts/stop-recorded-pid.sh --pid "$holder" "$(pwd)/.demo/testorama" serve
        holder=$(ss -tlnp 2>/dev/null | grep ':{{ demo_port }} ' | grep -oP 'pid=\K[0-9]+' | head -1 || true)
        if [ -n "$holder" ]; then
            echo "demo: port {{ demo_port }} is held by pid $holder, which is not our demo server (the line above says what it runs): leaving it alone" >&2
            exit 1
        fi
        echo "demo: stopped the stale server that held port {{ demo_port }} (the pidfile did not name it; data kept, .demo/)"
    elif [ -f .demo/serve.pid ]; then
        echo "demo: stop done as the pidfile's line above says (data kept, .demo/)"
    else
        echo "demo: no server running"
    fi
    rm -f .demo/serve.pid

# Rebuild EVERYTHING the demo serves (web dist first, then the embedding
# binary) and restart. `restart` alone re-embeds the CURRENT dist — after
# web/ changes use rebuild (the stale-bundle lesson).
[group('demo')]
_demo-rebuild: _web-build _demo-restart

# Restart the demo server (stop + serve; data kept). DEMO_ADDR /
# TESTORAMA_AUTH_INSECURE_BIND pass through for a tailscale-style bind.
_demo-restart: _demo-stop
    @just _demo-serve

# Stop server/agent/SSE capture and wipe all demo state.
[group('demo')]
_demo-clean:
    # Every signal through the one verified script, one expectation per
    # pidfile (RULING R11): a file naming a stranger's pid stops nothing.
    @bash scripts/stop-recorded-pid.sh .demo/serve.pid "$(pwd)/.demo/testorama" serve
    @bash scripts/stop-recorded-pid.sh .demo/agent.pid "$(pwd)/.demo/testorama" watch
    @bash scripts/stop-recorded-pid.sh .demo/sse.pid "$(readlink -f "$(command -v curl)")" /api/v1/events
    # NONSTANDARD_DEMO_GUARD: .demo sometimes carries OWNER data (real
    # uploads). Refuse to wipe beyond the standard seed footprint unless
    # DEMO_FORCE=1 (the 2026-11-20 wipe lesson; web/scripts/demo-seed.sh
    # carries the same guard). Two pre-existing defects fixed here with
    # the seed's (design 6.5): `$$` is NOT an escape in just (1.40 passes
    # it through, so `sh` read `DBSZ=<pid>(du ...)` and the recipe died
    # with a syntax error whenever .demo/ existed: the guard never ran;
    # and just runs these lines under `sh -cu`, where a bare $DEMO_FORCE
    # unset dies as "parameter not set", so it is read as ${DEMO_FORCE:-}),
    # and `du -m <dir>` prints one line per subdirectory, so the sizes
    # are read with `du -sm`, one line, the total.
    @if [ -d .demo ] && [ -z "${DEMO_FORCE:-}" ]; then \
        DBSZ=$(du -sm .demo/testorama.db 2>/dev/null | cut -f1); DBSZ=${DBSZ:-0}; \
        BLOBSZ=$(du -sm .demo/data 2>/dev/null | cut -f1); BLOBSZ=${BLOBSZ:-0}; \
        if [ "$DBSZ" -gt 8 ] || [ "$BLOBSZ" -gt 64 ]; then \
            echo "demo guard: .demo carries ${DBSZ}MB db + ${BLOBSZ}MB blobs (beyond the standard seed)."; \
            echo "This looks like real data. Set DEMO_FORCE=1 to wipe it anyway."; \
            echo "To seed fresh without wiping this demo, 'just docs screenshots' shoots a scratch demo of its own; to wipe this one once its data is disposable, DEMO_FORCE=1."; \
            exit 1; \
        fi; \
    fi
    @rm -rf .demo examples/demo/tests/python/.allure-results
    @echo "demo: removed .demo/ and examples/demo/tests/python/.allure-results"

### release ### — one-command release prep, CI does the publishing
# (openspec: add-ci-release, add-ci-build-labels; full guide in
# DEVELOPMENT.md)
#
# `just release cut [major|minor|patch] [--pre rc|beta|alpha]`
# (the bare `just release` is the Tier-3 verify battery now):
#   1. computes the next version from the latest strict vX.Y.Z tag
#      (v0.0.0 base; prerelease tags never feed the version math).
#      Without --pre that's the stable vX.Y.Z; with --pre it is
#      vX.Y.Z-<pre>.N where N = max existing prerelease number of the
#      TARGET version + 1 (v0.3.0-rc.1 → v0.3.0-rc.2; fresh target →
#      v0.3.0-rc.1) — see DEVELOPMENT.md > Prereleases.
#   2. git-cliff rewrites CHANGELOG.md and every non-empty changelogs/*.md
#      for the new tag (labels come from the GitHub API — export
#      GITHUB_TOKEN first), then scripts/changelog-prerelease.py applies
#      the prerelease lifecycle: a prerelease cut keeps its section with
#      an auto pre-release note under the header, and puts every EARLIER
#      prerelease section back as its own tag holds it (`restore`: the
#      render prints pull-request-matched commits alone, so a
#      pre-release's hand-worded lines live in the tagged file alone —
#      the alpha.8 confirmation's D2, fix-release-notes-keep-alphas); the
#      stable cut folds all same-version prerelease sections into it
#      (union of entries, dedup by PR number — the long-run changelog shows
#      stable sections only). A domain changelog with no matching PRs is not
#      written, and an existing one that renders empty is removed —
#      untouched domains stay out of the repo until their first PR.
#   3. warns when BREAKING-labeled PRs are merged below the chosen level
#      (bump rules: 0.x → breaking means MINOR; 1.0+ → MAJOR)
#   4. commits "Release <tag>" + creates the annotated tag — and NEVER
#      pushes. Review, then: git push origin <branch> <tag> — the tag
#      push triggers .github/workflows/release.yml. Stable cuts get the
#      full flow (binaries + GitHub Release + ghcr vX.Y.Z/X.Y/latest +
#      docs); prereleases get a GitHub Release marked prerelease with the
#      same archives + the ghcr <tag> images (server, UI, client) — no
#      promotion, no docs (openspec add-prerelease-client-assets, the
#      reversal of the Dec 15 "no pre release" ruling).
[group('release')]
_release-cut *args:
    #!/usr/bin/env bash
    set -euo pipefail
    # just hands recipe args to shebang recipes via interpolation only.
    # Route them through a quoted heredoc (body is never parsed as code)
    # instead of interpolating into the script — a stray argument can't
    # become shell syntax. Newlines are stripped from the interpolation
    # first: a newline in an arg could smuggle a fake JUST_ARGS delimiter
    # line and end the heredoc early, so replace() keeps the transport a
    # single line (quotes and $() stay inert inside the quoted heredoc).
    mkdir -p "$TMPDIR"

    read -r -a argv <<'JUST_ARGS'
    {{ replace(args, "\n", " ") }}
    JUST_ARGS
    set -- "${argv[@]}"

    die() { echo "release: $*" >&2; exit 1; }

    command -v git-cliff >/dev/null 2>&1 || { \
        echo "release: git-cliff is not installed — https://git-cliff.org (DEVELOPMENT.md)"; exit 1; }
    command -v python3 >/dev/null 2>&1 || { \
        echo "release: python3 is not installed — the changelog prerelease lifecycle needs it"; exit 1; }

    # Arguments: an optional level (major|minor|patch, default patch) and
    # an optional --pre <channel>. Order-free; unknown args abort.
    level=""
    pre=""
    while [ $# -gt 0 ]; do
        case "$1" in
            --pre)
                [ $# -ge 2 ] || die "--pre needs a channel: --pre rc|beta|alpha"
                pre="$2"; shift 2 ;;
            major|minor|patch)
                [ -z "$level" ] || die "level given twice ('$level' and '$1')"
                level="$1"; shift ;;
            *) die "unrecognized argument '$1' — usage: just release cut [major|minor|patch] [--pre rc|beta|alpha]" ;;
        esac
    done
    [ -n "$level" ] || level=patch
    case "$pre" in
        ""|rc|beta|alpha) ;;
        *) die "--pre channel must be rc, beta or alpha (got '$pre')" ;;
    esac
    if [ -z "${GITHUB_TOKEN:-}" ]; then
        echo "release: GITHUB_TOKEN is not set — changelog labels are read from the GitHub API."
        echo "         export GITHUB_TOKEN=\$(gh auth token), then retry (DEVELOPMENT.md)"
        exit 1
    fi

    # Latest STRICT vX.Y.Z tag = bump base (v0.0.0 before the first
    # release). Prerelease tags are filtered out here on purpose: they
    # never feed the version math (and the tag_pattern in .cliff/*.toml
    # renders their sections only during their own lifecycle).
    cur=$(git tag --list | { grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' || true; } \
        | sort -V | tail -1)
    [ -n "$cur" ] || cur=v0.0.0
    git rev-parse -q --verify HEAD >/dev/null
    if ! git diff-index --quiet HEAD --; then
        echo "release: working tree has tracked changes — commit or stash first"; exit 1
    fi
    IFS=. read -r M m p <<<"${cur#v}"

    base="v$((M+1)).0.0"
    [ "$level" = minor ] && base="v$M.$((m+1)).0"
    [ "$level" = patch ] && base="v$M.$m.$((p+1))"

    if [ -n "$pre" ]; then
        # Prerelease: N = max existing <base>-<pre>.* + 1 (1 when none).
        if git rev-parse -q --verify "refs/tags/$base" >/dev/null; then
            die "stable tag $base already exists — prereleases target the NEXT version; pick a higher level"
        fi
        last=$(git tag --list "$base-$pre.*" | sed "s|^$base-$pre\.||" \
            | { sort -n | tail -1 || true; })
        next="$base-$pre.$(( ${last:-0} + 1 ))"
    else
        next="$base"
        if git rev-parse -q --verify "refs/tags/$next" >/dev/null; then
            die "tag $next already exists"
        fi
    fi

    # BREAKING-label gate: list BREAKING-labeled PRs merged since the base
    # tag and warn when the chosen level is below what breaking changes
    # require (minor while 0.x, major from 1.0). gh missing/unauthed →
    # notice + skip.
    rank() { case "$1" in patch) echo 0 ;; minor) echo 1 ;; *) echo 2 ;; esac; }
    breaking_prs=""
    if command -v gh >/dev/null 2>&1 && gh auth status >/dev/null 2>&1; then
        args=(--label BREAKING --state merged --json number,title --jq '.[] | "  #\(.number)  \(.title)"')
        if [ "$cur" != "v0.0.0" ]; then
            since=$(git log -1 --format=%cI "$cur" 2>/dev/null || true)
            [ -n "$since" ] && args+=(--search "merged:>=$since")
        fi
        breaking_prs=$(gh pr list "${args[@]}" 2>/dev/null || true)
    else
        echo "release: gh CLI not available or not authenticated — SKIPPING the breaking check."
        echo "         Verify manually: no BREAKING-labeled PRs merged since $cur"
    fi
    required=minor
    [ "$M" -ge 1 ] && required=major
    if [ -n "$breaking_prs" ] && [ "$(rank "$level")" -lt "$(rank "$required")" ]; then
        echo "release: ⚠️  BREAKING-labeled PRs merged but level '$level' is below the required '$required':"
        echo "$breaking_prs"
        read -r -p "release: bump to $next anyway? [y/N] " ans
        [ "$ans" = "y" ] || { echo "release: aborted"; exit 1; }
    elif [ -n "$breaking_prs" ]; then
        echo "release: BREAKING-labeled PRs included, level '$level' covers the required '$required':"
        echo "$breaking_prs"
    fi

    echo "release: $cur → $next — regenerating CHANGELOG.md + changelogs/"
    git-cliff --config .cliff/cliff.toml --tag "$next" -o CHANGELOG.md

    # Prerelease lifecycle: a prerelease cut KEEPS its section (with the
    # auto note) and folds any older prerelease tags that re-rendered;
    # a stable cut folds everything into its own section — and when the
    # unreleased range was empty (stable cut right after the last rc,
    # no commits in between) cliff renders no new section at all, so
    # the fold synthesizes it from the rc sections.
    if [ -n "$pre" ]; then
        fold_args=(--keep-version "${base#v}")
    else
        fold_args=(--fold-into "${next#v}")
    fi
    python3 scripts/changelog-prerelease.py fold --file CHANGELOG.md \
        ${fold_args[@]+"${fold_args[@]}"}

    # A pre-release cut keeps every EARLIER pre-release section as its own tag
    # holds it (openspec fix-release-notes-keep-alphas, the alpha.8
    # confirmation's D2): the render above prints pull-request-matched commits
    # alone, so a pre-release's hand-worded lines live in the tagged file and
    # would vanish here. The section being cut stays as rendered (its tag does
    # not exist yet). The stable cut's fold drops the prerelease sections by
    # design: no restore there. A missing tag stops the cut before the commit.
    if [ -n "$pre" ]; then
        python3 scripts/changelog-prerelease.py restore --file CHANGELOG.md \
            --except "${next#v}"
    fi

    # Per-domain changelogs: each config filters to its domain:X label.
    # A render with no version sections (no matching PRs ever) leaves the
    # file unwritten; a previously-written file that renders empty now is
    # removed — plugin/web stay out of the repo until their first PR.
    tmp=$(mktemp)
    trap 'rm -f "$tmp"' EXIT
    for pair in API:api CLI:cli PLUGIN:plugin WEB:web; do
        name=${pair%%:*}; dom=${pair##*:}
        git-cliff --config ".cliff/cliff-$dom.toml" --tag "$next" -o "$tmp"
        if grep -Eq '^[[:space:]]*## ' "$tmp"; then
            if [ -n "$pre" ]; then
                python3 scripts/changelog-prerelease.py fold --file "$tmp" \
                    --keep-version "${base#v}"
            else
                python3 scripts/changelog-prerelease.py fold --file "$tmp" \
                    --fold-into "${next#v}"
            fi
            mkdir -p changelogs && mv "$tmp" "changelogs/$name.md"
        else
            rm -f "changelogs/$name.md"
        fi
    done

    # Schema freshness gate (openspec: add-config-schema; alpha policy:
    # only config.v1.json + config.latest.json are published — no
    # release-tag snapshots, git history keeps every shipped state).
    [ -f schemas/config.latest.json ] || { \
        echo "release: schemas/config.latest.json is missing — run just config-schema"; exit 1; }
    go test ./internal/config -run TestSchemaGolden || { \
        echo "release: schemas/ is stale — run just config-schema"; exit 1; }

    git add CHANGELOG.md
    [ -d changelogs ] && git add -A -- changelogs
    if git diff --cached --quiet; then
        echo "release: changelogs unchanged — nothing to release"; exit 1
    fi
    git commit -m "Release $next"
    git tag -a "$next" -m "Release $next"

    echo ""
    echo "release: $next committed and tagged (NOT pushed). Next steps:"
    echo "  1. review:    git show $next"
    echo "  2. publish:   git push origin $(git branch --show-current) $next"
    if [ -n "$pre" ]; then
        echo "  3. CI:        release.yml — GitHub prerelease $next (the archives + checksums) + ghcr images $next (server, UI, client; no X.Y/latest promotion)"
    else
        echo "  3. CI:        release.yml builds binaries + ghcr images (server, UI, client) + GitHub Release + docs"
    fi

### web ### — SPA workspace (openspec: add-ui-shell)
# Node is a BUILD-time dependency only, never at runtime: `just web build`
# compiles web/dist and go:embed's it via a generated bridge file
# (web/scripts/gen-embed.sh → web/distembed_gen.go). Without node, plain
# `go build` / `go test` stay green: web.Dist() is nil and the server
# answers / with a "UI not built" notice (web/web.go documents the contract).

# (internal) SYMLINKED-MODULES GUARD (openspec fix-micro-2026-12-12,
# item 2; ci-release "Three-tier verify ladder"): every working-tree
# recipe that runs `pnpm install` against `web/` runs this guard BEFORE
# its install (and before `_journey-serve` where the recipe starts a
# scratch server, or the compile slot on `_web-build`), save `journey`
# and `visual`, which skip the install through a link instead
# (`_web-check-linked-modules` below). On a shared dev
# box a clone often symlinks `web/node_modules` to the worktree's
# install; `pnpm install --frozen-lockfile` resolves to remove
# `node_modules` and re-create it, wiping every lane's and the demo's
# shared install (stopped on 2026-12-12 only by a missing TTY). Law: a
# clone that runs an installing gate carries a real, private install.
# `[ -L ... ]` catches both a live symlink and a dangling one.
[group('web')]
_web-guard-modules:
    #!/usr/bin/env bash
    set -euo pipefail
    if [ -L web/node_modules ]; then
        target=$(readlink web/node_modules 2>/dev/null || true)
        echo "web-modules-guard: refused: web/node_modules is a symlink${target:+ (-> $target)}; pnpm install through a symlink can remove or rewrite the shared modules directory. Law: a clone that runs the gate carries a real, private install — remove the symlink (rm web/node_modules) and install privately (cd web && CI=true pnpm install --frozen-lockfile --prefer-offline)." >&2
        exit 2
    fi

# (internal) LINKED-MODULES CHECK (openspec fix-micro-2026-12-25, item
# 4): `journey` and `visual`, which lanes run by hand, accept a symlinked
# `web/node_modules` that resolves to a directory, and then run NO
# install: the guard above's law (never an install through the link)
# holds. A dangling link is refused before a scratch server starts.
[group('web')]
_web-check-linked-modules:
    #!/usr/bin/env bash
    set -euo pipefail
    if [ -L web/node_modules ] && [ ! -d web/node_modules ]; then
        echo "web-modules-check: refused: web/node_modules is a symlink (-> $(readlink web/node_modules)) that leads to no directory; point it at a real install, or remove it and install privately." >&2
        exit 2
    fi

# Install web workspace dependencies (node_modules/, gitignored).
# pnpm (pinned via web/package.json "packageManager" — corepack resolves
# it); frozen lockfile, same discipline as go.mod/go.sum.
[group('web')]
_web-install: _web-guard-modules
    cd web && pnpm install --frozen-lockfile

# Build the SPA (vue-tsc type-check + vite build), embed it, and rebuild
# the binary so bin/testorama serves the dashboard at /. THE COMPILE
# SLOT (openspec add-compile-slot, R-C1): _web-build is the slot around
# the steps, one take covering the pnpm build and the go build; the
# steps live in _web-build-steps, unslotted, and run only from here.
# THE WEB GATE (openspec improve-build-time, R3): the take is --web, so
# one type check or web bundle runs on the machine at a time, started
# only with the memory for it (TESTORAMA_WEB_MIN_GB).
[group('web')]
_web-build: _web-guard-modules
    bash scripts/compile-slot.sh --web just _web-build-steps

# (internal) _web-build's steps, verbatim; take them through _web-build
# (the compile slot), never directly.
[group('web')]
_web-build-steps: _web-guard-modules
    bash scripts/gen-web-buildinfo.sh
    cd web && pnpm install --frozen-lockfile && pnpm run build && bash scripts/gen-embed.sh
    go build -trimpath -ldflags="-s -w" -o bin/testorama ./cmd/testorama
    @echo "web-build: UI embedded — serve it: ./bin/testorama serve (dashboard at /)"

# The app WITHOUT the type check and WITHOUT an install (openspec
# fix-micro-2026-12-26-type-check-once): the build of a commit that is
# already checked (a reviewer's, an evidence pair's, a journey
# rebuild's). _web-build's steps with those two left out, through the
# web gate, so a clone whose node_modules is a link can run it. The
# implementer's check is `just web types`.
[group('web')]
_web-bundle: _web-check-linked-modules
    bash scripts/compile-slot.sh --web just _web-bundle-steps

# (internal) _web-bundle's steps; take them through _web-bundle (the
# compile slot), never directly.
[group('web')]
_web-bundle-steps: _web-check-linked-modules
    bash scripts/gen-web-buildinfo.sh
    cd web && pnpm run build:bundle && bash scripts/gen-embed.sh
    go build -trimpath -ldflags="-s -w" -o bin/testorama ./cmd/testorama
    @echo "web-bundle: UI embedded, no type check — serve it: ./bin/testorama serve (dashboard at /)"

# The type check alone, incremental and through the web gate, with NO
# install (openspec improve-build-time, R3): a clone whose node_modules
# is a link gets a gated check, where `just web build` refuses it.
[group('web')]
_web-types: _web-check-linked-modules
    cd web && bash ../scripts/compile-slot.sh --web pnpm run check

# Web workspace gates: type-check, unit tests (vitest), lint + the
# design-token lint (every referenced var(--tor-*) defined —
# openspec add-test-strategy layer 3) + the quarantine gate beside the
# vocabulary gate (openspec add-test-strategy task 5.5, law L7:
# scripts/check-quarantine.sh refuses an expected-failure annotation
# without its QUARANTINE marker, Reason and Owner, and a skip that
# carries the marker), so a red without a disposition fails the slice
# before any test runs. The type check alone goes through the web gate
# (openspec improve-build-time, R3); the suite runs outside it.
[group('web')]
_web-test:
    bash scripts/token-lint.sh
    bash scripts/check-vocabulary.sh
    bash scripts/check-quarantine.sh
    cd web && bash ../scripts/compile-slot.sh --web pnpm run check && pnpm run test --maxWorkers={{ web_workers }} && pnpm run lint

# Dev loop: demo server (auth=none loopback, .demo state — same one
# `just demo-serve` starts, reused if alive) + Vite HMR on :5173
# proxying /api, /files and /testruns to the Go server.
# DEMO_PORT= selects the backend port (default 8670).
[group('web')]
_web-dev: _demo-serve
    @echo "web-dev: SPA on http://127.0.0.1:5173 (HMR, proxies /api to {{ demo_base }})"
    cd web && TOR_API_TARGET={{ demo_base }} pnpm run dev

# Deterministic UI demo data: finished + live lanes through the public API
# (idempotent; `bash web/scripts/demo-seed.sh reset` wipes .demo first —
# openspec add-ui-shell). Live lanes are seeded seconds old, never finished.
[group('web')]
_web-demo-seed:
    bash web/scripts/demo-seed.sh

### dogfood ### — Testorama tests itself with real allure-go output
# (openspec: add-dogfood-tests; the local mirror of
# .github/workflows/dogfood.yml — full guide in DEVELOPMENT.md)
#
# The adapter (internal/dogfood) is inert unless TESTORAMA_DOGFOOD=1, so
# `just test` / `just ci` never write results and stay unchanged. The
# results dir accumulates uuid-named files across runs (like any
# allure-results dir); dogfood-loop wipes it first for deterministic
# counters.

dogfood_port := env_var_or_default("DOGFOOD_PORT", "18086")
dogfood_base := "http://127.0.0.1:" + dogfood_port
dogfood_results := "internal/dogfood/allure-results"

# Run the dogfood suite with allure output ON (TESTORAMA_DOGFOOD=1):
# real allure-go results land in internal/dogfood/allure-results/, and the
# in-suite drift guard (TestDogfoodRoundTrip) validates them through
# internal/ingest — the parser production uploads hit.
[group('dogfood')]
dogfood-test:
    #!/usr/bin/env bash
    set -euo pipefail
    export TMPDIR="$HOME/.tmp-ci"; mkdir -p "$TMPDIR"
    TESTORAMA_DOGFOOD=1 ALLURE_OUTPUT_PATH="$PWD/internal/dogfood" \
        go test ./internal/dogfood/... -count=1 -v -timeout 10m

# The full dogfood loop, exactly what CI runs: suite (allure output on) →
# ephemeral serve (loopback, auth=none) → testo upload the results →
# REST-verify run/counters/verdict against the files on disk. Leaves the
# server running so the report stays browsable (just dogfood-clean stops
# it and wipes .dogfood/).
[group('dogfood')]
dogfood-loop: build
    #!/usr/bin/env bash
    set -euo pipefail
    export TMPDIR="$HOME/.tmp-ci"; mkdir -p "$TMPDIR"
    base="{{ dogfood_base }}"; port="{{ dogfood_port }}"

    echo "dogfood: 1/4 suite (TESTORAMA_DOGFOOD=1, fresh results dir)"
    rm -rf {{ dogfood_results }}
    TESTORAMA_DOGFOOD=1 ALLURE_OUTPUT_PATH="$PWD/internal/dogfood" \
        go test ./internal/dogfood/... -count=1 -timeout 10m
    echo "dogfood: $(find {{ dogfood_results }} -name '*-result.json' | wc -l) result files"

    echo "dogfood: 2/4 ephemeral serve ($base, auth=none)"
    rm -rf .dogfood && mkdir -p .dogfood
    TESTORAMA_ADDR=127.0.0.1:$port TESTORAMA_DB=sqlite://.dogfood/dogfood.db \
        TESTORAMA_STORAGE=fs://.dogfood/data TESTORAMA_AUTH=none \
        ./bin/testorama serve > .dogfood/serve.log 2>&1 &
    echo $! > .dogfood/serve.pid
    for i in $(seq 1 60); do
        curl -sf "$base/healthz" >/dev/null && break
        sleep 0.25
    done
    curl -sf "$base/healthz" >/dev/null \
        || { echo "dogfood: server not ready — .dogfood/serve.log"; exit 1; }

    echo "dogfood: 3/4 upload through the product (batch lane)"
    ref="dogfood-local-$(date +%Y%m%d%H%M%S)"
    ./bin/testorama upload --api-url "$base" --project dogfood \
        --testrun-ref "$ref#1" --results-dir {{ dogfood_results }} \
        --title "Testorama dogfood (local)" --format json > .dogfood/upload.json
    cat .dogfood/upload.json

    echo "dogfood: 4/4 REST-verify the stored testrun"
    python3 internal/dogfood/verify-upload.py --api-url "$base" \
        --project dogfood --upload-json .dogfood/upload.json \
        --results-dir {{ dogfood_results }}
    id=$(python3 -c 'import json; print(json.load(open(".dogfood/upload.json"))["testrunId"])')
    echo "dogfood: report viewer → $base/testruns/$id/report/"

# Stop the dogfood server and wipe its state (results dir is kept).
[group('dogfood')]
dogfood-clean:
    # the pid is verified against this checkout's bin/testorama (argv serve)
    # before any signal (RULING R11)
    @bash scripts/stop-recorded-pid.sh .dogfood/serve.pid "$(pwd)/bin/testorama" serve
    @rm -rf .dogfood
    @echo "dogfood: removed .dogfood/"

### journey ### — the layered verification battery (openspec:
# add-test-strategy). Layer 1: Playwright journeys against a REAL
# server — the embedded dist, seeded demo data, a SCRATCH port and a
# SCRATCH DB (never the demo's 8670, never .demo/). Layer 2: the
# catchup battery. Layer 5: the parity-pair chore. Docs:
# DEVELOPMENT.md.

# The journey port: JOURNEY_PORT, else the lane workspace's port block
# (scripts/lane-port.sh reads the managed block of .env.local; openspec
# lane-workspaces-workz), else 8891. The fallback to 8891 sits INSIDE the
# shell call: just evaluates this variable as the justfile loads, for EVERY
# recipe, and a non-zero exit there fails them all, outside a workspace and
# in CI included.
journey_port := env_var_or_default("JOURNEY_PORT", shell("bash scripts/lane-port.sh 2>/dev/null || echo 8891"))
journey_base := "http://127.0.0.1:" + journey_port
# The scratch world's directory, relative to the repo root. journey-shards
# gives each shard its own (with its own JOURNEY_PORT).
journey_dir := env_var_or_default("JOURNEY_DIR", ".journey")

# Build + start the journey scratch server (idempotent: reuses a live
# one), then seed: the product demo data (web/scripts/demo-seed.sh —
# idempotent, pointed at the scratch DB) + the journey extras
# (seed-journey.sh: echarts attachment + grouping labels + the hide
# target). Mirrors the demo recipe's shape (version ldflags, healthz
# wait, auth=none loopback) but owns .journey/ state — the demo's
# pidfile/port must never be shared with the gate.
#
# One DETECTOR PLUGIN rides the scratch server (openspec
# add-detector-plugin-protocol, the journey of task 10): the test plugin
# in detector mode under .journey/plugins, registered through a config
# dir that holds plugins.yaml alone (TESTORAMA_CONFIG_DIR), so the
# candidates read lists a plugin type and the instance-plane plugin
# routes answer. Built from the current tree on every fresh start.
#
# READY means THIS checkout's server answers (openspec
# fix-small-2026-12-28-test-infra): scripts/wait-own-server.sh asks that
# the recorded pid holds the port, so a stranger's healthz refuses the
# recipe before a seed writes into another run's server.
[group('verify')]
_journey-serve:
    @mkdir -p {{ journey_dir }}
    @if [ -f {{ journey_dir }}/serve.pid ] && kill -0 $(cat {{ journey_dir }}/serve.pid) 2>/dev/null; then \
        echo "journey: server already running (pid $(cat {{ journey_dir }}/serve.pid)) at {{ journey_base }}"; \
        echo "journey: WARNING — reusing the RUNNING binary; a Go/seed change since it started is NOT in it (visual baselines and pairs would capture a stale build). Run 'just journey-clean' first to rebuild from the current tree" >&2; \
    else \
        go build -ldflags="-X github.com/burgdev/testorama/internal/version.Version=edge-$(git rev-parse --short HEAD)" \
            -o {{ journey_dir }}/testorama ./cmd/testorama; \
        mkdir -p {{ journey_dir }}/conf {{ journey_dir }}/plugins/testorama.journey.detector; \
        go build -o {{ journey_dir }}/plugins/testorama.journey.detector/testplugin ./internal/plugin/testplugin; \
        printf '%s\n' 'id: testorama.journey.detector' 'name: Journey detector plugin' 'version: 1.0.0' 'api: ">=1.2.0 <2.0.0"' 'entrypoint: ./testplugin' 'capabilities: [provider:triage.detector]' 'detectors:' '  - id: failing-file' '    types:' '      - {name: plugin:failing-file, role: primary}' > {{ journey_dir }}/plugins/testorama.journey.detector/plugin.yaml; \
        printf '%s\n' 'enabled: true' 'dir: '"$(pwd)"'/{{ journey_dir }}/plugins' 'defaults:' '  timeout: 2s' '  fail: fail-open' 'plugins:' '  - id: testorama.journey.detector' '    env:' '      TESTORAMA_TESTPLUGIN_DETECTOR_MODE: ok' '      TESTPLUGIN_DETECTOR_TYPE: failing-file' '      TESTPLUGIN_DETECTOR_ROLE: primary' > {{ journey_dir }}/conf/plugins.yaml; \
        echo "journey: starting scratch server at {{ journey_base }}: auth=none (loopback only), sqlite+fs under {{ journey_dir }}/, log {{ journey_dir }}/serve.log, one detector plugin (testorama.journey.detector)"; \
        (TESTORAMA_ADDR=127.0.0.1:{{ journey_port }} \
        TESTORAMA_CONFIG_DIR=$(pwd)/{{ journey_dir }}/conf \
        TESTORAMA_DB=sqlite://{{ journey_dir }}/testorama.db \
        TESTORAMA_STORAGE=fs://{{ journey_dir }}/data \
        TESTORAMA_AUTH=none \
        TESTORAMA_RATE_READ=6000 \
        TESTORAMA_IP_RATE_PER_MIN=-1 \
        ./{{ journey_dir }}/testorama serve >> {{ journey_dir }}/serve.log 2>&1 & echo $! > {{ journey_dir }}/serve.pid); \
    fi
    @bash scripts/wait-own-server.sh {{ journey_dir }}/serve.pid "$(pwd)/{{ journey_dir }}/testorama" {{ journey_port }} \
        || { echo "journey: see {{ journey_dir }}/serve.log" >&2; exit 1; }
    @echo "journey: server ready ({{ journey_base }}/healthz)"
    # DEMO_FORCE=1 (design 6.5, RULING R9): .journey/ is THIS recipe's own
    # scratch state (law L5: the fixture owns its resources), recreated by
    # `just journey-clean` and grown by design ("data kept", below), so no
    # owner data can be in it. The seed's guard is written for the
    # OWNER'S .demo/ and would otherwise refuse the scratch seed once the
    # scratch directory grew past the guard's sizes.
    @DEMO_FORCE=1 DEMO_BASE={{ journey_base }} DEMO_DB={{ journey_dir }}/testorama.db DEMO_DIR={{ journey_dir }} bash web/scripts/demo-seed.sh
    @bash web/tests/journey/seed-journey.sh {{ journey_base }}

# The journey suite (layer 1, hard gate): ~15 user journeys against the
# seeded scratch server, zero-failed-fetches asserted on every page.
# Playwright deps live in web/package.json (@playwright/test);
# browsers: `cd web && pnpm exec playwright install chromium` once.
# ARGS pass to playwright after the gate's own file filter: ci.yaml's
# `journeys` matrix runs `just journey --shard=N/16`, one scratch server
# and seed per shard (openspec fix-ci-split-release-tail). A file name
# passed here does NOT narrow the run (playwright ORs positional
# filters, so the gate's own filter still takes every file): narrow
# with --grep.
[group('verify')]
journey *args: _web-check-linked-modules _journey-serve
    #!/usr/bin/env bash
    set -euo pipefail
    cd web
    # a symlinked node_modules is another tree's install: run on it, never
    # install through it
    if [ ! -L node_modules ]; then pnpm install --frozen-lockfile; fi
    # scale.e2e.ts is NOT in this gate (RULING R6): its probe refuses by
    # design on a busy box, which is a verdict about the box, not a
    # product red. It runs alone, by hand on a quiet box: `just scale`.
    # (The filter is a negative lookahead on the file's path: Playwright's
    # positional filters are regular expressions.)
    filter='^(?!.*scale\.e2e\.ts)'
    # JOURNEY_TOUCH_FLOORS=false is ci.yaml's `plan` saying that no web
    # change can move what touch-floors.e2e.ts reads (openspec
    # fix-ci-journey-speed; scripts/journey-plan.sh). Unset, every file runs.
    if [ "${JOURNEY_TOUCH_FLOORS:-}" = "false" ]; then
        filter+='(?!.*touch-floors\.e2e\.ts)'
        echo "journeys: touch-floors skipped by the plan (no web change)"
    fi
    TOR_JOURNEY_BASE={{ journey_base }} pnpm --config.verify-deps-before-run=false exec playwright test -c tests/journey/playwright.config.ts "$filter" {{ args }}

# Stop the journey server (keeps .journey/ data — `just journey-clean`
# wipes it; a fresh seed happens on the next `just journey`).
[group('verify')]
_journey-stop:
    #!/usr/bin/env bash
    set -euo pipefail
    # Every signal through scripts/stop-recorded-pid.sh: the pidfile's pid
    # must be THIS worktree's .journey/testorama (argv serve), and a port
    # still held afterwards is either ours under a stale pidfile (the
    # holder checked the same way through --pid, then stopped) or a
    # foreign process, which is NEVER killed (design 6.4, RULING R11;
    # the old cmdline substring matched every worktree's server, since
    # the server runs as ./.journey/testorama).
    bash scripts/stop-recorded-pid.sh {{ journey_dir }}/serve.pid "$(pwd)/{{ journey_dir }}/testorama" serve
    holder=$(ss -tlnp 2>/dev/null | grep ':{{ journey_port }} ' | grep -oP 'pid=\K[0-9]+' | head -1 || true)
    if [ -n "$holder" ]; then
        echo "journey: port {{ journey_port }} is still held by pid $holder after the pidfile's verdict: checking the holder the same way"
        bash scripts/stop-recorded-pid.sh --pid "$holder" "$(pwd)/{{ journey_dir }}/testorama" serve
        holder=$(ss -tlnp 2>/dev/null | grep ':{{ journey_port }} ' | grep -oP 'pid=\K[0-9]+' | head -1 || true)
        if [ -n "$holder" ]; then
            echo "journey: port {{ journey_port }} is held by pid $holder, which is not our journey server (the line above says what it runs): leaving it alone" >&2
            exit 1
        fi
        echo "journey: stopped the stale server that held port {{ journey_port }} (the pidfile did not name it)"
    elif [ -f {{ journey_dir }}/serve.pid ]; then
        echo "journey: stop done as the pidfile's line above says (data kept, {{ journey_dir }}/)"
    else
        echo "journey: no server running (data kept, {{ journey_dir }}/)"
    fi
    rm -f {{ journey_dir }}/serve.pid

# A shard run that is going keeps its worlds (refused); the servers a
# killed run left are stopped before their pidfiles go.
[group('verify')]
journey-clean: _journey-stop
    #!/usr/bin/env bash
    set -euo pipefail
    if [ -f .journey/shards.lock ] && ! flock -n .journey/shards.lock true; then
        echo "journey: a shard run is going in this clone: .journey/ is left as it is, wait for the run to end" >&2
        exit 1
    fi
    for p in .journey/shards/*/serve.pid; do
        [ -f "$p" ] || continue
        bash scripts/stop-recorded-pid.sh "$p" "$(pwd)/${p%/serve.pid}/testorama" serve
    done
    rm -rf .journey
    echo "journey: removed .journey/"

# THE SEEDED WORLD SNAPSHOT (openspec improve-lane-resources): `make` seeds
# one world on a quiet box and keeps its database and blobs; `apply <clone>`
# copies it into a clone's .journey/, so the journey recipes' seeds find
# every run present. A LANE THAT NEEDS A FRESH WORLD (a migration, a fixture
# change, a change to what ingest or triage stores) applies nothing: `just
# journey-clean`, then the journey recipe seeds as always. The script's
# header holds the key and the age bound. The port is journey_port, handed
# to the script as JOURNEY_PORT: the script has its own default (8891), which
# would otherwise bind a workspace's `make` outside its block (openspec
# lane-workspaces-workz).
[doc('a seeded journey world, made once and copied into clones: make | apply <clone>')]
[group('verify')]
journey-world-seed *args:
    @JOURNEY_PORT={{ journey_port }} bash scripts/journey-world-seed.sh {{ args }}

# Journey files on N servers and N worlds at once (openspec
# improve-lane-resources): `just journey-shards 3 touch-floors.e2e.ts`. N is
# lowered to the available memory (2 GB a shard); a shard's red reds the run.
# The split and the variables: the script's header.
[doc('journey files on N servers and N worlds at once: <N> <files...>')]
[group('verify')]
journey-shards n *args: _web-check-linked-modules
    @bash scripts/journey-shards.sh {{ n }} {{ args }}

# THE VIEWER-COOKIE CELLS' OWN WORLD (openspec fix-viewer-cookie-journey-world):
# the three cells of the P0 (fix-report-viewer-session-cookie:
# viewerCookie.e2e.ts, viewerCookieLoop.e2e.ts) need a world the seeded
# journey gate cannot state — a server in auth=keys mode with the loopback
# IdP stub as its issuer, two logged-in users, one finished run with an
# attachment — so under `just journey` they SKIP, naming this recipe
# (viewerCookieWorld.ts), and run HERE. web/tests/journey/viewer-cookie-
# recipe.sh owns the world (the stub, the server built from the current
# tree, the seed, .journey-viewer/world.json); this recipe wraps its three
# phases — serve, run, stop — in ONE take of the compile slot (A11), stops
# both servers by their recorded pids on every exit path (the trap), and
# keeps playwright's exit code: a cell that fails, or skips (the world is
# the recipe's own), fails the recipe. ci.yaml's `e2e-dogfood` job runs
# it on every push to main.
#
# NO INSTALL, NO WEB BUILD: the recipe runs on the node_modules it finds
# (the shared-install law; a clone with a symlinked web/node_modules may
# run it), and the SPA is `_web-build`'s — CI runs it first, locally `just
# web build` — refused here when absent, never rebuilt. The binary is built
# with _web-build-steps' own flags, so in CI it relinks from that build's
# cache. Ports: VIEWER_COOKIE_PORT (9221), VIEWER_COOKIE_IDP_PORT (9222).
[group('verify')]
journey-viewer-cookie:
    bash scripts/compile-slot.sh just _journey-viewer-cookie-steps

# (internal) journey-viewer-cookie's steps, verbatim; take them through
# journey-viewer-cookie (the compile slot), never directly.
[group('verify')]
_journey-viewer-cookie-steps:
    #!/usr/bin/env bash
    set -euo pipefail
    [ -f web/distembed_gen.go ] || { echo "journey-viewer-cookie: web/distembed_gen.go is absent — the SPA is _web-build's (just web build); this recipe never installs or rebuilds it" >&2; exit 2; }
    go build -trimpath -ldflags="-s -w" -o .journey-viewer/testorama ./cmd/testorama
    # every exit path stops both servers by their recorded pids (the trap
    # runs after a failed serve or run too, keeping the exit code)
    trap 'bash web/tests/journey/viewer-cookie-recipe.sh stop' EXIT
    bash web/tests/journey/viewer-cookie-recipe.sh serve
    bash web/tests/journey/viewer-cookie-recipe.sh run

# THE SCALE FAMILY (openspec add-test-strategy, task 5.6; design 7.5,
# RULINGS R6 and R7; openspec improve-web-performance, ruling R13;
# journey-battery "The scale family states its precondition"): the timed
# cells of web/tests/journey/scale.e2e.ts run HERE, by hand, and never in
# the journey gate (the `journey` recipe filters the file out). Every
# timed cell times a fixed reference workload on an empty page before and
# after each visit; a box that reads slower than 1.25 times its record
# (web/tests/journey/reference-record.json) says "not measured: busy box".
# Three steps:
#   1. THE REFERENCE, before anything is seeded or run
#      (web/tests/journey/reference-cli.ts check). The plain run stops here
#      on a busy box, names why with the reference, its record and the
#      load, and exits 0, having failed nothing. A box without a record is
#      not a busy one: the run goes on, its counted checks and visits run,
#      and each timed reading says "not measured: no reference for this
#      box".
#   2. THE SEED (RULING R7): the fixtures are seeded by the recipe before
#      the tests, idempotently and gap-aware (seed-journey.sh --scale),
#      with a progress line; no timed test waits on a compile. A second
#      run finds nothing to do and says so.
#   3. THE CELLS, on the seeded scratch server: the family's legs, then the
#      motion probe (web/tests/visual/perf.vis.ts), in both forms. A
#      measured breach fails naming the surface and the measurement, after
#      a second judgement repeated it.
# `just scale quiet-box` is the STRICT form, owed by hand on a quiet box
# before a release (no workflow names it): it goes on past a busy reading,
# and it fails on a cell that was not measured, for whatever reason, and on
# a reference more than 1.25 times faster than its record. `just scale
# record` writes this box's record and is the only writer of it: run it on a
# quiet box; it refuses takes that spread more than 1.25 times.

# The scale family by hand: plain, `quiet-box` (strict) or `record` (this box's reference).
[group('verify')]
scale mode="": _web-guard-modules _journey-serve
    #!/usr/bin/env bash
    set -euo pipefail
    case "{{ mode }}" in
        "" | quiet-box | record) ;;
        *) echo "usage: just scale [quiet-box|record]" >&2; exit 2 ;;
    esac
    (cd web && pnpm install --frozen-lockfile)
    if [ "{{ mode }}" = record ]; then
        cd web && exec node tests/journey/reference-cli.ts record
    fi
    strict=0
    if [ "{{ mode }}" = quiet-box ]; then strict=1; fi
    # 1/3 the reference. Exit 3 is a busy box; a box without a record exits
    # 0 and goes on. Any other failure is tooling (no browser) and fails the
    # recipe. The strict run goes on either way: each cell then names itself.
    rc=0
    (cd web && node tests/journey/reference-cli.ts check) || rc=$?
    case "$rc" in
        0) ;;
        3)
            if [ "$strict" = 0 ]; then
                echo "scale: failing nothing; run again on a quiet box."
                exit 0
            fi
            ;;
        *) echo "scale: the reference could not be taken (the line above says why)" >&2; exit "$rc" ;;
    esac
    # 2/3 the seed (idempotent; its progress lines are its own). A failed
    # upload stops the recipe here, exit 1 naming the count and the kept
    # directories: the fixture would be short, and the family must not
    # measure a short list.
    bash web/tests/journey/seed-journey.sh {{ journey_base }} --scale
    # 3/3 the cells; the motion probe runs whatever the family said
    cd web
    status=0
    TOR_SCALE_STRICT=$strict TOR_JOURNEY_BASE={{ journey_base }} pnpm exec playwright test -c tests/journey/playwright.config.ts scale.e2e.ts || status=1
    TOR_SCALE_STRICT=$strict TOR_JOURNEY_BASE={{ journey_base }} pnpm exec playwright test -c tests/visual/playwright.config.ts perf.vis.ts || status=1
    exit "$status"

### audit ### — the frontend audit sweep (openspec: add-frontend-audit)
#
# The full-matrix evidence sweep: every route × {390, 820, 1440} × both
# themes × admin/non-admin × the OPEN state of every dropdown/
# popover/menu/combobox/dialog/sheet trigger (the trigger inventory
# built from source; the manifest FAILS on any uncaptured trigger) —
# per-cell DOM measurements (min font, <44px interactive boxes at
# coarse pointer, axe color-contrast both themes, scrollWidth, panel
# width ÷ viewport) land in the run's manifest.json, the generated
# FINDINGS.md skeleton starts the sonnet review loop. ON DEMAND,
# NEVER A GATE (the spec's law): no lane gate, check or release flow
# waits on it.
#
# Output: .review/screens/<run>/ (the evidence law, gitignored).
# ~20-40 min full pass. Args pass through to scripts/screenshot-sweep.mjs:
#   just audit-frontend                    # the full matrix
#   just audit-frontend --quick            # light theme, 390+1440 (dev)
#   just audit-frontend --plan             # inventory only, no browser
#   just audit-frontend --filter testruns  # one route subtree
#   just audit-frontend --run <id>         # resume/extend a run dir
[group('audit')]
audit-frontend *args: _demo-serve
    #!/usr/bin/env bash
    set -euo pipefail
    # the scale cells ride the examples-huge fixture — seed it when the
    # project is absent on the demo server (the documented ~1GB upload,
    # minutes on the first run, a no-op afterwards)
    if ! curl -sf "{{ demo_base }}/api/v1/projects/examples-huge/testruns?limit=1" >/dev/null 2>&1; then
        echo "audit: seeding the examples-huge scale fixture (the just examples huge flow)"
        just _example-huge 4000
    fi
    node scripts/screenshot-sweep.mjs --base {{ demo_base }} {{ args }}

# The audit COMPOSITOR (openspec add-frontend-audit — the owner's
# composite step for the sonnet review loop: "Run all screenshot by
# sonnet. Maybe combine screenshots into one (e.g. light and dark)").
# Composites an EXISTING sweep run into per-group review sheets —
# light | dark as columns, the widths 390/820/1440 as rows, cells at
# natural size, every cell labeled — via a file:// image grid re-shot
# through Playwright (zero new deps; sharp is not in the tree). No
# server needed. Output: .review/screens/composites-<run>/ with the
# composites, composites-manifest.json (100% cell mapping or it
# FAILS; skipped cells listed with reasons, never dropped silently)
# and INDEX.md (the sonnet reviewers' entry point). ON DEMAND, NEVER
# A GATE. Args pass through to scripts/screenshot-composite.mjs:
#   just audit-composite                    # newest run on disk
#   just audit-composite --run smoke-xxx    # a specific run
#   just audit-composite --plan             # groups + coverage only
#   just audit-composite --filter board     # one subtree
[group('audit')]
audit-composite *args:
    node scripts/screenshot-composite.mjs {{ args }}

# The cross-surface SHEETS of a sweep run (add-ui-page-anatomy task 1.8;
# carried in from the owner's _work/ script of 2026-11-29 so every lane's
# clone regenerates them from its own run): the sweep's own compositor
# groups PER ROUTE; these group pages of one KIND in one row, the same
# viewport and theme, so a slot's position, size and style can be compared
# neighbour to neighbour. Thirteen groups (list-1 to list-4, detail-1 to
# detail-3, board-1 and board-2, settings-1 and settings-2, shell-1 and
# shell-2), each at light and dark and 390, 820, 1440, composed from an
# EXISTING run's base cells under .review/screens/<run-id>/ through a
# file:// grid re-shot by Playwright (zero new deps). Output:
# .review/sheets-<run-id>/ with the sheets and sheets-manifest.json (the
# cell mapping and each sheet's size: two runs of the same cells are
# compared by a diff of the manifests, never of the PNG bytes). A group
# whose cell the run lacks skips with a line and is recorded in the
# manifest, never a silent gap. No server needed. ON DEMAND, NEVER A
# GATE. Args pass through (themes, then widths):
#   just audit-sheets                        # the before run (ui-consistency-1)
#   just audit-sheets p-after                # a lane's run
#   just audit-sheets p-after light 1440,390 # one theme, two widths
[group('audit')]
audit-sheets run="ui-consistency-1" *args:
    node scripts/ui-sheets.mjs {{ run }} {{ args }}

# The visual regression suite (openspec add-design-system §8.4; the
# skeleton lands in S1b): the six key views on the seeded journey
# server, both themes, frozen clock (page.clock), volatile regions
# masked, animations off through reduced-motion emulation, Chromium /
# Linux, pixel threshold maxDiffPixelRatio 0.001. Baselines live
# committed under web/tests/visual/__screenshots__/ (owner call 11.9)
# and NEVER refresh automatically or in CI: a lane that changes
# visuals on purpose runs `just visual update` and the diff images
# ride with its review. S2 appends the styleguide sections to the
# suite.
[group('verify')]
visual what="": _web-check-linked-modules _journey-serve
    #!/usr/bin/env bash
    set -euo pipefail
    case "{{ what }}" in
        "")     mode="" ;;
        update) mode="--update-snapshots" ;;
        *) echo "usage: just visual [update]" >&2; exit 2 ;;
    esac
    cd web
    # a symlinked node_modules is another tree's install: run on it, never
    # install through it
    if [ ! -L node_modules ]; then pnpm install --frozen-lockfile; fi
    TOR_JOURNEY_BASE={{ journey_base }} pnpm --config.verify-deps-before-run=false exec playwright test -c tests/visual/playwright.config.ts $mode

# The committed-tree battery's docs leg, the LAST GATE after a landing
# (openspec add-test-strategy, design 9.3, RULING R15): `just check
# committed-full` runs it from the working tree, outside its archive
# subshell (an archive has no .git), and it runs by hand after a landing
# that touches no Go: `just battery-docs [SHA]`. A Tier 2 green in the
# working tree does not prove the COMMIT builds: a pathspec landing can
# leave the committed tree without a regenerated file the working tree
# had, and a docs-only landing (a guide page with a broken link) is
# exactly where that shows. THE LEG: a `git clone --local` of this
# repository under $TMPDIR, checked out at SHA (default: the caller's
# `git rev-parse HEAD`, the landed commit, never "the branch", which
# another lane's commit can move); the web and docs-site dependencies
# installed there with `pnpm install --offline --frozen-lockfile` from
# the machine's shared store (hard links, no network; a miss FAILS
# naming the install and never falls back to the network); `_docs-build`
# WHOLE, its generators included (a fresh clone lacks the gitignored
# generated inputs, so the three build steps alone would fail for the
# wrong reason); then `git status --porcelain` in the clone: the
# generators rewrite the tracked reference pages, so a page the landing
# forgot to regenerate shows as drift and the leg fails naming the file.
#
# THE PROBE (openspec fix-docs-build-stale-include, design R3): the leg
# then proves its build tells the truth of the files its pages include.
# AFTER the drift check (it comes first: the probe's edit is a tracked
# change) `scripts/docs-include-freshness.mjs plant` appends a marker to
# the image tag of the compose file the volume guide embeds, refusing
# unless the FIRST build's page shows the tag as the tree has it (a
# rotted pair, or a build that embeds nothing, is never a pass); the leg
# builds a SECOND time under the same lock, like any build (between the
# two builds a waiter may take the lock: it builds its own tree, and the
# clone is private); `verify` reads the second build's page (its tags
# stripped) and its search-index.json and reds naming the page, the
# included file and the marker when either kept the first build's
# content. On a tree whose `_docs-build` reuses an earlier build's cache
# the second build is warm and lies, and the leg reds: that is the
# change's mutant. The leg asserts nothing about a pack's presence under
# the clone's node_modules/.cache (the behavioural pin alone is the bar:
# a cache-aware include may one day bring the cache back on, correctly).
# THE LEG HOLDS ITS CLONE (law L5, the final review's F2): a descriptor
# on <clone>/.git/leg.lock, flocked for the leg's whole life, its pid
# written into it, so the sweep below (_battery-docs-sweep) can tell a
# DEAD leg's clone from a LIVE one's by a fact and not by the clock.
# The clone is removed on every exit path (a trap: a gate leaves no state
# behind). Cost: two cold docs builds (about 100 s each on a quiet box)
# plus the offline installs; the leg prints its measured wall time, the
# probe's apart.
# Usage: just battery-docs [SHA] (default HEAD): the committed tree's
# docs build in a local clone, dependencies offline, the drift check, then
# the include-freshness probe (a second build).
#
# THE SWEEP the leg opens with: a clone under $TMPDIR named
# battery-docs.* is removed only when TWO facts agree, its age over two
# hours (a dead leg's clone reaches it; a live one's is minutes old, the
# leg prints its wall time) AND its lock taking `flock -n` (no process
# holds it: the leg that made it is gone). The lock is the ownership
# fact; the age, a second condition. A live leg blocked over two hours
# (on the docs build's own lock, behind a hung holder) keeps its clone:
# the sweep leaves a locked directory WHATEVER its age and says so with
# the pid in its lock; a fresh one is left by its age and said too; a
# clone with no lock file was never locked by a leg (made before the
# lock, or by hand): unlocked, removable. Every decision is printed.
# No recipe or script ever removes a lock file (the inode is the lock:
# the race slot's rule, design 17.2).
[group('verify')]
_battery-docs-sweep:
    #!/usr/bin/env bash
    set -euo pipefail
    mkdir -p "$TMPDIR"
    for old in $(find "$TMPDIR" -maxdepth 1 -type d -name 'battery-docs.*' 2>/dev/null | sort); do
        lock="$old/.git/leg.lock"
        held=0 # the lock takes: no process holds it (or no lock file: no leg ever locked this clone)
        if [ -e "$lock" ]; then
            flock -n "$lock" -c true 2>/dev/null || held=$?
        fi
        if [ "$held" -eq 1 ]; then
            holder=$(head -n1 "$lock" 2>/dev/null | tr -d '[:blank:]')
            echo "battery-docs: left $old: its lock is held (pid ${holder:-not yet written}): a live leg, never swept whatever its age"
            continue
        fi
        if [ "$held" -ne 0 ]; then
            echo "battery-docs: left $old: its lock could not be read (flock exit $held): nothing done"
            continue
        fi
        mtime=$(stat -c %Y "$old" 2>/dev/null) || continue # gone meanwhile: nothing left to decide
        if [ $(( $(date +%s) - mtime )) -le $((120 * 60)) ]; then
            echo "battery-docs: left $old: under two hours old (the sweep's age; a live leg's clone is minutes old), and no leg holds its lock"
            continue
        fi
        rm -rf "$old" && echo "battery-docs: removed the stale clone $old (over two hours old, unlocked: no leg holds it)"
    done

[group('verify')]
battery-docs SHA="": _battery-docs-sweep
    #!/usr/bin/env bash
    set -euo pipefail
    mkdir -p "$TMPDIR"
    sha="{{ SHA }}"
    [ -n "$sha" ] || sha=$(git rev-parse HEAD)
    if ! full=$(git rev-parse --verify --quiet "$sha^{commit}"); then
        echo "battery-docs: '$sha' is not a commit in this repository" >&2
        exit 2
    fi
    # A KILLed leg cannot run its trap and leaves its clone behind (its
    # review's finding). The sweep above (a dependency of this recipe)
    # removes such a clone once it is over two hours old AND unlocked.
    d="$(mktemp -d "$TMPDIR/battery-docs.XXXXXX")"
    trap 'rm -rf "$d"' EXIT
    started=$SECONDS
    echo "battery-docs: $full (a local clone under $d, removed on exit)"
    git clone --local --quiet --no-checkout . "$d"
    # THE LEG'S LOCK, held to the end: under .git, where the drift check's
    # `git status --porcelain` never lists it. Opened AFTER the clone (git
    # refuses a directory that is not empty; the seconds between mktemp
    # and this line are covered by the sweep's age condition, a clone is
    # swept only over two hours old), on a descriptor opened without
    # truncation, the leg's pid written into the file for the sweep's
    # line. The descriptor is inherited by the leg's children on purpose:
    # a child of the build that outlives the leg keeps the lock, and its
    # clone is kept with it (the safe direction; the race slot's rule).
    exec 9<>"$d/.git/leg.lock"
    flock -n 9 || { echo "battery-docs: $d: its lock is held by another process, which a directory mktemp just made cannot be: nothing done, the directory left" >&2; exit 1; }
    echo $$ >&9
    git -C "$d" checkout --quiet --detach "$full"
    if ! (cd "$d/web" && pnpm install --offline --frozen-lockfile); then
        echo "battery-docs: the web install failed (pnpm install --offline --frozen-lockfile in web/ of the clone: a package outside the machine's store; no network fallback by design)" >&2
        exit 1
    fi
    if ! (cd "$d/docs-site" && pnpm install --offline --frozen-lockfile); then
        echo "battery-docs: the docs-site install failed (pnpm install --offline --frozen-lockfile in docs-site/ of the clone: a package outside the machine's store; no network fallback by design)" >&2
        exit 1
    fi
    build_started=$SECONDS
    (cd "$d" && just _docs-build)
    build_secs=$((SECONDS - build_started))
    if [ -n "$(git -C "$d" status --porcelain)" ]; then
        echo "battery-docs: drift in the clone after the docs build at $full (a tracked file the build rewrote: a page the commit did not regenerate, or a generator whose output moved; or an untracked file the commit lacks):" >&2
        git -C "$d" status --porcelain >&2
        exit 1
    fi
    # THE INCLUDE-FRESHNESS PROBE (openspec fix-docs-build-stale-include,
    # design R3): after the drift check, since the probe's edit is a
    # tracked change. plant marks the include; the second build takes the
    # lock like any build; verify reads the second build's page and index.
    probe_started=$SECONDS
    if ! node "$d/scripts/docs-include-freshness.mjs" plant "$d"; then
        echo "battery-docs: red at $full: the include-freshness probe's plant step refused (its lines above name the pair: a rotted pair, or a first build that embeds nothing, is never a proof)" >&2
        exit 1
    fi
    second_started=$SECONDS
    (cd "$d" && just _docs-build)
    second_secs=$((SECONDS - second_started))
    if ! node "$d/scripts/docs-include-freshness.mjs" verify "$d"; then
        echo "battery-docs: red at $full: the second docs build kept the first build's include (the docs build reused an earlier build's cache: _docs-build's DOCUSAURUS_NO_PERSISTENT_CACHE=1 is gone from the tree, or the docs framework stopped honouring it)" >&2
        exit 1
    fi
    probe_secs=$((SECONDS - probe_started))
    echo "battery-docs: green at $full (the docs build ${build_secs} s, the include-freshness probe ${probe_secs} s (a second build, ${second_secs} s of it), the leg $((SECONDS - started)) s; no clone left under $TMPDIR)"

# The catchup battery (layer 2, standing commit gate): the FULL suite
# against a clean `git archive` of HEAD — never the working tree (lanes
# share it), never targeted-only. Runs build + vet + lint + the full
# race suite + the web gates + the token lint + the docs leg
# (`battery-docs`, openspec add-test-strategy design 9.3: a local clone
# at the same sha, an offline install, `_docs-build` whole, then the
# drift check; the one part that needs the repository, since an archive
# has no .git and `showLastUpdateTime` reads the history).
# NOTE: the web gates need node_modules in the archive — pnpm install
# runs there (cached store, no lockfile mutation), FIRST: the bundle is
# built before any Go step compiles (openspec fix-server-red-set-2,
# section 6 — the Go binaries embed web/dist at compile time).
[group('verify')]
_check-committed-full:
    #!/usr/bin/env bash
    set -euo pipefail
    mkdir -p "$TMPDIR"
    sha=$(git rev-parse HEAD)
    d="$(mktemp -d "$TMPDIR/commitfull.XXXXXX")"
    trap 'rm -rf "$d"' EXIT
    git archive "$sha" | tar -x -C "$d"
    (
      cd "$d"
      # THE BUNDLE FIRST (openspec fix-server-red-set-2, section 6; the
      # ci-release requirement "The committed tree is the last gate"): the
      # Go binaries embed web/dist at COMPILE time through the bridge file
      # `just web build` generates, so the bundle is built BEFORE any Go
      # step compiles — the server battery below (just _test-full) tests
      # the built product and no shell-reading test skips for want of it.
      # The web install moved here, right after the extract; the build is
      # the recipe's own (just web build takes the compile slot).
      (cd web && pnpm install --frozen-lockfile)
      just web build
      go build ./...
      go vet ./internal/... ./cmd/...
      # The lint leg through the recipe: the void-directive guard, then
      # the plain `golangci-lint run ./...` on a fresh, private cache
      # (openspec fix-lint-gosec, design 9, R-LG-10). No route is
      # pinned and none exists to pin: the recipe reads no file.
      just lint
      # Full race suite via the split battery (openspec add-ci-speed):
      # the server package through the parallel shards, the rest as one
      # invocation — same coverage as the old `go test ./...`, in a
      # fraction of the wall time (Tier 3's _test-full).
      just _test-full
      # The type check alone goes through the web gate (openspec
      # improve-build-time, R3); the suite runs outside it. --force: the
      # train's check reads no cache of the type check (R1).
      (cd web && bash ../scripts/compile-slot.sh --web pnpm run check --force && pnpm run test --maxWorkers={{ web_workers }} && pnpm run lint)
      bash scripts/token-lint.sh
      bash scripts/check-vocabulary.sh
      # The layout pin (openspec fix-repo-layout, R-RL7) reads the index —
      # here the tree walk, the extract having no .git — and must stay
      # INSIDE this subshell: this is the committed tree; outside, it would
      # read the working tree's index instead.
      bash scripts/check-layout.sh
      bash scripts/check-quarantine.sh
    )
    # The docs leg (design 9.3, R15; task 7.3): from the working tree,
    # OUTSIDE the archive subshell above (an archive has no .git), at
    # the sha the archive was taken from. It clones the repository itself.
    just battery-docs "$sha"
    echo "committed tree OK (catchup battery: build + vet + lint + race suite + web + token lint + vocab gate + layout gate + quarantine gate + the docs leg)"

# Parity screenshot pairs (layer 5, the board-keeper chore): capture
# ours + the vendored awesome report on the SAME run, light + dark, per
# canonical view — into .parity/pairs/<stamp>/. After any demo rebuild
# (just demo rebuild), run this and diff the pairs (allure-parity
# skill). NOT a gate: the chore produces the evidence for review.
[group('parity')]
parity-capture: _journey-serve
    cd web && TOR_JOURNEY_BASE={{ journey_base }} node tests/journey/parity-capture.mjs

### security ### - one entry point, every scanner (openspec:
# add-security-gates). Lanes, the orchestrator and CI run the SAME
# thing: `just security` runs every gate, collects exit codes (a failing
# scanner never hides the others), prints one summary line per gate and
# fails at the end. `just security <gate>` runs a single gate
# fail-fast: go|deps|secrets|semgrep|actions|web|licenses.
#
# What BLOCKS vs what only REPORTS (design D3 + risks):
#   blocks  - govulncheck (reachable Go CVEs), gitleaks, semgrep ERROR
#             tier, zizmor, pnpm audit HIGH+, npm osv HIGH+, license
#             gates; SG-3 adds the tenancy matrices.
#   reports - osv on go.sum (govulncheck is the Go authority), semgrep
#             WARNING tier, CodeQL/Trivy/Scorecard/ZAP (CI-only tiers).
#
# SG-1 covers the tooling slice only: _sec-orgscope (SG-3), _sec-fuzz
# (SG-4) and _sec-dast (SG-5) land with their slices and get appended to
# sec_gates below by those lanes.
#
# SG-3 UPDATE (the tenancy slice): _sec-orgscope LANDED and joined the
# blocking gates list (a missing tenant predicate is the class no other
# scanner finds). _sec-fuzz (SG-4) and _sec-dast (SG-5) are implemented
# as standalone recipes — NIGHTLY tier, never in the PR aggregate (the
# security.yml fuzz/zap job stubs invoke them directly).

# D2: scanner versions pinned in ONE place - a scanner upgrade changes
# gate results, so it must be a deliberate commit, never a drift. CI
# installs these exact pins via `just security-setup`.
sec_govulncheck_version := "v1.9.0"
sec_osv_scanner_version := "v2.7.0"
sec_gitleaks_version := "v8.30.1"
sec_semgrep_version := "1.184.0"
sec_zizmor_version := "1.32.0"
sec_go_licenses_version := "v1.6.0"

# sqlc: the pinned generator of internal/db/queries (openspec
# fix-sqlc-generate). Never edit a generated file: change the query
# or the schema, then `just sqlc`.
sqlc_version := "v1.30.0"

# DAST image pinned BY DIGEST (D2; zaproxy 2.16.0). Resolved with
# `docker manifest inspect` - bumping means re-resolving + a deliberate
# commit. The trailing comment carries the human-readable version.
sec_zap_image := "ghcr.io/zaproxy/zaproxy@sha256:391f66efa53b30de40d4a1c6e28146477263552fc828bc7613c9cd11a2949908" # v2.16.0

# The fuzz time box per target (design D5: "time-boxed per target").
# The nightly job overrides via FUZZTIME; locally 10s keeps `just
# _sec-fuzz` a fast sanity pass.
sec_fuzz_time := env_var_or_default("FUZZTIME", "10s")

# Supply-chain hardening (design D10): go commands during gates never
# mutate go.mod - readonly is the go default, this pins it explicitly
# for the go-run/go-build tooling below (task 7.5).
sec_go_flags := "-mod=readonly"

# (internal) verify scanners exist at the pinned versions; prints one
# install hint per problem, never fails on its own (the gates fail).
[group('security')]
_sec-verify-tools:
    #!/usr/bin/env bash
    set -uo pipefail
    problems=0
    check_go_bin() { # label module want bin
        local label=$1 mod=$2 want=$3 bin=$4
        if ! command -v "$bin" >/dev/null 2>&1; then
            echo "security: $label MISSING - run: just security-setup"; problems=$((problems+1)); return
        fi
        local got
        # `go version -m` prints a `path <mod>` line BEFORE the `mod <mod> <version>` one - match the mod row specifically or the empty path row shadows it
        got=$(go version -m "$(command -v "$bin")" 2>/dev/null | awk -v m="$mod" '$1=="mod" && $2==m {print $3; exit}')
        if [ "$got" != "$want" ]; then
            echo "security: $label is '${got:-unknown}', want $want - run: just security-setup"
            problems=$((problems+1))
        fi
    }
    check_uv_bin() { # label want bin
        local label=$1 want=$2 bin=$3
        if ! command -v "$bin" >/dev/null 2>&1; then
            echo "security: $label MISSING - run: just security-setup"; problems=$((problems+1)); return
        fi
        local got
        # uv tool list reports versions v-prefixed (semgrep v1.2.3) - shed it before the compare
        got=$(uv tool list 2>/dev/null | awk -v b="$bin" '$1==b {print $2; exit}' | tr -d '()' | sed 's/^v//')
        if [ "$got" != "$want" ]; then
            echo "security: $label is '${got:-unknown}', want $want - run: just security-setup"
            problems=$((problems+1))
        fi
    }
    check_go_bin "govulncheck" "golang.org/x/vuln" "{{ sec_govulncheck_version }}" govulncheck
    check_go_bin "osv-scanner" "github.com/google/osv-scanner/v2" "{{ sec_osv_scanner_version }}" osv-scanner
    check_go_bin "gitleaks" "github.com/zricethezav/gitleaks/v8" "{{ sec_gitleaks_version }}" gitleaks
    check_go_bin "go-licenses" "github.com/google/go-licenses" "{{ sec_go_licenses_version }}" go-licenses
    check_uv_bin "semgrep" "{{ sec_semgrep_version }}" semgrep
    check_uv_bin "zizmor" "{{ sec_zizmor_version }}" zizmor
    [ "$problems" -eq 0 ] && echo "security: scanners present at pinned versions"

# Install every scanner at the pinned versions (D2). CI runs this before
# `just security`; locally it is one-time setup per worktree machine.
[group('security')]
security-setup:
    #!/usr/bin/env bash
    set -euo pipefail
    mkdir -p "$TMPDIR"
    GOFLAGS={{ sec_go_flags }} go install golang.org/x/vuln/cmd/govulncheck@{{ sec_govulncheck_version }}
    GOFLAGS={{ sec_go_flags }} go install github.com/google/osv-scanner/v2/cmd/osv-scanner@{{ sec_osv_scanner_version }}
    GOFLAGS={{ sec_go_flags }} go install github.com/zricethezav/gitleaks/v8@{{ sec_gitleaks_version }}
    GOFLAGS={{ sec_go_flags }} go install github.com/google/go-licenses@{{ sec_go_licenses_version }}
    uv tool install --force "semgrep=={{ sec_semgrep_version }}"
    uv tool install --force "zizmor=={{ sec_zizmor_version }}"
    just _sec-verify-tools

# Every gate, exit codes collected, one summary line per gate (task 1.1).
[group('security')]
security gate="":
    #!/usr/bin/env bash
    set -uo pipefail
    mkdir -p "$TMPDIR"

    gates=(go deps secrets semgrep actions web licenses orgscope)
    if [ -n "{{ gate }}" ]; then
        if ! printf '%s\n' "${gates[@]}" | grep -qx "{{ gate }}"; then
            echo "usage: just security [go|deps|secrets|semgrep|actions|web|licenses|orgscope]" >&2
            exit 2
        fi
        exec just "_sec-{{ gate }}"
    fi

    just _sec-verify-tools || true

    logdir="$TMPDIR/security-logs"
    rm -rf "$logdir"; mkdir -p "$logdir"
    overall=0
    summary=()
    for g in "${gates[@]}"; do
        log="$logdir/$g.log"
        echo ""
        echo "security: ══ _sec-$g ══════════════════════════════════════"
        if just "_sec-$g" 2>&1 | tee "$log"; then
            summary+=("PASS    _sec-$g")
        else
            rc=${PIPESTATUS[0]}
            summary+=("FAIL($rc) _sec-$g  - last line: $(grep -v '^[[:space:]]*$' "$log" | tail -1 | cut -c1-110)")
            overall=1
        fi
    done

    echo ""
    echo "security: ══ summary ════════════════════════════════════════"
    for line in "${summary[@]}"; do echo "  $line"; done
    if [ "$overall" -eq 0 ]; then
        echo "security: ALL GATES GREEN"
    else
        echo "security: FAILURES - full logs: $logdir/" >&2
    fi
    exit "$overall"

# Go dependency CVEs that the code actually REACHES (D3: the Go gate -
# low noise, high signal). govulncheck exits 3 even for module-level
# (unreachable) advisories, so the BLOCKING decision is parsed from the
# JSON stream: a finding is reachable when its call stack terminates in
# OUR module; everything else is report-only. Root module only (the sdk
# module was deleted: openspec fix-repo-layout, R-RL5).
[group('security')]
_sec-go:
    #!/usr/bin/env bash
    set -uo pipefail
    command -v govulncheck >/dev/null 2>&1 || { echo "security: govulncheck missing - run: just security-setup (golang.org/x/vuln/cmd/govulncheck@{{ sec_govulncheck_version }})" >&2; exit 2; }
    mkdir -p "$TMPDIR"

    run_govulncheck() { # workdir main-module
        local dir=$1 mainmod=$2
        # sanitize the path into a filename: a/b -> a_b (the root's . stays)
        local slug=${dir//\//_}
        local json="$TMPDIR/govulncheck-$slug.json" err="$TMPDIR/govulncheck-$slug.err"
        # FAIL CLOSED: govulncheck exit 0 = clean, 3 = findings found -
        # anything else (build error, network failure, crash) fails the
        # gate; stderr is captured and surfaced on failure.
        local rc=0
        (cd "$dir" && GOFLAGS={{ sec_go_flags }} govulncheck -json ./... \
            > "$json" 2> "$err") || rc=$?
        if [ "$rc" != 0 ] && [ "$rc" != 3 ]; then
            echo "security: govulncheck failed (exit $rc) in $dir - NOT failing open:" >&2
            cat "$err" >&2
            return 1
        fi
        # baseline ids from osv-scanner.toml (if present) are
        # report-only here too: one dated, reasoned baseline file serves
        # both gates (DEVELOPMENT.md (the security gates))
        local baseline=""
        [ -f osv-scanner.toml ] && baseline=osv-scanner.toml
        python3 - "$mainmod" "$json" "$baseline" <<'PY'
    import json, os, re, sys
    mainmod = sys.argv[1]
    text = open(sys.argv[2]).read()
    baseline_path = sys.argv[3] if len(sys.argv) > 3 and sys.argv[3] else ""

    dec, idx, objs = json.JSONDecoder(), 0, []
    try:
        while idx < len(text):
            while idx < len(text) and text[idx] in " \n\t\r":
                idx += 1
            if idx >= len(text):
                break
            obj, idx = dec.raw_decode(text, idx)
            objs.append(obj)
    except ValueError as e:
        print("security: govulncheck stream unparseable (%s) - failing closed" % e, file=sys.stderr)
        sys.exit(1)
    if not any("config" in o for o in objs):
        print("security: govulncheck stream has no config message (truncated run?) - failing closed", file=sys.stderr)
        sys.exit(1)

    ignored = set()
    if baseline_path and os.path.exists(baseline_path):
        ignored = set(re.findall(r'^id\s*=\s*"([^"]+)"', open(baseline_path).read(), re.M))

    osvs = {o["osv"]["id"]: o["osv"] for o in objs if "osv" in o}
    findings = [o["finding"] for o in objs if "finding" in o]
    reachable, module_level, baselined = [], [], []
    for f in findings:
        trace = f.get("trace") or []
        if trace and trace[-1].get("module") == mainmod:
            if f["osv"] in ignored:
                baselined.append(f)
            else:
                reachable.append(f)
        else:
            module_level.append(f)
    for f in sorted(set(f["osv"] for f in baselined)):
        osv = osvs.get(f, {})
        print("security: REACHABLE but BASELINED %s %s - re-triage before the ignore_until date (%s)" % (f, osv.get("aliases", ["?"]), "DEVELOPMENT.md (the security gates)"))
    for f in sorted(set(f["osv"] for f in reachable)):
        osv = osvs.get(f, {})
        print("security: REACHABLE %s %s - %s" % (f, osv.get("aliases", ["?"]), osv.get("summary", "")[:100]))
    for f in sorted(set(f["osv"] for f in module_level)):
        osv = osvs.get(f, {})
        print("security: report-only %s %s - %s" % (f, osvs.get(f, {}).get("aliases", ["?"]), osv.get("summary", "")[:100]))
    if reachable:
        print("security: reachable vulnerabilities BLOCK the gate - bump the dependency or triage with a baseline (DEVELOPMENT.md)", file=sys.stderr)
        sys.exit(1)
    PY
    }

    rc=0
    run_govulncheck . github.com/burgdev/testorama || rc=$?
    exit "$rc"

# Lockfile CVEs (osv-scanner, D3): go.sum is REPORT-ONLY (govulncheck is
# the Go authority); web/pnpm-lock.yaml BLOCKS at HIGH+. Baselines live
# in osv-scanner.toml (repo root, when needed): every [[ignore]] entry
# needs a non-empty reason and an ignore_until date; expired ignores
# fail this gate so a baseline can never go stale silently (task 1.6).
[group('security')]
_sec-deps:
    #!/usr/bin/env bash
    set -uo pipefail
    command -v osv-scanner >/dev/null 2>&1 || { echo "security: osv-scanner missing - run: just security-setup (github.com/google/osv-scanner/v2@{{ sec_osv_scanner_version }})" >&2; exit 2; }
    mkdir -p "$TMPDIR"
    cfg_args=()
    [ -f osv-scanner.toml ] && cfg_args=(--config osv-scanner.toml)

    # baseline hygiene: reason + unexpired date on every ignore (the
    # heredoc python carries its own file-exists guard - just recipes
    # must not nest heredocs)
    python3 - <<'PY'
    import datetime, os, re, sys
    if not os.path.exists("osv-scanner.toml"):
        sys.exit(0)
    today = datetime.date.today()
    text = open("osv-scanner.toml").read()
    blocks = re.split(r"^\[\[(?:ignore|IgnoredVulns)\]\]", text, flags=re.M)[1:]
    bad = []
    for i, b in enumerate(blocks):
        head = b.split("[[", 1)[0]
        reason = re.search(r'^reason\s*=\s*"([^"]+)"', head, re.M | re.S)
        until = re.search(r'^ignore_?[uU]ntil\s*=\s*"?(\d{4}-\d{2}-\d{2})"?', head, re.M)
        if not reason or not reason.group(1).strip():
            bad.append("ignore #%d: missing non-empty reason" % (i + 1))
        if not until:
            bad.append("ignore #%d: missing ignore_until review date" % (i + 1))
        elif datetime.date.fromisoformat(until.group(1)) < today:
            bad.append("ignore #%d: expired %s - re-triage or extend with a reason" % (i + 1, until.group(1)))
    if bad:
        print("security: osv-scanner.toml baseline problems:", file=sys.stderr)
        print("\n".join("  - " + b for b in bad), file=sys.stderr)
        sys.exit(1)
    PY
    baseline_rc=$?
    if [ "$baseline_rc" -ne 0 ]; then exit "$baseline_rc"; fi

    echo "security: go.sum - REPORT ONLY (govulncheck is the Go authority)"
    osv-scanner scan source "${cfg_args[@]}" -L go.sum --format table || true

    echo "security: web/pnpm-lock.yaml - BLOCKS at HIGH+"
    osv-scanner scan source "${cfg_args[@]}" -L web/pnpm-lock.yaml --format table || true
    # FAIL CLOSED: osv exit 0 = no vulns, 1 = vulns found - anything
    # else (config error, network failure, crash) fails the gate, and
    # the JSON must exist and parse (no silent empty results)
    osv-scanner scan source "${cfg_args[@]}" -L web/pnpm-lock.yaml --format json \
        2> "$TMPDIR/osv-npm.err" > "$TMPDIR/osv-npm.json"
    osv_rc=$?
    if [ "$osv_rc" != 0 ] && [ "$osv_rc" != 1 ]; then
        echo "security: osv-scanner failed (exit $osv_rc) - NOT failing open:" >&2
        cat "$TMPDIR/osv-npm.err" >&2
        exit 1
    fi
    python3 - "$TMPDIR/osv-npm.json" <<'PY'
    import json, sys
    try:
        data = json.load(open(sys.argv[1]))
    except Exception as e:
        print("security: osv-scanner JSON missing/invalid (%s) - failing closed" % e, file=sys.stderr)
        sys.exit(1)
    if not isinstance(data, dict):
        print("security: osv-scanner JSON is not an object - failing closed", file=sys.stderr)
        sys.exit(1)
    blocking = []
    for r in data.get("results", []):
        for pkg in r.get("packages", []):
            p = pkg.get("package", {})
            if "npm" not in (p.get("ecosystem") or "").lower():
                continue
            for v in pkg.get("vulnerabilities", []):
                sev = ((v.get("database_specific") or {}).get("severity") or "").upper()
                if sev in ("HIGH", "CRITICAL"):
                    blocking.append("%s@%s %s %s" % (p.get("name"), p.get("version"), v.get("id"), sev))
    if blocking:
        print("security: npm HIGH+ advisories BLOCK the gate:", file=sys.stderr)
        print("\n".join("  - " + b for b in sorted(set(blocking))), file=sys.stderr)
        sys.exit(1)
    print("security: no npm HIGH+ advisories")
    PY

# Secrets in the full git history (task 1.4). Allowlist entries live in
# .gitleaks.toml and must name exact fixture paths with a comment.
[group('security')]
_sec-secrets:
    #!/usr/bin/env bash
    set -euo pipefail
    command -v gitleaks >/dev/null 2>&1 || { echo "security: gitleaks missing - run: just security-setup (github.com/zricethezav/gitleaks/v8@{{ sec_gitleaks_version }})" >&2; exit 2; }
    gitleaks detect --source . --no-banner --config .gitleaks.toml

# Semgrep: (1) repo-rule unit tests, (2) the blocking ERROR tier over
# repo rules + registry packs (D5). Drop --severity to see the WARNING
# (report-only) tier - e.g. outbound-HTTP sites pending netguard review.
[group('security')]
_sec-semgrep:
    #!/usr/bin/env bash
    set -euo pipefail
    command -v semgrep >/dev/null 2>&1 || { echo "security: semgrep missing - run: just security-setup (semgrep=={{ sec_semgrep_version }} via uv)" >&2; exit 2; }
    mkdir -p "$TMPDIR"
    # rule unit tests: every repo rule has positive + negative cases
    semgrep --metrics=off --test --config .semgrep/go.yml .semgrep/go.go
    semgrep --metrics=off --test --config .semgrep/web.yml .semgrep/web.vue
    # blocking tier: repo rules + packs, ERROR severity only.
    # (no p/vue registry pack exists - Vue SFCs are the eslint tier's
    # job: vue/no-v-html + tor/safe-url-binding in web/eslint.config.js,
    # plus the web-no-* repo rules above)
    semgrep scan --metrics=off --error --severity ERROR \
        --config .semgrep/ \
        --config p/golang --config p/gosec --config p/owasp-top-ten \
        --config p/typescript \
        cmd internal plugins examples/plugins web/src

# GitHub Actions hardening (zizmor, task 2.5/3.5). Fix findings in the
# workflow being added/changed; existing-workflow findings land on the
# triage list with a reason. The GATE fails on medium+ (errors and
# notable findings); the low/informational pedantic tier (comment
# conventions, concurrency hints) reports only - run
# `zizmor --pedantic .github/` directly to see it. Deliberate
# exceptions live in .zizmor.yml / inline ignores with their reasons.
[group('security')]
_sec-actions:
    #!/usr/bin/env bash
    set -euo pipefail
    command -v zizmor >/dev/null 2>&1 || { echo "security: zizmor missing - run: just security-setup (zizmor=={{ sec_zizmor_version }} via uv)" >&2; exit 2; }
    zizmor --pedantic --min-severity medium .github/

# npm advisory second opinion (D3): pnpm audit at HIGH+.
[group('security')]
_sec-web:
    #!/usr/bin/env bash
    set -euo pipefail
    command -v pnpm >/dev/null 2>&1 || { echo "security: pnpm missing (corepack enable)" >&2; exit 2; }
    cd web && pnpm audit --audit-level=high

# License + supply-chain gates (tasks 7.2/7.5): go-licenses over the
# shipped binaries' closures, pnpm licenses over the web deps, and the
# no-fork-replace audit. The allowlists live here (in-repo, one home);
# additions need a reason per DEVELOPMENT.md. licenses/ +
# NOTICE are regenerated by the dependency-review process described
# there - this gate checks the DEPENDENCY SET, not the prose files.
[group('security')]
_sec-licenses:
    #!/usr/bin/env bash
    set -euo pipefail
    command -v go-licenses >/dev/null 2>&1 || { echo "security: go-licenses missing - run: just security-setup (github.com/google/go-licenses@{{ sec_go_licenses_version }})" >&2; exit 2; }
    mkdir -p "$TMPDIR"

    # go allowlist: AGPL-3.0 = this repo; the rest = permissive only.
    # modernc.org/mathutil ships a BSD-3-Clause LICENSE that go-licenses
    # fails to classify (detection gap, verified in the module cache).
    allowed="MIT,Apache-2.0,BSD-2-Clause,BSD-3-Clause,ISC,MPL-2.0,AGPL-3.0,AGPL-3.0-only"
    GOFLAGS={{ sec_go_flags }} go-licenses check \
        --allowed_licenses "$allowed" \
        --ignore modernc.org/mathutil \
        ./cmd/...

    # no fork replace directives without a documented exception (7.5)
    if grep -nE '^\s*replace\s' go.mod; then
        echo "security: go.mod carries a replace directive - forks need a written justification in DEVELOPMENT.md and the owner's sign-off (task 7.5)" >&2
        exit 1
    fi

    # pnpm license allowlist (web deps). Excepted packages are listed by
    # NAME with the ONE licence string each admits and its reason - no
    # blanket pass on a licence string, and none on a package name either
    # (openspec fix-licence-notice-hardening).
    cd web && pnpm licenses list --json 2>/dev/null > "$TMPDIR/pnpm-licenses.json"
    python3 - "$TMPDIR/pnpm-licenses.json" <<'PY'
    import json, sys
    ALLOWED = {
        "MIT", "MIT-0", "ISC", "Apache-2.0", "BSD-2-Clause", "BSD-3-Clause",
        "BSD", "0BSD", "Unlicense", "CC0-1.0", "BlueOak-1.0.0", "PSF-2.0",
        "OFL-1.1", "MPL-2.0", "(MPL-2.0 OR Apache-2.0)",
    }
    # NAME-level exceptions, each naming the ONE licence string it admits
    # (the exact key `pnpm licenses list` groups the package under; pnpm's
    # own word "Unknown" for a package whose metadata declares none)
    # beside its written reason. Two classes, both owner-approved, never a
    # blanket pass on a licence string:
    #  (a) a licence pnpm cannot classify from metadata (khroma: MIT per
    #      its repository LICENSE, listed by pnpm under "Unknown");
    #  (b) a package the OWNER admitted under one arm of a dual licence,
    #      used unmodified from npm, its notice shipped by the web build
    #      (elkjs: EPL-2.0, fix-deps-npm-web-2026-12-16). The licence
    #      string stays out of ALLOWED: any OTHER package under it reds -
    #      and the excepted package reds under any OTHER string.
    # The gate reds on an excepted package under another string exactly as
    # on a package without a ruling; only a new dated ruling re-admits it.
    PKG_EXCEPTIONS = {
        "khroma": {
            "licence": "Unknown",
            "reason": "MIT per its repository LICENSE; pnpm metadata declares none (echarts dep)",
        },
        "elkjs": {
            "licence": "EPL-2.0 OR GPL-3.0-or-later",
            "reason": "EPL-2.0 arm (EPL-2.0 OR GPL-3.0-or-later), used unmodified from npm via @allurereport/web-components through mermaid - installed into the production tree, reaching no built asset as measured on 2026-12-16; the owner's ruling of 2026-12-16 (fix-deps-npm-web-2026-12-16); the notice shipped by the web build at /third-party-notices.txt names it regardless",
        },
    }
    data = json.load(open(sys.argv[1]))
    bad = []
    for lic, pkgs in data.items():
        for p in pkgs:
            name = p.get("name", "?")
            admitted = PKG_EXCEPTIONS.get(name)
            if lic not in ALLOWED and (admitted is None or admitted["licence"] != lic):
                bad.append("%s@%s: %s" % (name, ",".join(p.get("versions", [])) or "?", lic or "(none)"))
    if bad:
        print("security: pnpm license gate - packages outside the allowlist:", file=sys.stderr)
        print("\n".join("  - " + b for b in sorted(set(bad))), file=sys.stderr)
        sys.exit(1)
    print("security: web dependency licenses within the allowlist")
    PY

    # THE THIRD LEG (openspec update-vendored-allure-report, the security
    # spec's gate requirement): the Go-embedded static trees — the vendored
    # Allure viewer's inventory check over internal/reports/vendor_licenses.yml:
    # the tree's identity, every row's presence, the copyleft family strings
    # and the licence identifiers against the allowlist with its one
    # owner-admitted arm (TestVendoredInventoryPins,
    # TestVendoredTreeIdentityMatchesInventory), and the notice the binary
    # serves is what the generator renders from the inventory, the licence
    # texts and the variant files (TestVendoredNoticeIsGenerated: a row
    # removed from the inventory, or an altered licence text — a variant's
    # or the canonical licenses/*.txt — reds the GATE, not the suite alone;
    # fix-micro-2026-12-17).
    # (from the repository root: the pnpm line above left this shell under web/)
    cd "{{ justfile_directory() }}" && GOFLAGS={{ sec_go_flags }} bash scripts/compile-slot.sh go test -count=1 -run 'TestVendoredInventoryPins|TestVendoredTreeIdentityMatchesInventory|TestVendoredNoticeIsGenerated' ./internal/reports
    echo "security: the Go-embedded trees' inventory check passed"

# The org-scope SQL lint (openspec add-security-gates task 4.7/4.9,
# design D7, tenancy-isolation spec): tenant-owned tables are derived
# from the schema (org_id wired in with add-orgs-tenancy); every sqlc
# query / migration view over one of them needs a tenant predicate or
# a reasoned '-- tenancy: global' marker. BLOCKING: a missing tenant
# predicate is valid SQL - no other scanner finds this class.
[group('security')]
_sec-orgscope:
    #!/usr/bin/env bash
    set -euo pipefail
    bash scripts/check-org-scope.sh

# Fuzz targets, time-boxed per target (openspec add-security-gates task
# 5.4, design D5). NIGHTLY tier - never in the PR aggregate; the
# security.yml fuzz job (NIGHTLY_FUZZ) runs this with a larger FUZZTIME
# box and uploads crashers as artifacts. A crasher fails the recipe; the
# input lands under <pkg>/testdata/fuzz/<Fuzz>/ and is committed
# alongside its fix (security-scanning spec).
[group('security')]
_sec-fuzz:
    #!/usr/bin/env bash
    set -uo pipefail
    mkdir -p "$TMPDIR"
    rc=0
    fuzz_one() { # pkg target
        local pkg=$1 target=$2
        echo "security: fuzz {{ sec_fuzz_time }} box - $target ($pkg)"
        if ! GOFLAGS={{ sec_go_flags }} go test -p 1 -run '^$' -fuzz "^${target}$" \
                -fuzztime "{{ sec_fuzz_time }}" "$pkg"; then
            echo "security: FUZZ FAILURE - $target ($pkg); the crasher input is under $pkg/testdata/fuzz/$target/ (commit it with the fix)" >&2
            rc=1
        fi
    }
    # scope grammar (task 5.1)
    fuzz_one ./internal/auth FuzzParseScope
    fuzz_one ./internal/auth FuzzParseScopeSet
    # importfmt untrusted-input parsers (task 5.2)
    fuzz_one ./internal/importfmt FuzzXMLRootElement
    fuzz_one ./internal/importfmt FuzzParseListing
    fuzz_one ./internal/importfmt FuzzParseA3ShellOptions
    fuzz_one ./internal/importfmt FuzzParseA3IndexBody
    # URL-segment resolution (task 5.3's in-zone half; the slug half
    # lives with the orgs lane's URL grammar)
    fuzz_one ./internal/importfmt FuzzSafeRel
    fuzz_one ./internal/importfmt FuzzValidManifestEntry
    fuzz_one ./internal/importfmt FuzzZipEOCD
    # upload/tus header parsing (task 5.3)
    fuzz_one ./internal/server FuzzSanitizeUploadName
    fuzz_one ./internal/server FuzzTUSMetadataHeader
    [ "$rc" -eq 0 ] && echo "security: all fuzz targets survived their boxes"
    exit "$rc"

# DAST: OWASP ZAP API scan against a scratch server (openspec
# add-security-gates task 5.5). NIGHTLY/reporting tier - never blocks
# PRs. ENVIRONMENTAL SKIP: docker unavailable (no daemon, no pull
# rights - the srv-size lane hit denied pulls) SKIPS loudly with exit 0
# and a ledger line, so the recipe works wherever docker works and
# never fails a machine that cannot run it. SEC_REQUIRE_DAST=1 flips
# both environmental skips to FAILURES (the nightly CI job sets it:
# there, docker IS part of the contract and a silent skip would read
# as a green DAST that never ran). The ZAP image is pinned by
# digest (D2). The scratch server: fresh build, auth=keys, an admin
# token minted at runtime (never a literal in the repo), the committed
# api/openapi-v1.json as the scan definition, reports under .dast/.
[group('security')]
_sec-dast:
    #!/usr/bin/env bash
    set -euo pipefail
    mkdir -p "$TMPDIR"
    # one env check for both skips below: unset/0 (default) = skip
    # loudly, 1 (SEC_REQUIRE_DAST, the nightly job) = skip is a failure
    dast_skip() {
        if [ "${SEC_REQUIRE_DAST:-0}" = "1" ]; then
            echo "security: SEC_REQUIRE_DAST=1 and DAST could not run - $1 (this lane treats the environmental skip as a FAILURE)" >&2
            exit 1
        fi
        echo "security: $1 - ZAP DAST SKIPPED (environmental skip; ledgered in tasks.md 5.5 - the nightly CI job runs it where docker works)"
        exit 0
    }
    if ! command -v docker >/dev/null 2>&1 || ! docker info >/dev/null 2>&1; then
        dast_skip "docker unavailable"
    fi
    work=.dast
    port=${DAST_PORT:-8903}
    rm -rf "$work"; mkdir -p "$work"
    if ! docker pull {{ sec_zap_image }} >/dev/null 2>&1; then
        dast_skip "ZAP image pull denied"
    fi
    go build -o "$work/testorama" ./cmd/testorama
    admin_tok="tor_dast_$(head -c 24 /dev/urandom | od -An -tx1 | tr -d ' \n')"
    (TESTORAMA_ADDR=127.0.0.1:$port \
     TESTORAMA_DB=sqlite://$work/dast.db \
     TESTORAMA_STORAGE=fs://$work/data \
     TESTORAMA_AUTH=keys \
     TESTORAMA_ADMIN_TOKEN="$admin_tok" \
     TESTORAMA_IP_RATE_PER_MIN=-1 \
     TESTORAMA_RATE_READ=6000 \
     ./$work/testorama serve >"$work/serve.log" 2>&1 & echo $! >"$work/serve.pid")
    cleanup() { [ -f "$work/serve.pid" ] && kill "$(cat "$work/serve.pid")" 2>/dev/null || true; }
    trap cleanup EXIT
    for _ in $(seq 1 60); do curl -sf "http://127.0.0.1:$port/healthz" >/dev/null 2>&1 && break; sleep 0.25; done
    curl -sf "http://127.0.0.1:$port/healthz" >/dev/null || { echo "security: scratch server did not start - see $work/serve.log" >&2; exit 1; }
    # the committed OpenAPI artifact is the scan definition (spec 10) -
    # ZAP reads it from the mounted workdir (file:// target: the server
    # itself serves no /openapi.json route)
    cp api/openapi-v1.json "$work/openapi.json"
    chmod -R a+rw "$work"
    echo "security: ZAP API scan against http://127.0.0.1:$port (reports: $work/zap-report.html)"
    zap_rc=0
    docker run --rm --network host \
        -v "$PWD/$work":/zap/wrk/:rw \
        {{ sec_zap_image }} \
        zap-api-scan.py -t "openapi.json" -f openapi \
        -O "http://127.0.0.1:$port" \
        -z "-config replacer.full_list[0].description=authheader -config replacer.full_list[0].enabled=true -config replacer.full_list[0].matchtype=REQ_HEADER -config replacer.full_list[0].matchstr=Authorization -config replacer.full_list[0].replacement=Bearer $admin_tok" \
        -r "zap-report.html" || zap_rc=$?
    if [ "$zap_rc" -eq 0 ]; then
        echo "security: ZAP DAST clean"
    elif [ "$zap_rc" -eq 1 ] || [ "$zap_rc" -eq 2 ]; then
        echo "security: ZAP reported findings (WARN/FAIL) - report: $work/zap-report.html" >&2
        exit 1
    else
        echo "security: ZAP itself failed (exit $zap_rc) - check docker + $work/zap-report.html" >&2
        exit "$zap_rc"
    fi

### web-security ### — the browser-driven security regressions (openspec
# add-security-invariants layer 6, the run-6 lift; harness docs:
# web/tests/security/README.md). CHROMIUM-ONLY per the run's CSP
# analysis. The suite manages its own transform server (serve-src.mjs,
# one per CSP variant: go / nginx / none) against the REAL web/src tree
# — no vite build needed; the standing CSP assertion reads the SHIPPED
# policies from internal/server/routes_ui.go + docker/nginx-default.conf
# so it can never drift from them.

# The whole security browser suite (all CSP variants). Browsers:
# `cd web && pnpm exec playwright install chromium` once, or a system
# chromium at /usr/bin/chromium is used automatically.
[group('verify')]
security-browser: _web-guard-modules
    #!/usr/bin/env bash
    set -euo pipefail
    mkdir -p "$TMPDIR"
    cd web && pnpm install --frozen-lockfile
    TOR_SEC_PORT=8897 pnpm exec playwright test -c tests/security/playwright.config.ts

### examples ### — the example-suite gallery (openspec: add-example-suites)
#
# The gallery index lives in examples/README.md; the how-to in
# examples/README.md. Four assets, one dispatcher:
#
#   just examples            # the gallery menu
#   just examples python     # the demo suite, local (live tour: just demo all)
#   just examples js         # node:test suite → allure2 JSONs
#   just examples c          # the minimal C99 runner → allure2 JSONs
#   just examples large      # generate the 396-case suite + upload + report URL
#   just examples large 7    # …with a different seed
#   just examples huge       # the synthetic scale fixture: 4000 results
#                             #   ~1GB → upload + report URL
#   just examples huge 10000 # …any count; extra flags pass through:
#                             #   just _example-huge -- -series nightly -run 2
#   just examples clean      # wipe the gallery's generated state
#
# The suites fail on purpose (the deterministic failure palette is the
# feature); `just demo serve` starts the shared loopback server the
# upload lanes use.

# Gallery dispatcher (default: the menu)
[group('examples')]
examples what="" seed="42":
    #!/usr/bin/env bash
    case "{{ what }}" in
        ""|gallery)  echo "examples: the gallery — examples/README.md has the index table"; \
                     echo "  just examples python  # the demo suite (local; live tour: just demo all)"; \
                     echo "  just examples js      # node:test suite → .allure-results/"; \
                     echo "  just examples c       # the minimal C99 runner → .allure-results/"; \
                     echo "  just examples large   # 396-case generated suite + upload + report URL"; \
                     echo "  just examples huge    # the synthetic scale fixture: 4000 results ~1GB → upload + report URL"; \
                     echo "  just examples clean   # wipe the generated state" ;;
        python)      exec just _demo-tests ;;
        js)          exec just _example-js ;;
        c)           exec just _example-c ;;
        large)       exec just _example-large "{{ seed }}" ;;
        huge)        n="{{ seed }}"; [ "$n" = "42" ] && n=4000; \
                     exec just _example-huge "$n" ;;
        clean)       exec just _example-clean ;;
        *) echo "usage: just examples [gallery|python|js|c|large [seed]|huge [count]|clean]" >&2; exit 2 ;;
    esac

# The JS suite: node:test + the zero-dependency allure2 reporter
# (examples/demo/tests/js — 13 items, python parity; exits non-zero on
# purpose).
[group('examples')]
_example-js:
    #!/usr/bin/env bash
    set -euo pipefail
    cd examples/demo/tests/js
    node --test --test-isolation=none --test-concurrency=1 \
        --test-reporter=./lib/allure_reporter.mjs test_demo.mjs \
        || echo "js-suite: failures are shipped on purpose (the demo palette)"
    echo "examples: upload hint — ./.demo/testorama watch --once --api-url http://127.0.0.1:${DEMO_PORT:-8670} \\"
    echo "            --project examples-js --testrun-ref js-1 --results-dir examples/demo/tests/js/.allure-results"

# The C suite: build + run the minimal runner (examples/demo/tests/c — 13
# cases, python parity; exits non-zero on purpose; make already says so).
[group('examples')]
_example-c:
    make -C examples/demo/tests/c

# The large suite, one command: generate (seeded, deterministic) +
# upload via the watcher (--once: one batch of everything, finish,
# exit) + the report URL. Reuses the demo server (just demo serve).
[group('examples')]
_example-large seed="42": _demo-serve
    #!/usr/bin/env bash
    set -euo pipefail
    (cd examples/demo/tests/large && node generate.mjs --seed "{{ seed }}")
    ref="large-{{ seed }}-$(date +%Y%m%d%H%M%S)"
    ./.demo/testorama watch --once \
        --api-url {{ demo_base }} --project examples-large \
        --testrun-ref "$ref" --title "Large example suite (seed {{ seed }})" \
        --results-dir examples/demo/tests/large/.allure-results --format json \
        > .demo/large-upload.jsonl || { cat .demo/large-upload.jsonl; exit 1; }
    tail -1 .demo/large-upload.jsonl
    LID=$(grep -o '"testrunId":"[^"]*"' .demo/large-upload.jsonl | head -1 | cut -d'"' -f4)
    echo "examples: report viewer → {{ demo_base }}/testruns/$LID/report/"
    echo "examples: re-run with: just examples large <seed> (same seed = same report)"

# Wipe the gallery's generated state (results dirs + the C binary).
# Not the demo state — that stays `just demo clean`.
[group('examples')]
_example-clean:
    @rm -rf examples/demo/tests/js/.allure-results examples/demo/tests/c/.allure-results examples/demo/tests/large/.allure-results examples/synthetic/.allure-results
    @rm -f examples/demo/tests/c/test_demo
    @echo "examples: removed js/c/large generated state (demo state: just demo clean)"

# The synthetic scale fixture (examples/synthetic/gen): N results
# (~250KB each incl. attachments → 4000 ≈ 1GB in ~10s), uploaded to
# the demo server with a series-stable ref so reruns build history.
# Extra generator flags: `just _example-huge -- -series x -run 2`.
[group('examples')]
_example-huge results="4000" *flags: _demo-serve
    #!/usr/bin/env bash
    set -euo pipefail
    out="examples/synthetic/.allure-results"
    mkdir -p "$out"
    echo "examples: generating {{ results }} results (~10s)..."
    go run ./examples/synthetic/gen -results "{{ results }}" -out "$out" -force -quiet {{ flags }} \
        && echo "examples: generated $(find "$out" -type f | wc -l) files, $(du -sh "$out" | cut -f1)"
    echo "examples: uploading to {{ demo_base }} (progress in .demo/huge-upload.jsonl)..."
    ref="huge-{{ results }}-$(date +%Y%m%d%H%M%S)"
    ./.demo/testorama watch --once \
        --api-url {{ demo_base }} --project examples-huge \
        --testrun-ref "$ref" --title "Synthetic scale fixture ({{ results }} results)" \
        --results-dir "$out" --format json \
        > .demo/huge-upload.jsonl || { cat .demo/huge-upload.jsonl; exit 1; }
    tail -1 .demo/huge-upload.jsonl
    HID=$(grep -o '"testrunId":"[^"]*"' .demo/huge-upload.jsonl | head -1 | cut -d'"' -f4)
    echo "examples: report viewer → {{ demo_base }}/testruns/$HID/report/"

### bench ### — the JS detector engine measurements (openspec:
# add-js-detector-runtime, task 1 — the spike's afterlife; the
# owner's numbers on demand).
#
# `just bench-js` runs the measurement harness in the spike's
# ISOLATED nested module: internal/script/bench/ carries its own
# go.mod (wazero + goja live THERE — the main go.mod stays clean
# until the master's landing folds the chosen engine per the
# spike's decision). The numbers: results/s/core, p99 per
# 500-result batch, the fresh-context-per-call cost, the
# parse-vs-bytecode-vs-frozen-globalThis comparison, and the goja
# fallback arms. Flags pass through: `just bench-js -n 5000`,
# `just bench-js -arm goja`, `just bench-js -probe 20`.
[group('bench')]
bench-js *args:
    @mkdir -p "$TMPDIR"
    @cd internal/script/bench && go run . {{ args }}

### devtool ### — the one dev entry (openspec: add-devtool)
#
# `just dev <anything>` / `just devtool <anything>` run the Go devtool
# (cmd/devtool): the typed CLI over these recipes (pflag POSIX flags,
# --quiet/--json/--dry-run) with the examples command (series/runs
# loops, per-run links) NATIVE from day one. Always current source via
# `go run` — no binary drift. `just dev-build` compiles ./devtool for
# instant mode (the binary, /devtool, is gitignored).
#
# The names dev / devtool / dev-build are RESERVED: the devtool's
# delegates call BACK into just recipes, so these three can never be
# devtool subcommands — that would cycle. `dev help` lists everything.
[group('devtool')]
dev *args:
    @mkdir -p "$TMPDIR"
    @go run ./cmd/devtool {{ args }}

# Alias recipe — same entry, both spellings (the owner's ruling
# 2026-11-22: "support just dev and just devtool").
[group('devtool')]
devtool *args:
    @just dev {{ args }}

# Compile the devtool for instant mode (no go-run startup on every
# call). Dev-only convenience; `just dev` stays the canonical entry.
[group('devtool')]
dev-build:
    @mkdir -p "$TMPDIR"
    @go build -o devtool ./cmd/devtool
    @echo "devtool: built ./devtool (instant mode: ./devtool <command>)"
