#!/usr/bin/env bash
# viewer-cookie-recipe.sh — the HAND-RUN journey recipe for the
# fix-report-viewer-session-cookie cells (the brief's "where its seeded
# recipe refuses your clone, by the lane's hand-run recipe"):
#
#   WHY the seeded recipe (just journey / dev web journey) refuses this
#   clone: (1) the journey recipe runs `pnpm install --frozen-lockfile`
#   and its _web-guard-modules guard REFUSES the symlinked
#   web/node_modules this lane shares (the shared-install law), and (2)
#   the seeded journey server is auth=none with no issuer — the owner's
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
# Usage (from the repo root, the binary prebuilt — see the recipe's
# build step below):
#   bash web/tests/journey/viewer-cookie-recipe.sh serve   # boot + seed
#   bash web/tests/journey/viewer-cookie-recipe.sh run      # the cells
#   bash web/tests/journey/viewer-cookie-recipe.sh stop     # stop both
# The build step (run once, under the compile slot, install left out —
# the shared-install law):
#   bash scripts/gen-web-buildinfo.sh && cd web && pnpm run build \
#     && bash scripts/gen-embed.sh && cd .. \
#     && go build -o .journey-viewer/testorama ./cmd/testorama
set -euo pipefail
cd "$(cd "$(dirname "$0")" && pwd)/../../.."

PORT=9221
IDP_PORT=9222
BASE="http://127.0.0.1:${PORT}"
STATE=.journey-viewer
ADMIN="tor_viewer_cookie_admin_token_0123456789"
LOG=${VIEWER_COOKIE_LOG:-$HOME/.tmp-ci/viewer-cookie-logs/impl}
mkdir -p "$STATE" "$LOG"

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
}

wait_health() { # <url> <what>
  for _ in $(seq 1 60); do
    curl -sf "$1" >/dev/null 2>&1 && { say "$2 ready"; return 0; }
    sleep 0.25
  done
  echo "$2 never became ready — see $LOG" >&2
  exit 1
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
  rm -rf "$STATE/db" "$STATE/objects"
  mkdir -p "$STATE/db" "$STATE/objects"
  setsid nohup node web/tests/journey/idp-stub.mjs "$IDP_PORT" \
    > "$LOG/idp-stub.log" 2>&1 < /dev/null & echo $! > "$STATE/idp.pid"
  wait_health "http://127.0.0.1:${IDP_PORT}/.well-known/openid-configuration" "the idp stub"
  setsid nohup env \
    TESTORAMA_ADDR="127.0.0.1:${PORT}" \
    TESTORAMA_DB="sqlite://$STATE/db/testorama.db" \
    TESTORAMA_STORAGE="fs://$STATE/objects" \
    TESTORAMA_AUTH=keys \
    TESTORAMA_ADMIN_TOKEN="$ADMIN" \
    TESTORAMA_KEY_PEPPER=viewer-cookie-pepper \
    TESTORAMA_IP_RATE_PER_MIN=-1 \
    TESTORAMA_OIDC_ISSUER_URL="http://127.0.0.1:${IDP_PORT}" \
    TESTORAMA_OIDC_CLIENT_ID=testorama \
    "$STATE/testorama" serve \
    > "$LOG/viewer-cookie-serve.log" 2>&1 < /dev/null & echo $! > "$STATE/serve.pid"
  wait_health "$BASE/healthz" "the viewer-cookie server"
  # --- the seed (idempotent; the admin token drives it) ---
  api() { # <method> <path> [data]
    local code
    if [ -n "${3:-}" ]; then
      code=$(curl -s -o "$STATE/resp.json" -w '%{http_code}' -X "$1" \
        -H "Authorization: Bearer $ADMIN" -H 'Content-Type: application/json' -d "$3" "$BASE$2")
    else
      code=$(curl -s -o "$STATE/resp.json" -w '%{http_code}' -X "$1" \
        -H "Authorization: Bearer $ADMIN" "$BASE$2")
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
d = json.load(open('$STATE/resp.json'))
print((d.get('data') or d)['id'])" 2>/dev/null || echo MISSING)/roles/$PROJECT" \
    '{"role":"developer"}' >/dev/null || true
  # a second user for the password lane (fresh, role granted below)
  mk_user "cookie.browser" "correct-horse-1"
  UID2=$(python3 -c "
import json
d = json.load(open('$STATE/resp.json'))
print((d.get('data') or d)['id'])")
  api PUT "/api/v1/admin/users/$UID2/roles/$PROJECT" '{"role":"developer"}' >/dev/null
  # the run: one finished testrun with a passed result, a failed retry
  # and a real PNG attachment (the report tree has data paths + an
  # attachment by hash to open with ONLY the cookie)
  if ! curl -sf -H "Authorization: Bearer $ADMIN" "$BASE/api/v1/projects/$PROJECT/testruns?limit=50" \
    | grep -q cookie-journey; then
    RID=$(api POST "/api/v1/projects/$PROJECT/testruns" \
      '{"external_ref":"cookie-journey","title":"Cookie journey run"}' \
      | cat >/dev/null; python3 -c "
import json
try:
    d = json.load(open('$STATE/resp.json'))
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
    curl -s -o "$STATE/resp.json" -H "Authorization: Bearer $ADMIN" \
      -F "r1=@$tmp/r1.json;filename=01-login-result.json;type=application/json" \
      -F "r2=@$tmp/r2.json;filename=02-login-retry-result.json;type=application/json" \
      -F "shot=@$tmp/screenshot.png;filename=screenshot.png;type=image/png" \
      "$BASE/api/v1/projects/$PROJECT/testruns/$RID/results" >/dev/null
    curl -s -o /dev/null -X POST -H "Authorization: Bearer $ADMIN" -H 'Content-Type: application/json' \
      -d '{"finish_reason":"explicit"}' "$BASE/api/v1/projects/$PROJECT/testruns/$RID/finish"
    rm -rf "$tmp"
    say "run finished + attachment seeded"
  else
    say "run already seeded"
  fi
  # THE WORLD'S FACTS for the cells (the recipe states its world — the
  # storedZip precedent): the run id, the attachment hash, a result id
  python3 - "$STATE/db/testorama.db" "$STATE/world.json" <<'PY'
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
  say "world ready: $BASE (admin bearer; idp http://127.0.0.1:$IDP_PORT)"
  ;;
run)
  # the journey cells, ONE worker, the shared node_modules (no install)
  cd web
  TOR_JOURNEY_BASE="$BASE" TESTORAMA_WEB_WORKERS=4 \
    pnpm exec playwright test -c tests/journey/playwright.config.ts \
    tests/journey/viewerCookie.e2e.ts tests/journey/viewerCookieLoop.e2e.ts
  ;;
*)
  echo "usage: $0 serve|run|stop" >&2
  exit 2
  ;;
esac
