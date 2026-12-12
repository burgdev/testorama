#!/usr/bin/env bash
# ci-fast-path.sh — classify a pull-request synchronize push as
# ledger/brief/docs-only (`run=false`) vs full test matrix (`run=true`)
# (openspec fix-ci-gates-alpha item E2).
#
# Fail-closed by construction:
#   - Any non-pull_request event (e.g. push to main) -> run=true.
#   - Any PR action other than synchronize (opened, reopened) -> run=true.
#   - Missing, zero, or unreachable before/after commit -> run=true.
#   - Empty diff or any diff error -> run=true.
#   - ONLY when every changed path in `git diff --name-only before after`
#     is one of:
#       openspec/FOLLOWUPS.md
#       _work/*
#       docs/*
#       <root>/*.md  (no slash in path)
#     does this script emit `run=false` (Go and web matrices skip;
#     `ci-checks` still runs, including the strict docs build).
#
# Usage:
#   EVENT_NAME=... EVENT_ACTION=... BEFORE=... AFTER=... bash scripts/ci-fast-path.sh
#   bash scripts/ci-fast-path.sh --diff <before> <after>   (local test helper)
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

if ! git cat-file -e "${BEFORE}^{commit}" 2>/dev/null || ! git cat-file -e "${AFTER}^{commit}" 2>/dev/null; then
    echo "fast-path: before ($BEFORE) or after ($AFTER) commit not in local history (force-push/shallow?) -> full matrix (fail-closed)" >&2
    echo "run=true"
    exit 0
fi

if ! changed=$(git diff --name-only "$BEFORE" "$AFTER" 2>/dev/null); then
    echo "fast-path: git diff failed -> full matrix (fail-closed)" >&2
    echo "run=true"
    exit 0
fi

if [ -z "$changed" ]; then
    echo "fast-path: empty diff between $BEFORE and $AFTER -> full matrix (fail-closed)" >&2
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

echo "fast-path: all $count changed file(s) are ledger/briefs/docs/root-md -> run=false (Go & web matrices skip; ci-checks still runs)" >&2
echo "run=false"
