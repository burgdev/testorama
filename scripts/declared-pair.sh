#!/usr/bin/env bash
# declared-pair.sh — THE EVIDENCE PAIR's one recipe (openspec
# add-projects-as-config, design §9; A18 as it reads plus Opus's ruling
# of Dec 20: the pair is the lane's, ONE committed recipe shoots both
# sides, never a file under the logs).
#
# Usage:
#   scripts/declared-pair.sh <before|after> <clone> <port>
#
#   <side>    before | after — names the sweep's run (`declared-<side>`)
#             and the logs directory. The BEFORE side is a clone at the
#             change's base on `main` (7edf5920: no projects.yaml, so no
#             declared row); the AFTER side is the reviewed tip (its boot
#             applies the file's three declarations: two under
#             `payments`, one ungrouped). The pair's difference is the
#             declared rows in the standing list and NOTHING else: both
#             sides get the same hand-made baseline (step 3).
#   <clone>   the checkout to shoot (the recipe cds there and builds IN
#             it: the web build without the install — node_modules must
#             already stand — and the binary under the web gate).
#   <port>    the scratch server's port. THE LANE'S BAND: 9180–9189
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
#   3. THE BASELINE (both sides alike, NO projects.yaml — the file is the
#      only difference): a scratch server serves on the port (sqlite and
#      fs under the side's logs dir, TESTORAMA_CONFIG_DIR a scratch
#      config dir, TESTORAMA_AUTH=none, --insecure, `setsid nohup ... <
#      /dev/null &`, the pid recorded); the wait ends on /healthz (the
#      fact), a 60 s clock only bounds it. Through the admin API: ONE
#      hand-made, undeclared project (`Sandbox` — the sweep resolves its
#      entities from the listing and refuses an empty server) and the
#      `payments` space (design §3's A5: the space is created first).
#      The server stops by its recorded pid;
#   4. the after side only: projects.yaml is written into the config dir
#      (the three declarations, verbatim below);
#   5. the server serves again on the same database — the after side's
#      boot applies the file before the listener (design §4); the wait
#      ends on /healthz;
#   6. the sweep's `projects` cell: node scripts/screenshot-sweep.mjs
#      --base http://127.0.0.1:<port> --run declared-<side>
#      --filter projects --phases base (the filter names two cells: the
#      landing `projects` and the settings page
#      `settings-global-virtual-projects`; 390, 820 and 1440, light and
#      dark; axe's color-contrast rule and the measurements ride the
#      manifest). The sweep runs from the repo that OWNS this recipe, so
#      both sides are shot by the same code — its manifest's run.gitHead
#      is THAT repo's HEAD (the shooter's), never the served side's: the
#      served commit is the log's first line and side.json beside the
#      shots. The sweep's exit is 1 on a filtered run (the trigger check
#      counts every trigger the filter left uncaptured): the pair's proof
#      is the manifest — the `projects` cell captured at 390 and 1440 in
#      both themes, no cell errored, axe never skipped — and the recipe
#      asserts exactly that;
#   7. the listing (GET /api/v1/projects: id, name, space per row) and
#      the status route's keys (GET /api/v1/admin/config/status) ride the
#      log. On the after side the refusal cycle follows through the API
#      reload (design §6): a file naming a space that does not exist
#      answers 409 projects-not-applied and sets `projects_error` on the
#      status route while the listing stands; the clean file again
#      answers 200 and clears it — each answer logged;
#   8. every shot's sha256 rides the log (`sha256sum` of the cell PNGs);
#      the shots, the manifest and FINDINGS.md are copied under the
#      side's logs dir;
#   9. the server stops by its recorded pid (scripts/stop-recorded-pid.sh,
#      the executable and the `serve` argument checked).
#
# The pair the review reads: <logs>/<side>/shots/ (twelve PNGs: two cells
# × 390, 820 and 1440 × light and dark) with manifest.json and side.json
# beside them, under $DECLARED_PAIR_LOGS (default
# ~/.tmp-ci/projects-config-logs/cont/pair); the shots also stand in
# .review/screens/declared-<side>/ in the repo that owns this recipe.
set -euo pipefail

