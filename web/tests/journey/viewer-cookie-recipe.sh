#!/usr/bin/env bash
# viewer-cookie-recipe.sh — the HAND-RUN journey recipe for the
# fix-report-viewer-session-cookie cells (the brief's "where its seeded
# recipe refuses your clone, by the lane's hand-run recipe"):
#
#   WHY the seeded recipe (just journey / dev web journey) cannot run
#   these cells: its server is auth=none with no issuer — the owner's
#   end-to-end cell needs auth=keys + a REAL OIDC round trip through the
#   loopback IdP stub.
#
#   WHAT this recipe owns: the IdP stub (web/tests/journey/idp-stub.mjs,
#   port 9222) + the testorama server built from the CURRENT tree
#   (.journey-viewer/testorama, port 9221, auth=keys, the stub issuer)
#   + the seed (the password user + the OIDC-mapped user, both viewers
#   of the project; one finished testrun with a retry and an
#   attachment). Both servers run in the background with their pids
#   recorded, their streams to the log; every server is stopped by its
#   recorded pid at the end (and by stop-recorded-pid on re-run).
#
#   THE CAPTURE HALF (the UI review's D-1: the change owes its committed
#   capture recipe — A18's evidence pair): `capture-after` shoots the
#   tip's refused-session state (the loop cell's own staged world, 390
#   and 1440, light and dark, axe on each read); `capture-before
#   <clone>` builds the change's base on main IN the given clone (the
#   git-link-evidence-pair precedent: the web build without the install
#   + the binary under the compile slot) and shoots the owner's REAL
#   loop there (a real password login, the base's real mount 401, the
#   bounces through the real IdP stub, the 429 settle — the claim staged
#   as {} per the O-2 ruling, the capture script's one named staging
#   point); `capture-manifest` assembles the committed manifest
#   (web/tests/journey/viewer-cookie-manifest.json: each side's commit,
#   every shot's sha256, the axe reads, the guard and loop facts).
#
# Usage (from the repo root, the binary prebuilt — see the recipe's
# build step below):
#   bash web/tests/journey/viewer-cookie-recipe.sh serve            # boot + seed
#   bash web/tests/journey/viewer-cookie-recipe.sh run              # the cells (extra args reach playwright)
#   bash web/tests/journey/viewer-cookie-recipe.sh stop             # stop both
#   bash web/tests/journey/viewer-cookie-recipe.sh report <run.json> # the cells' outcomes (run reads them itself)
#   `just journey-viewer-cookie` wraps serve, run and stop in ONE take of
#   the compile slot, stopping both servers by their recorded pids on
#   every exit path (openspec fix-viewer-cookie-journey-world; ci.yaml's
#   tier-3 tail runs it on every push to main).
#   VIEWER_COOKIE_PORT=9261 VIEWER_COOKIE_IDP_PORT=9262 \
#     bash web/tests/journey/viewer-cookie-recipe.sh capture-after  # the tip's pair half
#   VIEWER_COOKIE_PORT=9261 VIEWER_COOKIE_IDP_PORT=9262 \
#     VIEWER_COOKIE_BEFORE_PORT=9263 \
#     bash web/tests/journey/viewer-cookie-recipe.sh capture-before <base clone>
#   bash web/tests/journey/viewer-cookie-recipe.sh capture-manifest
# The build step (run once, under the web gate, scripts/compile-slot.sh
#   --web; install left out — the shared-install law; the bundle alone,
#   no type check: the commit is already checked):
#   bash scripts/gen-web-buildinfo.sh && cd web && pnpm exec vite build \
#     && bash scripts/gen-embed.sh && cd .. \
#     && go build -o .journey-viewer/testorama ./cmd/testorama
# The BEFORE side's build (in the base clone, under the web gate):
#   the recipe runs it itself (capture-before builds the clone it is
#   given: web without the install + ./cmd/testorama).
set -euo pipefail
cd "$(cd "$(dirname "$0")" && pwd)/../../.."
ROOT=$(pwd)

