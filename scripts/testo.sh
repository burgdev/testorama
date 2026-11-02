#!/usr/bin/env bash
# testo.sh — minimal dependency-free Testorama client (bash + curl OR wget + zip).
#
#   testo.sh upload [DIR]   one-shot: zip DIR, POST it (the run finishes)
#   testo.sh watch [DIR]    on change: POST with live=1 (run stays open);
#                           a final upload on exit finishes the run
#
# Config (env): TESTORAMA_API_URL   (required) e.g. http://testorama:8080
#               TESTORAMA_PROJECT   (required) project id
#               TESTORAMA_TESTRUN_REF (required) run ref, e.g. ci#42
#               TESTORAMA_API_KEY   (optional) sent as Authorization: Bearer
#               TITLE, QUIET, POLL  (optional) run title, debounce/poll secs
#
# Semantics that make this safe: uploads are idempotent (the server
# content-hash dedupes), so re-uploading a whole dir is always correct;
# finished runs accept more files and just grow their counters.
# The full CLI (testo / testo-client) adds tus, resume, preflight —
# this script is the no-binary escape hatch, not a replacement.
set -euo pipefail

API_URL="${TESTORAMA_API_URL:?set TESTORAMA_API_URL}"
PROJECT="${TESTORAMA_PROJECT:?set TESTORAMA_PROJECT}"
REF="${TESTORAMA_TESTRUN_REF:?set TESTORAMA_TESTRUN_REF}"
KEY="${TESTORAMA_API_KEY:-}"
TITLE="${TITLE:-}"
DIR="${2:-allure-results}"
QUIET="${QUIET:-3}"
POLL="${POLL:-2}"
MODE="${1:-}"

# esc S -> S percent-encoded for a URL path segment (# is COMMON in refs —
# ci#42 — and would otherwise truncate the path as a fragment)
esc() { printf %s "$1" | sed -e 's/%/%25/g' -e 's/#/%23/g' -e 's/ /%20/g' -e 's|/|%2F|g'; }

# --- HTTP helper: curl or wget, whichever exists -------------------------
post() { # post URL LIVE FILE -> response body; REF rides the X-Testrun-Ref header
  local url="$1" live="$2" file="$3"
  [ "$live" = "1" ] && url="$url&live=1"
  local auth=(); [ -n "$KEY" ] && auth=(-H "Authorization: Bearer $KEY")
  if command -v curl >/dev/null; then
    curl -fsS -X POST -H 'Content-Type: application/zip' -H "X-Testrun-Ref: $REF" "${auth[@]}" \
      --data-binary @"$file" "$url"
  elif command -v wget >/dev/null; then
    local hdrs=(--header='Content-Type: application/zip' --header="X-Testrun-Ref: $REF")
    [ -n "$KEY" ] && hdrs+=(--header="Authorization: Bearer $KEY")
    wget -q -O - "${hdrs[@]}" --post-file="$file" "$url"
  else
    echo "testo.sh: need curl or wget" >&2; exit 1
  fi
}

upload() { # upload LIVE -> 0 ok
  command -v zip >/dev/null || { echo "testo.sh: need zip" >&2; exit 1; }
  local z; z="$(mktemp --suffix=.zip)"; rm -f "$z"   # zip must CREATE the file (an empty one reads as invalid)
  trap 'rm -f "$z"' RETURN
  ( cd "$DIR" && zip -q -r -X "$z" . ) || return 1
  local url="$API_URL/api/v1/projects/$(esc "$PROJECT")/uploads"
  [ -n "$TITLE" ] && url="$url?title=$(printf %s "$TITLE" | sed 's/ /%20/g')" || url="$url?x=1"
  post "$url" "$1" "$z" >/dev/null
}

[ -d "$DIR" ] || { echo "testo.sh: results dir '$DIR' not found" >&2; exit 1; }

case "$MODE" in
  upload) upload 0; echo "testo.sh: uploaded $DIR (run finished)" ;;
  watch)
    MARKER="$(mktemp)"; trap 'rm -f "$MARKER"; upload 0 && echo "testo.sh: final upload (run finished)"' EXIT
    echo "testo.sh: watching $DIR (poll ${POLL}s, quiet ${QUIET}s)"
    while sleep "$POLL"; do
      if [ -n "$(find "$DIR" -type f -newer "$MARKER" -print -quit 2>/dev/null)" ]; then
        sleep "$QUIET"                        # let a burst settle
        upload 1 && echo "testo.sh: incremental upload (run live)" \
                 && touch "$MARKER" || true    # retry on next change
      fi
    done ;;
  *) sed -n '2,12p' "$0"; exit 1 ;;
esac
