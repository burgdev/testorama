#!/usr/bin/env bash
# scripts/ci/e2e-pg-s3.sh — Postgres (C collation) + S3 (Garage, path style)
# end to end against the built binary (openspec add-ci-pg-s3-e2e, design 3;
# the alpha.3 report's item 3). THE PIN OF THE JOB ITSELF: against a tree
# carrying the two P0 defects it fails on the project list's 500 (S8) and on
# the upload's `http: panic serving` (S5, S9); against the cured tree it is
# green end to end. ci.yaml's `e2e-pg-s3` job runs it after `go build`.
#
# THE SHAPE (design R1-R9): the script OWNS its two containers on its own
# network and port band (8951 Postgres, 8952 S3, 8953 the server — the
# brief's 8951-8959), every credential is GENERATED PER RUN (R9: the RPC
# secret 32 random bytes hex-encoded, the admin token, the key pepper; the
# S3 key is Garage's own CLI's), the Garage configuration is written from a
# heredoc into the work directory and mounted read-only — nothing secret is
# committed, and the log carries identifiers and lengths alone. The server
# is started the way scripts/stress-run.sh starts a command (job control:
# the shell hands back the group's leader, where `setsid` would fork and
# hand back a pid that exits at once), its pid recorded, its executable and
# its listener checked against that pid, and stopped by that recorded pid
# (scripts/stop-recorded-pid.sh). Every step prints one line
# `e2e-pg-s3: <step>: <fact>`; a failed assertion prints the fact and exits
# non-zero; the trap removes what the script started, on every exit path.
#
# Usage: E2E_BIN=<testorama> bash scripts/ci/e2e-pg-s3.sh
#   E2E_BIN          the binary under test (required)
#   E2E_REPO         the checkout (default: the script's own repository)
#   E2E_WORK         the work directory (default: ${TMPDIR:-${RUNNER_TEMP:-/tmp}}/e2e-pg-s3,
#                    the runner's RUNNER_TEMP or a set TMPDIR — never a
#                    dot-directory, so upload-artifact needs no hidden files)
#   E2E_PORT_PG/S3/API  the port band (default 8951/8952/8953), each asserted free first
set -euo pipefail

# ── the pinned images (design R2: tag AND digest; a bump is a deliberate edit) ──
POSTGRES_IMAGE='postgres:17-alpine@sha256:84962f84a57fd2e6333de040999ad81cb6497e10bbf428579955fec06c5db325'
GARAGE_IMAGE='dxflrs/garage:v2.6.0@sha256:4b5a318fc9fe2fbec5d3af590eeafe05d83492e6411266fa0b9e215c20264013'
# Postgres 17.12 with these initdb args reads datcollate=C datctype=C encoding=UTF8 (design 1.3).
POSTGRES_INITDB_ARGS='--locale=C --encoding=UTF8'

NET=testorama-e2e
PGC=testorama-e2e-pg
S3C=testorama-e2e-s3
PG_USER=testorama PG_PASS=testorama PG_DB=testorama

REPO=${E2E_REPO:-$(cd "$(dirname "$0")/../.." && pwd)}
BIN=${E2E_BIN:?set E2E_BIN to the testorama binary under test}
BIN=$(readlink -f "$BIN")
[ -x "$BIN" ] || { echo "e2e-pg-s3: FAIL: E2E_BIN '$BIN' is not an executable" >&2; exit 2; }
PORT_PG=${E2E_PORT_PG:-8951} PORT_S3=${E2E_PORT_S3:-8952} PORT_API=${E2E_PORT_API:-8953}
WORK=${E2E_WORK:-${TMPDIR:-${RUNNER_TEMP:-/tmp}}/e2e-pg-s3}
BASE="http://127.0.0.1:$PORT_API"
S3_URL="http://127.0.0.1:$PORT_S3"

