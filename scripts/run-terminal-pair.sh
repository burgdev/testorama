#!/usr/bin/env bash
# run-terminal-pair.sh — THE EVIDENCE PAIR of openspec
# fix-run-wrapper-terminal-and-status (design D9, R12; A18: the terminal
# is the screen reached, the pair is the lane's, ONE committed recipe
# shoots both sides, never a file under the logs).
#
# Usage:
#   scripts/run-terminal-pair.sh <before|after> <clone> <port>
#
#   <side>    before | after — names the run refs (run-pair-<side>-<stage>)
#             and the output directory. The BEFORE side is a clone at the
#             change's base on `main` (89e45fd4); the AFTER side, the
#             reviewed tip.
#   <clone>   the checkout to shoot: the recipe builds the thin client
#             (testo-client, the owner's binary: nostyle) and the server
#             in it, under scripts/compile-slot.sh.
#   <port>    the scratch server's port. THE LANE'S BAND: 9140–9149
#             (never 8670 — the shared demo — never 49231).
#
# Per side, in order:
#   1. the side's log opens with its commit (`git rev-parse HEAD`);
#   2. the build under the compile slot: testo-client (nostyle) and
#      testorama (the scratch server), from the clone;
#   3. a scratch server serves (sqlite and fs under the side's state
#      dir, TESTORAMA_AUTH=none, `setsid nohup ... < /dev/null &`, the
#      pid recorded); the wait ends on /healthz (the fact), a 60 s clock
#      only bounds it;
#   4. the live client runs INSIDE a detached tmux pane of 83 by 24 (a
#      real pty of that size, the lane's reproduction's shape), wrapping
#      scripts/run-terminal-standin.py from THIS repo with the upload
#      flags the e2e cells use; `tmux pipe-pane -O` tees the pane's raw
#      bytes to a file; `capture-pane` shoots the screen mid-run (at the
#      stand-in's pause: a byte replay cannot be paced for a mid-run
#      shot) and at the end, per stage:
#        - first-row: a fresh pane, the cursor on the first row;
#        - last-row: the pane filled first (40 rows), the cursor on the
#          last row — a used terminal, the arm from the bottom row;
#        - edge: the pending-wrap probe (design.md, Risks): a row written
#          to the last column, a pause, then WRAP;
#        - progress-off (the after side alone: the base has no flag):
#          `--progress off`, the status silent while the command runs;
#   5. the raw bytes rendered with every escape shown (cat -v);
#   6. the manifest: the side, the commit, tmux's version, the binaries'
#      and the stand-in's sha256, and every file's;
#   7. the server stops by its recorded pid (scripts/stop-recorded-pid.sh).
#
# The output lands under ${RUN_TERMINAL_PAIR_OUT:-<this repo>/_work/shots/
# fix-run-wrapper-terminal-and-status}/<side>/ — UNTRACKED (never
# committed: the handoff names the manifest). A real-terminal screenshot
# pair is shot beside it where a terminal can be had on the box, and
# named in the handoff.
set -euo pipefail

SIDE="${1:-}"
CLONE="${2:-}"
PORT="${3:-}"

die() { echo "run-terminal-pair: $*" >&2; exit 1; }

[ "$SIDE" = "before" ] || [ "$SIDE" = "after" ] || die "usage: run-terminal-pair.sh <before|after> <clone> <port>"
[ -n "$CLONE" ] && [ -d "$CLONE" ] || die "clone directory required (got '$CLONE')"
case "$PORT" in
  ''|*[!0-9]*) die "port must be a number (got '$PORT')" ;;
esac
[ "$PORT" -ge 9140 ] && [ "$PORT" -le 9149 ] || die "port $PORT is outside the lane's band (9140-9149; never 8670, never 49231)"

