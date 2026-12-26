#!/usr/bin/env bash
# projects-repo-key-pair.sh — THE EVIDENCE PAIR's one recipe (openspec
# add-projects-config-repo-key, design §5; A18's cheap form: no file
# under web/ changes and the server's data moves the Links form's cell —
# ONE committed recipe shoots both sides, never a file under the logs).
# A sibling of git-link-evidence-pair.sh's steps (the closer ancestor:
# the same cell, two sides) with declared-pair.sh's config-dir serve.
#
# Usage:
#   scripts/projects-repo-key-pair.sh <before|after> <clone> <port>
#
#   <side>    before | after — names the sweep's run
#             (`projects-repo-key-<side>`) and the logs directory. The
#             BEFORE side is a clone at the change's base on `main`
#             (b3bbdd17: the `repo` key is refused at the load, so the
#             side stages the SAME condition by the only writer it has —
#             the scratch project's pair set through the admin API); the
#             AFTER side is the reviewed tip (the pair DECLARED in the
#             file; the boot applies it before the listener). Both sides
#             carry the same project (`demo`) and the same pair.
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
#   3. the scratch config dir: the AFTER side's projects.yaml (one
#      declaration, `demo`, with the pair — verbatim below); the BEFORE
#      side's stays empty;
#   4. the server serves (sqlite and fs under the side's logs dir,
#      TESTORAMA_CONFIG_DIR the scratch dir, TESTORAMA_AUTH=none,
#      --insecure, `setsid nohup ... < /dev/null &`, the pid recorded,
#      its exe and cwd logged); the wait ends on /healthz (the fact), a
#      60 s clock only bounds it;
#   5. the BEFORE side only: the project `demo` created and its pair set
#      through the admin API (the base's only writer);
#   6. the project read's `repo` rides the log (both sides: the pair,
#      normalized, the same);
#   7. the sweep's `settings-project-links` cell: node
#      scripts/screenshot-sweep.mjs --base http://127.0.0.1:<port> --run
#      projects-repo-key-<side> --filter settings-project-links --phases
#      base (390, 820 and 1440, light and dark; axe's color-contrast rule
#      and the measurements ride the manifest). The sweep runs from the
#      repo that OWNS this recipe, so both sides are shot by the same
#      code — its manifest's run.gitHead is THAT repo's HEAD (the
#      shooter's), never the served side's: the served commit is the
#      log's first line and side.json beside the shots. The sweep exits 1
#      on a filtered run (the trigger check counts every trigger the
#      filter left uncaptured): the pair's proof is the manifest — the
#      cell captured at 390 and 1440 in both themes, no cell errored,
#      axe never skipped — and the recipe asserts exactly that;
#   8. every shot's sha256 rides the log; the shots, the manifest and
#      FINDINGS.md are copied under the side's logs dir, side.json beside
#      them (the served commit, the clone, the port, the binary's sha256);
#   9. the server stops by its recorded pid (scripts/stop-recorded-pid.sh,
#      the executable and the `serve` argument checked).
#
# The pair the review reads: <logs>/<side>/shots/ (the cell's PNGs: 390,
# 820 and 1440 × light and dark) with manifest.json and side.json beside
# them, under $PROJECTS_REPO_KEY_LOGS (default
# ~/.tmp-ci/projects-config-logs/repo-key/pair); the shots also stand in
# .review/screens/projects-repo-key-<side>/ in the repo that owns this
# recipe. The shots are expected BYTE-IDENTICAL (no marker is the
# ruling); every shot that differs, the reviewer opens and rules.
set -euo pipefail

SIDE="${1:-}"
CLONE="${2:-}"
PORT="${3:-}"

die() { echo "projects-repo-key-pair: $*" >&2; exit 1; }

[ "$SIDE" = "before" ] || [ "$SIDE" = "after" ] || die "usage: projects-repo-key-pair.sh <before|after> <clone> <port>"
[ -n "$CLONE" ] && [ -d "$CLONE" ] || die "clone directory required (got '$CLONE')"
case "$PORT" in
  ''|*[!0-9]*) die "port must be a number (got '$PORT')" ;;
esac
[ "$PORT" -ge 9190 ] && [ "$PORT" -le 9199 ] || die "port $PORT is outside the lane's band (9190-9199; never 8670, never 49231)"

# THE COMPILE SLOT lives under the machine's one TMPDIR (the justfile
# exports it unconditionally; a recipe run by hand exports it itself, or
# its slot would be another machine's).
export TMPDIR="${TMPDIR:-$HOME/.tmp-ci}"
mkdir -p "$TMPDIR"