step() { printf 'e2e-pg-s3: %s: %s\n' "$1" "$2"; }
# die: an infrastructure fact no later step can build on — print it, stop.
# fail: an assertion of the product — print it, record it, let the later
# steps run so ONE run reports every defect (the pin of the job reads both
# P0 defects in one log); the exit is non-zero if anything failed.
die()  { printf 'e2e-pg-s3: FAIL: %s\n' "$*" >&2; exit 1; }
FAILS=0
fail() { FAILS=$((FAILS + 1)); printf 'e2e-pg-s3: FAIL(%d): %s\n' "$FAILS" "$*" >&2; }
# poll SECONDS CMD... — true once CMD succeeds inside the bound, else dies naming it.
poll() {
	local secs=$1; shift
	local deadline=$((SECONDS + secs)) n=0
	until "$@" >/dev/null 2>&1; do
		n=$((n + 1))
		[ "$SECONDS" -lt "$deadline" ] || die "timeout after ${secs}s waiting for: $*"
		sleep 1
	done
}
hex() { od -An -v -tx1 -N"$1" /dev/urandom | tr -d ' \n'; } # N random bytes, hex-encoded
http() { curl -sS -o "$WORK/resp" -w '%{http_code}' "$@"; }   # status; the body in $WORK/resp
api() { http -H "Authorization: Bearer $1" "${@:2}"; }          # api TOKEN CURL-ARGS...

serve_pid=''; started_pg=0; started_s3=0; net_created=0
cleanup() {
	local rc=$?
	trap - EXIT
	if [ -n "$serve_pid" ]; then
		if [ -d "/proc/$serve_pid" ]; then
			bash "$REPO/scripts/stop-recorded-pid.sh" --pid "$serve_pid" "$BIN" serve >&2 || true
		fi
		if [ -d "/proc/$serve_pid" ] && [ "$(awk '/^State:/{print $2}' "/proc/$serve_pid/status" 2>/dev/null)" != "Z" ]; then
			step S10 "WARN: serve pid $serve_pid still alive after the stop script"
		else
			step S10 "serve pid $serve_pid stopped"
		fi
	fi
	[ "$started_s3" = 1 ] && { docker rm -f "$S3C" >/dev/null 2>&1 && step S10 "removed $S3C" || step S10 "WARN: $S3C not removed"; }
	[ "$started_pg" = 1 ] && { docker rm -f "$PGC" >/dev/null 2>&1 && step S10 "removed $PGC" || step S10 "WARN: $PGC not removed"; }
	[ "$net_created" = 1 ] && { docker network rm "$NET" >/dev/null 2>&1 && step S10 "removed network $NET" || step S10 "WARN: network $NET not removed"; }
	rm -f "$WORK/garage.toml" "$WORK/.creds" 2>/dev/null || true
	step S10 "credentials removed; the run's logs stay in $WORK"
	exit "$rc"
}
trap cleanup EXIT

# ── S0 PREFLIGHT ────────────────────────────────────────────────────────────────
docker info >/dev/null 2>&1 || die "docker info: no usable daemon"
for t in curl jq zip sha256sum ss od; do command -v "$t" >/dev/null 2>&1 || die "tool missing: $t"; done
for p in "$PORT_PG" "$PORT_S3" "$PORT_API"; do
	# a connect that succeeds means a listener: the port is taken (design 1.5: never talk to a stray)
	if (exec 3<>"/dev/tcp/127.0.0.1/$p") 2>/dev/null; then exec 3>&- 3<&-; die "port $p already has a listener"; fi
done
rm -rf "$WORK"; mkdir -p "$WORK/tus" "$WORK/in/junit" "$WORK/in/allure-tus"
ADMIN_TOKEN="e2e-$(hex 16)"; KEY_PEPPER="e2e-$(hex 16)"; RPC_SECRET="$(hex 32)"
[ "${#RPC_SECRET}" = 64 ] || die "rpc secret length ${#RPC_SECRET}, want 64 hex characters"
step S0 "ports $PORT_PG $PORT_S3 $PORT_API free; admin token ${#ADMIN_TOKEN} bytes, pepper ${#KEY_PEPPER} bytes, rpc secret ${#RPC_SECRET} hex characters (generated per run)"

# ── S1 POSTGRES, the C collation ────────────────────────────────────────────────
docker network create "$NET" >/dev/null && net_created=1 || die "network create"
docker run -d --name "$PGC" --network "$NET" -p "127.0.0.1:$PORT_PG:5432" \
	-e POSTGRES_USER="$PG_USER" -e POSTGRES_PASSWORD="$PG_PASS" -e POSTGRES_DB="$PG_DB" \
	-e "POSTGRES_INITDB_ARGS=$POSTGRES_INITDB_ARGS" "$POSTGRES_IMAGE" >/dev/null && started_pg=1 || die "postgres run"
