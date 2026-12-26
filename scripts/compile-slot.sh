#!/usr/bin/env bash
# compile-slot.sh: THE COMPILE SLOT (openspec add-compile-slot, design
# R-C1; the owner's ruling of 2026-12-03: at most two of testf, lint,
# build and web build at once, machine-wide).
#
# Usage:
#   bash scripts/compile-slot.sh [--web] <cmd> [args...]
#
# The call sites are the justfile's: testf (`go test -race ...`), lint
# (`golangci-lint run ./...`, once scripts/lint-directives.sh has run
# unslotted, or `go vet` on the reduced leg),
# build (the dispatcher's `exec just _build-X`) and _web-build (`--web
# just _web-build-steps`: one take covers the pnpm build and the go
# build); the other --web sites are named under THE WEB GATE.
#
# THE WEB GATE (openspec improve-build-time, R3). --web is for a type
# check or a bundle of the web app: one at a time on the machine
# (justfile _web-build, _web-bundle, _web-test and
# _check-committed-full's type checks, web/justfile's build and check,
# the viewer-cookie recipe's capture-before). A --web run needs THREE
# things at once, asked in
# this order: the one web slot (testorama-web-slot.1, beside the
# compile slots), enough memory available, and one of the two compile
# slots. All or nothing: it gives the web slot back when the memory or
# a compile slot is missing, and asks the compile slot LAST, so that one
# is never taken and given back. It holds nothing while it waits: it
# cannot deadlock with a Go gate, and a web build waiting for memory
# keeps no Go test out.
#
# THE MEMORY RULE, asked of --web runs at their start only (the gate
# does not watch a running build): 6 GB available (MemAvailable in
# /proc/meminfo), or half the machine's memory when that is less, so a
# small laptop does not wait for ever. TESTORAMA_WEB_MIN_GB sets another
# whole number; 0 turns the rule off; anything else exits 2. Not asked
# under CI (the runner is the job's alone) or where the machine does not
# report its memory. TESTORAMA_MEMINFO_FILE names another file to read
# (the pin's). There is no timeout: the wait ends on a fact.
#
# THE KERNEL'S CHOICE. On every path the script raises its own
# oom_score_adj to 900 before it runs the command, the children
# inheriting it: a box out of memory ends a build before the session
# that started it. A higher value already set stays; where the file
# cannot be written nothing is printed and the command runs.
#
# THE SLOT. Two files, testorama-compile-slot.1 and .2, under
# ${TESTORAMA_COMPILE_SLOT_DIR:-$TMPDIR} (the justfile's TMPDIR, one
# directory for every worktree of the machine; /tmp only when the script
# runs outside just). The slot is an exclusive flock on a descriptor
# opened WITHOUT truncation (<>: the inode IS the slot; a waiter opens
# the file too, and a truncating open would wipe the holder's pid every
# second). The file is never removed: a deleted file gives the next
# opener a new inode and two gates would share one slot. The taker asks
# each slot with `flock -n`; with both taken it asks again once a
# second: the wait ENDS ON A FACT (the lock is ours), the clock only
# paces the asking. No FIFO order is promised: flock has none. A waiter
# prints ONE line when it starts waiting, naming each holder's pid, and
# one line when it takes a slot; between the two it speaks only when a
# holder's state changes (a holder's shell that died while its process
# tree holds the slot), never per round (the race slot's rule,
# justfile _test-tier2, whose loop is the shape of this one).
#
# THE HOLD. flock reports no holder, so the holder writes its pid into
# the slot file right after it takes it. It exports
# TESTORAMA_COMPILE_SLOTS=0, so a slotted command's own children take
# no slot (the slot never nests), and execs the command: the descriptor
# is inherited by the whole process tree, so the slot frees when the
# tree has ended, by any exit path, and only then. The slot is held for
# the command's whole life (a testf holds it while its tests run, not
# only while they compile: the ruling counts the four gates, not their
# compile phases). The race batteries take no compile slot: they hold a
# race slot, and they run in the quiet window.
#
# THE OPT-OUT. TESTORAMA_COMPILE_SLOTS=0 turns the slot off (the
# master's quiet window): the command execs at once and nothing prints.
# The exported 0 of a holder is the same switch. Any other value than 0
# or 1 is a usage error (exit 2): a typo never picks a mode silently.
# CI keeps the slot on: an ephemeral runner's slots are always free.
#
# WITHOUT FLOCK (`just build` is the cold contributor's first recipe;
# macOS has no flock) the script prints one line and runs unslotted:
# it never fails a recipe of its own.

set -euo pipefail

web=0
if [ "${1:-}" = "--web" ]; then
    web=1
    shift
fi

[ "$#" -ge 1 ] || {
    echo "compile-slot: usage: bash scripts/compile-slot.sh <cmd> [args...] (--web before <cmd> for a web build or type check)" >&2
    exit 2
}

# Refused before anything runs, the quiet window's runs included: a
# typo never picks a floor silently.
min_gb="${TESTORAMA_WEB_MIN_GB:-}"
if [ "$web" -eq 1 ]; then
    case "$min_gb" in
        *[!0-9]*) echo "compile-slot: TESTORAMA_WEB_MIN_GB must be a whole number of GB (0 turns the memory rule off); got '$min_gb'" >&2; exit 2 ;;
    esac
fi

oom="/proc/$$/oom_score_adj"
score=""
{ read -r score <"$oom"; } 2>/dev/null || score=""
if [ -n "$score" ] && [ "$score" -lt 900 ]; then
    { echo 900 >"$oom"; } 2>/dev/null || true
fi

case "${TESTORAMA_COMPILE_SLOTS:-1}" in
    0) exec "$@" ;;
    1) ;;
    *) echo "compile-slot: TESTORAMA_COMPILE_SLOTS must be 0 (off) or 1 (on); got '${TESTORAMA_COMPILE_SLOTS}'" >&2; exit 2 ;;
