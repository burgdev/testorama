#!/usr/bin/env bash
# ci-upload.sh — the DEFAULT CI path for Testorama (change add-agent-publishing):
# watch a results directory and upload debounced zip batches with X-Testrun-Ref.
# Needs bash + curl + zip + GNU find (find -printf; macOS: brew install
# findutils for gfind, or run from a Linux container — see docs/how-to/ci-upload.md).
#
# Modes:
#   --once  single batch of everything present, then exit (server auto-finishes)
#   --live  keep watching until SIGTERM/SIGINT, then upload the tail and finish
#
# Usage:
#   scripts/ci-upload.sh --api-url http://testorama:8080 --project acme \
#     --testrun-ref "ci-tests#42" --results-dir allure-results --live
#
# Env fallbacks: TESTORAMA_API_URL, TESTORAMA_API_KEY, TESTORAMA_PROJECT,
# TESTORAMA_TESTRUN_REF (flags override env). Additional env:
#   TESTORAMA_QUEUE_DIR       offline queue dir (default: .testorama-queue
#                             next to the results dir)
#   TESTORAMA_HEARTBEAT_SECS  live-mode heartbeat interval (default: 60)
#
# Design notes (spec 02 agent protocol / spec 05 watcher mechanics):
#   - Poll watch via `find -newer <stamp>` — no inotify, works on any mount.
#   - Debounce: a batch uploads only after the (name, size) signature of new
#     files is stable across one poll interval (half-written tolerance).
#   - Retry: exponential backoff 1s,2s,4s… capped at 30s — ONLY 5xx, 429,
#     409 (testrun-closed race) and network errors retry; permanent 4xx
#     (400/401/403/404…) parks the batch without retrying.
#   - Parked batches live in an offline queue dir OUTSIDE the wiped temp
#     dir, are retried every cycle and again on the next run (uploads are
#     idempotent upserts, so re-sending is safe). If anything is still
#     parked at exit the script prints the queue location and exits 1 —
#     data is never silently dropped.
#   - --live batches POST with ?live=1 (no per-batch auto-finish); the
#     script heartbeats on a timer (never starved by busy cycles) and
#     sends the explicit finish on shutdown.
set -uo pipefail

API_URL="${TESTORAMA_API_URL:-}"
API_KEY="${TESTORAMA_API_KEY:-}"
PROJECT="${TESTORAMA_PROJECT:-}"
TESTRUN_REF="${TESTORAMA_TESTRUN_REF:-}"
RESULTS_DIR="allure-results"
REPORT_DIR=""
MODE="once"
POLL_MS=1000
TITLE=""
RETRIES=5
TESTRUN_ID=""
HB_INTERVAL="${TESTORAMA_HEARTBEAT_SECS:-60}"
case "$HB_INTERVAL" in ''|*[!0-9]*) HB_INTERVAL=60 ;; esac

usage() {
  sed -n '2,35p' "$0" | sed 's/^# \{0,1\}//'
  cat <<'EOF'

flags:
  --api-url URL        server base URL            (env TESTORAMA_API_URL)
  --project P          project id                 (env TESTORAMA_PROJECT)
  --testrun-ref REF     test run ref, e.g. ci#42     (env TESTORAMA_TESTRUN_REF)
  --results-dir DIR    dir to watch/upload        (default allure-results)
  --report-dir DIR     optional pre-built report dir; zipped under report/
  --live               watch until SIGTERM/SIGINT, then finish the test run
  --once               single batch then exit (default)
  --poll-ms N          poll interval in ms        (default 1000)
  --title TEXT         test run title
  --retries N          upload attempts per batch  (default 5)
  --api-key KEY        API key                    (env TESTORAMA_API_KEY)
EOF
}

die() { echo "ci-upload: $*" >&2; exit "${2:-1}"; }
log() { printf 'ci-upload: %s\n' "$*" >&2; }

while [ $# -gt 0 ]; do
  case "$1" in
    --api-url) API_URL="${2:-}"; shift 2 ;;
    --project) PROJECT="${2:-}"; shift 2 ;;
    --testrun-ref) TESTRUN_REF="${2:-}"; shift 2 ;;
    --results-dir) RESULTS_DIR="${2:-}"; shift 2 ;;
    --report-dir) REPORT_DIR="${2:-}"; shift 2 ;;
    --poll-ms) POLL_MS="${2:-}"; shift 2 ;;
    --title) TITLE="${2:-}"; shift 2 ;;
    --retries) RETRIES="${2:-}"; shift 2 ;;
    --api-key) API_KEY="${2:-}"; shift 2 ;;
    --live) MODE="live"; shift ;;
    --once) MODE="once"; shift ;;
    -h|--help) usage; exit 0 ;;
    *) die "unknown flag $1 (try --help)" 2 ;;
  esac