step S1 "postgres container $PGC started (postgres:17-alpine, $POSTGRES_INITDB_ARGS); waiting for it over TCP"
# Over TCP, not pg_isready: the image's initdb runs a temporary socket-only
# server that pg_isready answers before the real one restarts.
poll 120 docker exec "$PGC" psql -h 127.0.0.1 -U "$PG_USER" -d "$PG_DB" -Atc 'select 1'
coll=$(docker exec "$PGC" psql -h 127.0.0.1 -U "$PG_USER" -d "$PG_DB" -Atc "select datcollate||'|'||datctype||'|'||pg_encoding_to_char(encoding) from pg_database where datname=current_database()")
[ "$coll" = 'C|C|UTF8' ] || die "postgres came up with '$coll', want C|C|UTF8 (the collation is the point)"
step S1 "postgres ready: collation $coll"

# ── S2 GARAGE, path style, its configuration written per run ────────────────────
cat >"$WORK/garage.toml" <<EOF
replication_factor = 1
consistency_mode = "consistent"
metadata_dir = "/var/lib/garage/meta"
data_dir = "/var/lib/garage/data"
db_engine = "sqlite"
rpc_bind_addr = "[::]:3901"
rpc_public_addr = "127.0.0.1:3901"
rpc_secret = "$RPC_SECRET"
[s3_api]
s3_region = "garage"
api_bind_addr = "[::]:3900"
[s3_web]
bind_addr = "[::]:3902"
index = "index.html"
EOF
chmod 600 "$WORK/garage.toml"
docker run -d --name "$S3C" --network "$NET" -p "127.0.0.1:$PORT_S3:3900" \
	-v "$WORK/garage.toml:/etc/garage.toml:ro" "$GARAGE_IMAGE" >/dev/null && started_s3=1 || die "garage run"
step S2 "garage container $S3C started (dxflrs/garage:v2.6.0, config written per run); waiting for its S3 API"
poll 120 bash -c "[ \"\$(curl -s -o /dev/null -w '%{http_code}' '$S3_URL/')\" = 403 ]"
garage() { docker exec "$S3C" /garage "$@" >"$WORK/garage.out" 2>"$WORK/garage.err" || { cat "$WORK/garage.err" >&2; die "garage $*: exit $?"; }; }
# The layout first: until it is applied, every admin operation — key
# creation included — answers `Layout not ready`.
poll 60 bash -c "docker exec '$S3C' /garage status 2>/dev/null | grep -qE '^[0-9a-f]{16}'"   # the admin API answers a moment after the S3 port
node=$(docker exec "$S3C" /garage status 2>/dev/null | grep -oE '^[0-9a-f]{16}' | head -1)
[ -n "$node" ] || die "garage status: no node id"
garage layout assign -z dc1 -c 1G "$node"
garage layout apply --version 1
garage key create testorama-ci
S3_KEY_ID=$(sed -n 's/^Key ID: *//p' "$WORK/garage.out" | tr -d '[:space:]')
S3_SECRET=$(sed -n 's/^Secret key: *//p' "$WORK/garage.out" | tr -d '[:space:]')
[ -n "$S3_KEY_ID" ] && [ -n "$S3_SECRET" ] || die "garage key create: the table's fields are empty"
garage bucket create testorama
garage bucket allow testorama --key "$S3_KEY_ID" --read --write --owner
step S2 "garage ready: layout applied on node $node, key $S3_KEY_ID (secret ${#S3_SECRET} bytes), bucket testorama allowed read-write-owner"

