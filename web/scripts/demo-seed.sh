#!/usr/bin/env bash
# NONSTANDARD_DEMO_GUARD: .demo sometimes carries OWNER data (uploads the
# team imported). A seed/clean that would wipe it must be refused unless
# DEMO_FORCE=1. Standard seed footprint: DB < 8MB, blobs < 64MB.
# Each size is read as ONE number, the directory's total (du -sm):
# `du -m <dir>` printed one line per subdirectory with the total LAST,
# so `cut -f1` of it yielded several numbers and the comparison errored
# ("integer expression expected"), which made the `if` false and the
# guard pass silently, for the owner's .demo/ as much as for any other
# directory; `head -1` of that listing would have compared a
# SUBDIRECTORY's size instead (openspec add-test-strategy, design 6.5,
# RULING R9). The message names the directory it measured.
GUARD_DIR="${DEMO_DIR:-.demo}"
if [ -d "$GUARD_DIR" ] && [ -z "$DEMO_FORCE" ]; then
  DBSZ=$(du -sm "$GUARD_DIR/testorama.db" 2>/dev/null | cut -f1); DBSZ=${DBSZ:-0}
  BLOBSZ=$(du -sm "$GUARD_DIR/data" 2>/dev/null | cut -f1); BLOBSZ=${BLOBSZ:-0}
  if [ "$DBSZ" -gt 8 ] || [ "$BLOBSZ" -gt 64 ]; then
    echo "demo guard: $GUARD_DIR carries ${DBSZ}MB db + ${BLOBSZ}MB blobs (beyond the standard seed)."
    echo "This looks like real data. Set DEMO_FORCE=1 to wipe it anyway."
    echo "To seed fresh without wiping this demo, 'just docs screenshots' shoots a scratch demo of its own; to wipe this one once its data is disposable, DEMO_FORCE=1."
    exit 1
  fi
fi
# Demo seed for the web UI (openspec: add-ui-shell — FIX R5).
#
# What went wrong before: the demo test runs were seeded ad-hoc with a
# `live` lifecycle AND a 14-month-old ended_at (10316h "durations"). A live
# test run's ended_at is "last result seen", never "test run over" — seeded
# correctly that means SECONDS, not months.
#
# This script seeds through the public API (same wire the CLI uses):
#   ci-nightly#1..3   finished lanes; #1 has title≠ref (two-line test run
#                     cell), #2 title=ref (single line), #3 all-pass
#   live-run-43       finished, mixed counters
#   live-run-44/45    LIVE — created seconds ago, results seconds old,
#                     never finished → honest small live durations
#
# Modes:
#   demo-seed.sh            idempotent: existing refs are left untouched
#                           (create answers 200 instead of 201), stale
#                           "live but ended long ago" rows are repaired
#   demo-seed.sh reset      stop the demo server, wipe .demo state,
#                           restart it, seed from scratch
#
# Requires: the demo server (just demo serve) + python3 (JSON, sqlite).
set -euo pipefail

BASE="${DEMO_BASE:-http://127.0.0.1:8080}"
DB="${DEMO_DB:-.demo/testorama.db}"
PROJECT=demo

# SCRATCH IS PRIVATE TO THE RUN (openspec fix-seed-scripts-private-tmp).
# Every file this seed writes — the response capture an id is read from,
# the id, the error-panel's request body, the screenshot upload's files —
# lives under ONE directory made here and removed by its EXIT trap on
# every exit path: a normal end, a failed command, an explicit exit and an
# interrupt. THE FINDING (2026-12-08): those files had fixed machine-wide
# names; two lanes seeding two servers at once read each other's ids, and
# a lane addressed its own server with the other lane's testrun — the
# likely cause of the visual cells' seed drift. THE LAW: one directory per
# run, made with mktemp under ${TMPDIR:-$HOME/.tmp-ci}, removed on exit.
SEED_PARENT="${TMPDIR:-$HOME/.tmp-ci}"
mkdir -p "$SEED_PARENT"
SEED_TMP=$(mktemp -d "$SEED_PARENT/demo-seed.XXXXXX")
trap 'rm -rf "$SEED_TMP"' EXIT

say() { echo "seed: $*"; }

reset_mode=0
[ "${1:-}" = "reset" ] && reset_mode=1

