#!/usr/bin/env bash
# run-backpressure-terminal-pair.sh — THE EVIDENCE PAIR of openspec
# add-storage-backpressure's terminal surface (A18: the terminal is the
# screen reached and the pair is the lane's; ONE committed recipe shoots
# every side, never a file under the logs).
#
# Usage:
#   scripts/run-backpressure-terminal-pair.sh <before|reviewed|after> <clone>
#
#   <side>    names the output directory and the cell's EXPECTED verdict:
#             before   — a clone at the change's base on `main`: no storage-
#                        slow handling at all (no line, the body re-sent);
#             reviewed — a clone at the reviewed tip a383be87: the terminal
#                        read's F2 (the line written straight to stderr
#                        lands in a row the wrapped command is writing);
#             after    — the reviewed tip plus this fix round: green.
#             The first two sides' cell is EXPECTED RED — its picture is
#             taken inside the condition, before the cell asserts.
#   <clone>   the checkout to shoot: the recipe builds `testorama` (the
#             fat binary the e2e harness runs) in it under
#             scripts/compile-slot.sh, then runs the e2e cell from THIS
#             repo with the side's binary in its hands.
#
# The cell (cmd/testorama/testo_terminal_backpressure_e2e_test.go) is the
# engine: the real `testo run` on a 24×83 pty wrapping the terminal
# stand-in, a stub server answering the server's own 429 storage-slow
# envelope, 120 results pre-seeded so the batches shrink where the stub's
# log sees them. With TESTORAMA_BACKPRESSURE_SHOTS set it writes, BEFORE
# any assertion: the pane's raw bytes and every escape shown (mid-run and
# at the end), the numbered screens, the stub's request log and its upload
# posts (the Retry-After waits, the sizes), and a manifest naming the
# binary and the stand-in by sha256.
#
# Per side, in order:
#   1. the side's log opens with its commit (`git rev-parse HEAD`);
#   2. the build under the compile slot: testorama, from the clone;
#   3. the cell from THIS repo, under the compile slot, its full log kept
#      beside the shots (cell.log); its rc is recorded and checked against
#      the side's expectation;
#   4. the manifest: the side, the commit, the cell's rc, and every
#      file's sha256 (sha256sum), the cell's own manifest.json included.
#      `sha256sum -c manifest.txt` in the side's directory exits 0:
#      manifest.txt does not list itself, and the side's log takes its
#      last line before the block and never the block.
#
# The output lands under ${RUN_BACKPRESSURE_PAIR_OUT:-<this repo>/_work/shots/
# add-storage-backpressure}/<side>/ — UNTRACKED (never committed: the
# handoff names the manifest).
set -euo pipefail

SIDE="${1:-}"
CLONE="${2:-}"

die() { echo "run-backpressure-terminal-pair: $*" >&2; exit 1; }

case "$SIDE" in
  before|reviewed|after) ;;
  *) die "usage: run-backpressure-terminal-pair.sh <before|reviewed|after> <clone>" ;;
esac
[ -n "$CLONE" ] && [ -d "$CLONE" ] || die "clone directory required (got '$CLONE')"
command -v python3 >/dev/null 2>&1 || die "python3 is not on PATH: the stand-in needs it"
command -v sha256sum >/dev/null 2>&1 || die "sha256sum is not on PATH: the manifest needs it"

RECIPE_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
[ -x "$RECIPE_ROOT/devtool" ] || die "the devtool is not built in $RECIPE_ROOT (just dev-build once)"
[ -f "$RECIPE_ROOT/cmd/testorama/testo_terminal_backpressure_e2e_test.go" ] || die "the cell is missing from $RECIPE_ROOT"
STANDIN="$RECIPE_ROOT/scripts/run-terminal-standin.py"
[ -f "$STANDIN" ] || die "the stand-in is missing: $STANDIN"

OUT="${RUN_BACKPRESSURE_PAIR_OUT:-$RECIPE_ROOT/_work/shots/add-storage-backpressure}"
RUN_DIR="$OUT/$SIDE"
LOG="$RUN_DIR/$SIDE.log"
# A side is shot WHOLE into a fresh directory.
if [ -d "$RUN_DIR" ] && [ "$(basename "$RUN_DIR")" = "$SIDE" ] && [ -n "$OUT" ] && [ "$OUT" != "/" ]; then
  rm -rf "$RUN_DIR"
