#!/usr/bin/env bash
# ci-fast-path.sh — classify a pull-request synchronize push as
# ledger/brief/docs-only (`run=false`) vs full test matrix (`run=true`)
# (openspec fix-ci-gates-alpha item E2, Round 5 fail-closed proof).
#
# Fail-closed by construction:
#   1. Any non-pull_request event (e.g. push to main) -> run=true.
#   2. Any PR action other than synchronize (opened, reopened) -> run=true.
#   3. Missing, zero, or unreachable before/after commit -> run=true.
#   4. Empty diff or any diff error -> run=true.
#   5. Any changed path in `git diff --no-renames --name-only before after` outside:
#        openspec/FOLLOWUPS.md
#        _work/*
#        docs/*
#        <root>/*.md  (no slash in path)
#      -> run=true.
#   6. Inductive proof of the superseded head (`before`): queries
#      GET /repos/${REPO}/actions/workflows/ci.yaml/runs?head_sha=${BEFORE}
#      with GH_TOKEN (`actions: read`). ONLY when the latest matching
#      ci.yaml run for `before` has status == "completed" AND
#      conclusion == "success" may this script emit `run=false`. Any
#      other state (cancelled, failure, timed_out, startup_failure,
#      in_progress, absent, missing token, HTTP != 200, or parse error)
#      fails closed to `run=true`.
#
# Usage:
#   EVENT_NAME=... EVENT_ACTION=... BEFORE=... AFTER=... \
#     GH_TOKEN=... REPO=owner/repo bash scripts/ci-fast-path.sh
#   GH_TOKEN=... REPO=owner/repo bash scripts/ci-fast-path.sh --diff <before> <after>
set -euo pipefail

is_fast_path() {
    case "$1" in
        openspec/FOLLOWUPS.md) return 0 ;;
        _work/*) return 0 ;;
        docs/*) return 0 ;;
        */*) return 1 ;;
        *.md) return 0 ;;
        *) return 1 ;;
    esac
}

if [ "${1:-}" = "--diff" ]; then
    if [ "$#" -ne 3 ]; then
        echo "usage: bash scripts/ci-fast-path.sh --diff <before> <after>" >&2
        exit 2
    fi
    EVENT_NAME="pull_request"
    EVENT_ACTION="synchronize"
    BEFORE="$2"
    AFTER="$3"
else
    EVENT_NAME="${EVENT_NAME:-}"
    EVENT_ACTION="${EVENT_ACTION:-}"
    BEFORE="${BEFORE:-}"
    AFTER="${AFTER:-}"
fi

if [ "$EVENT_NAME" != "pull_request" ]; then
    echo "fast-path: event '$EVENT_NAME' is not pull_request -> full matrix" >&2
    echo "run=true"
    exit 0
fi

if [ "$EVENT_ACTION" != "synchronize" ]; then
    echo "fast-path: PR action '$EVENT_ACTION' is not synchronize -> full matrix" >&2
    echo "run=true"
    exit 0
fi

zero="0000000000000000000000000000000000000000"
if [ -z "$BEFORE" ] || [ "$BEFORE" = "$zero" ] || [ -z "$AFTER" ] || [ "$AFTER" = "$zero" ]; then
    echo "fast-path: missing or zero before/after SHA -> full matrix (fail-closed)" >&2
    echo "run=true"
    exit 0
fi

if ! before_full=$(git rev-parse --verify "${BEFORE}^{commit}" 2>/dev/null) \
   || ! after_full=$(git rev-parse --verify "${AFTER}^{commit}" 2>/dev/null); then
    echo "fast-path: before ($BEFORE) or after ($AFTER) commit not in local history (force-push/shallow?) -> full matrix (fail-closed)" >&2
    echo "run=true"
    exit 0
fi

if ! changed=$(git diff --no-renames --name-only "$before_full" "$after_full" 2>/dev/null); then
    echo "fast-path: git diff failed -> full matrix (fail-closed)" >&2
    echo "run=true"
    exit 0
fi

if [ -z "$changed" ]; then
    echo "fast-path: empty diff between $before_full and $after_full -> full matrix (fail-closed)" >&2
    echo "run=true"
    exit 0
fi

count=0
while IFS= read -r path; do
    [ -n "$path" ] || continue
    count=$((count + 1))
    if ! is_fast_path "$path"; then
        echo "fast-path: '$path' requires full matrix -> run=true" >&2
        echo "run=true"
        exit 0
    fi
done <<<"$changed"

# Inductive proof of the previous head (`before_full`): a ledger push that
# cancelled an in-flight code push (or follows a failed/absent run) MUST
# run the full matrix so an unproven head can never merge green.
GH_TOKEN="${GH_TOKEN:-}"
REPO="${REPO:-}"
API_BASE="${GITHUB_API_URL:-https://api.github.com}"
API_BASE="${API_BASE%/}"

if [ -z "$GH_TOKEN" ] || [ -z "$REPO" ]; then
    echo "fast-path: GH_TOKEN or REPO unset; cannot verify previous head $before_full -> full matrix (fail-closed)" >&2
    echo "run=true"
    exit 0
fi

url="${API_BASE}/repos/${REPO}/actions/workflows/ci.yaml/runs?head_sha=${before_full}&per_page=20"
if ! resp=$(curl -sS --max-time 15 -w '\n%{http_code}' \
    -H "Authorization: Bearer $GH_TOKEN" \
    -H "Accept: application/vnd.github+json" \
    -H "X-GitHub-Api-Version: 2022-11-28" \
    "$url" 2>/dev/null); then
    echo "fast-path: GitHub Actions API request failed for $before_full -> full matrix (fail-closed)" >&2
    echo "run=true"
    exit 0
fi

code=${resp##*$'\n'}
body=${resp%$'\n'*}
if [ "$code" != "200" ]; then
    echo "fast-path: GitHub Actions API returned HTTP $code for $before_full -> full matrix (fail-closed)" >&2
    echo "run=true"
    exit 0
fi

verdict=$(python3 -c '
import json, sys

before = sys.argv[1]
try:
    data = json.load(sys.stdin)
except Exception as e:
    print(f"err:invalid-json:{e}")
    sys.exit(0)

runs = data.get("workflow_runs")
if not isinstance(runs, list):
    print("err:missing-workflow_runs")
    sys.exit(0)

matching = [r for r in runs if isinstance(r, dict) and r.get("head_sha") == before]
if not matching:
    print("absent")
    sys.exit(0)

matching.sort(key=lambda r: (str(r.get("created_at") or ""), int(r.get("id") or 0)), reverse=True)
latest = matching[0]
status = str(latest.get("status") or "")
conclusion = str(latest.get("conclusion") or "")
run_id = latest.get("id")
if status == "completed" and conclusion == "success":
    print(f"ok:{run_id}")
else:
    print(f"not-green:id={run_id},status={status},conclusion={conclusion}")
' "$before_full" <<<"$body")

case "$verdict" in
ok:*)
    run_id=${verdict#ok:}
    echo "fast-path: all $count changed file(s) are ledger/briefs/docs/root-md AND prior head $before_full has ci.yaml run $run_id conclusion=success -> run=false" >&2
    echo "run=false"
    ;;
*)
    echo "fast-path: all $count changed file(s) are ledger/briefs/docs/root-md BUT prior head $before_full is unproven ($verdict) -> full matrix (fail-closed)" >&2
    echo "run=true"
    ;;
esac