LOGS="${PROJECTS_REPO_KEY_LOGS:-$HOME/.tmp-ci/projects-config-logs/repo-key/pair}"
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
CELL=settings-project-links
PAIR_URL="https://git.example.com/team/demo"
PAIR_PROVIDER="gitlab"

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
  note "serve: pid $SERVE_PID recorded ($PIDFILE)"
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
  # the exe is read AFTER the wait: at $! setsid has not always exec'd
  # the binary yet (the first read can still name the shell)
  note "serve: exe $(readlink "/proc/$SERVE_PID/exe" 2>/dev/null || echo '?'), cwd $(readlink "/proc/$SERVE_PID/cwd" 2>/dev/null || echo '?')"
}

stop() {
  [ -f "$PIDFILE" ] || return 0
  bash "$RECIPE_ROOT/scripts/stop-recorded-pid.sh" "$PIDFILE" "$BIN" serve | tee -a "$LOG" || true
  rm -f "$PIDFILE"
}
trap stop EXIT

# ── 1. the commit the side shoots ───────────────────────────────────
# The served tree is the WORKING tree: a side shot before its change
# lands (the after side, reviewed at the lane's tip) serves HEAD plus the
# uncommitted change, so the provenance names both — the commit, the
# dirty path count and the diff's sha256 — never the commit alone.
COMMIT="$(git rev-parse HEAD)"
DIRTY="$(git status --porcelain | grep -v '^?? web/node_modules$' | grep -v '^?? devtool$' | wc -l | tr -d ' ')"
DIFF_SHA="$( { git diff HEAD; git status --porcelain | grep -v '^?? web/node_modules$' | grep -v '^?? devtool$' | grep '^??' | cut -c4- | while read -r f; do [ -f "$f" ] && git diff --no-index /dev/null "$f" || true; done; } 2>/dev/null | sha256sum | cut -c1-64)"
step "side $SIDE — commit $COMMIT ($(git rev-parse --abbrev-ref HEAD 2>/dev/null || echo detached)), clone $CLONE, $DIRTY uncommitted path(s), tree diff sha256 $DIFF_SHA"
git rev-parse HEAD >> "$LOG"
echo "dirty_paths=$DIRTY tree_diff_sha256=$DIFF_SHA" >> "$LOG"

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

# ── 3. the config dir: the after side's file ────────────────────────
if [ "$SIDE" = "after" ]; then
  step "file: projects.yaml written into $CONFIG_DIR (one declaration, demo, with the pair)"
  cat > "$CONFIG_DIR/projects.yaml" <<YAML
projects:
  - id: demo
    name: Demo
    repo:
      url: $PAIR_URL
      provider: $PAIR_PROVIDER
YAML
  note "file: sha256 $(sha256sum "$CONFIG_DIR/projects.yaml" | cut -c1-64)"
  note "file: $(cat "$CONFIG_DIR/projects.yaml" | tr '\n' ' ')"
else
  step "file: none (the before side's config dir stays empty: $(ls -A "$CONFIG_DIR" | wc -l) entries — the base refuses the key at the load)"
fi

# ── 4. the serve ────────────────────────────────────────────────────
step "serve: the side's server on $BASE (the after side's boot applies the file before the listener)"
serve

# ── 5. the before side only: the pair by the admin API ──────────────
if [ "$SIDE" = "before" ]; then
  step "baseline: POST /api/v1/projects demo, then PUT its repository (the base's only writer)"
  CODE="$(curl -s -o "$STATE_ABS/project-create.json" -w '%{http_code}' -X POST "$BASE/api/v1/projects" \
    -H 'Content-Type: application/json' -d '{"name":"Demo"}')"
  [ "$CODE" = 201 ] || [ "$CODE" = 200 ] || { cat "$STATE_ABS/project-create.json" >&2; die "the project create answered $CODE"; }
  note "baseline: POST /api/v1/projects answered $CODE: $(cut -c1-200 "$STATE_ABS/project-create.json")"
  CODE="$(curl -s -o "$STATE_ABS/repo-put.json" -w '%{http_code}' -X PUT "$BASE/api/v1/projects/demo/repo" \
    -H 'Content-Type: application/json' \
    -d "{\"url\":\"$PAIR_URL\",\"provider\":\"$PAIR_PROVIDER\"}")"
  [ "$CODE" = 200 ] || { cat "$STATE_ABS/repo-put.json" >&2; die "the repository PUT answered $CODE"; }
  note "baseline: PUT /api/v1/projects/demo/repo answered $CODE: $(cat "$STATE_ABS/repo-put.json")"
fi