done

[ -n "$API_URL" ] && [ -n "$PROJECT" ] && [ -n "$TESTRUN_REF" ] ||
  die "--api-url, --project and --testrun-ref are required" 2
[ -d "$RESULTS_DIR" ] || die "results dir '$RESULTS_DIR' is not a directory" 2
for bin in curl zip find awk; do
  command -v "$bin" >/dev/null || die "required binary '$bin' not found" 2
done

API_URL="${API_URL%/}"
POLL_S=$(awk "BEGIN{printf \"%.3f\", $POLL_MS/1000}")
TMP=$(mktemp -d "${TMPDIR:-/tmp}/ci-upload.XXXXXX")
STAMP="$TMP/stamp"
# The offline queue must SURVIVE this process (parked batches are retried
# on the next run), so it lives outside the wiped temp dir — next to the
# results dir by default, overridable via TESTORAMA_QUEUE_DIR.
QUEUE="${TESTORAMA_QUEUE_DIR:-$(dirname -- "$RESULTS_DIR")/.testorama-queue}"
mkdir -p "$QUEUE" 2>/dev/null || die "cannot create offline queue dir '$QUEUE'" 2
touch -d '2000-01-01' "$STAMP"   # everything present now counts as new
FINISHING=0
trap 'FINISHING=1' INT TERM