# ── S3 SERVE: the report's environment ──────────────────────────────────────────
export TESTORAMA_ADDR="127.0.0.1:$PORT_API" TESTORAMA_BASE_URL="$BASE" TESTORAMA_AUTH=keys
export TESTORAMA_DB="postgresql://$PG_USER:$PG_PASS@127.0.0.1:$PORT_PG/$PG_DB?sslmode=disable"
export TESTORAMA_STORAGE="s3://testorama?region=garage&endpoint=$S3_URL&pathstyle=1"
export TESTORAMA_TUS_STAGING_DIR="$WORK/tus" TESTORAMA_AUTO_CREATE_PROJECTS=false
export TESTORAMA_ADMIN_TOKEN="$ADMIN_TOKEN" TESTORAMA_KEY_PEPPER="$KEY_PEPPER"
export AWS_ACCESS_KEY_ID="$S3_KEY_ID" AWS_SECRET_ACCESS_KEY="$S3_SECRET"
: >"$WORK/server.log"
cd "$WORK"
set -m
"$BIN" serve >"$WORK/server.log" 2>&1 </dev/null &
serve_pid=$!
set +m
sleep 0.5
[ "$(readlink "/proc/$serve_pid/exe" 2>/dev/null)" = "$BIN" ] || die "serve pid $serve_pid is not $BIN (readlink: $(readlink "/proc/$serve_pid/exe" 2>/dev/null || echo gone)); log: $(head -c 400 "$WORK/server.log")"
poll 30 bash -c "ss -ltnp 2>/dev/null | grep -F '127.0.0.1:$PORT_API ' | grep -qF 'pid=$serve_pid,'"
step S3 "serve pid $serve_pid owns 127.0.0.1:$PORT_API (db=postgresql storage=s3 auth=keys); waiting for /readyz"
poll 120 bash -c "[ \"\$(curl -s -o /dev/null -w '%{http_code}' '$BASE/readyz')\" = 200 ]"
# The banner: `testorama: serving on <url> (<fields>)`. The address is the first
# token after `serving on`, as the e2e reader serveBannerURL reads it; the
# fields are space-separated and may carry more after auth=keys (the cured
# tree prints base_url=…), so the match never names a closing parenthesis.
banner=$(grep -m1 'serving on ' "$WORK/server.log" | sed 's/\x1b\[[0-9;]*m//g' || true)
[ -n "$banner" ] || die "the banner is missing from the server log: $(head -c 400 "$WORK/server.log")"
addr=${banner#*serving on }; addr=${addr%% *}
[ "$addr" = "http://127.0.0.1:$PORT_API" ] || die "the banner names $addr, want http://127.0.0.1:$PORT_API"
fields=${banner#*(}; fields=${fields%)}
grep -qE 'db=postgresql storage=s3 auth=keys( |$)' <<<"$fields" || die "the banner's fields are '$fields', want db=postgresql storage=s3 auth=keys"
grep -q 'resumable uploads disabled' "$WORK/server.log" && die "tus plane disabled: $(grep -m1 'tus:' "$WORK/server.log")"
grep -q 'staging in the OS temp dir' "$WORK/server.log" && die "tus staging fell back to the OS temp dir"
step S3 "ready; the banner read: $addr ($fields); the tus plane live in $WORK/tus"

# ── S4 ADMIN: a user, a project, the write-only key, the UI's own key ────────────
adm() { api "$ADMIN_TOKEN" -H 'Content-Type: application/json' "$@"; }
c=$(adm -X POST --data "{\"login\":\"ci-e2e\",\"display_name\":\"CI e2e\",\"email\":\"ci-e2e@example.test\",\"password\":\"$(hex 12)-aA1!\"}" "$BASE/api/v1/admin/users"); [ "$c" = 201 ] || die "user create: http $c $(head -c 300 "$WORK/resp")"
c=$(adm -X POST --data '{"name":"ci e2e"}' "$BASE/api/v1/projects"); [ "$c" = 201 ] || die "project create: http $c $(head -c 300 "$WORK/resp")"
PROJ=$(jq -r '.data.id // empty' "$WORK/resp"); [ -n "$PROJ" ] || die "project create: no data.id"
c=$(adm -X POST --data "{\"name\":\"ci-e2e-write\",\"projects\":[\"$PROJ\"],\"scopes\":[\"results:write\"]}" "$BASE/api/v1/admin/keys"); [ "$c" = 201 ] || die "write key: http $c $(head -c 300 "$WORK/resp")"
KEY_W_ID=$(jq -r '.data.id // empty' "$WORK/resp"); TOKEN_W=$(jq -r '.token // .data.token // empty' "$WORK/resp")
[ -n "$TOKEN_W" ] && [ "${#TOKEN_W}" -ge 20 ] || die "write key: the token is empty or short (${#TOKEN_W} bytes) — the key leg never worked"
c=$(adm -X POST --data "{\"name\":\"ci-e2e-ui\",\"projects\":[\"$PROJ\"],\"scopes\":[\"read:*\"]}" "$BASE/api/v1/admin/keys"); [ "$c" = 201 ] || die "ui key: http $c $(head -c 300 "$WORK/resp")"
KEY_UI_ID=$(jq -r '.data.id // empty' "$WORK/resp"); TOKEN_UI=$(jq -r '.token // .data.token // empty' "$WORK/resp")
[ -n "$TOKEN_UI" ] && [ "${#TOKEN_UI}" -ge 20 ] || die "ui key: the token is empty or short (${#TOKEN_UI} bytes) — the key leg never worked"
c=$(api "$ADMIN_TOKEN" "$BASE/api/v1/admin/keys/$KEY_W_ID"); [ "$c" = 200 ] && [ "$(jq -c '.data.scopes' "$WORK/resp")" = '["results:write"]' ] || die "write key read-back: http $c scopes $(jq -c '.data.scopes' "$WORK/resp")"
c=$(api "$ADMIN_TOKEN" "$BASE/api/v1/admin/keys/$KEY_UI_ID"); [ "$c" = 200 ] && [ "$(jq -c '.data.scopes' "$WORK/resp")" = '["read:*"]' ] || die "ui key read-back: http $c scopes $(jq -c '.data.scopes' "$WORK/resp")"
# THE TUS LEG'S KEY. The product scopes the tus mount (creation, HEAD, PATCH,
# DELETE and the client's OPTIONS capabilities probe alike) `testruns:write`
# (internal/auth/routes.go): a key carrying only results:write can upload by
# the batch and never by tus. The tus leg therefore carries the two write
# scopes and nothing else — the minimum the product demands; the brief's
# write-only key stays exactly results:write for the batch legs and the 403
# sweep (recorded in the handoff: the spec was silent on it).
c=$(adm -X POST --data "{\"name\":\"ci-e2e-tus\",\"projects\":[\"$PROJ\"],\"scopes\":[\"results:write\",\"testruns:write\"]}" "$BASE/api/v1/admin/keys"); [ "$c" = 201 ] || die "tus key: http $c $(head -c 300 "$WORK/resp")"
KEY_T_ID=$(jq -r '.data.id // empty' "$WORK/resp"); TOKEN_T=$(jq -r '.token // .data.token // empty' "$WORK/resp")
[ -n "$TOKEN_T" ] && [ "${#TOKEN_T}" -ge 20 ] || die "tus key: the token is empty or short (${#TOKEN_T} bytes) — the key leg never worked"
c=$(api "$ADMIN_TOKEN" "$BASE/api/v1/admin/keys/$KEY_T_ID"); [ "$c" = 200 ] && [ "$(jq -c '.data.scopes' "$WORK/resp")" = '["results:write","testruns:write"]' ] || die "tus key read-back: http $c scopes $(jq -c '.data.scopes' "$WORK/resp")"
step S4 "user, project $PROJ, write-only key $KEY_W_ID (token ${#TOKEN_W} bytes), the UI's read:* key $KEY_UI_ID (token ${#TOKEN_UI} bytes), the tus key $KEY_T_ID (results:write testruns:write, token ${#TOKEN_T} bytes); all read back with exactly their scopes"

# ── S5/S6 uploads by scripts/testo.sh (the write-only key) ──────────────────────
cp "$REPO/internal/ingest/testdata/junit/junit-basic.xml" "$WORK/in/junit/"
if ! ( cd "$REPO" && TESTORAMA_API_URL="$BASE" TESTORAMA_PROJECT="$PROJ" TESTORAMA_TESTRUN_REF='e2e#junit' TESTORAMA_API_KEY="$TOKEN_W" TITLE='ci e2e junit' bash scripts/testo.sh upload "$WORK/in/junit" ) >"$WORK/upload-junit.out" 2>&1; then fail "testo.sh upload (junit) exited non-zero: $(tail -c 400 "$WORK/upload-junit.out")"; fi
step S5 "testo.sh upload (junit-basic.xml): $(tail -1 "$WORK/upload-junit.out")"
if ! ( cd "$REPO" && TESTORAMA_API_URL="$BASE" TESTORAMA_PROJECT="$PROJ" TESTORAMA_TESTRUN_REF='e2e#allure' TESTORAMA_API_KEY="$TOKEN_W" TITLE='ci e2e allure' bash scripts/testo.sh upload "$REPO/internal/ingest/testdata/allure2" ) >"$WORK/upload-allure.out" 2>&1; then fail "testo.sh upload (allure) exited non-zero: $(tail -c 400 "$WORK/upload-allure.out")"; fi
step S6 "testo.sh upload (allure2): $(tail -1 "$WORK/upload-allure.out")"

# ── S7 tus: the attachment by tus through the product's own client ──────────────
cp "$REPO/scripts/ci/fixtures/allure-tus/000-tus-attachment-result.json" "$WORK/in/allure-tus/"
head -c 65536 /dev/zero | tr '\0' 'x' >"$WORK/in/allure-tus/big-attachment.txt"
if ! ( cd "$WORK" && "$BIN" upload --api-url "$BASE" --project "$PROJ" --testrun-ref 'e2e#tus' --api-key "$TOKEN_T" --results-dir "$WORK/in/allure-tus" --format json --tus-threshold 8kb --no-git-props ) >"$WORK/tus.ndjson" 2>"$WORK/tus.stderr"; then fail "testorama upload (tus) exited non-zero: $(tail -c 400 "$WORK/tus.stderr")"; fi
grep -q '"via":"tus"' "$WORK/tus.ndjson" || fail "tus leg: no \"via\":\"tus\" event"
grep -q '"event":"tus.done"' "$WORK/tus.ndjson" || fail "tus leg: no tus.done event"
tail -1 "$WORK/tus.ndjson" | jq -e '.lifecycle == "finished" and .counters.total == 1' >/dev/null 2>&1 || fail "tus leg: the last line is not a finished BatchResult of one result: $(tail -1 "$WORK/tus.ndjson" | head -c 300)"
step S7 "testorama upload by tus (64 KiB attachment above 8kb, the result by the batch): via=tus x$(grep -c '"via":"tus"' "$WORK/tus.ndjson" || true), tus.done x$(grep -c '"event":"tus.done"' "$WORK/tus.ndjson" || true), last line: $(tail -1 "$WORK/tus.ndjson" 2>/dev/null | jq -r '.event // .lifecycle // "none"' 2>/dev/null || echo none)"

# ── S8 the read sweep: the UI's key reads 2xx, the write-only key 403 ───────────
run_of() { api "$TOKEN_UI" "$BASE/api/v1/projects/$PROJ/testruns" >/dev/null; jq -r --arg ref "$1" '.data[] | select(.externalRef==$ref) | "\(.id) \(.lifecycle) \(.counters.total)"' "$WORK/resp"; }
# `read` answers 1 at EOF (no run found): the fields are still assigned, and
# a missing run is the next line's failure, never the script's early exit.
read JRUN JLC JTOT < <(run_of 'e2e#junit') || true; [ "$JLC" = finished ] && [ "$JTOT" = 4 ] || fail "junit run: '$JRUN' lifecycle '$JLC' total '$JTOT', want finished 4"
# The committed allure2 fixture is three results over two cases: the checkout
# retry folds into one flaky case (total 2, flaky 1); the three rows stay in
# the results list.
read ARUN ALC ATOT < <(run_of 'e2e#allure') || true; [ "$ALC" = finished ] && [ "$ATOT" = 2 ] || fail "allure run: '$ARUN' lifecycle '$ALC' total '$ATOT', want finished 2 (three results, one retry folded)"
read TUSRUN TLC TTOT < <(run_of 'e2e#tus') || true; [ "$TLC" = finished ] && [ "$TTOT" = 1 ] || fail "tus run: '$TUSRUN' lifecycle '$TLC' total '$TTOT', want finished 1"
step S8 "runs read back: junit '$JRUN' $JLC/$JTOT, allure '$ARUN' $ALC/$ATOT (3 rows), tus '$TUSRUN' $TLC/$TTOT"
# readback RUN LABEL WANT_SHA MIN_BYTES — every result of the run, every
# attachment it lists: 200 with bytes whose sha256 is the hash in its URL
# (the spec: "its results and attachments SHALL be read back"); when
# WANT_SHA is set, that attachment must be among them, at least MIN_BYTES.
# Sets RB_ROWS (the run's result rows), RB_N (attachments read), RB_SEEN.
readback() {
	local run=$1 label=$2 want=$3 minb=$4
	RB_N=0; RB_SEEN=0
	api "$TOKEN_UI" "$BASE/api/v1/projects/$PROJ/testruns/$run/results?limit=50" >/dev/null
	RB_ROWS=$(jq -r '(.data // .) | length' "$WORK/resp")
	local r c h got size
	for r in $(jq -r '(.data // .)[] | (.id // .uuid // empty)' "$WORK/resp"); do
		c=$(api "$TOKEN_UI" "$BASE/api/v1/projects/$PROJ/testruns/$run/results/$r/attachments")
		[ "$c" = 200 ] || { fail "$label: result $r, attachments list: http $c"; continue; }
		while read -r h; do
			[ -n "$h" ] || continue; RB_N=$((RB_N + 1))
			c=$(http -H "Authorization: Bearer $TOKEN_UI" "$BASE/api/v1/projects/$PROJ/testruns/$run/results/$r/attachments/$h")
			case "$c" in 2*) ;; *) fail "$label: attachment $h: http $c"; continue;; esac
			got=$(sha256sum "$WORK/resp" | cut -d' ' -f1); [ "$got" = "$h" ] || fail "$label: attachment $h: the bytes answer sha256 $got"
			if [ -n "$want" ] && [ "$h" = "$want" ]; then
				RB_SEEN=1; size=$(wc -c <"$WORK/resp"); [ "$size" -ge "$minb" ] || fail "$label: attachment $h is $size bytes, want at least $minb"
			fi
		done < <(jq -r '(.data // .)[] | .hash // empty' "$WORK/resp")
	done
	[ -z "$want" ] || [ "$RB_SEEN" = 1 ] || fail "$label: the attachment $want is not among the run's"
}
RESULT=''; HASH=''
PNG_SHA=$(sha256sum "$REPO/internal/ingest/testdata/allure2/screenshot-1-attachment.png" | cut -d' ' -f1)
TUS_SHA=$(sha256sum "$WORK/in/allure-tus/big-attachment.txt" | cut -d' ' -f1)
if [ -n "$ARUN" ]; then
	readback "$ARUN" "allure run" "$PNG_SHA" 67
	[ "$RB_ROWS" = 3 ] || fail "allure run: $RB_ROWS result rows, want 3"
	api "$TOKEN_UI" "$BASE/api/v1/projects/$PROJ/testruns/$ARUN/results?limit=50" >/dev/null
	for r in $(jq -r '(.data // .)[] | (.id // .uuid // empty)' "$WORK/resp"); do
		c=$(api "$TOKEN_UI" "$BASE/api/v1/projects/$PROJ/testruns/$ARUN/results/$r/attachments")
		if [ "$c" = 200 ] && jq -e --arg h "$PNG_SHA" '(.data // .)[] | select(.hash==$h) | true' "$WORK/resp" >/dev/null; then RESULT=$r; HASH=$PNG_SHA; break; fi
	done