SIDE="${1:-}"
CLONE="${2:-}"
PORT="${3:-}"

die() { echo "declared-pair: $*" >&2; exit 1; }

[ "$SIDE" = "before" ] || [ "$SIDE" = "after" ] || die "usage: declared-pair.sh <before|after> <clone> <port>"
[ -n "$CLONE" ] && [ -d "$CLONE" ] || die "clone directory required (got '$CLONE')"
case "$PORT" in
  ''|*[!0-9]*) die "port must be a number (got '$PORT')" ;;
esac
[ "$PORT" -ge 9180 ] && [ "$PORT" -le 9189 ] || die "port $PORT is outside the lane's band (9180-9189; never 8670, never 49231)"

# THE COMPILE SLOT lives under the machine's one TMPDIR (the justfile
# exports it unconditionally; a recipe run by hand exports it itself, or
# its slot would be another machine's).
export TMPDIR="${TMPDIR:-$HOME/.tmp-ci}"
mkdir -p "$TMPDIR"

LOGS="${DECLARED_PAIR_LOGS:-$HOME/.tmp-ci/projects-config-logs/cont/pair}"
RUN_DIR="$LOGS/$SIDE"
LOG="$RUN_DIR/$SIDE.log"
STATE="$RUN_DIR/state"
SHOTS="$RUN_DIR/shots"
mkdir -p "$STATE" "$SHOTS"
LOG_ABS="$(cd "$RUN_DIR" && pwd)"
STATE_ABS="$(cd "$STATE" && pwd)"

# The sweep is INFRASTRUCTURE, not product: it runs from the repo that
# OWNS this recipe (its own web/node_modules and cell table), so the
# before clone needs no cell of its own — the pair's difference comes
# only from the served build and the served rows.
RECIPE_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

cd "$CLONE"
[ -d web/node_modules ] || die "web/node_modules missing in $CLONE — the recipe builds without the install"

BIN="$STATE_ABS/testorama"
BASE="http://127.0.0.1:$PORT"
PIDFILE="$STATE_ABS/serve.pid"
CONFIG_DIR="$STATE_ABS/config"

step() { echo "== $(date -u +%H:%M:%SZ) $*" | tee -a "$LOG"; }
note() { echo "$*" | tee -a "$LOG"; }

# a previous run of this side that died with its server up: stopped by
# ITS recorded pid (the executable checked), never by a pattern
if [ -f "$PIDFILE" ]; then
  step "previous run: stopping the server its pidfile names, if it is still ours"
  bash "$RECIPE_ROOT/scripts/stop-recorded-pid.sh" "$PIDFILE" "$BIN" serve | tee -a "$LOG" || true
fi
rm -rf "$STATE_ABS"
mkdir -p "$STATE_ABS" "$CONFIG_DIR" "$SHOTS"
: > "$LOG"

# the serve shape: one shell, the standard streams closed, the pid read
# from $! (the lane-worker skill's law)
serve() {
  ( TESTORAMA_ADDR="127.0.0.1:$PORT" \
      TESTORAMA_DB="sqlite://$STATE_ABS/testorama.db" \
      TESTORAMA_STORAGE="fs://$STATE_ABS/data" \
      TESTORAMA_CONFIG_DIR="$CONFIG_DIR" \
      TESTORAMA_AUTH=none \
      setsid nohup "$BIN" serve --insecure < /dev/null >> "$STATE_ABS/serve.log" 2>&1 & echo $! > "$PIDFILE" )
  SERVE_PID="$(cat "$PIDFILE")"
  note "serve: pid $SERVE_PID recorded ($PIDFILE), exe $(readlink "/proc/$SERVE_PID/exe" 2>/dev/null || echo '?'), cwd $(readlink "/proc/$SERVE_PID/cwd" 2>/dev/null || echo '?')"
  local up=0
  for _ in $(seq 1 60); do
    if curl -sf "$BASE/healthz" > /dev/null 2>&1; then up=1; break; fi
    if ! kill -0 "$SERVE_PID" 2>/dev/null; then
      tail -20 "$STATE_ABS/serve.log" >&2 || true
      die "the server (pid $SERVE_PID) ended before answering /healthz"
    fi
    sleep 1
  done
  [ "$up" = 1 ] || { tail -20 "$STATE_ABS/serve.log" >&2 || true; die "no /healthz inside the 60 s bound"; }
  note "serve: /healthz answers on $BASE"
}

