#!/usr/bin/env bash
# git-link-evidence-pair.sh — THE EVIDENCE PAIR's one recipe (openspec
# add-project-git-link, design §8; A18: the pair is the lane's, ONE
# committed recipe shoots both sides, never a file under the logs).
#
# Usage:
#   scripts/git-link-evidence-pair.sh <before|after> <clone> <port>
#
#   <side>    before | after — names the run ids (`git-link-<side>-<cell>`)
#             and the logs directory. The BEFORE side is a clone at the
#             change's base on `main` (7edf5920); the AFTER side is the
#             reviewed tip. Only the after side sets the demo project's
#             repository (the pair's difference IS the form and the chip).
#   <clone>   the checkout to shoot (the recipe cds there and builds IN
#             it: the web build without the install — node_modules must
#             already stand — and the binary under the web gate).
#   <port>    the scratch demo's port. THE LANE'S BAND: 9130–9139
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
#   3. a scratch demo serves (sqlite and fs under the side's logs dir,
#      TESTORAMA_AUTH=none, --insecure, `setsid nohup ... < /dev/null &`,
#      the pid recorded) on the given port; the wait ends on /healthz
#      (the fact), a 60 s clock only bounds it;
#   4. the seeds: web/scripts/demo-seed.sh and web/scripts/docs-seed.sh;
#   5. ONE finished run uploaded to `demo` by scripts/testo.sh upload —
#      an allure-results dir whose environment.properties carries
#      git.branch, git.commit, git.merge_request, build.order and
#      build.url, so BOTH chips ride the fact line on the after side;
#   6. the after side only: the demo project's repository set through
#      the admin API (gitlab, https://git.example.com/team/demo);
#   7. per cell (settings-project-links, then report):
#      node scripts/screenshot-sweep.mjs --base http://127.0.0.1:<port>
#        --run git-link-<side>-<cell> --filter <cell> --phases base
#      (390, 820, 1440, light and dark, axe and measurements in the
#      manifest); the recipe asserts the `report` cell's path carries
#      the UPLOADED run's id (the sweep takes the listing's first
#      finished run);
#   8. every shot's sha256 rides the log (`sha256sum` of the cell PNGs);
#   9. the server stops by its recorded pid (scripts/stop-recorded-pid.sh).
#
# The pairs the review reads: .review/screens/git-link-<side>-<cell>/
# in EACH clone (eight PNGs that differ: two cells, 390 and 1440, two
# themes) and the two manifests beside them.
set -euo pipefail

SIDE="${1:-}"
CLONE="${2:-}"
PORT="${3:-}"

die() { echo "git-link-pair: $*" >&2; exit 1; }

[ "$SIDE" = "before" ] || [ "$SIDE" = "after" ] || die "usage: git-link-evidence-pair.sh <before|after> <clone> <port>"
[ -n "$CLONE" ] && [ -d "$CLONE" ] || die "clone directory required (got '$CLONE')"
case "$PORT" in
  ''|*[!0-9]*) die "port must be a number (got '$PORT')" ;;
esac
[ "$PORT" -ge 9130 ] && [ "$PORT" -le 9139 ] || die "port $PORT is outside the lane's band (9130-9139; never 8670, never 49231)"

LOGS="${GIT_LINK_LOGS:-$HOME/.tmp-ci/git-link-logs/pair}"
RUN_DIR="$LOGS/$SIDE"
LOG="$RUN_DIR/$SIDE.log"
STATE="$RUN_DIR/state"
mkdir -p "$STATE"
LOG_ABS="$(cd "$RUN_DIR" && pwd)"
STATE_ABS="$(cd "$STATE" && pwd)"

# The sweep is INFRASTRUCTURE, not product: it runs from the repo that
# OWNS this recipe (its own web/node_modules and cell table), so the
# before clone needs no new cell — the pair's difference comes only
# from the served binary. Both sides' shots land in THIS repo's
# .review/screens/ side by side for the review.
RECIPE_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

cd "$CLONE"
[ -f web/dist/index.html ] || [ -d web/node_modules ] || die "web/node_modules missing in $CLONE — the recipe builds without the install"
[ -f scripts/screenshot-sweep.mjs ] || die "scripts/screenshot-sweep.mjs missing in $CLONE"

BIN="$STATE_ABS/testorama"
BASE="http://127.0.0.1:$PORT"
PIDFILE="$STATE_ABS/serve.pid"

step() { echo "== $(date -u +%H:%M:%SZ) $*" | tee -a "$LOG"; }
note() { echo "$*" | tee -a "$LOG"; }

# ── 1. the commit the side shoots ───────────────────────────────────
step "side $SIDE — commit $(git rev-parse HEAD)"
git rev-parse HEAD >> "$LOG"

# ── 2. the build (one take, under the web gate) ────────────────────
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

# ── 3. the scratch demo ─────────────────────────────────────────────
step "serve: scratch demo on $BASE (sqlite+fs under $STATE_ABS, auth=none, insecure)"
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