RECIPE_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
STANDIN="$RECIPE_ROOT/scripts/run-terminal-standin.py"
[ -f "$STANDIN" ] || die "the stand-in is missing: $STANDIN"
command -v tmux >/dev/null 2>&1 || die "tmux is not on PATH: the pane is the pair's screen"
command -v python3 >/dev/null 2>&1 || die "python3 is not on PATH: the stand-in needs it"

OUT="${RUN_TERMINAL_PAIR_OUT:-$RECIPE_ROOT/_work/shots/fix-run-wrapper-terminal-and-status}"
RUN_DIR="$OUT/$SIDE"
STATE="$RUN_DIR/state"
LOG="$RUN_DIR/$SIDE.log"
# A side is shot WHOLE into a fresh directory: a stale scratch database
# would answer the second run of a ref with a reuse notice.
if [ -n "$RUN_DIR" ] && [ "$RUN_DIR" != "/" ] && [ -d "$OUT" ] && [ "$(basename "$RUN_DIR")" = "$SIDE" ]; then
  rm -rf "$RUN_DIR"
fi
mkdir -p "$STATE"
STATE_ABS="$(cd "$STATE" && pwd)"
LOG_ABS="$(cd "$RUN_DIR" && pwd)"
SESSION="run-pair-$SIDE-$$"

step() { echo "== $(date -u +%H:%M:%SZ) $*" | tee -a "$LOG"; }
note() { echo "$*" | tee -a "$LOG"; }

cd "$CLONE"

# ── 1. the commit the side shoots ───────────────────────────────────
: > "$LOG"
step "side $SIDE — commit $(git rev-parse HEAD)"
git rev-parse HEAD >> "$LOG"

# ── 2. the build (one take, under the compile slot) ─────────────────
CLIENT="$STATE_ABS/testo-client"
SRV="$STATE_ABS/testorama"
step "build: testo-client (nostyle) + testorama, under scripts/compile-slot.sh"
bash "$RECIPE_ROOT/scripts/compile-slot.sh" bash -c "
  set -e
  CGO_ENABLED=0 go build -trimpath -tags nostyle -ldflags='-s -w' -o '$CLIENT' ./cmd/testo-client
  go build -o '$SRV' ./cmd/testorama
" 2>&1 | tee -a "$LOG"
[ -x "$CLIENT" ] || die "the thin client did not build ($CLIENT)"
[ -x "$SRV" ] || die "the server did not build ($SRV)"
note "build: client at $CLIENT, server at $SRV"

# ── 3. the scratch server ───────────────────────────────────────────
BASE="http://127.0.0.1:$PORT"
PIDFILE="$STATE_ABS/serve.pid"
step "serve: scratch server on $BASE (sqlite+fs under $STATE_ABS, auth=none)"
( TESTORAMA_ADDR="127.0.0.1:$PORT" \
    TESTORAMA_DB="sqlite://$STATE_ABS/testorama.db" \
    TESTORAMA_STORAGE="fs://$STATE_ABS/data" \
    TESTORAMA_AUTH=none \
    TESTORAMA_DISK_CAP=1 \
    setsid nohup "$SRV" serve < /dev/null >> "$STATE_ABS/serve.log" 2>&1 & echo $! > "$PIDFILE" )
SERVE_PID="$(cat "$PIDFILE")"
note "serve: pid $SERVE_PID recorded ($PIDFILE)"
stop() { bash "$RECIPE_ROOT/scripts/stop-recorded-pid.sh" "$PIDFILE" "$SRV" serve || true; }
trap stop EXIT

UP=0
for i in $(seq 1 60); do
  if curl -sf "$BASE/healthz" > /dev/null 2>&1; then UP=1; break; fi
  if ! kill -0 "$SERVE_PID" 2>/dev/null; then
    tail -20 "$STATE_ABS/serve.log" >&2 || true
    die "the server (pid $SERVE_PID) ended before answering /healthz"
  fi
  sleep 1
done
[ "$UP" = 1 ] || { tail -20 "$STATE_ABS/serve.log" >&2 || true; die "no /healthz inside the 60 s bound"; }
note "serve: /healthz answers"