stop() {
  [ -f "$PIDFILE" ] || return 0
  bash "$RECIPE_ROOT/scripts/stop-recorded-pid.sh" "$PIDFILE" "$BIN" serve | tee -a "$LOG" || true
  rm -f "$PIDFILE"
}
trap stop EXIT

# ── 1. the commit the side shoots ───────────────────────────────────
COMMIT="$(git rev-parse HEAD)"
step "side $SIDE — commit $COMMIT ($(git rev-parse --abbrev-ref HEAD 2>/dev/null || echo detached)), clone $CLONE"
git rev-parse HEAD >> "$LOG"

# ── 2. the build (one take, under the web gate) ────────────────────
step "build: web without the install + binary, under the web gate"
TMPDIR="${TMPDIR:-$HOME/.tmp-ci}" GOFLAGS="${GOFLAGS:--p=4}" GOMAXPROCS="${GOMAXPROCS:-4}" bash "$RECIPE_ROOT/scripts/compile-slot.sh" --web bash -c "
  set -e
  bash scripts/gen-web-buildinfo.sh
  cd web && pnpm exec vite build && bash scripts/gen-embed.sh
  cd ..
  go build -trimpath -ldflags='-s -w' -o '$BIN' ./cmd/testorama
" 2>&1 | tee -a "$LOG"
[ -x "$BIN" ] || die "the binary did not build ($BIN)"
note "build: binary at $BIN ($(sha256sum "$BIN" | cut -c1-64))"

# ── 3. the baseline (both sides alike; no projects.yaml yet) ────────
step "baseline: serve without projects.yaml, then Sandbox (hand-made) and the payments space through the admin API"
serve
note "listing before the baseline: $(curl -sf "$BASE/api/v1/projects" | python3 -c 'import json, sys; print([p["id"] for p in json.load(sys.stdin)["data"]])')"
CODE="$(curl -s -o "$STATE_ABS/project-create.json" -w '%{http_code}' -X POST "$BASE/api/v1/projects" \
  -H 'Content-Type: application/json' \
  -d '{"name":"Sandbox","description":"Hand-made through the admin API; projects.yaml does not declare it"}')"
[ "$CODE" = 201 ] || [ "$CODE" = 200 ] || { cat "$STATE_ABS/project-create.json" >&2; die "the project create answered $CODE"; }
note "baseline: POST /api/v1/projects Sandbox answered $CODE: $(cat "$STATE_ABS/project-create.json" | cut -c1-200)"
CODE="$(curl -s -o "$STATE_ABS/space-create.json" -w '%{http_code}' -X POST "$BASE/api/v1/admin/spaces" \
  -H 'Content-Type: application/json' \
  -d '{"name":"Payments"}')"
[ "$CODE" = 201 ] || [ "$CODE" = 200 ] || { cat "$STATE_ABS/space-create.json" >&2; die "the space create answered $CODE"; }
SPACE_SLUG="$(python3 -c 'import json, sys; print(json.load(open(sys.argv[1]))["data"]["slug"])' "$STATE_ABS/space-create.json")"
[ "$SPACE_SLUG" = "payments" ] || die "the Payments space's slug is '$SPACE_SLUG', not payments (the file names the slug)"
note "baseline: POST /api/v1/admin/spaces Payments answered $CODE (slug $SPACE_SLUG)"
stop
note "baseline: server stopped"