parked_count() {
  local n=0 z
  for z in "$QUEUE"/*.zip; do [ -e "$z" ] && n=$((n + 1)); done
  printf '%s' "$n"
}

# Last line of defense against silent data loss: anything still parked at
# exit means results never reached the server — say where they are and
# fail the CI step (exit 1), even when the test run itself finished fine.
on_exit() {
  rm -rf "$TMP"
  local parked
  parked=$(parked_count)
  if [ "$parked" -gt 0 ]; then
    log "$parked batch(es) never reached the server — parked in: $QUEUE"
    log "fix the server/auth, then rerun this script (same test run ref) to drain the queue"
    exit 1
  fi
}
trap on_exit EXIT

urlencode() {
  local s="$1" out="" c i hex
  for ((i = 0; i < ${#s}; i++)); do
    c=${s:i:1}
    case "$c" in [a-zA-Z0-9.~_-]) out+="$c" ;;
      *) printf -v hex '%%%02X' "'$c"; out+="$hex" ;;
    esac
  done
  printf '%s' "$out"
}

# Portable unique id: GNU `date +%s%N` prints a literal 'N' on BSD/macOS.
# bash ≥5 has EPOCHREALTIME (µs); older bash falls back to seconds+RANDOM+PID.
uniq_id() {
  local t="${EPOCHREALTIME:-}"
  case "$t" in
    *.*) printf '%s-%s' "${t//./}" "$$" ;;
    *)   printf '%s%s-%s' "${EPOCHSECONDS:-$(date +%s)}" "$RANDOM" "$$" ;;
  esac
}

# touch FILE at EPOCH seconds — portable across GNU (-d @epoch) and BSD
# (macOS) touch (-t with a date -r conversion).
stamp_epoch() {
  touch -d "@$2" "$1" 2>/dev/null && return 0
  touch -t "$(date -r "$2" +%Y%m%d%H%M.%S)" "$1"
}

# Retry policy (docs/how-to/ci-upload.md): 5xx, 429 (rate limit), 409
# (testrun-closed race — the retry can land once the test run re-opens) and
# network failures (curl error → code 000) are retried. Every other 4xx
# is permanent for this batch: the identical request cannot succeed.
retryable_code() {
  case "$1" in
    000|409|429|5*) return 0 ;;
    *) return 1 ;;
  esac
}

# Interruptible sleep: a signal during the wait breaks out immediately.
sleep_poll() { sleep "$POLL_S" & wait $! 2>/dev/null || true; }

auth_args=()
[ -n "$API_KEY" ] && auth_args=(-H "Authorization: Bearer $API_KEY")

# upload_zip FILE LIVE -> prints response body on 2xx, queues on failure.
upload_zip() {
  local zip_file="$1" live="$2" url code attempt delay=1
  url="$API_URL/api/v1/projects/$(urlencode "$PROJECT")/uploads?live=$live"
  [ -n "$TITLE" ] && url="$url&title=$(urlencode "$TITLE")"
  for attempt in $(seq 1 "$RETRIES"); do
    code=$(curl -sS -o "$TMP/body" -w '%{http_code}' \
      --connect-timeout 10 --max-time 120 \
      -X POST "$url" \
      -H 'Content-Type: application/zip' -H "X-Testrun-Ref: $TESTRUN_REF" \
      ${auth_args[@]+"${auth_args[@]}"} --data-binary @"$zip_file" 2>"$TMP/curlerr") || code=000
    case "$code" in
      2*) cat "$TMP/body"; return 0 ;;
    esac
    [ -s "$TMP/curlerr" ] && log "upload attempt $attempt: http $code: $(cat "$TMP/curlerr")" \
                           || log "upload attempt $attempt: http $code: $(head -c 200 "$TMP/body")"
    if ! retryable_code "$code"; then
      log "http $code is permanent for this batch — not retrying (parking it)"
      break
    fi
    if [ "$attempt" -lt "$RETRIES" ]; then
      sleep "$delay" || true
      delay=$((delay * 2)); [ "$delay" -gt 30 ] && delay=30
    fi
    [ "$FINISHING" = 1 ] && break   # shutdown during backoff: stop retrying
  done
  if mv "$zip_file" "$QUEUE/$(uniq_id).zip" 2>/dev/null; then
    log "batch parked offline in $QUEUE ($(parked_count) queued)"
  else
    log "PARKING FAILED for $zip_file — copy it out before exit (temp dir is wiped)"
  fi
  return 1
}

# scan_sig: (name, size) signature of files newer than the stamp.
scan_sig() {
  {
    find "$RESULTS_DIR" -type f -newer "$STAMP" -printf '%P %s\n' 2>/dev/null
    [ -z "$REPORT_DIR" ] || find "$REPORT_DIR" -type f -newer "$STAMP" -printf 'report/%P %s\n' 2>/dev/null
  } | sort
}

# stage_and_zip: copy new files into a staging tree, then zip it (results at
# the root, report files under report/). The NEXT stamp is touched FIRST (one
# second in the past — coarse 1s-mtime filesystems would otherwise miss
# same-second writes) so files arriving during staging/upload stay newer than
# it and are caught by the next cycle (swap happens only on upload success).
stage_and_zip() {
  local stage zip_file rel
  stamp_epoch "$STAMP.next" "$(( $(date +%s) - 1 ))"
  stage=$(mktemp -d "$TMP/stage.XXXXXX")
  zip_file="$TMP/batch-$(uniq_id).zip"
  while IFS= read -r line; do
    [ -n "$line" ] || continue
    rel=${line%% *}
    case "$rel" in
      report/*) mkdir -p "$stage/$(dirname "${rel#report/}")"
                cp "${REPORT_DIR}/${rel#report/}" "$stage/$rel" 2>/dev/null || true ;;
      *)        mkdir -p "$stage/$(dirname "$rel")"
                cp "$RESULTS_DIR/$rel" "$stage/$rel" 2>/dev/null || true ;;
    esac
  done < <(find "$RESULTS_DIR" -type f -newer "$STAMP" -printf '%P\n' 2>/dev/null;
           [ -z "$REPORT_DIR" ] || find "$REPORT_DIR" -type f -newer "$STAMP" -printf 'report/%P\n' 2>/dev/null)
  (cd "$stage" && zip -q -r "$zip_file" .) || { rm -rf "$stage"; return 1; }
  rm -rf "$stage"
  printf '%s' "$zip_file"
}

# drain_queue LIVE: retry parked batches. Stops at the first failure — the
# server is unhappy, the parked file stays put and the next cycle retries.
drain_queue() {
  local live="$1" z out
  for z in "$QUEUE"/*.zip; do
    [ -e "$z" ] || continue
    if out=$(upload_zip "$z" "$live"); then
      rm -f "$z"
      printf '%s\n' "$out"
      remember_testrun "$out"
    else
      break
    fi
  done
}

heartbeat() {
  [ -n "$TESTRUN_ID" ] || return 0
  if curl -sS -o /dev/null --connect-timeout 10 --max-time 30 -X POST \
    "$API_URL/api/v1/projects/$(urlencode "$PROJECT")/testruns/$TESTRUN_ID/heartbeat" \
    ${auth_args[@]+"${auth_args[@]}"} 2>/dev/null; then
    log "heartbeat ok — test run $TESTRUN_ID stays live"
  else
    log "heartbeat failed (test run stays live via uploads)"
  fi
}

# Heartbeat whenever due — checked at the top of the watch loop AND inside
# the debounce loop: continuous writes (signature never settles) must not
# starve the heartbeat, or the finisher auto-finishes a live test run
# mid-suite. Successful uploads also refresh server-side liveness, so
# LAST_HB resets after a landing batch too.
hb_maybe() {
  if [ -n "$TESTRUN_ID" ] && [ $((SECONDS - LAST_HB)) -ge "$HB_INTERVAL" ]; then
    heartbeat
    LAST_HB=$SECONDS
  fi
}

finish_testrun() {
  [ -n "$TESTRUN_ID" ] || { log "nothing ingested — no test run to finish"; return 0; }
  local code
  code=$(curl -sS -o "$TMP/body" -w '%{http_code}' \
    --connect-timeout 10 --max-time 60 -X POST \
    "$API_URL/api/v1/projects/$(urlencode "$PROJECT")/testruns/$TESTRUN_ID/finish" \
    -H 'Content-Type: application/json' ${auth_args[@]+"${auth_args[@]}"} -d '{}' 2>/dev/null) || code=000
  if [ "${code:0:1}" = "2" ]; then
    log "test run finished: $(cat "$TMP/body")"
  else
    log "finish failed (http $code) — the test run auto-finishes on heartbeat timeout"
    return 1
  fi
}

remember_testrun() {
  [ -n "$TESTRUN_ID" ] && return 0
  TESTRUN_ID=$(printf '%s' "$1" | grep -o '"testrunId":"[^"]*"' | head -1 | cut -d'"' -f4)
}

LAST_HB=$SECONDS

if [ "$MODE" = "once" ]; then
  # Batches parked by an earlier (failed) run are retried first; a rerun
  # that only drains the queue needs no new result files.
  had_parked=$(parked_count)
  [ "$had_parked" = "0" ] || log "draining $had_parked parked batch(es) from $QUEUE"
  drain_queue 0
  if [ -n "$(find "$RESULTS_DIR" -type f 2>/dev/null | head -1)" ]; then
    :
  elif [ "$had_parked" != "0" ] && [ "$(parked_count)" = "0" ]; then
    log "offline queue drained; no new result files — done"
    exit 0
  else
    die "no result files in $RESULTS_DIR"
  fi
  zip_file=$(stage_and_zip) || die "zip failed"
  out=$(upload_zip "$zip_file" 0) || die "upload failed after $RETRIES attempts (batch parked in $QUEUE)"
  printf '%s\n' "$out"
  exit 0
fi

# --- live mode: watch → debounced batches → heartbeat → finish on signal ------
log "watching $RESULTS_DIR (poll ${POLL_MS}ms, heartbeat ${HB_INTERVAL}s) as $PROJECT/$TESTRUN_REF"
last_failed_sig=""
while :; do
  [ "$FINISHING" = 1 ] && break
  hb_maybe
  drain_queue 1
  sig=$(scan_sig)
  if [ -n "$sig" ] && [ "$sig" != "$last_failed_sig" ]; then
    # Debounce: upload only after the signature is stable across one poll.
    while [ "$FINISHING" != 1 ]; do
      hb_maybe
      sleep_poll
      sig2=$(scan_sig)
      [ "$sig" = "$sig2" ] && break
      sig="$sig2"
    done
    [ "$FINISHING" = 1 ] && break
    zip_file=$(stage_and_zip) || { log "zip failed; retrying next cycle"; sleep_poll; continue; }
    out=$(upload_zip "$zip_file" 1)
    if [ -n "$out" ]; then
      printf '%s\n' "$out"
      remember_testrun "$out"
      mv -f "$STAMP.next" "$STAMP"
      LAST_HB=$SECONDS     # a landed upload refreshes server-side liveness
      last_failed_sig=""
    else
      # The batch is parked and drain_queue retries it every cycle; skip
      # re-staging the identical signature (unbounded queue growth) until
      # new files change the signature.
      last_failed_sig="$sig"
    fi
  else
    sleep_poll
  fi
done

log "shutting down: uploading the tail and finishing"
tail=$(scan_sig)
if [ -n "$tail" ]; then
  zip_file=$(stage_and_zip) || true
  if [ -n "${zip_file:-}" ] && [ -e "$zip_file" ]; then
    out=$(upload_zip "$zip_file" 1) && { printf '%s\n' "$out"; remember_testrun "$out"; mv -f "$STAMP.next" "$STAMP"; }
  fi
fi
drain_queue 1
finish_testrun