if [ "$reset_mode" = 1 ]; then
  # Stop through the recipe, which ends the recorded server through
  # scripts/stop-recorded-pid.sh (design 6.4 site 8: the pid must be
  # $(pwd)/.demo/testorama with argv serve, or it is left alone and said
  # so) and, when the pidfile is stale, checks the port's holder the
  # same way. A bare kill of the pidfile's pid missed a server holding
  # the port under a stale file: its database was then deleted under it
  # and the restart could not bind.
  just demo stop
  rm -f "$DB" "$DB-shm" "$DB-wal"
  # the dispatcher's name: `just demo-serve` has not existed since the
  # recipe became `_demo-serve` (the reset mode died here on "Justfile
  # does not contain recipe `demo-serve`")
  just demo serve >/dev/null
fi

curl -sf "$BASE/healthz" >/dev/null || { echo "seed: demo server not reachable at $BASE — run: just demo-serve" >&2; exit 1; }

# --- repair: legacy rows claiming live with an ancient end ----------------
# ended_at on a live test run is fine (last result), ended months ago is not.
python3 - "$DB" <<'PY'
import sqlite3, sys, time
db = sqlite3.connect(sys.argv[1], timeout=5)
now = int(time.time() * 1000)
n = db.execute(
    "UPDATE testruns SET lifecycle='finished', finish_reason=COALESCE(finish_reason,'explicit') "
    "WHERE lifecycle='live' AND ended_at IS NOT NULL AND ended_at < ?", (now - 3_600_000,)
).rowcount
db.commit()
if n:
    print(f"seed: repaired {n} stale live test run(s) → finished (their data already claimed an end)")
PY

# --- seed -----------------------------------------------------------------
# mk_results <start_ms> <spec...>  spec: "name:status:duration_ms"
mk_results() {
  local start="$1"; shift
  local out="[" first=1 t="$start"
  for spec in "$@"; do
    IFS=: read -r name status dur <<<"$spec"
    [ $first = 1 ] || out+=","
    first=0
    out+="{\"uuid\":\"$(printf '%s-%s' "$name" "$start" | cksum | cut -d' ' -f1)-$(date +%s%N | tail -c 5)\",\"name\":\"$name\",\"status\":\"$status\",\"stage\":\"finished\",\"start\":$t,\"stop\":$((t + dur))}"
    t=$((t + dur + 700))
  done
  echo "$out]"
}

NOW=$(date +%s000)
H3600=3600000; H2400=2400000; H1500=1500000; M10=600000; S50=50000; S20=20000
post() { curl -s -o "$SEED_TMP/resp.json" -w '%{http_code}' -X POST -H 'Content-Type: application/json' "$@"; }

# create_testrun <ref> <title> → echoes test run id; rc 0 if newly created
create_testrun() {
  local code
  code=$(post -d "{\"external_ref\":\"$1\",\"title\":\"$2\"}" "$BASE/api/v1/projects/$PROJECT/testruns")
  # create answers the raw test run view (not an envelope) — handle both
  python3 -c "
import json
d = json.load(open('$SEED_TMP/resp.json'))
print((d.get('data') or d)['id'])" > "$SEED_TMP/id"
  [ "$code" = 201 ]
}

seed_lane() { # <ref> <title> <start_ms> <finish?:explicit|live> <results...>
  local ref="$1" title="$2" start="$3" finish="$4"; shift 4
  if ! create_testrun "$ref" "$title"; then
    say "$ref already exists — skipping"
    return
  fi
  local lid; lid=$(cat "$SEED_TMP/id")
  post -d "$(mk_results "$start" "$@")" "$BASE/api/v1/projects/$PROJECT/testruns/$lid/results" >/dev/null
  if [ "$finish" = explicit ]; then
    post -d '{"finish_reason":"explicit"}' "$BASE/api/v1/projects/$PROJECT/testruns/$lid/finish" >/dev/null
  fi
  say "$ref seeded ($([ "$finish" = explicit ] && echo finished || echo live))"
  LAST_CREATED_REF="$ref"
  LAST_CREATED_ID="$lid"
}

