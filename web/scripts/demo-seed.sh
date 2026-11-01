#!/usr/bin/env bash
# Demo seed for the web UI (openspec: add-ui-shell — FIX R5).
#
# What went wrong before: the demo launches were seeded ad-hoc with a
# `live` lifecycle AND a 14-month-old ended_at (10316h "durations"). A live
# launch's ended_at is "last result seen", never "launch over" — seeded
# correctly that means SECONDS, not months.
#
# This script seeds through the public API (same wire the CLI uses):
#   ci-nightly#1..3   finished lanes; #1 has title≠ref (two-line launch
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
# Requires: the demo server (just demo-serve) + python3 (JSON, sqlite).
set -euo pipefail

BASE="${DEMO_BASE:-http://127.0.0.1:8080}"
DB="${DEMO_DB:-.demo/testorama.db}"
PIDFILE=".demo/serve.pid"
PROJECT=demo

say() { echo "seed: $*"; }

reset_mode=0
[ "${1:-}" = "reset" ] && reset_mode=1

if [ "$reset_mode" = 1 ]; then
  if [ -f "$PIDFILE" ]; then
    kill "$(cat "$PIDFILE")" 2>/dev/null || true
    for _ in $(seq 1 40); do kill -0 "$(cat "$PIDFILE")" 2>/dev/null || break; sleep 0.25; done
  fi
  rm -f "$DB" "$DB-shm" "$DB-wal"
  just demo-serve >/dev/null
fi

curl -sf "$BASE/healthz" >/dev/null || { echo "seed: demo server not reachable at $BASE — run: just demo-serve" >&2; exit 1; }

# --- repair: legacy rows claiming live with an ancient end ----------------
# ended_at on a live launch is fine (last result), ended months ago is not.
python3 - "$DB" <<'PY'
import sqlite3, sys, time
db = sqlite3.connect(sys.argv[1], timeout=5)
now = int(time.time() * 1000)
n = db.execute(
    "UPDATE launches SET lifecycle='finished', finish_reason=COALESCE(finish_reason,'explicit') "
    "WHERE lifecycle='live' AND ended_at IS NOT NULL AND ended_at < ?", (now - 3_600_000,)
).rowcount
db.commit()
if n:
    print(f"seed: repaired {n} stale live launch(es) → finished (their data already claimed an end)")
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
post() { curl -s -o /tmp/seed-resp.json -w '%{http_code}' -X POST -H 'Content-Type: application/json' "$@"; }

# create_launch <ref> <title> → echoes launch id; rc 0 if newly created
create_launch() {
  local code
  code=$(post -d "{\"external_ref\":\"$1\",\"title\":\"$2\"}" "$BASE/api/v1/projects/$PROJECT/launches")
  # create answers the raw launch view (not an envelope) — handle both
  python3 -c "
import json
d = json.load(open('/tmp/seed-resp.json'))
print((d.get('data') or d)['id'])" > /tmp/seed-id
  [ "$code" = 201 ]
}

seed_lane() { # <ref> <title> <start_ms> <finish?:explicit|live> <results...>
  local ref="$1" title="$2" start="$3" finish="$4"; shift 4
  if ! create_launch "$ref" "$title"; then
    say "$ref already exists — skipping"
    return
  fi
  local lid; lid=$(cat /tmp/seed-id)
  post -d "$(mk_results "$start" "$@")" "$BASE/api/v1/projects/$PROJECT/launches/$lid/results" >/dev/null
  if [ "$finish" = explicit ]; then
    post -d '{"finish_reason":"explicit"}' "$BASE/api/v1/projects/$PROJECT/launches/$lid/finish" >/dev/null
  fi
  say "$ref seeded ($([ "$finish" = explicit ] && echo finished || echo live))"
}

F=failed; B=broken; S=skipped

# finished lanes (oldest first so created:desc keeps newest on top)
seed_lane "ci-nightly#1" "Nightly regression #1" $((NOW - H3600)) explicit \
  "checkout:passed:900" "build:passed:2400" "api/login:$F:1300" "api/logout:passed:600" \
  "ui/smoke:$B:3100" "ui/cart:passed:5200" "perf/load:passed:4100" "report/render:$S:200" \
  "api/users:$F:800" "cleanup:passed:300"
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

say "done — browse $BASE/p/$PROJECT/launches"
