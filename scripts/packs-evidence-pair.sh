#!/usr/bin/env bash
# packs-evidence-pair.sh — THE EVIDENCE PAIR's one recipe (openspec
# add-ingest-batch-packs, design §13; A18 as the master ruled on round 1's
# Q6: ONE committed recipe shoots both sides, never a file under the logs).
#
# Usage:
#   scripts/packs-evidence-pair.sh <before|after> <clone> <port>
#
#   <side>    before | after — names the sweep's runs (`packs-<side>-<cell>`)
#             and the logs directory. The BEFORE side is a clone at the
#             change's base on `main` (578e51dc: the trusted blobs landed,
#             no packs); the AFTER side is the reviewed tip. The pair's
#             difference is ONE reachable condition and nothing else: a
#             testrun past its attachments TTL, INSIDE the grace window —
#             its attachment row tombstoned by the ladder, the object still
#   <clone>   the checkout to shoot (the recipe cds there and builds IN
#             it: the web build without the install — node_modules must
#             already stand — and the binary under the web gate).
#   <port>    the scratch server's port. THE LANE'S BAND: 9190–9199
#             (never 8670 — the shared demo — never 49231).
#
# Per side, in order:
#   1. the side's log opens with its commit (`git rev-parse HEAD`);
#   2. the web build without the install (scripts/gen-web-buildinfo.sh,
#      `pnpm exec vite build`, web/scripts/gen-embed.sh) and the binary
#      (./cmd/testorama), one take under the web gate (the slot script of
#      the tree this recipe runs from, --web).
#      The bundle alone, NO type check: the commit is already checked
#      (openspec fix-micro-2026-12-26-type-check-once). `vite build` by
#      its own name, not the `build:bundle` script: a before clone may
#      predate the script;
#   3. a scratch server serves on the port (sqlite and fs under the side's
#      logs dir, TESTORAMA_AUTH=none, --insecure, `setsid nohup ... <
#      /dev/null &`, the pid recorded); the wait ends on /healthz (the
#      fact), a 60 s clock only bounds it;
#   4. THE FIXTURE (both sides alike): ONE finished run uploaded to `demo`
#      — a failed result carrying one small PNG attachment (8 KB: a pack
#      member on the after side, a blob on the before side);
#   5. THE CONDITION (both sides alike): the attachment row is tombstoned
#      exactly as the attachments ladder does it — `deleted_at` set, the
#      ledger ref handed back — while the object stays (the grace window
#      has not passed). On the before side the reference's ledger row
#      stands and the attachment is NOT missed; on the after side the
#      tombstoned PACKED attachment is missed from its tombstone;
#   6. the sweep's `report-detail` cell (the failed test's detail, its
#      attachment list in the test body — where the placeholder stands):
#      node scripts/screenshot-sweep.mjs --base http://127.0.0.1:<port>
#        --run packs-<side>-report-detail --filter report-detail --phases base
#      (390, 820 and 1440, light and dark; the measurements ride the
#      manifest). The sweep runs from the repo that OWNS this recipe, so
#      both sides are shot by the same code — its manifest's run.gitHead
#      is THAT repo's HEAD (the shooter's), never the served side's: the
#      served commit is the log's first line and side.json beside the
#      shots. The sweep's exit is 1 on a filtered run (the trigger check
#      counts every trigger the filter left uncaptured): the pair's proof
#      is the manifest — the cell captured at 390 and 1440 in both
#      themes, 0 cells errored — and the recipe asserts exactly that;
#   7. the data file's word for the attachment (`missed`) and the ledger
#      row ride the log, so the read is a fact and not a guess;
#   8. every shot's sha256, the server stopped by its recorded pid, and the
#      side's run directories, log and side.json copied UNTRACKED under
#      <recipe root>/_work/shots/add-ingest-batch-packs/<side>/.
set -euo pipefail
SIDE="${1:-}"
CLONE="${2:-}"
PORT="${3:-}"
die() { echo "packs-pair: $*" >&2; exit 1; }
[ "$SIDE" = "before" ] || [ "$SIDE" = "after" ] || die "usage: packs-evidence-pair.sh <before|after> <clone> <port>"
[ -n "$CLONE" ] && [ -d "$CLONE" ] || die "clone directory required (got '$CLONE')"
case "$PORT" in
  ''|*[!0-9]*) die "port must be a number (got '$PORT')" ;;
