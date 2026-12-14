#!/usr/bin/env bash
# compile-slot.sh: THE COMPILE SLOT (openspec add-compile-slot, design
# R-C1; the owner's ruling of 2026-12-03: at most two of testf, lint,
# build and web build at once, machine-wide).
#
# Usage:
#   bash scripts/compile-slot.sh <cmd> [args...]
#
# The call sites are the justfile's: testf (`go test -race ...`), lint
# (`golangci-lint run ./...`, once scripts/lint-directives.sh has run
# unslotted, or `go vet` on the reduced leg),
# build (the dispatcher's `exec just _build-X`) and _web-build (`just
# _web-build-steps`: one take covers the pnpm build and the go build).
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

[ "$#" -ge 1 ] || {
    echo "compile-slot: usage: bash scripts/compile-slot.sh <cmd> [args...]" >&2
    exit 2
}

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

# holder describes slot $1's holder, as the race slot names it: the pid
# it wrote; or that it has not written one yet; or that the pid has
# ended while its process tree still holds the slot (a zombie is
# ended). /proc is Linux's; a box without it reads every pid as ended,
# which changes the wording of one line and nothing else.
holder() {
    local n="$1" pid=""
    read -r pid <"$dir/testorama-compile-slot.$n" 2>/dev/null || pid=""
    pid="${pid//[[:space:]]/}"
    if [ -z "$pid" ]; then echo "slot $n: its holder has not written its pid yet"
    elif [ -d "/proc/$pid" ] && ! grep -q '^State:[[:space:]]*Z' "/proc/$pid/status" 2>/dev/null; then
        echo "slot $n: holder $pid"
    else echo "slot $n: holder $pid has ended; its process tree still holds the slot"
    fi
}

# WHICHEVER IS RELEASED FIRST: a non-blocking flock over every slot,
# asked again once a second. A blocking flock on one descriptor would
# park the waiter on that slot alone and miss the other's release.
held=""
waiting=0
declare -a shown=()
while :; do
    for i in "${!slot_fds[@]}"; do
        n=$((i + 1))
        if flock -n "${slot_fds[$i]}"; then
            held="${slot_fds[$i]}"
            break 2
        fi
    done
    # Both taken: the state of each holder, printed when it changes.
    changed=0; state=""
    for i in "${!slot_fds[@]}"; do
        n=$((i + 1))
        d="$(holder "$n")"
        state="$state$d; "
        if [ "${shown[$i]:-}" != "$d" ]; then shown[$i]="$d"; changed=1; fi
    done
    if [ "$changed" -eq 1 ]; then
        if [ "$waiting" -eq 0 ]; then
            echo "compile-slot: waiting: both slots taken (${state%; }); taking whichever is released first"
        else
            echo "compile-slot: still waiting: ${state%; }"
        fi
    fi
    waiting=1
    sleep 1
done
for fd in "${slot_fds[@]}"; do [ "$fd" -eq "$held" ] || exec {fd}>&-; done
# n is the taken slot's: the number of the round that broke the loop.
echo "$$" >"$dir/testorama-compile-slot.$n"
echo "compile-slot: took slot $n of $slots (holder pid $$; $dir/testorama-compile-slot.$n)"
export TESTORAMA_COMPILE_SLOTS=0
exec "$@"