PORT=${VIEWER_COOKIE_PORT:-9221}
IDP_PORT=${VIEWER_COOKIE_IDP_PORT:-9222}
BEFORE_PORT=${VIEWER_COOKIE_BEFORE_PORT:-9223}
BASE="http://127.0.0.1:${PORT}"
STATE=.journey-viewer
ADMIN="tor_viewer_cookie_admin_token_0123456789"
LOG=${VIEWER_COOKIE_LOG:-$HOME/.tmp-ci/viewer-cookie-logs/impl}
CAPTURE_LOG=${VIEWER_COOKIE_CAPTURE_LOG:-$HOME/.tmp-ci/viewer-cookie-logs/capture}
mkdir -p "$STATE" "$LOG" "$CAPTURE_LOG"

say() { echo "viewer-cookie-recipe: $*"; }

stop_recorded() { # <pidfile> <what>
  local pf="$1" what="$2"
  if [ -f "$pf" ]; then
    local pid; pid=$(cat "$pf")
    if [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null; then
      kill "$pid" 2>/dev/null || true
      for _ in $(seq 1 40); do kill -0 "$pid" 2>/dev/null || break; sleep 0.25; done
      kill -9 "$pid" 2>/dev/null || true
      say "stopped $what (pid $pid)"
    fi
    rm -f "$pf"
  fi
}

stop_all() {
  stop_recorded "$STATE/idp.pid" "the idp stub"
  stop_recorded "$STATE/serve.pid" "the viewer-cookie server"
  stop_recorded "$CAPTURE_LOG/before-state/serve.pid" "the before server"
}

wait_health() { # <url> <what>
  for _ in $(seq 1 60); do
    curl -sf "$1" >/dev/null 2>&1 && { say "$2 ready"; return 0; }
    sleep 0.25
  done
  echo "$2 never became ready — see $LOG" >&2
  exit 1
}

boot_idp() { # the loopback IdP stub (shared by the tip and the base)
  setsid nohup node web/tests/journey/idp-stub.mjs "$IDP_PORT" \
    > "$LOG/idp-stub.log" 2>&1 < /dev/null & echo $! > "$STATE/idp.pid"
  wait_health "http://127.0.0.1:${IDP_PORT}/.well-known/openid-configuration" "the idp stub"
}

boot_server() { # <bin> <port> <state-dir> <rate-per-min> <log>
  local bin="$1" port="$2" st="$3" rate="$4" slog="$5"
  rm -rf "$st/db" "$st/objects"
  mkdir -p "$st/db" "$st/objects"
  setsid nohup env \
    TESTORAMA_ADDR="127.0.0.1:${port}" \
    TESTORAMA_DB="sqlite://$st/db/testorama.db" \
    TESTORAMA_STORAGE="fs://$st/objects" \
    TESTORAMA_AUTH=keys \
    TESTORAMA_ADMIN_TOKEN="$ADMIN" \
    TESTORAMA_KEY_PEPPER=viewer-cookie-pepper \
    TESTORAMA_IP_RATE_PER_MIN="$rate" \
    TESTORAMA_OIDC_ISSUER_URL="http://127.0.0.1:${IDP_PORT}" \
    TESTORAMA_OIDC_CLIENT_ID=testorama \
    "$bin" serve \
    > "$slog" 2>&1 < /dev/null & echo $! > "$st/serve.pid"
  wait_health "http://127.0.0.1:${port}/healthz" "the viewer-cookie server (${port})"
}

seed_world() { # <base-url> <state-dir> — the world both sides shoot
  local b="$1" st="$2"
  # --- the seed (idempotent; the admin token drives it) ---
  api() { # <method> <path> [data]
    local code
    if [ -n "${3:-}" ]; then
      code=$(curl -s -o "$st/resp.json" -w '%{http_code}' -X "$1" \
        -H "Authorization: Bearer $ADMIN" -H 'Content-Type: application/json' -d "$3" "$b$2")
    else
      code=$(curl -s -o "$st/resp.json" -w '%{http_code}' -X "$1" \
        -H "Authorization: Bearer $ADMIN" "$b$2")
    fi
    echo "$code"
  }
  PROJECT=demo
  if [ "$(api POST /api/v1/projects "{\"id\":\"$PROJECT\",\"name\":\"Demo\"}")" = 201 ] \
    || [ "$(api GET "/api/v1/projects/$PROJECT")" = 200 ]; then
    say "project $PROJECT present"
  fi
  mk_user() { # <login> <password> <email?>
    local body
    body="{\"login\":\"$1\",\"password\":\"$2\",\"display_name\":\"$1\""
    if [ -n "${3:-}" ]; then body="$body,\"email\":\"$3\""; fi
    body="$body}"
    local code; code=$(api POST /api/v1/admin/users "$body")
    say "user $1 → $code"
  }
  mk_user "cookie.owner" "correct-horse-1" "alice@example.com"
  # both lanes read the project: the password user's role + the
  # OIDC-mapped user's role (the same account here — the owner's cell
  # walks password and OIDC as the SAME mapped user, the honest SSO
  # shape)
  api PUT "/api/v1/admin/users/$(python3 -c "
import json
d = json.load(open('$st/resp.json'))
print((d.get('data') or d)['id'])" 2>/dev/null || echo MISSING)/roles/$PROJECT" \
    '{"role":"developer"}' >/dev/null || true
  # a second user for the password lane (fresh, role granted below)
  mk_user "cookie.browser" "correct-horse-1"
  UID2=$(python3 -c "
import json
d = json.load(open('$st/resp.json'))
print((d.get('data') or d)['id'])")
  api PUT "/api/v1/admin/users/$UID2/roles/$PROJECT" '{"role":"developer"}' >/dev/null
  # the run: one finished testrun with a passed result, a failed retry
  # and a real PNG attachment (the report tree has data paths + an
  # attachment by hash to open with ONLY the cookie)
  if ! curl -sf -H "Authorization: Bearer $ADMIN" "$b/api/v1/projects/$PROJECT/testruns?limit=50" \
    | grep -q cookie-journey; then
    RID=$(api POST "/api/v1/projects/$PROJECT/testruns" \
      '{"external_ref":"cookie-journey","title":"Cookie journey run"}' \
      | cat >/dev/null; python3 -c "
import json
try:
    d = json.load(open('$st/resp.json'))
    print((d.get('data') or d)['id'])
except Exception:
    print('')")
    say "run $RID seeded"
    tmp=$(mktemp -d)
    python3 - "$tmp/screenshot.png" <<'PY'
import random, struct, sys, zlib
rng = random.Random(42)
W = H = 64
out = sys.argv[1]
def chunk(t, d):
    c = struct.pack('>I', len(d)) + t + d
    return c + struct.pack('>I', zlib.crc32(c) & 0xffffffff)
raw = b''
for y in range(H):
    raw += b'\x00' + bytes(rng.randrange(256) for _ in range(3 * W))
png = b'\x89PNG\r\n\x1a\n' + chunk(b'IHDR', struct.pack('>IIBBBBB', W, H, 8, 2, 0, 0, 0)) \
    + chunk(b'IDAT', zlib.compress(raw, 9)) + chunk(b'IEND', b'')
open(out, 'wb').write(png)
PY
    cat > "$tmp/r1.json" <<'EOF'
{"uuid":"cookie-journey-1","name":"login","fullName":"auth.login","status":"passed","stage":"finished","start":1000,"stop":2000}
EOF
    cat > "$tmp/r2.json" <<'EOF'
{"uuid":"cookie-journey-2","name":"login retry","fullName":"auth.login","status":"failed","stage":"finished","start":3000,"stop":3600,
 "message":"the retry the fixture pins","retry":true,
 "attachments":[{"name":"screenshot.png","source":"screenshot.png","type":"image/png"}]}
EOF
    curl -s -o "$st/resp.json" -H "Authorization: Bearer $ADMIN" \
      -F "r1=@$tmp/r1.json;filename=01-login-result.json;type=application/json" \
      -F "r2=@$tmp/r2.json;filename=02-login-retry-result.json;type=application/json" \
      -F "shot=@$tmp/screenshot.png;filename=screenshot.png;type=image/png" \
      "$b/api/v1/projects/$PROJECT/testruns/$RID/results" >/dev/null
    curl -s -o /dev/null -X POST -H "Authorization: Bearer $ADMIN" -H 'Content-Type: application/json' \
      -d '{"finish_reason":"explicit"}' "$b/api/v1/projects/$PROJECT/testruns/$RID/finish"
    rm -rf "$tmp"
    say "run finished + attachment seeded"
  else
    say "run already seeded"
  fi
  # THE WORLD'S FACTS for the cells (the recipe states its world — the
  # storedZip precedent): the run id, the attachment hash, a result id
  python3 - "$st/db/testorama.db" "$st/world.json" <<'PY'
import json, sqlite3, sys
db, out = sys.argv[1], sys.argv[2]
c = sqlite3.connect(db)
run = c.execute(
    "SELECT id FROM testruns WHERE external_ref = 'cookie-journey'").fetchone()[0]
h = c.execute(
    "SELECT hash FROM attachments WHERE testrun_id = ? LIMIT 1", (run,)).fetchone()
r = c.execute(
    "SELECT id FROM test_results WHERE testrun_id = ? AND is_latest = 1 "
    "ORDER BY seq LIMIT 1", (run,)).fetchone()
json.dump({"run": run, "hash": h[0] if h else "", "result": r[0] if r else ""},
          open(out, "w"), indent=1)
print("world: run %s (attachment %s, result %s)" % (run, bool(h), bool(r)))
PY
}

capture_run() { # <side> <base> <world> <commit> — the capture script + the shas
  local sd="$1" b="$2" w="$3" commit="$4"
  local wabs
  wabs="$(cd "$(dirname "$w")" 2>/dev/null && pwd)/$(basename "$w")"
  [ -f "$wabs" ] || { echo "world $wabs missing — run serve first" >&2; exit 2; }
  local side_log="$CAPTURE_LOG/$sd.log"
  mkdir -p "$CAPTURE_LOG/$sd"
  {
    echo "== capture $sd $(date -u +%FT%TZ)"
    echo "commit: $commit"
  } >> "$side_log"
  ( cd web && TOR_CAPTURE_SIDE="$sd" TOR_JOURNEY_BASE="$b" \
      OUT_DIR="$CAPTURE_LOG/$sd" FACTS_FILE="$CAPTURE_LOG/$sd-facts.json" \
      WORLD="$wabs" CAPTURE_COMMIT="$commit" \
      node tests/journey/viewer-cookie-capture.mjs ) 2>&1 | tee -a "$side_log"
  for shot in "$CAPTURE_LOG/$sd"/*.png; do
    [ -f "$shot" ] || continue
    sha256sum "$shot" | tee -a "$side_log"
  done
}

case "${1:-serve}" in
stop)
  stop_all
  exit 0
  ;;
serve)
  if [ ! -x "$STATE/testorama" ]; then
    echo "no $STATE/testorama — build it first (the recipe header's build step)" >&2
    exit 2
  fi
  # a FRESH scratch state per serve (the journey recipe's own law:
  # never the demo's 8670, never shared state)
  stop_all
  boot_idp
  boot_server "$STATE/testorama" "$PORT" "$STATE" -1 "$LOG/viewer-cookie-serve.log"
  seed_world "$BASE" "$STATE"
  say "world ready: $BASE (admin bearer; idp http://127.0.0.1:$IDP_PORT)"
  ;;
run)
  # the journey cells, ONE worker, the shared node_modules (no install);
  # extra arguments reach playwright (${@:2}). The JSON reporter rides
  # along (list for the reader, its file under the state dir) and the
  # outcomes are READ BACK (report, below): a cell that did not PASS is a
  # red here, a SKIP included — the world is this recipe's own, so a skip
  # under it means serve did not state it (under the seeded gate the skip
  # is the guard's business, viewerCookieWorld.ts). Playwright's exit code
  # is kept, never swallowed by the read-back; the read-back's own verdict
  # fails the phase too.
  cd web
  rc=0
  PLAYWRIGHT_JSON_OUTPUT_NAME="$ROOT/$STATE/run.json" \
    TOR_JOURNEY_BASE="$BASE" TESTORAMA_WEB_WORKERS=4 \
    pnpm exec playwright test -c tests/journey/playwright.config.ts \
      --reporter=list,json \
      tests/journey/viewerCookie.e2e.ts tests/journey/viewerCookieLoop.e2e.ts "${@:2}" || rc=$?
  bash "$ROOT/web/tests/journey/viewer-cookie-recipe.sh" report "$ROOT/$STATE/run.json" || rc=1
  exit "$rc"
  ;;
report)
  # <run.json> — each cell's outcome from the JSON reporter, one line per
  # cell (a skip's reason included): exit 0 only when every cell passed and
  # at least one ran
  [ -n "${2:-}" ] || { echo "usage: $0 report <run.json>" >&2; exit 2; }
  python3 - "$2" <<'PY'
import json, sys
path = sys.argv[1]
try:
    with open(path) as f:
        data = json.load(f)
except Exception as e:
    sys.exit(f"viewer-cookie-recipe: the JSON report {path} could not be read: {e}")
rows = []
def walk(suite):
    for nested in suite.get("suites", []):
        walk(nested)
    for spec in suite.get("specs", []):
        for t in spec.get("tests", []):
            rows.append((spec, t))
for s in data.get("suites", []):
    walk(s)
counts = {"passed": 0, "skipped": 0, "failed": 0}
# Playwright's JSON words a test's verdict `expected` (passed), `skipped`,
# `unexpected` (failed) or `flaky`; flaky is a red here (retries: 0)
VERDICT = {"expected": "passed", "skipped": "skipped"}
for spec, t in rows:
    status = t.get("status", "?")
    verdict = VERDICT.get(status, "failed")
    counts[verdict] += 1
    where = f"{spec.get('file', '?')}:{spec.get('line', '?')}"
    results = t.get("results", [])
    secs = (results[-1].get("duration") or 0) / 1000.0 if results else 0.0
    line = f"viewer-cookie-recipe: {verdict.upper():7} {spec.get('title', '?')} ({where}, {secs:.1f}s)"
    if status != "expected":
        line += f" [playwright: {status}]"
    notes = [a.get("description", "") for a in t.get("annotations", []) if a.get("type") == "skip"]
    for r in results:
        notes += [a.get("description", "") for a in r.get("annotations", []) if a.get("type") == "skip"]
    # the skip's annotation rides the test AND its result: one hearing
    notes = list(dict.fromkeys(n for n in notes if n))
    if status == "skipped":
        line += " — " + ("; ".join(notes) or "no reason stated")
    if verdict == "failed":
        errs = [e.get("message", "") for r in results for e in r.get("errors", [])]
        if errs:
            line += "\n  " + errs[0].strip().splitlines()[0][:200]
    print(line)
print(f"viewer-cookie-recipe: {len(rows)} cell(s): {counts['passed']} passed, "
      f"{counts['skipped']} skipped, {counts['failed']} failed")
if not rows or counts["skipped"] or counts["failed"]:
    why = ("no cell ran" if not rows else
           "a cell skipped: the world is this recipe's own — serve did not state it" if counts["skipped"] else "")
    sys.exit(f"viewer-cookie-recipe: RED — every cell must pass here ({why})")
PY
  ;;
capture-after)
  # the tip's pair half: the staged refusing-mount world (the loop
  # cell's own fixture), landed through the provider's return
  if [ ! -x "$STATE/testorama" ]; then
    echo "no $STATE/testorama — build it first (the recipe header's build step)" >&2
    exit 2
  fi
  curl -sf "$BASE/healthz" >/dev/null 2>&1 \
    || { stop_recorded "$STATE/idp.pid" "the idp stub"; boot_idp; \
         boot_server "$STATE/testorama" "$PORT" "$STATE" -1 "$LOG/viewer-cookie-serve.log"; \
         seed_world "$BASE" "$STATE"; }
  capture_run after "$BASE" "$STATE/world.json" "$(git rev-parse HEAD)"
  ;;
capture-before)
  # the base's pair half: build the given clone (the change's base on
  # main), serve it, shoot the owner's REAL loop there, stop it
  CLONE="${2:-}"
  [ -n "$CLONE" ] && [ -d "$CLONE" ] || { echo "usage: $0 capture-before <base clone>" >&2; exit 2; }
  [ -d "$CLONE/web/node_modules" ] || [ -L "$CLONE/web/node_modules" ] \
    || { echo "$CLONE/web/node_modules missing — symlink it (never an install)" >&2; exit 2; }
  stop_recorded "$CAPTURE_LOG/before-state/serve.pid" "the before server"
  mkdir -p "$CAPTURE_LOG/before-state"
  # the build IN the clone (the git-link-evidence-pair precedent): the
  # web build without the install + the binary, ONE take under the web
  # gate (openspec improve-build-time, R3). The slot script is THIS
  # tree's ($ROOT), not the clone's, whose own may predate --web and
  # refuse it; the slot files live in the justfile's TMPDIR. The bundle
  # alone, NO type check (openspec fix-micro-2026-12-26-type-check-once);
  # `vite build` by its own name: the before clone may predate
  # `build:bundle`.
  ( cd "$CLONE" && TMPDIR="${TMPDIR:-$HOME/.tmp-ci}" bash "$ROOT/scripts/compile-slot.sh" --web bash -c "
    set -e
    bash scripts/gen-web-buildinfo.sh
    cd web && pnpm exec vite build && bash scripts/gen-embed.sh
    cd ..
    go build -trimpath -o '$CAPTURE_LOG/before-state/testorama' ./cmd/testorama
  " ) 2>&1 | tee "$CAPTURE_LOG/before-build.log"
  [ -x "$CAPTURE_LOG/before-state/testorama" ] || { echo "the before binary did not build" >&2; exit 2; }
  # the idp stub shared with the tip side (booted fresh if down)
  curl -sf "http://127.0.0.1:${IDP_PORT}/.well-known/openid-configuration" >/dev/null 2>&1 \
    || boot_idp
  # the rate cap ON (the owner's loop must run into the login limiter's
  # 429 — the world the owner reported; the tip side keeps -1)
  boot_server "$CAPTURE_LOG/before-state/testorama" "$BEFORE_PORT" \
    "$CAPTURE_LOG/before-state" 60 "$CAPTURE_LOG/before-serve.log"
  seed_world "http://127.0.0.1:${BEFORE_PORT}" "$CAPTURE_LOG/before-state"
  capture_run before "http://127.0.0.1:${BEFORE_PORT}" \
    "$CAPTURE_LOG/before-state/world.json" "$(git -C "$CLONE" rev-parse HEAD)"
  stop_recorded "$CAPTURE_LOG/before-state/serve.pid" "the before server"
  ;;
capture-manifest)
  # the committed manifest (the docs-site manifest precedent's shape):
  # each side's commit, every shot's sha256, the axe reads, the guard
  # and loop facts — assembled from the two sides' facts
  python3 - "$CAPTURE_LOG" web/tests/journey/viewer-cookie-manifest.json <<'PY'
import json, hashlib, os, sys
cap, out = sys.argv[1], sys.argv[2]
manifest = {"schema": 1, "change": "fix-report-viewer-session-cookie"}
sides = {}
for side in ("after", "before"):
    facts = json.load(open(os.path.join(cap, f"{side}-facts.json")))
    shots = {}
    d = os.path.join(cap, side)
    for name in sorted(facts.get("shots", [])):
        h = hashlib.sha256(open(os.path.join(d, name), "rb").read()).hexdigest()
        shots[name] = h
    sides[side] = {
        "capturedAt": facts.get("capturedAt"),
        "base": facts.get("base"),
        "commit": facts.get("commit"),
        "shots": shots,
        "axe": facts.get("axe", {}),
        "axeNote": (
            "axe reads the AFTER's four reads (the refused-session state, the "
            "UI surface this change owns); the BEFORE's settle is the server's "
            "raw 429 JSON document, not a Testorama UI surface — the UI "
            "review's own model"
        ) if side == "before" else "axe on each of the four reads, the state included: zero violations owed",
        "facts": {k: v for k, v in facts.items()
                  if k in ("guard", "loops", "side", "run")},
    }
manifest["sides"] = sides
json.dump(manifest, open(out, "w"), indent=2)
print("manifest →", out, "(after %d shots, before %d shots)" % (
    len(sides["after"]["shots"]), len(sides["before"]["shots"])))
PY
  ;;
*)
  echo "usage: $0 serve|run|stop|report <run.json>|capture-after|capture-before <clone>|capture-manifest" >&2
  exit 2
  ;;
esac
