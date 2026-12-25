#!/usr/bin/env bash
# run-drain-throttle-terminal-pair.sh — THE EVIDENCE PAIR of openspec
# fix-batch-queued-small-1224's terminal line (A18's cheap form): the real
# client on a terminal against a storage that stays slow past the drain's
# budget.
#
# Usage:
#   scripts/run-drain-throttle-terminal-pair.sh <before|after> <clone>
#
# The side's testorama is built from <clone>; a stub on a loopback port
# answers every batch 429 storage-slow with Retry-After: 95 (past the 90 s
# budget) and logs each request. Two commands run on a pty (script(1)), over
# three result files each: `testorama watch --once`, then `testorama run --
# true`. The before side waits the header out, so it takes about four
# minutes; the after side ends at once.
#
# The output lands under ${RUN_DRAIN_PAIR_OUT:-<this repo>/_work/shots/
# fix-batch-queued-small-1224/terminal}/<side>/ — UNTRACKED: the side's log
# (the commit, the binary's sha256, each command's exit code), each command's
# transcript (raw, and .txt without the escapes), its stub request log, and
# manifest.txt (`sha256sum -c manifest.txt` there exits 0).
set -euo pipefail

SIDE="${1:-}"
CLONE="${2:-}"

die() { echo "run-drain-throttle-terminal-pair: $*" >&2; exit 1; }

case "$SIDE" in
  before|after) ;;
  *) die "usage: run-drain-throttle-terminal-pair.sh <before|after> <clone>" ;;
esac
[ -n "$CLONE" ] && [ -d "$CLONE" ] || die "clone directory required (got '$CLONE')"
command -v python3 >/dev/null 2>&1 || die "python3 is not on PATH: the stub needs it"
command -v script >/dev/null 2>&1 || die "script(1) is not on PATH: the transcript needs a pty"

RECIPE_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CLONE="$(cd "$CLONE" && pwd)"
OUT="${RUN_DRAIN_PAIR_OUT:-$RECIPE_ROOT/_work/shots/fix-batch-queued-small-1224/terminal}"
RUN_DIR="$OUT/$SIDE"
rm -rf "$RUN_DIR"
mkdir -p "$RUN_DIR"
RUN_DIR="$(cd "$RUN_DIR" && pwd)"
LOG="$RUN_DIR/$SIDE.log"
WORK="$(mktemp -d "${TMPDIR:-/tmp}/drain-pair.XXXXXX")"
STUB_PID=""
cleanup() {
  [ -z "$STUB_PID" ] || kill "$STUB_PID" 2>/dev/null || true
  rm -rf "$WORK"
}
trap cleanup EXIT

note() { echo "$*" | tee -a "$LOG"; }

: > "$LOG"
note "side $SIDE — commit $(git -C "$CLONE" rev-parse HEAD)"
BIN="$WORK/testorama"
bash "$RECIPE_ROOT/scripts/compile-slot.sh" bash -c "cd '$CLONE' && go build -o '$BIN' ./cmd/testorama" >>"$LOG" 2>&1
note "binary sha256: $(sha256sum "$BIN" | cut -d' ' -f1)"

cat > "$WORK/stub.py" <<'PY'
import http.server, json, sys, time

start = time.monotonic()
log = open(sys.argv[2], "w", buffering=1)
run = {"id": "tr-1", "projectId": "acme", "lifecycle": "live", "verdict": "unknown",
       "counters": {"passed": 0, "total": 0}}


class Stub(http.server.BaseHTTPRequestHandler):
    def log_message(self, *args):
        pass

    def do_POST(self):
        self.rfile.read(int(self.headers.get("Content-Length", "0")))
        path = self.path.split("?")[0]
        status, body, extra = 200, run, {}
        if path.endswith("/testruns"):
            status = 201
        elif path.endswith("/uploads"):
            status, extra = 429, {"Retry-After": "95"}
            body = {"status": 429, "error": "storage-slow", "message": "the storage is slow"}
        elif path.endswith("/finish"):
            body = dict(run, lifecycle="finished")
        log.write("t=%6.1fs POST %s -> %d\n" % (time.monotonic() - start, path, status))
        data = json.dumps(body).encode()
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(data)))
        for key, value in extra.items():
            self.send_header(key, value)
        self.end_headers()
        self.wfile.write(data)


server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), Stub)
with open(sys.argv[1], "w") as port:
    port.write(str(server.server_address[1]))
server.serve_forever()
PY

shoot() { # <name> <command words...>
  local name="$1" dir="$WORK/$1" rc i
  shift
  mkdir -p "$dir/allure-results" "$dir/home" "$dir/tmp"
  for i in 1 2 3; do echo "{\"name\":\"result $i\"}" > "$dir/allure-results/r$i-result.json"; done
  rm -f "$WORK/port"
  python3 -I "$WORK/stub.py" "$WORK/port" "$RUN_DIR/$name.requests.log" &
  STUB_PID=$!
  for i in $(seq 1 100); do [ -s "$WORK/port" ] && break; sleep 0.1; done
  [ -s "$WORK/port" ] || die "the stub did not start"
  note "\$ testorama $* (Retry-After: 95)"
  set +e
  ( cd "$dir" && env -i PATH="$PATH" HOME="$dir/home" TMPDIR="$dir/tmp" TERM=xterm \
      TESTORAMA_API_URL="http://127.0.0.1:$(cat "$WORK/port")" TESTORAMA_PROJECT=acme \
      script -q -e -c "stty cols 100 rows 30; '$BIN' $*" "$RUN_DIR/$name.raw" </dev/null >/dev/null 2>&1 )
  rc=$?
  set -e
  kill "$STUB_PID" 2>/dev/null || true
  STUB_PID=""
  python3 -I - "$RUN_DIR/$name.raw" > "$RUN_DIR/$name.txt" <<'PY'
import re, sys

text = open(sys.argv[1], encoding="utf-8", errors="replace").read()
# The run pane redraws its status line on the bottom row: mark those writes,
# so a note shown there and replayed at exit does not read as printed twice.
text = re.sub(r"\x1b\[[0-9]+;1H", "\n[status line] ", text)
text = re.sub(r"\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)|\x1b\[[0-9;?]*[ -/]*[@-~]|\x1b[D-M78=>]", "", text)
out, redraws, previous = [], 0, None
for line in text.replace("\r\n", "\n").split("\n"):
    line = line.split("\r")[-1].rstrip()
    if line.startswith("Script ") or line in ("", "[status line]"):
        continue
    # A spinner line that differs only in its glyph and elapsed time.
    spin = re.sub(r"^[\u2800-\u28ff] | \u00b7 [0-9ms]+$", "", line) if re.match(r"[\u2800-\u28ff] ", line) else None
    if spin is not None and spin == previous:
        redraws, last = redraws + 1, line
        continue
    if redraws:
        out += ["  (%d spinner redraws)" % redraws, last]
    out.append(line)
    redraws, previous = 0, spin
if redraws:
    out += ["  (%d spinner redraws)" % redraws, last]
print("\n".join(out))
PY
  note "exit $rc; finishes posted: $(grep -c '/finish ' "$RUN_DIR/$name.requests.log" || true); batch posts: $(grep -c '/uploads ' "$RUN_DIR/$name.requests.log" || true)"
}

shoot watch-once watch --testrun-ref drain-pair --results-dir allure-results --once
shoot run run --testrun-ref drain-pair --results-dir allure-results -- true

( cd "$RUN_DIR" && ls -1 | grep -vxF manifest.txt | xargs sha256sum ) > "$RUN_DIR/manifest.txt"
echo "manifest: $RUN_DIR/manifest.txt"
