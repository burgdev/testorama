#!/usr/bin/env bash
# journey-plan.sh: does this ci.yaml run owe the touch floors
# (openspec fix-ci-journey-speed)? It speaks for main's sixteen journey shards
# alone; the journeys of a pull request are the files it touches or names,
# dealt by scripts/pr-plan.sh (openspec add-pr-workflow, R7).
# Prints `touch_floors=true|false` on stdout, the reason on stderr. The `plan` job publishes it and the journey
# recipe reads it as JOURNEY_TOUCH_FLOORS.
#
# The base is NOT the push's `before`: a newer push cancels the run it
# supersedes, so `before` may carry no verdict, and a web change would reach
# a green main with its touch floors never run. The base is the newest
# ancestor of this commit whose ci.yaml PUSH run on main ended `success`:
# behind a green push, that is `before`. A green run that skipped the file
# had nothing of the paths below since its own base, so its verdict stands.
#
# `false` only when that base is found and the diff from it names no path of:
#   web/*  scripts/journey*  justfile  .github/workflows/ci.yaml
# Every doubt answers `true`: a pull request (no journey shard reads it),
# ALL_JOURNEYS (a manual run's force), no token, an API or diff error, an
# empty diff, no green ancestor among the newest 20 green runs.
#
# Usage:
#   EVENT_NAME=... AFTER=<sha> ALL_JOURNEYS=true|false GH_TOKEN=... \
#     REPO=owner/repo bash scripts/journey-plan.sh
set -euo pipefail

answer() {
    echo "journey-plan: $2" >&2
    echo "touch_floors=$1"
    exit 0
}

EVENT_NAME="${EVENT_NAME:-}"
AFTER="${AFTER:-}"
GH_TOKEN="${GH_TOKEN:-}"
REPO="${REPO:-}"
API_BASE="${GITHUB_API_URL:-https://api.github.com}"
API_BASE="${API_BASE%/}"

[ "$EVENT_NAME" != "pull_request" ] || answer true "a pull request runs no journey shard: scripts/pr-plan.sh deals its journeys"
[ "${ALL_JOURNEYS:-}" != "true" ] || answer true "all_journeys is set: every file"

if ! after=$(git rev-parse --verify "${AFTER}^{commit}" 2>/dev/null); then
    answer true "the run's commit '$AFTER' is not in the local history"
fi
if [ -z "$GH_TOKEN" ] || [ -z "$REPO" ]; then
    answer true "GH_TOKEN or REPO unset: the last green run cannot be read"
fi

url="${API_BASE}/repos/${REPO}/actions/workflows/ci.yaml/runs?branch=main&event=push&status=success&per_page=20"
if ! resp=$(curl -sS --max-time 15 -w '\n%{http_code}' \
    -H "Authorization: Bearer $GH_TOKEN" \
    -H "Accept: application/vnd.github+json" \
    -H "X-GitHub-Api-Version: 2022-11-28" \
    "$url" 2>/dev/null); then
    answer true "the GitHub Actions API request failed"
fi
code=${resp##*$'\n'}
body=${resp%$'\n'*}
[ "$code" = "200" ] || answer true "the GitHub Actions API returned HTTP $code"

# the green runs' head commits, newest first
if ! heads=$(python3 -c '
import json, sys

runs = json.load(sys.stdin)["workflow_runs"]
runs.sort(key=lambda r: (str(r.get("created_at") or ""), int(r.get("id") or 0)), reverse=True)
for r in runs:
    if r.get("status") == "completed" and r.get("conclusion") == "success":
        print(r["head_sha"])
' <<<"$body" 2>/dev/null); then
    answer true "the GitHub Actions API answer cannot be read"
fi

base=""
for sha in $heads; do
    if git merge-base --is-ancestor "$sha" "$after" 2>/dev/null; then
        base=$sha
        break
    fi
done
[ -n "$base" ] || answer true "no green ci run on main is an ancestor of $after"

# --no-renames: a file moved out of web/ must still name its web/ path
if ! changed=$(git diff --no-renames --name-only "$base" "$after" 2>/dev/null); then
    answer true "git diff $base $after failed"
fi
[ -n "$changed" ] || answer true "empty diff since the green run of $base"

while IFS= read -r path; do
    case "$path" in
        # \"*: git quotes a path it has to escape; its directory is not read here
        web/* | scripts/journey* | justfile | .github/workflows/ci.yaml | \"*)
            answer true "'$path' changed since the green run of $base"
            ;;
    esac
done <<<"$changed"

answer false "no web change since the green run of $base: touch-floors is skipped"