fi
if [ -n "$TUSRUN" ]; then
	readback "$TUSRUN" "tus run" "$TUS_SHA" 65536
	[ "$RB_ROWS" = 1 ] || fail "tus run: $RB_ROWS result rows, want 1"
	grep -q "\"msg\":\"tus: upload stored\".*\"size\":65536,\"hash\":\"$TUS_SHA\"" "$WORK/server.log" || fail "tus run: the server's 'tus: upload stored' line for $TUS_SHA (65536 bytes) is missing"
fi
READS=("/api/v1/projects" "/api/v1/projects/$PROJ" "/api/v1/projects/$PROJ/testruns" "/api/v1/projects/$PROJ/testcases" "/api/v1/projects/$PROJ/results/groupings")
if [ -n "$ARUN" ]; then
	READS+=("/api/v1/projects/$PROJ/testruns/$ARUN" "/api/v1/projects/$PROJ/testruns/$ARUN/results?limit=5" "/api/v1/projects/$PROJ/testruns/$ARUN/results/tree?group_by=suite" "/api/v1/projects/$PROJ/testruns/$ARUN/failure-groups")
fi
[ -n "$HASH" ] && READS+=("/api/v1/projects/$PROJ/testruns/$ARUN/results/$RESULT/attachments/$HASH")
for path in "${READS[@]}"; do
	c=$(api "$TOKEN_UI" "$BASE$path"); case "$c" in 2*) ;; *) fail "read $path with the UI's key: http $c $(head -c 200 "$WORK/resp")";; esac
	c=$(api "$TOKEN_W" "$BASE$path"); [ "$c" = 403 ] || fail "read $path with the write-only key: http $c $(head -c 120 "$WORK/resp"), want exactly 403 (401 names a broken key leg)"