# ── 4. the stages: the live client inside a detached tmux pane ─────
#
# pane <stage> <fill-lines> <client flags...> -- <stand-in args...>
#   Writes the stage's pane script: it fills the screen when asked, then
#   execs the client wrapping the stand-in with the e2e cells' upload
#   flags; tmux runs it in a detached pane of 83 by 24.
q() { printf '%q' "$1"; }

pane() {
  local stage="$1" fill="$2"; shift 2
  local client_flags=() standin_args=()
  local seen_terminator=0
  for a in "$@"; do
    if [ "$a" = "--" ]; then seen_terminator=1; continue; fi
    if [ "$seen_terminator" = 0 ]; then client_flags+=("$a"); else standin_args+=("$a"); fi
  done
  local dir="$RUN_DIR/$stage"
  mkdir -p "$dir/results" "$dir/pause"
  local cmd="exec $(q "$CLIENT") run --api-url $(q "$BASE") --project run-pair --testrun-ref $(q "run-pair-$SIDE-$stage")"
  cmd+=" --results-dir $(q "$dir/results") --format text --debounce 150ms --settle 100ms --poll 250ms --batch-wait 800ms"
  local a
  for a in "${client_flags[@]}"; do cmd+=" $(q "$a")"; done
  cmd+=" -- python3 $(q "$STANDIN") $(q "$dir/results")"
  for a in "${standin_args[@]}"; do cmd+=" $(q "$a")"; done
  {
    echo "#!/usr/bin/env bash"
    echo "stty cols 83 rows 24"
    echo "i=0"
    echo "while [ \"\$i\" -lt $fill ]; do printf 'old screen line %d\\n' \"\$i\"; i=\$((i+1)); done"
    echo "$cmd"
  } > "$dir/pane.sh"
  chmod +x "$dir/pane.sh"
}

# shoot <stage>: the pane runs; the stand-in pauses (the mid-run fact),
# the recipe captures the screen, releases the pause, waits for the
# client's exit and captures again.
shoot() {
  local stage="$1"
  local dir="$RUN_DIR/$stage"
  local raw="$dir/raw.bytes"
  step "stage $stage: tmux pane 83x24, ref run-pair-$SIDE-$stage"
  : > "$raw"
  rm -f "$dir/exit.code"
  tmux kill-session -t "$SESSION" 2>/dev/null || true
  tmux new-session -d -s "$SESSION" -x 83 -y 24 "bash '$dir/pane.sh'; echo \$? > '$dir/exit.code'; sleep 600"
  tmux pipe-pane -O -t "$SESSION" "cat >> '$raw'"
  local up=0
  for i in $(seq 1 600); do
    if [ -f "$dir/pause/paused" ]; then up=1; break; fi
    if [ -f "$dir/exit.code" ]; then break; fi
    sleep 0.1
  done
  [ "$up" = 1 ] || { tmux capture-pane -p -t "$SESSION" > "$dir/end.txt" || true; die "the stand-in never reached its pause in stage $stage (exit $(cat "$dir/exit.code" 2>/dev/null || echo '?'))"; }
  sleep 0.6   # a landed batch paints its frame within the throttle's 80 ms
  tmux capture-pane -p -t "$SESSION" > "$dir/mid.txt"
  note "stage $stage: mid-run screen captured ($(wc -l < "$dir/mid.txt") rows)"
  : > "$dir/pause/continue"
  finish_stage "$stage"
}

# finish_stage <stage>: waits for the client's exit, captures the end.
finish_stage() {
  local stage="$1"
  local dir="$RUN_DIR/$stage"
  for i in $(seq 1 600); do
    [ -f "$dir/exit.code" ] && break
    sleep 0.1
  done
  [ -f "$dir/exit.code" ] || { tmux capture-pane -p -t "$SESSION" > "$dir/end.txt" || true; die "the client never exited in stage $stage"; }
  sleep 0.5
  tmux capture-pane -p -t "$SESSION" > "$dir/end.txt"
  tmux pipe-pane -O -t "$SESSION"
  tmux kill-session -t "$SESSION" 2>/dev/null || true
  note "stage $stage: end screen captured; the client exited $(cat "$dir/exit.code")"
  cat -v "$dir/raw.bytes" > "$dir/raw.escapes.txt"
}