esac
[ "$PORT" -ge 9190 ] && [ "$PORT" -le 9199 ] || die "port $PORT is outside the lane's band (9190-9199; never 8670, never 49231)"
LOGS="${PACKS_PAIR_LOGS:-$HOME/.tmp-ci/packs-impl-logs/pair}"
RUN_DIR="$LOGS/$SIDE"
LOG="$RUN_DIR/$SIDE.log"
STATE="$RUN_DIR/state"
mkdir -p "$STATE"
: > "$LOG"  # each run of the recipe opens its side's log fresh
LOG_ABS="$(cd "$RUN_DIR" && pwd)"
STATE_ABS="$(cd "$STATE" && pwd)"
RECIPE_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SHOTS="$RECIPE_ROOT/_work/shots/add-ingest-batch-packs/$SIDE"
cd "$CLONE"
[ -f web/dist/index.html ] || [ -d web/node_modules ] || [ -L web/node_modules ] || die "web/node_modules missing in $CLONE — the recipe builds without the install"
[ -f scripts/screenshot-sweep.mjs ] || die "scripts/screenshot-sweep.mjs missing in $CLONE"
BIN="$STATE_ABS/testorama"
BASE="http://127.0.0.1:$PORT"
# A clean state per side: an earlier run's database or store under the same
# directory would seed the server with another run (the sweep's ent.run is
# the first finished run; the pack count is per run).
rm -rf "$STATE_ABS/testorama.db" "$STATE_ABS/testorama.db-shm" "$STATE_ABS/testorama.db-wal" \
       "$STATE_ABS/data" "$STATE_ABS/allure-results" "$STATE_ABS/serve.log" "$STATE_ABS/sweep-report-detail.out"
PIDFILE="$STATE_ABS/serve.pid"
step() { echo "== $(date -u +%H:%M:%SZ) $*" | tee -a "$LOG"; }
note() { echo "$*" | tee -a "$LOG"; }
step "side $SIDE — commit $(git rev-parse HEAD)"
git rev-parse HEAD >> "$LOG"
step "build: web without the install + binary, under the web gate"
TMPDIR="${TMPDIR:-$HOME/.tmp-ci}" bash "$RECIPE_ROOT/scripts/compile-slot.sh" --web bash -c "
  set -e
  bash scripts/gen-web-buildinfo.sh
  cd web && pnpm exec vite build && bash scripts/gen-embed.sh
  cd ..
  go build -trimpath -ldflags='-s -w' -o '$BIN' ./cmd/testorama
" 2>&1 | tee -a "$LOG"
[ -x "$BIN" ] || die "the binary did not build ($BIN)"
note "build: binary at $BIN"
step "serve: scratch server on $BASE (sqlite+fs under $STATE_ABS, auth=none, insecure)"
( TESTORAMA_ADDR="127.0.0.1:$PORT" \
    TESTORAMA_DB="sqlite://$STATE_ABS/testorama.db" \
    TESTORAMA_STORAGE="fs://$STATE_ABS/data" \
    TESTORAMA_AUTH=none \
    setsid nohup "$BIN" serve --insecure < /dev/null >> "$STATE_ABS/serve.log" 2>&1 & echo $! > "$PIDFILE" )
SERVE_PID="$(cat "$PIDFILE")"
note "serve: pid $SERVE_PID recorded ($PIDFILE)"
stop() { bash scripts/stop-recorded-pid.sh "$PIDFILE" "$BIN" || true; }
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

step "fixture: one finished run to demo — a failed result with one small PNG attachment"
UP_DIR="$STATE_ABS/allure-results"
mkdir -p "$UP_DIR"
NOW=$(( $(date +%s) * 1000 ))
python3 - "$UP_DIR/pair-shot.png" <<'PY' | tee -a "$LOG"
import struct, sys, zlib
# A real 64x64 PNG (so a viewer renders it): a flat colour with a diagonal.
w = h = 64
rows = b""
for y in range(h):
    row = bytearray([0])
    for x in range(w):
        on = abs(x - y) < 6
        row += bytes([220 if on else 40, 120 if on else 90, 60 if on else 200, 255])
    rows += bytes(row)
def chunk(t, d):
    c = struct.pack(">I", len(d)) + t + d
    return c + struct.pack(">I", zlib.crc32(t + d) & 0xFFFFFFFF)