done
step S8 "${#READS[@]} reads with the UI's key and with the write-only key; attachments read back: the allure png ($PNG_SHA) and the tus attachment ($TUS_SHA, 65536 bytes, the server's stored line)"

# ── S8b the analytics rollup (fix-analytics-rollup-postgres): the one-shot
# job after the uploads — the hourly tick never fires inside the job's
# window, the CLI is the deterministic trigger. THE PIN: on a tree where the
# rollup fails per project (the bare '' grouping term, SQLSTATE 42601 on
# Postgres) the job STILL EXITS GREEN — the trailing pass swallows the
# failure into a log line and analytics_daily stays empty — so the cell
# asserts both halves: (a) the job's output carries no 'day slice failed'
# line, and (b) the day counts read back from the Postgres container this
# script owns. The read-back covers EVERY UTC day the uploads touched (a
# whole-table read: the container holds only this job's world, so a
# midnight straddle cannot flake it): the '' milestone bucket, no promoted
# key, cnt_runs summing to the three uploaded testruns.
if ! "$BIN" admin job run analytics-rollup >"$WORK/analytics-rollup.out" 2>&1; then
	fail "testorama admin job run analytics-rollup exited non-zero: $(tail -c 400 "$WORK/analytics-rollup.out")"
fi
if grep -q 'day slice failed' "$WORK/analytics-rollup.out"; then
	fail "analytics rollup: the job's output carries a day-slice failure: $(grep -m1 'day slice failed' "$WORK/analytics-rollup.out" | head -c 300)"