esac

if ! command -v flock >/dev/null 2>&1; then
    echo "compile-slot: flock is not on PATH; running unslotted: $1"
    exec "$@"
fi

dir="${TESTORAMA_COMPILE_SLOT_DIR:-${TMPDIR:-/tmp}}"
mkdir -p "$dir"
slots=2
slot_fds=()
for ((n = 1; n <= slots; n++)); do
    exec {fd}<>"$dir/testorama-compile-slot.$n"
    slot_fds+=("$fd")
done

# The web slot: opened only by a --web run.
web_fd=""
if [ "$web" -eq 1 ]; then
    exec {web_fd}<>"$dir/testorama-web-slot.1"
fi

# holder describes the holder of the slot file $2 under the name $1, as
# the race slot names it: the pid it wrote; or that it has not written
# one yet; or that the pid has ended while its process tree still holds
# the slot (a zombie is ended). /proc is Linux's; a box without it reads
# every pid as ended, which changes the wording of one line and nothing
# else.
holder() {
    local name="$1" pid=""
    read -r pid <"$2" 2>/dev/null || pid=""
    pid="${pid//[[:space:]]/}"
    if [ -z "$pid" ]; then echo "$name: its holder has not written its pid yet"
    elif [ -d "/proc/$pid" ] && ! grep -q '^State:[[:space:]]*Z' "/proc/$pid/status" 2>/dev/null; then
        echo "$name: holder $pid"
    else echo "$name: holder $pid has ended; its process tree still holds the slot"
    fi
}

# The memory rule's floor in kB; 0 = not asked.
meminfo="${TESTORAMA_MEMINFO_FILE:-/proc/meminfo}"
mem_kb() {
    local key value _
    while read -r key value _; do
        if [ "$key" = "$1:" ]; then echo "$value"; return 0; fi
    done <"$meminfo"
}
need_kb=0
if [ "$web" -eq 1 ] && [ -z "${CI:-}" ] && [ -r "$meminfo" ]; then
    if [ -n "$min_gb" ]; then
        need_kb=$((10#$min_gb * 1048576))
    else
        need_kb=$((6 * 1048576))
        total_kb="$(mem_kb MemTotal)"
        if [ -n "$total_kb" ] && [ $((total_kb / 2)) -lt "$need_kb" ]; then
            need_kb=$((total_kb / 2))
        fi
    fi
fi
# gb prints kB as GB, one decimal, cut and never rounded up (a short
# machine never reads as having what it needs).
gb() {
    local tenths=$(($1 * 10 / 1048576))
    if [ $((tenths % 10)) -eq 0 ]; then echo "$((tenths / 10)) GB"
    else echo "$((tenths / 10)).$((tenths % 10)) GB"
    fi
}

# Another --web waiter holds the web slot only for the instant of its own
# asking: a second ask after it keeps that instant off the wait line.
take_web() {
    flock -n "$web_fd" || { sleep 0.1; flock -n "$web_fd"; }
}

# WHICHEVER IS RELEASED FIRST: a non-blocking flock over every slot,
# asked again once a second. A blocking flock on one descriptor would
# park the waiter on that slot alone and miss the other's release. One
# line when the wait starts, another only when the REASON changes (a
# holder's state; never a new memory number).
held=""
waiting=0
shown=""
while :; do
    why="" key=""
    if [ "$web" -eq 1 ] && ! take_web; then
        why="the web slot is taken ($(holder "web slot" "$dir/testorama-web-slot.1"))"
        key="$why"
    else
        available_kb=""
        if [ "$need_kb" -gt 0 ]; then available_kb="$(mem_kb MemAvailable)"; fi
        if [ -n "$available_kb" ] && [ "$available_kb" -lt "$need_kb" ]; then
            why="memory is short: $(gb "$available_kb") available, $(gb "$need_kb") needed"
            key="memory"
        else
            for i in "${!slot_fds[@]}"; do
                n=$((i + 1))
                if flock -n "${slot_fds[$i]}"; then
                    held="${slot_fds[$i]}"
                    break 2
                fi
            done
            # Both taken: the state of each holder.
            state=""
            for i in "${!slot_fds[@]}"; do
                n=$((i + 1))
                state="$state$(holder "slot $n" "$dir/testorama-compile-slot.$n"); "
            done
            why="both slots taken (${state%; })"
            key="slots ${state%; }"
        fi
        if [ "$web" -eq 1 ]; then flock -u "$web_fd"; fi
    fi
    if [ "$key" != "$shown" ]; then
        if [ "$waiting" -eq 0 ]; then
            case "$key" in
                slots\ *) echo "compile-slot: waiting: $why; taking whichever is released first" ;;
                *) echo "compile-slot: waiting: $why" ;;
            esac
        elif [[ "$key" == slots\ * && "$shown" == slots\ * ]]; then
            echo "compile-slot: still waiting: ${key#slots }"
        else
            echo "compile-slot: still waiting: $why"
        fi
        shown="$key"
    fi
    waiting=1
    sleep 1
done
for fd in "${slot_fds[@]}"; do [ "$fd" -eq "$held" ] || exec {fd}>&-; done
# n is the taken slot's: the number of the round that broke the loop.
echo "$$" >"$dir/testorama-compile-slot.$n"
also=""
if [ "$web" -eq 1 ]; then
    echo "$$" >"$dir/testorama-web-slot.1"
    also="; the web slot too"
fi
echo "compile-slot: took slot $n of $slots (holder pid $$; $dir/testorama-compile-slot.$n$also)"
export TESTORAMA_COMPILE_SLOTS=0
exec "$@"