# ── 6. the project read's repo rides the log ────────────────────────
step "data: the project read's repo"
curl -sf "$BASE/api/v1/projects/demo" > "$SHOTS/project-read.json"
python3 - "$SHOTS/project-read.json" "$PAIR_URL" "$PAIR_PROVIDER" <<'PY' | tee -a "$LOG"
import json, sys
read, want_url, want_provider = json.load(open(sys.argv[1])), sys.argv[2], sys.argv[3]
data = read["data"]
repo = data.get("repo")
assert repo == {"url": want_url, "provider": want_provider}, f"the project read carries repo {repo!r}, want the pair"
print(f"project read: id={data['id']} name={data['name']!r} repo={repo}")
print(f"assert: the project read carries the pair ({want_url}, {want_provider})")
PY

# ── 7. the sweep's settings-project-links cell ──────────────────────
step "sweep: $CELL (projects-repo-key-$SIDE) from $RECIPE_ROOT"
SWEEP_DIR="$RECIPE_ROOT/.review/screens/projects-repo-key-$SIDE"
rm -rf "$SWEEP_DIR"
set +e
node "$RECIPE_ROOT/scripts/screenshot-sweep.mjs" --base "$BASE" \
  --run "projects-repo-key-$SIDE" --filter "$CELL" --phases base 2>&1 | tee -a "$LOG"
SWEEP_EXIT=${PIPESTATUS[0]}
set -e
note "sweep: exit $SWEEP_EXIT (1 is the filtered run's trigger check; the manifest is judged below)"
MANIFEST="$SWEEP_DIR/manifest.json"
[ -f "$MANIFEST" ] || die "no manifest at $MANIFEST"
python3 - "$MANIFEST" "$SIDE" "$CELL" <<'PY' | tee -a "$LOG"
import json, sys
manifest, side, cell = json.load(open(sys.argv[1])), sys.argv[2], sys.argv[3]
assert manifest["run"]["id"] == f"projects-repo-key-{side}", manifest["run"]["id"]
cells = [c for c in manifest["cells"] if c.get("kind") == "base"]
assert cells, "no base cell captured"
bad = [c["id"] for c in manifest["cells"] if c.get("error")]
assert not bad, f"errored cells: {bad}"
mine = [c for c in cells if c.get("route") == cell or c.get("id", "").startswith(cell) or cell in c.get("file", "")]
assert mine, f"no {cell} cell captured: {[c.get('id') for c in cells]}"
paths = {c.get("path") for c in mine}
assert all("/settings" in p and "section=links" in p for p in paths), paths
vp = {c["viewport"] for c in mine}
th = {c["theme"] for c in mine}
assert {390, 1440} <= vp, f"viewports {vp}"
assert {"light", "dark"} <= th, f"themes {th}"
assert len(mine) == len(vp) * len(th), f"{len(mine)} cells for {len(vp)} widths x {len(th)} themes"
for c in sorted(mine, key=lambda c: (c["viewport"], c["theme"])):
    m = c["measurements"]
    axe = m.get("axeColorContrast")
    assert axe is not None, f"{c['id']}: axe skipped — {m.get('axeSkipped')}"
    v = axe.get("violations", [])
    print(f"cell {c['file']}: {c['theme']} {c['viewport']} scrollGate={m['scrollGate']} minFontPx={m['minFontPx']} "
          f"axe-color-contrast violations={len(v)}" + (f" {[x['id'] for x in v]}" if v else ""))
print(f"assert: the {cell} cell at {sorted(vp)} x {sorted(th)}; {len(cells)} cells in all, none errored, axe never skipped")
PY

# ── 8. the shots, the manifest, the sha256, the side's record ────────
step "shots: copied under $SHOTS; sha256 of every shot"
cp -a "$SWEEP_DIR"/*.png "$SWEEP_DIR/manifest.json" "$SWEEP_DIR/FINDINGS.md" "$SHOTS/" 2>/dev/null || cp -a "$SWEEP_DIR"/*.png "$SWEEP_DIR/manifest.json" "$SHOTS/"
( cd "$SHOTS" && sha256sum ./*.png ) | tee -a "$LOG"
# the served side's provenance, machine-readable beside the shots (the
# sweep's own manifest names the SHOOTER's checkout, not the served one)
python3 - "$SHOTS/side.json" "$SIDE" "$COMMIT" "$CLONE" "$PORT" "$BIN" "$DIRTY" "$DIFF_SHA" <<'PY' | tee -a "$LOG"
import hashlib, json, sys
path, side, commit, clone, port, binary, dirty, diff_sha = sys.argv[1:9]
blob = open(binary, "rb").read()
json.dump({"side": side, "commit": commit, "clone": clone, "port": int(port),
           "dirty_paths": int(dirty), "tree_diff_sha256": diff_sha,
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
