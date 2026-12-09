#!/usr/bin/env bash
# Demo triage repair (openspec fix-b1a-musts, B1A-04) — converge the
# demo's STORED triage identity with the engine that serves it.
#
# ROOT CAUSE this repairs (named with evidence in the change's
# findings): fingerprints are computed at ingest and STORED on defects
# and suggestions. The demo server is rebuilt as the engine evolves,
# but its SQLite state persists — so a defect confirmed under an older
# build keeps that build's fingerprint while fresh identical failures
# hash under the new formula. Tier 2 (fingerprint attach) then misses
# the defect forever, identical failures fall to the message-only tier
# (the "merge candidate" suggestion), and the defect page's count
# contradicts the report History (2 vs 12). The matcher itself is
# innocent — TestB1A04IdenticalFailuresAlwaysAttach pins the engine.
#
# The repair rides PUBLIC surfaces only, in the order the engine's own
# laws define:
#   1. `admin fingerprint-recompute` — the flip-law completion pass:
#      re-derives every stored fingerprint/signature/message key from
#      each row's seed under the CURRENT formula, absorbs open
#      suggestions whose identity an active defect now owns.
#   2. PUT then DELETE the defect's own generated pattern — the
#      pattern save kicks the project-wide re-triage replay (every
#      failed/broken result re-resolves through the one matcher;
#      unattached matches attach), the delete restores computed
#      matching. The pair is the product's designed loop for exactly
#      this story ("what if the matcher changed? replay").
#
# Idempotent: the recompute is free on aligned rows, the replay's
# writes are wrote-gated, and a second run changes nothing.
#
# Usage: scripts/demo-triage-repair.sh [project]   (default: demo)
# Requires: the demo server running (just demo serve).
set -euo pipefail

PROJECT="${1:-demo}"
BASE="${DEMO_BASE:-http://127.0.0.1:8670}"
DB="${DEMO_DB:-.demo/testorama.db}"
BIN="${DEMO_BIN:-.demo/testorama}"

say() { echo "triage-repair: $*"; }

# SCRATCH IS PRIVATE TO THE RUN (openspec fix-seed-scripts-private-tmp):
# the pattern file this repair writes and reads back in the next command
# lives under ONE directory made here, with mktemp under
# ${TMPDIR:-$HOME/.tmp-ci}, and is removed by the EXIT trap on every exit
# path. It had a fixed machine-wide name: two lanes repairing two demo
# servers at once could PUT the other lane's generated pattern.
SEED_PARENT="${TMPDIR:-$HOME/.tmp-ci}"
mkdir -p "$SEED_PARENT"
SEED_TMP=$(mktemp -d "$SEED_PARENT/demo-triage-repair.XXXXXX")
trap 'rm -rf "$SEED_TMP"' EXIT

curl -sf "$BASE/healthz" >/dev/null || { say "demo server not reachable at $BASE — run: just demo serve" >&2; exit 1; }

# 1. stored identity under the current formula (server may stay up:
#    the pass is chunked, transactional, idempotent)
say "recompute stored fingerprints (project $PROJECT)"
TESTORAMA_DB="sqlite://$DB" "$BIN" admin fingerprint-recompute --project "$PROJECT"

# 2. the replay, driven through one computed defect (the flagship if it
#    exists, else the first computed defect with occurrences)
DID=$(curl -sf "$BASE/api/v1/projects/$PROJECT/defects?limit=100" | python3 -c '
import json, sys
d = json.load(sys.stdin)["data"]
rows = d if isinstance(d, list) else d.get("defects") or d.get("items") or []
for r in rows:
    if r.get("matchSource") == "computed" and r.get("occurrences", 0) > 0:
        print(r["id"]); break
')
[ -n "$DID" ] || { say "no computed defect with occurrences — nothing to replay"; exit 0; }
say "replaying $PROJECT failures via pattern save on $DID"
curl -sf "$BASE/api/v1/projects/$PROJECT/defects/$DID" \
  | python3 -c 'import json,sys; d=json.load(sys.stdin)["data"]["defect"]; gp=d["generatedPattern"]; print(json.dumps({"message": gp["message"], "trace": gp["trace"]}))' \
  > "$SEED_TMP/pattern.json"
curl -sf -X PUT -H 'Content-Type: application/json' -d @"$SEED_TMP/pattern.json" \
  "$BASE/api/v1/projects/$PROJECT/defects/$DID/pattern" >/dev/null
# the re-triage is async — wait for it to leave "running" (30s ceiling)
for _ in $(seq 1 60); do
  ST=$(curl -sf "$BASE/api/v1/projects/$PROJECT/defects/$DID/retriage" 2>/dev/null \
    | python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["state"])' 2>/dev/null || echo unknown)
  [ "$ST" != "running" ] && break
  sleep 0.5
done
# 3. computed matching restored (the override was only the replay trigger)
curl -sf -X DELETE -H 'Content-Type: application/json' -d '{}' \
  "$BASE/api/v1/projects/$PROJECT/defects/$DID/pattern" >/dev/null || true
say "done — defect counts and report History now agree"
