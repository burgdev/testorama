#!/usr/bin/env bash
# docs-seed.sh — THE COMPLETE SEED of the docs capture's scratch demo
# (openspec add-docs-screenshots-ci, design 5 and R4).
#
# The product seed (demo-seed.sh) creates test runs, milestones and one
# attachment — no space, no dashboard, no report of 100+ results and no
# known defect — so on a fresh seed FIVE of the eighteen screenshot kinds
# skipped (space, report-large, defect-detail, dashboard-board,
# board-edit). This script adds exactly those entities through the public
# API, each step IDEMPOTENT and each ASSERTING its own fact (a 2xx and a
# read-back), so the capture's discovery finds every kind's entity:
#
#   the space     "Testing" (slug testing; CreateSpace slugs it) with the
#                 demo's projects assigned by id
#   the board     "Trends", instantiated from the shipped template (the
#                 templates are served verbatim, never stored)
#   the large run the deterministic large suite (examples/demo/tests/large,
#                 seed 42: same seed, same report byte for byte; 360+
#                 cases over six hierarchy levels) uploaded through the
#                 binary's own `watch --once` to project examples-large —
#                 never the team's imported data
#   the defect    one KNOWN defect carrying occurrences: a triage
#                 suggestion confirmed when the queue holds one (polled,
#                 bounded), else a defect created through the API
#
# The scratch is PRIVATE TO THE RUN (the journey-battery law: one
# mktemp directory under ${TMPDIR:-$HOME/.tmp-ci}, removed by the EXIT
# trap on every exit path) — the generated suite and the upload's JSONL
# live there and nowhere else.
#
# Usage:
#   bash web/scripts/docs-seed.sh <base>        (or DEMO_BASE)
# Environment:
#   DOCS_SEED_BIN   the uploader binary (the scratch demo's own testorama;
#                   default .demo/testorama — the recipe passes its own)
#   DOCS_LARGE_SEED the large suite's seed (default 42 — fixed on purpose:
#                   the one pinned thing in the capture, R4)
#
# Requires: the scratch demo server answering <base>/healthz, python3
# (JSON), node (the generator), the uploader binary.
set -euo pipefail

BASE="${1:-${DEMO_BASE:-}}"
[ -n "$BASE" ] || { echo "docs-seed: usage: docs-seed.sh <base> (or DEMO_BASE)" >&2; exit 2; }
BIN="${DOCS_SEED_BIN:-.demo/testorama}"
LARGE_SEED="${DOCS_LARGE_SEED:-42}"
LARGE_PROJECT="examples-large"
LARGE_REF="large-${LARGE_SEED}"
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
PROJECT=demo

SEED_PARENT="${TMPDIR:-$HOME/.tmp-ci}"
mkdir -p "$SEED_PARENT"
SEED_TMP=$(mktemp -d "$SEED_PARENT/docs-seed.XXXXXX")
trap 'rm -rf "$SEED_TMP"' EXIT