# ── 4. the after side only: the file ───────────────────────────────
# the three declarations of design §9: two under `payments` (the space
# the baseline created), one ungrouped; the §2 example's two plus one
write_clean_file() {
  cat > "$CONFIG_DIR/projects.yaml" <<'YAML'
projects:
  - id: checkout
    name: Checkout
    description: The checkout flows
    space: payments
  - id: payments-api
    name: Payments API
    description: The payments service's contract and integration tests
    space: payments
  - id: platform-cli
    name: Platform CLI
    description: The command-line tool the platform teams ship
YAML
}

if [ "$SIDE" = "after" ]; then
  step "file: projects.yaml written into $CONFIG_DIR (three declarations: two under payments, one ungrouped)"
  write_clean_file
  note "file: sha256 $(sha256sum "$CONFIG_DIR/projects.yaml" | cut -c1-64)"
else
  step "file: none (the before side's config dir stays empty: $(ls -A "$CONFIG_DIR" | wc -l) entries)"
fi

# ── 5. the shot's serve ─────────────────────────────────────────────
step "serve: the side's server on the baseline database (the after side's boot applies the file before the listener)"
serve

# ── 6. the sweep's projects cell ────────────────────────────────────
step "sweep: projects (declared-$SIDE) from $RECIPE_ROOT"
SWEEP_DIR="$RECIPE_ROOT/.review/screens/declared-$SIDE"
rm -rf "$SWEEP_DIR"
set +e
node "$RECIPE_ROOT/scripts/screenshot-sweep.mjs" --base "$BASE" \
  --run "declared-$SIDE" --filter projects --phases base 2>&1 | tee -a "$LOG"
SWEEP_EXIT=${PIPESTATUS[0]}
set -e
note "sweep: exit $SWEEP_EXIT (1 is the filtered run's trigger check; the manifest is judged below)"
MANIFEST="$SWEEP_DIR/manifest.json"
[ -f "$MANIFEST" ] || die "no manifest at $MANIFEST"
python3 - "$MANIFEST" "$SIDE" <<'PY' | tee -a "$LOG"
import json, sys
manifest, side = json.load(open(sys.argv[1])), sys.argv[2]
assert manifest["run"]["id"] == f"declared-{side}", manifest["run"]["id"]
cells = [c for c in manifest["cells"] if c.get("kind") == "base"]
assert cells, "no base cell captured"
bad = [c["id"] for c in manifest["cells"] if c.get("error")]
assert not bad, f"errored cells: {bad}"
landing = [c for c in cells if c.get("route") == "projects"]
assert landing, "no projects cell captured"
assert all(c.get("path") == "/projects" for c in landing), [c.get("path") for c in landing]
vp = {c["viewport"] for c in landing}
th = {c["theme"] for c in landing}
assert {390, 1440} <= vp, f"viewports {vp}"
assert {"light", "dark"} <= th, f"themes {th}"
assert len(landing) == len(vp) * len(th), f"{len(landing)} landing cells for {len(vp)} widths x {len(th)} themes"
for c in sorted(cells, key=lambda c: (c["route"], c["viewport"], c["theme"])):
    m = c["measurements"]
    axe = m.get("axeColorContrast")
    assert axe is not None, f"{c['id']}: axe skipped — {m.get('axeSkipped')}"
    v = axe.get("violations", [])
    print(f"cell {c['file']}: {c['theme']} {c['viewport']} scrollGate={m['scrollGate']} minFontPx={m['minFontPx']} "
          f"axe-color-contrast violations={len(v)}" + (f" {[x['id'] for x in v]}" if v else ""))
print(f"assert: the projects cell at {sorted(vp)} x {sorted(th)}; {len(cells)} cells in all, none errored, axe never skipped")
PY

# ── 7. the listing and the status route's keys ──────────────────────
step "data: the listing and the status route's keys"
curl -sf "$BASE/api/v1/projects" > "$SHOTS/projects.json"
python3 - "$SHOTS/projects.json" <<'PY' | tee -a "$LOG"
import json, sys
rows = json.load(open(sys.argv[1]))["data"]
print(f"listing: {len(rows)} project(s)")
for p in rows:
    print(f"  {p['id']:<16} {p['name']:<16} space={p.get('spaceId') or 'ungrouped'}")