fi
pgq() { docker exec "$PGC" psql -h 127.0.0.1 -U "$PG_USER" -d "$PG_DB" -Atc "$1"; }
an_slices=$(pgq 'select count(*) from analytics_daily')
[ "$an_slices" -ge 1 ] || fail "analytics rollup: analytics_daily holds $an_slices day slice(s), want at least the uploads' day"
an_runs=$(pgq 'select coalesce(sum(cnt_runs), 0) from analytics_daily')
[ "$an_runs" = 3 ] || fail "analytics rollup: the day counts read back sum to $an_runs run(s), want 3 (the junit, allure and tus uploads)"
an_buckets=$(pgq "select count(*) from analytics_daily where milestone_id <> '' or promoted_key <> '' or promoted_value <> ''")
[ "$an_buckets" = 0 ] || fail "analytics rollup: $an_buckets row(s) outside the '' milestone bucket under no promoted key, want 0"
step S8b "the one-shot rollup ran; its day counts read back: $an_slices day slice(s), cnt_runs=$an_runs, all in the '' milestone bucket with no promoted key"

# ── S9 the log ──────────────────────────────────────────────────────────────────
panics=$(grep -c 'panic serving' "$WORK/server.log" || true)
[ "$panics" = 0 ] || fail "the server log carries $panics 'panic serving' line(s): $(grep -m1 'panic serving' "$WORK/server.log" | head -c 300)"
step S9 "'panic serving' lines in the server log: $panics (want 0)"

# ── S10 CLEANUP (the EXIT trap does it; this step asserts the stop) ──────────────
[ -n "$serve_pid" ] || die "no serve pid recorded"
step S10 "stopping serve pid $serve_pid and removing $S3C, $PGC, network $NET"
[ "$FAILS" = 0 ] || { printf 'e2e-pg-s3: FAIL: %d assertion(s) failed (the product, not the rig)\n' "$FAILS" >&2; exit 1; }
step S10 "green end to end"