# ── 4. the seeds ────────────────────────────────────────────────────
step "seed: demo-seed + docs-seed"
DEMO_BASE="$BASE" DEMO_DB="$STATE_ABS/testorama.db" bash web/scripts/demo-seed.sh 2>&1 | tee -a "$LOG"
DOCS_SEED_BIN="$BIN" bash web/scripts/docs-seed.sh "$BASE" 2>&1 | tee -a "$LOG"

# ── 5. ONE finished run with the git + build properties ────────────
step "upload: one finished run to demo (git.branch, git.commit, git.merge_request, build.order, build.url)"
UP_DIR="$STATE_ABS/allure-results"
mkdir -p "$UP_DIR"
NOW=$(( $(date +%s) * 1000 ))
cat > "$UP_DIR/environment.properties" <<'PROPS'
git.branch=feature/pair-shoot
git.commit=7edf5920abcdef0123456789abcdef0123456789
git.merge_request=42
build.order=25
build.url=https://ci.example.com/job/demo/25
PROPS
cat > "$UP_DIR/pair-smoke-result.json" <<JSON
{"uuid":"git-link-pair-$SIDE","name":"pair smoke","fullName":"demo#pair smoke","status":"passed","stage":"finished","start":$NOW,"stop":$((NOW + 1500))}
JSON
( cd "$STATE_ABS" && \
    TESTORAMA_API_URL="$BASE" TESTORAMA_PROJECT=demo \
    TESTORAMA_TESTRUN_REF='ci#git-link-pair' TITLE='Git link evidence' \
    bash "$CLONE/scripts/testo.sh" upload "$UP_DIR" ) 2>&1 | tee -a "$LOG"

# the sweep takes the LISTING'S FIRST FINISHED RUN — assert that run is
# OURS (the newest upload carries the ref ci#git-link-pair; a docs-seed
# run sneaking ahead would shoot a run with no git properties)
RUN_ID="$(curl -sf "$BASE/api/v1/projects/demo/testruns?limit=100" \
  | python3 -c '
import json, sys
runs = json.load(sys.stdin)["data"]
ours = [r for r in runs if r.get("externalRef") == "ci#git-link-pair"]
assert ours, "our ref (ci#git-link-pair) is not in the listing"
r = ours[0]
assert r.get("counters", {}).get("total", 0) > 0, f"our run has no results: {r}"
first = next(x for x in runs if x.get("counters", {}).get("total", 0) > 0)
assert first["id"] == r["id"], "the first finished run is %s (%s), not ours %s" % (first["id"], first.get("externalRef"), r["id"])
print(r["id"])')"
note "upload: first finished run (the sweep's ent.run) is $RUN_ID — ours"

# ── 6. the after side only: the repository pair ─────────────────────
if [ "$SIDE" = "after" ]; then
  step "pair: PUT demo's repository (gitlab, https://git.example.com/team/demo)"
  CODE="$(curl -s -o "$STATE_ABS/repo-put.json" -w '%{http_code}' -X PUT "$BASE/api/v1/projects/demo/repo" \
    -H 'Content-Type: application/json' \
    -d '{"url":"https://git.example.com/team/demo","provider":"gitlab"}')"
  [ "$CODE" = 200 ] || { cat "$STATE_ABS/repo-put.json" >&2; die "the repository PUT answered $CODE"; }
  note "pair: PUT answered 200: $(cat "$STATE_ABS/repo-put.json")"
fi

# ── 7. the cells ────────────────────────────────────────────────────
for CELL in settings-project-links report; do
  step "sweep: $CELL (git-link-$SIDE-$CELL)"
  node "$RECIPE_ROOT/scripts/screenshot-sweep.mjs" --base "$BASE" \
    --run "git-link-$SIDE-$CELL" --filter "$CELL" --phases base 2>&1 | tee -a "$LOG"
  MANIFEST="$RECIPE_ROOT/.review/screens/git-link-$SIDE-$CELL/manifest.json"
  [ -f "$MANIFEST" ] || die "no manifest at $MANIFEST"
  if [ "$CELL" = report ]; then
    python3 - "$MANIFEST" "$RUN_ID" <<'PY' | tee -a "$LOG"
import json, sys
manifest, run_id = json.load(open(sys.argv[1])), sys.argv[2]
paths = [c.get("path", "") for c in manifest.get("cells", []) if "/testruns/" in c.get("path", "")]
hit = [p for p in paths if run_id in p]
assert hit, f"no report cell path carries the uploaded run {run_id}: {paths[:6]}"
print(f"assert: the report cell's path carries the uploaded run {run_id}: {hit[0]}")
PY
  fi
done

# ── 8. the shots' sha256 rides the log ──────────────────────────────
step "sha256 of every shot"
for CELL in settings-project-links report; do
  sha256sum "$RECIPE_ROOT/.review/screens/git-link-$SIDE-$CELL"/*.png >> "$LOG" 2>/dev/null || true
done
tail -40 "$LOG" | grep '==' >/dev/null || true
note "pair: side $SIDE complete — log $LOG, shots under $RECIPE_ROOT/.review/screens/git-link-$SIDE-*/"

stop
trap - EXIT
note "serve: server stopped by its recorded pid"