PY
status_keys() {
  curl -sf "$BASE/api/v1/admin/config/status" > "$1"
  python3 -c 'import json, sys; d = json.load(open(sys.argv[1])); d = d["data"] if isinstance(d.get("data"), dict) else d; print("status keys:", sorted(d), "| status =", d.get("status"))' "$1"
}
status_keys "$SHOTS/config-status.json" | tee -a "$LOG"

if [ "$SIDE" = "after" ]; then
  step "refusal cycle: a space that does not exist → 409 projects-not-applied and projects_error; the clean file → 200 and the key gone"
  cat > "$CONFIG_DIR/projects.yaml" <<'YAML'
projects:
  - id: checkout
    name: Checkout
    space: no-such-space
YAML
  CODE="$(curl -s -o "$STATE_ABS/reload-refused.json" -w '%{http_code}' -X POST "$BASE/api/v1/admin/config/reload")"
  note "reload (the refused file): $CODE $(cut -c1-300 "$STATE_ABS/reload-refused.json")"
  [ "$CODE" = 409 ] || die "the reload of a refused file answered $CODE, not 409"
  status_keys "$SHOTS/config-status-refused.json" | tee -a "$LOG"
  python3 -c 'import json, sys; d = json.load(open(sys.argv[1])); d = d["data"] if isinstance(d.get("data"), dict) else d; assert "projects_error" in d, d; print("projects_error:", d["projects_error"])' "$SHOTS/config-status-refused.json" | tee -a "$LOG"
  note "listing through the refusal (kept: last applied): $(curl -sf "$BASE/api/v1/projects" | python3 -c 'import json, sys; print([p["id"] for p in json.load(sys.stdin)["data"]])')"
  write_clean_file
  CODE="$(curl -s -o "$STATE_ABS/reload-clean.json" -w '%{http_code}' -X POST "$BASE/api/v1/admin/config/reload")"
  note "reload (the clean file): $CODE $(cut -c1-300 "$STATE_ABS/reload-clean.json")"
  [ "$CODE" = 200 ] || [ "$CODE" = 204 ] || die "the reload of the clean file answered $CODE, not 200"
  status_keys "$SHOTS/config-status-clean.json" | tee -a "$LOG"
  python3 -c 'import json, sys; d = json.load(open(sys.argv[1])); d = d["data"] if isinstance(d.get("data"), dict) else d; assert "projects_error" not in d, d; print("projects_error: absent after the clean application")' "$SHOTS/config-status-clean.json" | tee -a "$LOG"
fi

# ── 8. the shots, the manifest, the sha256, the side's record ────────
step "shots: copied under $SHOTS; sha256 of every shot"
cp -a "$SWEEP_DIR"/*.png "$SWEEP_DIR/manifest.json" "$SWEEP_DIR/FINDINGS.md" "$SHOTS/"
( cd "$SHOTS" && sha256sum ./*.png ) | tee -a "$LOG"
# the served side's provenance, machine-readable beside the shots (the
# sweep's own manifest names the SHOOTER's checkout, not the served one)
python3 - "$SHOTS/side.json" "$SIDE" "$COMMIT" "$CLONE" "$PORT" "$BIN" <<'PY' | tee -a "$LOG"
import hashlib, json, sys
path, side, commit, clone, port, binary = sys.argv[1:7]
blob = open(binary, "rb").read()
json.dump({"side": side, "commit": commit, "clone": clone, "port": int(port),
           "binary": binary, "binary_sha256": hashlib.sha256(blob).hexdigest()},
          open(path, "w"), indent=2)
open(path, "a").write("\n")
print(open(path).read())
PY
note "shots: $(ls "$SHOTS"/*.png | wc -l) PNGs under $SHOTS"

# ── 9. the stop ─────────────────────────────────────────────────────
stop
trap - EXIT
note "serve: server stopped by its recorded pid (exe and argv checked)"
step "side $SIDE complete — log $LOG, shots $SHOTS"