# first-row: a fresh pane, the cursor on the first row.
pane first-row 0 -- --lines 16 --delay 0.05 --results-every 2 --pause-after 8 --marker-dir "$RUN_DIR/first-row/pause" --until "$RUN_DIR/first-row/pause/continue"
shoot first-row
# last-row: the pane filled first (40 rows), the cursor on the last row —
# a used terminal; the arm from the bottom row.
pane last-row 40 -- --lines 16 --delay 0.05 --results-every 2 --pause-after 8 --marker-dir "$RUN_DIR/last-row/pause" --until "$RUN_DIR/last-row/pause/continue"
shoot last-row
# edge: the pending-wrap probe (design.md, Risks): a row written to the
# last column, a 3 s pause during which batches land, then WRAP. The
# mid-run shot is timed (no pause marker): at 1.5 s.
pane edge 0 -- --edge-probe --delay 3 --cols 83
step "stage edge: tmux pane 83x24, the pending-wrap probe"
: > "$RUN_DIR/edge/raw.bytes"
rm -f "$RUN_DIR/edge/exit.code"
tmux kill-session -t "$SESSION" 2>/dev/null || true
tmux new-session -d -s "$SESSION" -x 83 -y 24 "bash '$RUN_DIR/edge/pane.sh'; echo \$? > '$RUN_DIR/edge/exit.code'; sleep 600"
tmux pipe-pane -O -t "$SESSION" "cat >> '$RUN_DIR/edge/raw.bytes'"
sleep 1.5
tmux capture-pane -p -t "$SESSION" > "$RUN_DIR/edge/mid.txt"
note "stage edge: mid-run screen captured at 1.5 s"
finish_stage edge
# progress-off (the after side alone: the base has no flag): the status
# silent while the command runs.
if [ "$SIDE" = "after" ]; then
  pane progress-off 0 --progress off -- --lines 16 --delay 0.05 --results-every 2 --pause-after 8 --marker-dir "$RUN_DIR/progress-off/pause" --until "$RUN_DIR/progress-off/pause/continue"
  shoot progress-off
fi

# ── 5. the manifest ─────────────────────────────────────────────────
step "manifest: the side, the commit, every file's sha256"
{
  echo "side: $SIDE"
  echo "commit: $(git rev-parse HEAD)"
  echo "clone: $CLONE"
  echo "working tree: $(git --no-optional-locks status --porcelain | wc -l) uncommitted path(s); diff sha256 $(git --no-optional-locks diff HEAD | sha256sum | cut -d' ' -f1)"
  echo "tmux: $(tmux -V)"
  echo "client: $CLIENT $(sha256sum "$CLIENT" | cut -d' ' -f1)"
  echo "server: $SRV $(sha256sum "$SRV" | cut -d' ' -f1)"
  echo "stand-in: $STANDIN $(sha256sum "$STANDIN" | cut -d' ' -f1)"
  echo "recipe: $RECIPE_ROOT/scripts/run-terminal-pair.sh $(sha256sum "$RECIPE_ROOT/scripts/run-terminal-pair.sh" | cut -d' ' -f1)"
  echo "files:"
  (cd "$RUN_DIR" && find . -type f ! -name manifest.txt ! -path './state/*' | sort | xargs sha256sum)
} > "$RUN_DIR/manifest.txt"
cat "$RUN_DIR/manifest.txt" | tee -a "$LOG"

stop
trap - EXIT
note "serve: server stopped by its recorded pid"
note "pair: side $SIDE complete — log $LOG, shots under $RUN_DIR"