fi
mkdir -p "$RUN_DIR"
RUN_DIR_ABS="$(cd "$RUN_DIR" && pwd)"

step() { echo "== $(date -u +%H:%M:%SZ) $*" | tee -a "$LOG"; }
note() { echo "$*" | tee -a "$LOG"; }

# ── 1. the commit the side shoots ───────────────────────────────────
: > "$LOG"
step "side $SIDE — commit $(git -C "$CLONE" rev-parse HEAD)"
COMMIT="$(git -C "$CLONE" rev-parse HEAD)"
git -C "$CLONE" rev-parse HEAD >> "$LOG"

# ── 2. the build (one take, under the compile slot) ─────────────────
BIN="$RUN_DIR_ABS/testorama"
step "build: testorama (the fat binary the e2e harness runs), under scripts/compile-slot.sh"
bash "$RECIPE_ROOT/scripts/compile-slot.sh" bash -c "
  set -e
  cd '$CLONE'
  go build -o '$BIN' ./cmd/testorama
" 2>&1 | tee -a "$LOG"
[ -x "$BIN" ] || die "the binary did not build ($BIN)"
note "build: $(sha256sum "$BIN")"

# ── 3. the cell from THIS repo, the side's binary in its hands ───────
step "cell: TestE2ETestoRunStorageSlowLineUnderTheFooter on $BIN, shots into $RUN_DIR_ABS"
cd "$RECIPE_ROOT"
set +e
TESTORAMA_BACKPRESSURE_BIN="$BIN" \
TESTORAMA_BACKPRESSURE_SHOTS="$RUN_DIR_ABS" \
TESTORAMA_BACKPRESSURE_SIDE="$SIDE" \
TESTORAMA_BACKPRESSURE_COMMIT="$COMMIT" \
  bash scripts/compile-slot.sh ./devtool test 'TestE2ETestoRunStorageSlowLineUnderTheFooter' './cmd/testorama' \
  > "$RUN_DIR/cell.log" 2>&1
RC=$?
set -e
step "cell rc=$RC"
case "$SIDE" in
  after)
    [ "$RC" -eq 0 ] || { tail -n 40 "$RUN_DIR/cell.log" | tee -a "$LOG"; die "the after side's cell reds (rc $RC): the lane is not cured"; } ;;
  *)
    [ "$RC" -ne 0 ] || { tail -n 40 "$RUN_DIR/cell.log" | tee -a "$LOG"; die "the $SIDE side's cell is green: it pictures no defect — is the clone at the right commit?"; } ;;
esac
# The red's clause, for the log.
grep -E -- '--- FAIL|never reached|landed in|landed at' "$RUN_DIR/cell.log" | head -n 3 | tee -a "$LOG" || true
# A red side stops at the mid wait: its mid shots are the picture (taken
# inside the condition); the after side leaves the end shots too.
FILES="mid.raw mid.escapes.txt mid.screen.txt stub-requests-mid.log manifest.json"
[ "$RC" -eq 0 ] && FILES="mid.raw mid.escapes.txt mid.screen.txt end.raw end.escapes.txt end.screen.txt stub-requests.log upload-posts.json manifest.json"
for f in $FILES; do
  [ -f "$RUN_DIR/$f" ] || die "the cell left no $f behind (the shots are the pair)"
done

# ── 4. the manifest ─────────────────────────────────────────────────
step "manifest"
note "shots: $RUN_DIR_ABS"
# Nothing is appended to the side's log from here: the block hashes it.
{
  echo "side: $SIDE"
  echo "commit: $COMMIT"
  echo "cell: TestE2ETestoRunStorageSlowLineUnderTheFooter (rc $RC, $( [ "$RC" -eq 0 ] && echo green || echo 'red as expected'))"
  echo "standin: $(sha256sum "$STANDIN")"
  echo "files:"
  ( cd "$RUN_DIR" && ls -1 cell.log manifest.json *.raw *.txt *.log *.json testorama 2>/dev/null | grep -vxF manifest.txt | sort -u | xargs sha256sum )
} | tee "$RUN_DIR/manifest.txt"