png = b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", struct.pack(">IIBBBBB", w, h, 8, 6, 0, 0, 0)) + chunk(b"IDAT", zlib.compress(rows, 9)) + chunk(b"IEND", b"")
open(sys.argv[1], "wb").write(png)
print(f"fixture: pair-shot.png written ({len(png)} bytes)")
PY
cat > "$UP_DIR/pair-result.json" <<JSON
{"uuid":"packs-pair-$SIDE","historyId":"packs-pair","testCaseId":"packs-pair","name":"pair smoke","fullName":"demo#pair smoke","status":"failed","stage":"finished","statusDetails":{"message":"the attachment's condition is what the pair shows"},"start":$NOW,"stop":$((NOW + 1500)),"attachments":[{"name":"pair shot","source":"pair-shot.png","type":"image/png"}]}
JSON
( cd "$STATE_ABS" && \
    TESTORAMA_API_URL="$BASE" TESTORAMA_PROJECT=demo \
    TESTORAMA_TESTRUN_REF='ci#packs-pair' TITLE='Packs evidence' \
    bash "$RECIPE_ROOT/scripts/testo.sh" upload "$UP_DIR" ) 2>&1 | tee -a "$LOG"

RUN_ID="$(curl -sf "$BASE/api/v1/projects/demo/testruns?limit=100" \
  | python3 -c '
import json, sys
runs = json.load(sys.stdin)["data"]
ours = [r for r in runs if r.get("externalRef") == "ci#packs-pair"]
assert ours, "our ref (ci#packs-pair) is not in the listing"
r = ours[0]
assert r.get("counters", {}).get("total", 0) > 0, f"our run has no results: {r}"
first = next(x for x in runs if x.get("counters", {}).get("total", 0) > 0)
assert first["id"] == r["id"], "the first finished run is %s (%s), not ours %s" % (first["id"], first.get("externalRef"), r["id"])
print(r["id"])')"
note "fixture: first finished run (the sweep's ent.run) is $RUN_ID — ours"
sleep 2  # the attachment pass lands after the batch commit

step "condition: the attachments ladder's tombstone on the attachment row (the object stays: inside the grace window)"
python3 - "$STATE_ABS/testorama.db" "$RUN_ID" <<'PY' | tee -a "$LOG"
import sqlite3, sys, time
db, run = sqlite3.connect(sys.argv[1], timeout=30), sys.argv[2]
now = int(time.time() * 1000)
rows = db.execute("SELECT id, hash, ref, deleted_at FROM attachments WHERE testrun_id = ?", (run,)).fetchall()
assert rows, f"no attachments rows on {run}: the fixture's attachment did not link"
ids = []
for id_, hash_, ref, deleted in rows:
    print(f"condition: attachment {id_} hash={hash_[:12]} ref={ref} deleted_at={deleted}")
    ids.append(id_)
db.execute("UPDATE attachments SET deleted_at = ? WHERE testrun_id = ? AND deleted_at IS NULL", (now, run))
for id_ in ids:
    # the ladder's hand-back: the ledger ref handed back, the row kept
    db.execute("UPDATE blobs SET refcount = CASE WHEN refcount > 0 THEN refcount - 1 ELSE 0 END WHERE (org_id, hash) = (SELECT org_id, hash FROM attachments WHERE id = ?)", (id_,))
db.commit()
for id_, hash_, ref, deleted in db.execute("SELECT id, hash, ref, deleted_at FROM attachments WHERE testrun_id = ?", (run,)).fetchall():
    print(f"condition: after — attachment {id_} deleted_at={deleted} ref={ref}")
# stored_as exists only where the packs' migration applied (the after side)
cols = [c[1] for c in db.execute("PRAGMA table_info(blobs)").fetchall()]
sel = "SELECT hash, refcount, missing_at" + (", stored_as" if "stored_as" in cols else "") + " FROM blobs WHERE hash IN (SELECT hash FROM attachments WHERE testrun_id = ?)"
for row in db.execute(sel, (run,)).fetchall():
    print(f"condition: ledger row hash={row[0][:12]} refcount={row[1]} missing_at={row[2]}" + (f" stored_as={row[3]}" if len(row) > 3 else " (no stored_as column: the base)"))
tables = [r[0] for r in db.execute("SELECT name FROM sqlite_master WHERE type = 'table'").fetchall()]
if "raw_packs" in tables:
    packs = db.execute("SELECT COUNT(*) FROM raw_packs WHERE testrun_id = ?", (run,)).fetchone()[0]
    print(f"condition: pack rows on the run: {packs}")
else:
    print("condition: no raw_packs table (the base: no packs)")
PY

for CELL in report-detail; do
  step "sweep: $CELL (packs-$SIDE-$CELL)"
  SWEEP_OUT="$STATE_ABS/sweep-$CELL.out"
  set +e
  node "$RECIPE_ROOT/scripts/screenshot-sweep.mjs" --base "$BASE" \
    --run "packs-$SIDE-$CELL" --filter "$CELL" --phases base 2>&1 | tee "$SWEEP_OUT" | tee -a "$LOG"
  set -e
  grep -q "cells captured (0 errored)" "$SWEEP_OUT" || die "the $CELL sweep did not report 0 errored cells (see $SWEEP_OUT)"
  MANIFEST="$RECIPE_ROOT/.review/screens/packs-$SIDE-$CELL/manifest.json"
  [ -f "$MANIFEST" ] || die "no manifest at $MANIFEST"
  python3 - "$MANIFEST" "$RUN_ID" "$CELL" <<'PY' | tee -a "$LOG"
