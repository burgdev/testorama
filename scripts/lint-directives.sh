#!/usr/bin/env bash
# lint-directives.sh: the lint gate's directive-form guard.
#
# Usage:
#   bash scripts/lint-directives.sh
#
# THE LAW (openspec fix-lint-gate, "The lint gate is honest"; carried
# whole by fix-lint-gosec, "The lint gate is plain and guarded", RULING
# R-LG-10): the lint SHALL refuse, before the linter runs, a `//nolint`
# directive whose linter list carries anything but linter names, commas
# and the blanks around them (a reason written without the `//`
# separator is read as linter names, so the suppression is void),
# naming the file and the line. A comment or a string that quotes the
# bad form is resolved by rewording, never by weakening the refusal.
#
# THE ORIGIN: the guard was step 1 of scripts/lint-baseline.sh (openspec
# fix-lint-gate, design 6.3), the lint gate's baseline script, from
# 2026-11-29 to 2026-12-04. The debt list it compared against was
# emptied by the four debt changes (fix-lint-mechanical,
# fix-lint-resources, fix-lint-context and fix-lint-gosec), and the last
# deleted the script and the file; deleting the guard with them would
# have broken the law and reopened the door the lint gate closed (33
# void directives the config had taught). So the guard moved here
# VERBATIM: the file walk's two branches, the fewer-than-ten refusal,
# the awk block and its regex, the red line naming file and line.
#
# THE CALLERS: the `lint` recipe (justfile) runs this script and then
# the plain `golangci-lint run ./...`, as two statements under `set -e`
# (a failure of the guard exits the recipe wherever it sits); the
# committed-tree battery runs the recipe. This script never runs the
# linter and needs none of its tools (neither golangci-lint nor jq): it
# walks, it reads, it answers.
#
# Exit 0: no void directive (one green line). Exit 1: each void
# directive named on its own red line, then one summary line. Exit 2: a
# usage error. A source it cannot walk is refused, never passed.
#
# WHY A GUARD AND NOT NOLINTLINT (fix-lint-gate, design 6.3): nolintlint
# caught 2 of the 33, and the linter's own filter only WARNS (the void
# directive leaves the finding on its line reported and prints
# `Found unknown linters in //nolint directives`). THE GUARD IS TEXTUAL,
# the linter's parser is not: golangci reads comments only, this guard
# reads every line, so a Go comment or a string that QUOTES the bad
# form (a line holding `//nolint:` and, after it, a dash and the
# reason's words) is refused too. Such a hit is resolved by REWORDING
# the line (the bad form is described, never quoted, on a `//nolint:`
# line), never by weakening the guard: a guard with an exception is the
# next void directive's door.

set -euo pipefail
export LC_ALL=C

fail() { echo "lint-directives: $*" >&2; exit 1; }
fail_with() { local code="$1"; shift; echo "lint-directives: $*" >&2; exit "$code"; }

[ $# -eq 0 ] || fail_with 2 "too many arguments (usage: scripts/lint-directives.sh)"

# Run from the repository root (the guard names files relative to it):
# the script's own parent, tested for a `.git` AT THAT ROOT. Never
# git's upward walk: an extract placed inside a checkout would then read
# the outer tree and answer for it (the review's probe). The guard runs
# over the tree this script belongs to, or not at all.
cd "$(dirname "$0")/.." || fail "cannot enter the repository root"
in_checkout=0
if [ -e .git ] && git rev-parse --show-toplevel >/dev/null 2>&1; then in_checkout=1; fi

tmp="${TMPDIR:-/tmp}"
mkdir -p "$tmp"

# Declared before the trap, empty until the walk: under `set -u` the
# trap's `rm -f "$files"` meets no unbound variable on a `fail` that
# precedes the walk.
files=""
cleanup() { rm -f "$files"; }
trap cleanup EXIT

# The Go files: git ls-files in a checkout (the tracked files and the
# untracked ones no rule ignores, since the linter lints those too); in
# an extract (the committed-tree battery's git archive has no .git)
# find, with the vocabulary gate's exclusions (scripts/check-vocabulary.sh).
go_files() {
  if [ "$in_checkout" = 1 ]; then
    git ls-files --cached --others --exclude-standard -- '*.go'
  else
    find . -type f -name '*.go' -not -path '*/.git/*' | sed 's|^\./||' \
      | grep -vE '(^|/)(archive|_work|node_modules|_site|vendor)(/|$)|^web/dist/|(^|/)\.venv(/|$)|\.min\.(js|css)$' || true
  fi
}

# The guard. For every line holding `//nolint:`, the text between the
# colon and the next `//` (or the end of the line) is the linter list:
# trimmed, it must be linter names separated by commas (the blanks
# around a comma allowed: golangci trims each name). Fewer than ten
# files walked is a broken source, not a clean one.
guard_directives() {
  local walked hits hit
  files="$(mktemp "$tmp/lint-directives.XXXXXX")"
  go_files > "$files"
  walked="$(wc -l < "$files")"
  if [ "$walked" -lt 10 ]; then
    fail "only $walked Go file(s) walked: the file source is broken (git missing? run from the repository or an extract); refusing to pass"
  fi
  hits=0
  while IFS= read -r f; do
    [ -f "$f" ] || continue
    while IFS= read -r hit; do
      echo "lint-directives: $hit" >&2
      hits=$((hits + 1))
    done < <(awk '
      index($0, "//nolint:") {
        rest = $0
        while (match(rest, /\/\/nolint:/)) {
          after = substr(rest, RSTART + RLENGTH)
          p = index(after, "//")
          list = after
          if (p > 0) list = substr(after, 1, p - 1)
          gsub(/^[[:space:]]+|[[:space:]]+$/, "", list)
          if (list !~ /^[a-z0-9_]+([[:space:]]*,[[:space:]]*[a-z0-9_]+)*$/) {
            printf "void //nolint directive at %s:%d: the linter list is read up to the first //; write //nolint:<linter> // <reason>\n", FILENAME, FNR
          }
          rest = after
        }
      }' "$f")
  done < "$files"
  rm -f "$files"; files=""
  [ "$hits" -eq 0 ] || fail "RED: $hits void //nolint directive(s), nothing linted"
  echo "lint-directives: green: $walked Go file(s) walked, no void //nolint directive"
}

guard_directives