# --- real screenshot attachment (review: the seeded demo screenshot was a
# 67-byte stub). Generates a deterministic ~20KB PNG (python3 stdlib only —
# zlib+struct, no imaging deps) and posts it as a multipart batch: a failed
# RETRY of the given result name whose attachments[] references the PNG by
# source name — the ingest lane stores the blob and links it to the result,
# so the per-result pane's attachment chip previews real bytes.
LAST_CREATED_REF=""; LAST_CREATED_ID=""
gen_shot_png() { # <out.png>
  python3 - "$1" <<'PY'
import random, struct, sys, zlib
rng = random.Random(42)
W = H = 104
out = sys.argv[1]
def chunk(t, d):
    c = struct.pack('>I', len(d)) + t + d
    return c + struct.pack('>I', zlib.crc32(t + d) & 0xffffffff)
raw = b''
for y in range(H):
    row = bytearray([0])  # filter: none
    for x in range(W):
        v = rng.randrange(256)
        row += bytes(((v * 3) // 4, v, min(255, v + 40) if y % 9 < 3 else v // 2))
    raw += bytes(row)
png = (b'\x89PNG\r\n\x1a\n'
       + chunk(b'IHDR', struct.pack('>IIBBBBB', W, H, 8, 2, 0, 0, 0))
       + chunk(b'IDAT', zlib.compress(raw, 6))
       + chunk(b'IEND', b''))
open(out, 'wb').write(png)
sys.stderr.write(f'seed: screenshot {len(png)} bytes\n')
PY
}

attach_screenshot() { # <testrun-id> <result-name> <start_ms> <duration_ms> <message>
  local lid="$1" name="$2" start="$3" dur="$4" msg="$5"
  local tmp; tmp=$(mktemp -d "$SEED_TMP/shot.XXXXXX")
  gen_shot_png "$tmp/screenshot.png" 2>/dev/null
  local uuid; uuid="$(printf '%s-retry-%s' "$name" "$start" | cksum | cut -d' ' -f1)-shot"
  cat >"$tmp/result.json" <<EOF
{"uuid":"$uuid","name":"$name","status":"failed","stage":"finished","start":$start,"stop":$((start + dur)),
 "message":"$msg",
 "attachments":[{"name":"screenshot.png","source":"screenshot.png","type":"image/png"}]}
EOF
  # FILENAME CONTRACT (spec 02): ingest parses result files by NAME — the
  # part must carry a *-result.json filename (the multipart field name is
  # irrelevant); the PNG's filename must match attachments[].source so the
  # content-addressed blob links back to the result.
  local code
  code=$(curl -s -o "$SEED_TMP/resp.json" -w '%{http_code}' \
    -F "result=@$tmp/result.json;filename=screenshot-retry-result.json;type=application/json" \
    -F "shot=@$tmp/screenshot.png;filename=screenshot.png;type=image/png" \
    "$BASE/api/v1/projects/$PROJECT/testruns/$lid/results")
  rm -rf "$tmp"
  if [ "$code" = 200 ] && grep -q 'screenshot-retry-result.json' "$SEED_TMP/resp.json"; then
    say "screenshot attached to $name (failed retry, real ~20KB PNG)"
  else
    say "screenshot attach FAILED (status $code): $(head -c 200 "$SEED_TMP/resp.json")"
  fi
}

F=failed; B=broken; S=skipped

# finished lanes (oldest first so created:desc keeps newest on top)
seed_lane "ci-nightly#1" "Nightly regression #1" $((NOW - H3600)) explicit \
  "checkout:passed:900" "build:passed:2400" "api/login:$F:1300" "api/logout:passed:600" \
  "ui/smoke:$B:3100" "ui/cart:passed:5200" "perf/load:passed:4100" "report/render:$S:200" \
  "api/users:$F:800" "cleanup:passed:300"
# a real ~20KB screenshot on the failed api/login (a failed retry carrying
# the PNG attachment — the pane's attachment chip previews actual bytes)
if [ "$LAST_CREATED_REF" = "ci-nightly#1" ]; then
  attach_screenshot "$LAST_CREATED_ID" "api/login" $((NOW - H3600 + 900 + 2400 + 1300)) 900 \
    "login page did not render within timeout"
fi
seed_lane "ci-nightly#2" "" $((NOW - H2400)) explicit \
  "checkout:passed:850" "build:passed:2100" "api/login:passed:1200" "api/logout:passed:540" \
  "ui/smoke:passed:2900" "ui/cart:passed:5400" "perf/load:passed:3900" "report/render:$S:180"
seed_lane "ci-nightly#3" "Nightly regression #3" $((NOW - H1500)) explicit \
  "checkout:passed:870" "build:passed:2200" "api/login:passed:1180" "api/logout:passed:610" \
  "ui/smoke:passed:3000" "ui/cart:passed:5100" "perf/load:passed:4000" "report/render:passed:900"
seed_lane "live-run-43" "Agent lane: SDK e2e" $((NOW - M10)) explicit \
  "sdk/upload:passed:1500" "sdk/query:passed:900" "sdk/finish:$F:400" "sdk/heartbeat:passed:100"

# live lanes: seconds old, never finished — ended_at (last result) stays
# within seconds of started_at; the durations stay live-scale
seed_lane "live-run-44" "" $((NOW - S50)) live \
  "watch/batch:passed:1200" "watch/batch:passed:1400" "watch/upload:$F:2200" "watch/poll:passed:300"
seed_lane "live-run-45" "Python demo suite" $((NOW - S20)) live \
  "test_login:passed:2100" "test_checkout:$B:5400" "test_report:passed:1300"

# --- second project (add-web-brand): a single-project server skips the
# projects landing (straight redirect) — the demo ships two so `/` renders
# the projects list/table. The first upload auto-creates the project.
PROJECT=mobile
seed_lane "mobile-e2e#7" "Device farm nightly #7" $((NOW - H2400 - M10)) explicit \
  "device/connect:passed:800" "login/mobile:passed:1500" "cart/ios:$F:2100" \
  "cart/android:passed:2300" "sync/offline:$B:3400" "report/export:$S:150"
seed_lane "mobile-e2e#8" "Device farm nightly #8" $((NOW - H1500 - 60000)) explicit \
  "device/connect:passed:790" "login/mobile:passed:1400" "cart/ios:passed:2050" \
  "cart/android:passed:2200" "sync/offline:passed:3100" "report/export:passed:120"
PROJECT=demo

# --- error-panel showcase (add-web-brand): a failed result with a real
# statusDetails message + trace + step tree — exercises the per-result
# pane's toned error panel and steps, which flat specs cannot show.
if create_testrun "err-lane#1" "Error panel showcase"; then
  ERR_ID=$(cat "$SEED_TMP/id")
  cat >"$SEED_TMP/err-lane.json" <<EOF
[{"uuid":"err-lane-stepcase-$NOW","name":"api/login/timeout",
  "fullName":"com.demo.api.LoginTimeoutTest.loginTimeout","status":"failed","stage":"finished",
  "start":$((NOW - S50 - 40000)),"stop":$((NOW - S50 - 10000)),
  "statusDetails":{"message":"TimeoutError: waiting for selector button[type=submit] failed: timeout 30000ms exceeded",
  "trace":"TimeoutError: waiting for selector button[type=submit] failed: timeout 30000ms exceeded\n    at Timeout._onTimeout (node:internal/timers:478:11)\n    at LoginFlow.submit (/build/flows/login.ts:88:14)\n    at LoginTimeoutTest.loginTimeout (/build/tests/api/login.spec.ts:41:5)"},
  "steps":[{"name":"open /login","status":"passed","start":$((NOW - S50 - 40000)),"stop":$((NOW - S50 - 38000)),"parameters":[],"attachments":[],"steps":[]},
   {"name":"fill credentials","status":"passed","start":$((NOW - S50 - 38000)),"stop":$((NOW - S50 - 35000)),"parameters":[{"name":"user","value":"qa-bot"}],"attachments":[],"steps":[]},
   {"name":"submit and wait for dashboard","status":"failed","start":$((NOW - S50 - 35000)),"stop":$((NOW - S50 - 10000)),"parameters":[],"attachments":[],"steps":[]}]}]
EOF
  post -d "$(cat "$SEED_TMP/err-lane.json")" "$BASE/api/v1/projects/$PROJECT/testruns/$ERR_ID/results" >/dev/null
  post -d '{"finish_reason":"explicit"}' "$BASE/api/v1/projects/$PROJECT/testruns/$ERR_ID/finish" >/dev/null
  say "err-lane#1 seeded (failed with message+trace+steps)"
fi

# --- milestones (fix-b1b-musts B1B-04): one OPEN + one RELEASED, assigned
# from the existing runs — the milestones table's populated state (the
# pinned identity column, fades, verdict + readiness cells) was never
# capturable because the demo carried 0 milestones. Idempotent: an
# existing name is left untouched (create answers 200 instead of 201);
# assignments re-POST as the same write.
milestone_state() { # <name> → "<id> <status>" or empty
  curl -sf "$BASE/api/v1/projects/$PROJECT/milestones?includeArchived=1" \
    | python3 -c "
import json, sys
for m in json.load(sys.stdin)['data']:
    if m['name'] == '$1':
        print(m['id'], m['status']); break"
}
run_id_by_ref() { # <ref> → id or empty
  curl -sf "$BASE/api/v1/projects/$PROJECT/testruns?limit=100" \
    | python3 -c "
import json, sys
for r in json.load(sys.stdin)['data']:
    if r.get('externalRef') == '$1':
        print(r['id']); break"
}

if read -r M_OPEN _ <<<"$(milestone_state "Sprint 43")"; [ -z "$M_OPEN" ]; then
  code=$(post -d "{\"name\":\"Sprint 43\",\"kind\":\"milestone\",\"description\":\"the current iteration: runs land here while it is open\",\"startsAt\":$((NOW - 14 * 86400000)),\"endsAt\":$((NOW + 14 * 86400000))}" \
    "$BASE/api/v1/projects/$PROJECT/milestones")
  M_OPEN=$(python3 -c "import json; print((json.load(open('$SEED_TMP/resp.json')).get('data') or {})['id'])")
  say "milestone Sprint 43 seeded open (status $code)"
fi
# CONVERGE: an existing Release that never froze (a seed run interrupted
# mid-block, or the pre-PATCH seed) still takes the freeze transition
read -r M_REL MS_REL <<<"$(milestone_state "Release 1.3")" || true
if [ -z "$M_REL" ]; then
  code=$(post -d "{\"name\":\"Release 1.3\",\"kind\":\"milestone\",\"description\":\"the frozen line: verdicts froze at release\",\"startsAt\":$((NOW - 40 * 86400000)),\"endsAt\":$((NOW - 5 * 86400000))}" \
    "$BASE/api/v1/projects/$PROJECT/milestones")
  M_REL=$(python3 -c "import json; print((json.load(open('$SEED_TMP/resp.json')).get('data') or {})['id'])")
  # open → released: the freeze transition (PATCH — the table's frozen
  # stamp); -f fails the seed loudly if the transition is refused
  curl -sf -o /dev/null -X PATCH -H 'Content-Type: application/json' \
    -d '{"status":"released"}' "$BASE/api/v1/projects/$PROJECT/milestones/$M_REL"
  say "milestone Release 1.3 seeded released (status $code)"
elif [ "$MS_REL" != "released" ]; then
  curl -sf -o /dev/null -X PATCH -H 'Content-Type: application/json' \
    -d '{"status":"released"}' "$BASE/api/v1/projects/$PROJECT/milestones/$M_REL"
  say "milestone Release 1.3 converged to released (was $MS_REL)"
fi
# assign from the EXISTING runs: the newest nightly feeds the open
# sprint; the oldest nightly froze inside the release
if R3=$(run_id_by_ref "ci-nightly#3"); [ -n "$R3" ]; then
  curl -sf -o /dev/null -X POST -H 'Content-Type: application/json' \
    -d "{\"milestoneId\":\"$M_OPEN\"}" "$BASE/api/v1/projects/$PROJECT/testruns/$R3/milestone" \
    && say "ci-nightly#3 → Sprint 43"
fi
if R1=$(run_id_by_ref "ci-nightly#1"); [ -n "$R1" ]; then
  curl -sf -o /dev/null -X POST -H 'Content-Type: application/json' \
    -d "{\"milestoneId\":\"$M_REL\"}" "$BASE/api/v1/projects/$PROJECT/testruns/$R1/milestone" \
    && say "ci-nightly#1 → Release 1.3"
fi

say "done — browse $BASE/projects/$PROJECT/testruns"