import json, os, sys
manifest, run_id, cell = json.load(open(sys.argv[1])), sys.argv[2], sys.argv[3]
cells = [c for c in manifest.get("cells", []) if c.get("route") == cell and c.get("kind") == "base"]
assert cells, f"no {cell} cell in the manifest (routes: {sorted({c.get('route') for c in manifest.get('cells', [])})})"
paths = sorted({c.get("path", "") for c in cells})
if cell == "report-detail":
    assert any(run_id in p for p in paths), f"no report-detail path carries the uploaded run {run_id}: {paths}"
widths = sorted({c["viewport"] for c in cells})
themes = sorted({c["theme"] for c in cells})
roles = sorted({c.get("role") for c in cells})
files = [c["file"] for c in cells]
missing = [f for f in files if not os.path.exists(os.path.join(os.path.dirname(sys.argv[1]), f))]
print(f"assert: {cell}: {len(cells)} shots, viewports {widths}, themes {themes}, roles {roles}, path {paths[0]}")
assert not missing, f"{cell}: manifest names shots that are not on disk: {missing}"
assert 390 in widths and 1440 in widths, f"{cell}: viewports {widths} miss 390 or 1440"
assert "light" in themes and "dark" in themes, f"{cell}: themes {themes} miss a theme"
PY
done

step "the data file's word for the attachment (missed): the fact behind the pixels"
RESULT_ID="$(curl -sf "$BASE/api/v1/projects/demo/testruns/$RUN_ID/results?limit=200" \
  | python3 -c '
import json, sys
res = json.load(sys.stdin)["data"]
failed = [r for r in res if r.get("status") in ("failed", "broken")] or res
assert failed, "no result on the run"
print(failed[0]["id"])')"
curl -sf "$BASE/testruns/$RUN_ID/report/awesome/data/test-results/$RESULT_ID.json" -o "$STATE_ABS/result-data.json" \
  || die "the test's data file answered an error (the report's data route)"
python3 - "$STATE_ABS/result-data.json" <<'PY' | tee -a "$LOG"
import json, sys
d = json.load(open(sys.argv[1]))
def walk(o):
    if isinstance(o, dict):
        if "attachments" in o and isinstance(o["attachments"], list):
            for a in o["attachments"]:
                link = a.get("link", a) if isinstance(a, dict) else {}
                print(f"data: attachment {link.get('name')!r} missed={link.get('missed')} used={link.get('used')} id={str(link.get('id'))[:12]}")
        for v in o.values(): walk(v)
    elif isinstance(o, list):
        for v in o: walk(v)
walk(d)
PY
cp "$STATE_ABS/result-data.json" "$RECIPE_ROOT/.review/screens/packs-$SIDE-report-detail/result-data.json"

step "sha256 of every shot"
sha256sum "$RECIPE_ROOT/.review/screens/packs-$SIDE-report-detail"/*.png >> "$LOG" 2>/dev/null || true

step "copy: the side's shots, manifest, log and side.json under _work/shots/add-ingest-batch-packs/$SIDE (untracked)"
rm -rf "$SHOTS"; mkdir -p "$SHOTS"
[ -d "$RECIPE_ROOT/.review/screens/packs-$SIDE-report-detail" ] && cp -r "$RECIPE_ROOT/.review/screens/packs-$SIDE-report-detail" "$SHOTS/report-detail"
cp "$LOG" "$SHOTS/$SIDE.log"
SERVED_HEAD="$(git -C "$CLONE" rev-parse HEAD)"
cat > "$SHOTS/side.json" <<JSON
{"side": "$SIDE", "commit": "$SERVED_HEAD", "clone": "$CLONE", "port": $PORT, "servePid": $SERVE_PID, "binary": "$BIN", "run": "$RUN_ID", "cells": ["report-detail"], "shooter": "$(git -C "$RECIPE_ROOT" rev-parse HEAD)"}
JSON
( cd "$SHOTS" && find . -type f | sort | xargs sha256sum ) > "$SHOTS/sha256.txt" 2>/dev/null || true
note "pair: side $SIDE complete — log $LOG, shots under $SHOTS"

stop
trap - EXIT
note "serve: server stopped by its recorded pid"