say() { echo "docs-seed: $*"; }
die() { echo "docs-seed: FAIL: $*" >&2; exit 1; }
# post <json> <url> → the http code; the answer lands in $SEED_TMP/resp.json
post() { curl -s -o "$SEED_TMP/resp.json" -w '%{http_code}' -X POST -H 'Content-Type: application/json' "$@"; }
# jfield <file> <python-expr over d> : d is the answer's `data` when the
# answer wraps one (the API's envelope), else the whole JSON document
jfield() { python3 -c "
import json,sys
d=json.load(open(sys.argv[1]))
if isinstance(d, dict) and 'data' in d: d=d['data']
$2" "$1"; }

command -v python3 >/dev/null 2>&1 || die "python3 not on PATH"
command -v node >/dev/null 2>&1 || die "node not on PATH (the large suite's generator)"
[ -x "$BIN" ] || die "uploader binary not executable: $BIN (DOCS_SEED_BIN)"

curl -sf "$BASE/healthz" >/dev/null || die "the scratch demo is not reachable at $BASE — the recipe starts it first"
say "scratch $SEED_TMP; demo $BASE; uploader $BIN"

# --- the space: Testing, with the demo's projects assigned ─────────────
curl -sf "$BASE/api/v1/admin/spaces" > "$SEED_TMP/spaces.json" || die "GET /api/v1/admin/spaces failed"
SPACE_ID=$(python3 -c '
import json,sys
for s in json.load(open(sys.argv[1]))["data"]:
    if s.get("slug") == "testing": print(s["id"]); break
' "$SEED_TMP/spaces.json")
if [ -z "$SPACE_ID" ]; then
  code=$(post -d '{"name":"Testing","description":"The docs capture'"'"'s space: the demo'"'"'s projects together"}' "$BASE/api/v1/admin/spaces")
  [ "$code" = 201 ] || die "space create answered $code: $(head -c 200 "$SEED_TMP/resp.json")"
  SPACE_ID=$(jfield "$SEED_TMP/resp.json" 'print(d["id"])')
  [ -n "$SPACE_ID" ] || die "space create carried no id"
  say "space Testing created ($SPACE_ID)"
else
  say "space Testing exists ($SPACE_ID)"
fi

curl -sf "$BASE/api/v1/projects" > "$SEED_TMP/projects.json" || die "GET /api/v1/projects failed"
for slug in demo mobile; do
  PID=$(python3 -c '
import json,sys
for p in json.load(open(sys.argv[1]))["data"]:
    if p["id"] == sys.argv[2] or p.get("slug") == sys.argv[2]: print(p["id"]); break
' "$SEED_TMP/projects.json" "$slug")
  [ -n "$PID" ] || die "project $slug not found (run demo-seed.sh first)"
  code=$(post -d '{}' "$BASE/api/v1/admin/spaces/$SPACE_ID/projects/$PID")
  [ "$code" = 200 ] || die "assign $PID to the space answered $code: $(head -c 200 "$SEED_TMP/resp.json")"
  say "project $PID → the space"
done

# --- the board: Trends from the shipped template ──────────────────────
curl -sf "$BASE/api/v1/projects/$PROJECT/dashboards" > "$SEED_TMP/boards.json" || die "GET dashboards failed"
if python3 -c '
import json,sys
sys.exit(0 if any(b.get("name") == "Trends" and (b.get("doc",{}).get("widgets") or []) for b in json.load(open(sys.argv[1]))["data"]) else 1)
' "$SEED_TMP/boards.json"; then
  say "board Trends exists"
else
  curl -sf "$BASE/api/v1/projects/$PROJECT/dashboards/templates" > "$SEED_TMP/templates.json" || die "GET dashboards/templates failed"
  python3 -c '
import json,sys
for t in json.load(open(sys.argv[1]))["data"]:
    if t.get("key") == "trends":
        print(json.dumps({"name": "Trends", "scope": "project", "doc": t["doc"]})); break
else:
    sys.exit("no trends template")
' "$SEED_TMP/templates.json" > "$SEED_TMP/board.json" || die "the trends template is missing"
  code=$(post -d "$(cat "$SEED_TMP/board.json")" "$BASE/api/v1/projects/$PROJECT/dashboards")
  [ "$code" = 201 ] || die "board create answered $code: $(head -c 200 "$SEED_TMP/resp.json")"
  BOARD_ID=$(jfield "$SEED_TMP/resp.json" 'print(d["id"])')
  say "board Trends created ($BOARD_ID, $(jfield "$SEED_TMP/resp.json" 'print(len(d["doc"]["widgets"]))') widgets)"
fi

# --- the large run: the generated suite, seed 42, through the binary ──
curl -sf "$BASE/api/v1/projects/$LARGE_PROJECT/testruns?limit=50" > "$SEED_TMP/large-runs.json" 2>/dev/null || echo '{"data":[]}' > "$SEED_TMP/large-runs.json"
LARGE_RUN=$(python3 -c '
import json,sys
for r in json.load(open(sys.argv[1]))["data"]:
    if r.get("externalRef") == sys.argv[2] and r.get("lifecycle") == "finished" and (r.get("counters") or {}).get("total", 0) >= 100:
        print(r["id"]); break
' "$SEED_TMP/large-runs.json" "$LARGE_REF")
if [ -n "$LARGE_RUN" ]; then
  say "large run $LARGE_REF exists ($LARGE_RUN)"
else
  (cd "$ROOT/examples/demo/tests/large" && node generate.mjs --seed "$LARGE_SEED" --out "$SEED_TMP/large" >/dev/null) || die "the large suite's generator failed"
  say "large suite generated (seed $LARGE_SEED): $(find "$SEED_TMP/large" -name '*-result.json' | wc -l) results"
  "$BIN" watch --once --api-url "$BASE" --project "$LARGE_PROJECT" \
      --testrun-ref "$LARGE_REF" --title "Large example suite (seed $LARGE_SEED)" \
      --results-dir "$SEED_TMP/large" --format json > "$SEED_TMP/large-upload.jsonl" \
      || { tail -3 "$SEED_TMP/large-upload.jsonl" >&2; die "the large suite's upload failed"; }
  LARGE_RUN=$(grep -o '"testrunId":"[^"]*"' "$SEED_TMP/large-upload.jsonl" | head -1 | cut -d'"' -f4)
  [ -n "$LARGE_RUN" ] || die "the upload's JSONL carries no testrunId"
  # the counters fill as the batch lands (the watcher exits on the finish
  # ack, before the server has counted every result): the wait ends on the
  # FACT, the clock bounds it (15 rounds, two seconds apart)
  TOTAL=0
  for round in $(seq 1 15); do
    curl -sf "$BASE/api/v1/projects/$LARGE_PROJECT/testruns/$LARGE_RUN" > "$SEED_TMP/large-run.json" || die "GET the large run failed"
    TOTAL=$(jfield "$SEED_TMP/large-run.json" 'print((d.get("counters") or {}).get("total", 0))')
    [ "$TOTAL" -ge 100 ] && break
    sleep 2
  done
  [ "$TOTAL" -ge 100 ] || die "the large run $LARGE_RUN carries $TOTAL results after 15 rounds, under the 100 the capture requires"
  say "large run $LARGE_REF uploaded ($LARGE_RUN, $TOTAL results)"
fi

# --- the defect: one KNOWN defect carrying occurrences ────────────────
curl -sf "$BASE/api/v1/projects/$PROJECT/defects?limit=1" > "$SEED_TMP/defects.json" || die "GET defects failed"
KNOWN=$(jfield "$SEED_TMP/defects.json" 'print(len(d))')
if [ "$KNOWN" -gt 0 ]; then
  say "a known defect exists ($(jfield "$SEED_TMP/defects.json" 'print(d[0]["id"])'))"
else
  SUGGESTION=""
  for round in 1 2 3 4 5 6 7 8 9 10; do
    curl -sf "$BASE/api/v1/projects/$PROJECT/triage/queue?limit=5" > "$SEED_TMP/queue.json" 2>/dev/null || echo '{"data":[]}' > "$SEED_TMP/queue.json"
    SUGGESTION=$(jfield "$SEED_TMP/queue.json" 'print(d[0]["id"] if d else "")')
    [ -n "$SUGGESTION" ] && break
    sleep 2
  done
  if [ -n "$SUGGESTION" ]; then
    code=$(post -d '{"category":"test","note":"docs seed: confirmed so the registry and the detail carry a known defect"}' \
      "$BASE/api/v1/projects/$PROJECT/triage/queue/$SUGGESTION/confirm")
    [ "$code" = 200 ] || die "confirm $SUGGESTION answered $code: $(head -c 200 "$SEED_TMP/resp.json")"
    say "defect: suggestion $SUGGESTION confirmed ($(jfield "$SEED_TMP/resp.json" 'print((d.get("id") or d.get("defectId") or "?"))'))"
  else
    code=$(post -d '{"title":"docs seed: a known defect for the registry and the detail","category":"test","note":"docs seed: created because the triage queue held no suggestion"}' \
      "$BASE/api/v1/projects/$PROJECT/defects")
    [ "$code" = 201 ] || die "defect create answered $code: $(head -c 200 "$SEED_TMP/resp.json")"
    say "defect: created $(jfield "$SEED_TMP/resp.json" 'print(d["id"])') (the queue held no suggestion)"
  fi
  curl -sf "$BASE/api/v1/projects/$PROJECT/defects?limit=1" > "$SEED_TMP/defects.json" || die "GET defects failed"
  [ "$(jfield "$SEED_TMP/defects.json" 'print(len(d))')" -gt 0 ] || die "no known defect after the seed"
fi

say "done — every screenshot kind's entity exists on $BASE"
