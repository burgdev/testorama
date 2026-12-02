#!/usr/bin/env bash
# lint-baseline.sh: the lint gate's baseline, a dated debt list
# (openspec fix-lint-gate, design 4 and 5).
#
# Usage:
#   bash scripts/lint-baseline.sh check   # the default: `just lint` and
#                                         # the committed-tree battery
#   bash scripts/lint-baseline.sh write   # the master alone, at landing
#
# The file (scripts/lint-baseline.txt by default, or $LINT_BASELINE) is
# a DATED DEBT LIST, not a ratchet: a header naming the day, the sha and
# the owner changes, then one sorted line per key,
# `<package directory> <linter> <count>`. Only the master writes it, at
# landing, downward: `write` refuses a new key or a higher count, lowers
# a count that fell, drops a key at zero, and with no file present it
# writes the born baseline. A lane never edits the file; it reads its
# gate through the scratch route (LINT_BASELINE=$TMPDIR/<change>-baseline.txt,
# a copy of the committed file it lowers with `write` on its own tree;
# design 4.1 and design 10). The debt changes fix-lint-mechanical,
# fix-lint-resources, fix-lint-context and fix-lint-gosec drive the keys
# to zero; the last deletes this script and the file, and `just lint`
# returns to the plain run.
#
# `check`, step by step (design 4.2):
#   1. The directive-form guard (design 6.3): a `//nolint:` line whose
#      linter list (the text between the colon and the next `//`) is
#      not linter names separated by commas is VOID (its reason is read
#      as linter names, so the suppression is lost); the script fails
#      naming the file and the line, before the linter runs. The guard
#      is textual: a comment or a string that quotes the bad form is
#      refused too, and is resolved by rewording, never by an exception.
#   2. The run: golangci-lint with JSON output, FAIL_ON_WARNINGS=1 in
#      its environment, its text output on stdout (every finding, the
#      caps are off), on a FRESH, PRIVATE cache: `GOLANGCI_LINT_CACHE`
#      is pointed at an empty directory the script creates for this one
#      run and removes afterwards (the caller's own setting is never
#      read), because a reused cache reuses per-package results after a
#      callee's body changed, so the interprocedural linters read stale
#      (openspec fix-lint-gate-fresh-cache, R-C1: a reused cache is
#      never evidence). Exit 0 or 1 means findings (none, or some) and
#      the comparison decides. Any other exit (a refused configuration,
#      a timeout, a typecheck failure) and any warning in the linter's
#      Report.Warnings (a dead exclusion rule, an unknown linter name in
#      a directive) fails the script with that code, and nothing is
#      compared.
#   3. The keys: (package directory, linter), counted.
#   4. The comparison with the file: a NEW KEY or a HIGHER count is red;
#      a count that fell with the file unchanged is red too (LOWER
#      WITHOUT LOWERING: the list stays tight); equal is green.
#   5. The verdict: one line per red key, then a summary naming the
#      file and its date; exit 1 on red.
# A tool the script needs and lacks (jq, golangci-lint) fails it, naming
# the tool: an oracle that cannot check refuses to pass.

set -euo pipefail
export LC_ALL=C

fail() { echo "lint-baseline: $*" >&2; exit 1; }
fail_with() { local code="$1"; shift; echo "lint-baseline: $*" >&2; exit "$code"; }
red() { echo "lint-baseline: RED: $*" >&2; }

mode="${1:-check}"
case "$mode" in
  check|write) ;;
  *) fail_with 2 "unknown mode '$mode' (usage: scripts/lint-baseline.sh [check|write])" ;;
esac
[ $# -le 1 ] || fail_with 2 "too many arguments (usage: scripts/lint-baseline.sh [check|write])"

# The file's route: LINT_BASELINE, or the committed file. Resolved to an
# absolute path before the script moves to the repository root, so a
# relative route given from elsewhere still names the same file.
baseline="${LINT_BASELINE:-scripts/lint-baseline.txt}"
case "$baseline" in /*) ;; *) baseline="$PWD/$baseline" ;; esac

# Run from the repository root (the linter reports paths relative to
# it): the script's own parent, tested for a `.git` AT THAT ROOT. Never
# git's upward walk: an extract placed inside a checkout would then read
# the outer tree and answer for it (the review's probe). The linter and
# the guard run over the tree this script belongs to, or not at all.
cd "$(dirname "$0")/.." || fail "cannot enter the repository root"
in_checkout=0
if [ -e .git ] && git rev-parse --show-toplevel >/dev/null 2>&1; then in_checkout=1; fi

tmp="${TMPDIR:-/tmp}"
mkdir -p "$tmp"

command -v golangci-lint >/dev/null \
  || fail "golangci-lint is not installed (just lint falls back to go vet, the reduced leg; this script does not)"
command -v jq >/dev/null \
  || fail "jq is not installed (the script reads the linter's JSON with it)"

json=""
files=""
# Declared before the trap, empty until step 2: under `set -u` the
# trap's `rm -rf "$cache"` meets no unbound variable on a `fail` that
# precedes the run (the guard, `parse_file`, the walked-files floor).
cache=""
cleanup() { rm -f "$json" "$files"; rm -rf "$cache"; }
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

# Step 1, the directive-form guard. For every line holding `//nolint:`,
# the text between the colon and the next `//` (or the end of the line)
# is the linter list: trimmed, it must be linter names separated by
# commas (the blanks around a comma allowed: golangci trims each name).
# Fewer than ten files walked is a broken source, not a clean one.
guard_directives() {
  local walked hits hit
  files="$(mktemp "$tmp/lint-baseline.XXXXXX")"
  go_files > "$files"
  walked="$(wc -l < "$files")"
  if [ "$walked" -lt 10 ]; then
    fail "only $walked Go file(s) walked: the file source is broken (git missing? run from the repository or an extract); refusing to pass"
  fi
  hits=0
  while IFS= read -r f; do
    [ -f "$f" ] || continue
    while IFS= read -r hit; do
      echo "lint-baseline: $hit" >&2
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
}

# The recorded keys, validated: `#` lines are comments, every other
# line is `<package directory> <linter> <count>` with a positive
# integer count, no key twice, the keys in byte order. Anything else
# fails the script. An absent file is the empty list.
parse_file() {
  local f="$1" n=0 prev="" rec d l c
  [ -f "$f" ] || return 0
  while IFS= read -r rec || [ -n "$rec" ]; do
    n=$((n + 1))
    case "$rec" in '#'*) continue ;; esac
    if ! [[ "$rec" =~ ^[^[:space:]]+\ [a-z0-9_]+\ [0-9]+$ ]]; then
      fail "$f:$n: a line of the wrong shape (expected <package directory> <linter> <count>): '$rec'"
    fi
    read -r d l c <<<"$rec"
    [ "$c" -gt 0 ] || fail "$f:$n: a count of zero ($d $l): a key at zero is dropped, never written"
    if [ -n "$prev" ]; then
      [ "$d $l" != "$prev" ] || fail "$f:$n: the key '$d $l' is written twice"
      [[ "$d $l" > "$prev" ]] || fail "$f:$n: '$d $l' sorts before '$prev': the file is not sorted"
    fi
    prev="$d $l"
    echo "$rec"
  done < "$f"
}

# The file's date for the verdict: the latest regeneration's day, else
# the birth's, else the file is undated (the master always dates it).
file_date() {
  local f="$1" d
  [ -f "$f" ] || { echo "absent: the empty list"; return; }
  d="$(grep -m1 -E '^# Regenerated [0-9]{4}-[0-9]{2}-[0-9]{2} ' "$f" | awk '{print $3}' || true)"
  [ -n "$d" ] || d="$(grep -m1 -E '^# Born [0-9]{4}-[0-9]{2}-[0-9]{2} ' "$f" | awk '{print $3}' || true)"
  echo "${d:-undated}"
}

# The file as a reader sees it: relative to the root when it is under
# it (the battery's pinned route), absolute otherwise (a lane's scratch).
show_path() {
  local p="$1"
  case "$p" in "$PWD"/*) p="${p#"$PWD"/}" ;; esac
  echo "$p"
}

guard_directives
recorded="$(parse_file "$baseline")"

# Step 2, the run, on a fresh, private cache (fix-lint-gate-fresh-cache,
# R-C1): the empty directory is created here and passed to the one run
# as a command prefix (no export, no subshell); the EXIT trap's cleanup
# removes it on every exit, SIGKILL excepted.
json="$(mktemp "$tmp/lint-baseline.XXXXXX")"
cache="$(mktemp -d "$tmp/lint-baseline-cache.XXXXXX")"
status=0
GOLANGCI_LINT_CACHE="$cache" FAIL_ON_WARNINGS=1 golangci-lint run ./... \
  --output.json.path "$json" --output.text.path stdout || status=$?
case "$status" in
  0|1) ;;
  *) fail_with "$status" "golangci-lint exited with $status (a failure the linter names above: a refused configuration, a timeout, a typecheck failure); nothing compared" ;;
esac
[ -s "$json" ] || fail "golangci-lint wrote no JSON output (exit $status); nothing compared"

# The warnings, from the JSON: on a tree with no findings
# FAIL_ON_WARNINGS=1 already made them exit 2; on a tree with findings
# the exit is 1 and only the JSON carries them.
warnings="$(jq -r '(.Report.Warnings // [])[] | "\(.Tag): \(.Text)"' "$json")"
if [ -n "$warnings" ]; then
  while IFS= read -r w; do red "golangci-lint warning: $w"; done <<<"$warnings"
  fail_with 2 "the linter warned (a dead exclusion rule, or an unknown linter in a //nolint directive); nothing compared"
fi

# Step 3, the keys: the package directory is dirname of the finding's
# file, a path from the root (an absolute path under the working
# directory made relative, a leading ./ dropped); the linter is its
# name. One line per key, in byte order.
grouped="$(jq -r --arg pwd "$PWD" '
  def reldir:
    sub("^\\./"; "")
    | if startswith($pwd + "/") then .[($pwd | length) + 1:] else . end
    | split("/") | .[0:-1] | join("/")
    | if . == "" then "." else . end;
  [(.Issues // [])[] | { dir: (.Pos.Filename | reldir), linter: .FromLinter }]
  | group_by([.dir, .linter])
  | map("\(.[0].dir) \(.[0].linter) \(length)")
  | .[]
' "$json" | sort)"
total="$(awk '{ s += $3 } END { print s + 0 }' <<<"$grouped")"
keys="$(grep -c . <<<"$grouped" || true)"

declare -A counted=() recorded_n=()
while read -r d l c; do [ -n "$d" ] || continue; counted["$d $l"]="$c"; done <<<"$grouped"
while read -r d l c; do [ -n "$d" ] || continue; recorded_n["$d $l"]="$c"; done <<<"$recorded"

all_keys="$(printf '%s\n' "${!counted[@]}" "${!recorded_n[@]}" | sort -u)"

# Step 4, the comparison. `write` refuses the rises and writes the rest
# (design 4.3); `check` reads every red key (design 4.2). With no file
# present, `write` is the birth: every key is written, none compared.
red_keys=0
present=0
[ -f "$baseline" ] && present=1
while IFS= read -r key; do
  [ -n "$key" ] || continue
  c="${counted[$key]:-0}"
  r="${recorded_n[$key]:-0}"
  if [ "$mode" = write ] && [ "$present" -eq 0 ]; then
    continue
  fi
  if [ "$r" -eq 0 ]; then
    red "$key: counted $c, recorded 0 (new key)"
    red_keys=$((red_keys + 1))
  elif [ "$c" -gt "$r" ]; then
    red "$key: counted $c, recorded $r"
    red_keys=$((red_keys + 1))
  elif [ "$c" -lt "$r" ]; then
    if [ "$mode" = write ]; then
      continue
    fi
    red "$key: counted $c, recorded $r (fell without the file being lowered)"
    red_keys=$((red_keys + 1))
  fi
done <<<"$all_keys"

if [ "$mode" = write ]; then
  if [ "$red_keys" -gt 0 ]; then
    red "write: refused, $red_keys key(s) would rise; nothing written (a count rises only through a deleted file, a visible diff the review refuses)"
    exit 1
  fi
  day="$(date +%Y-%m-%d)"
  if [ "$in_checkout" = 1 ] && sha="$(git rev-parse --short HEAD 2>/dev/null)"; then :; else sha="no sha (not a checkout)"; fi
  born=""
  if [ -f "$baseline" ]; then
    born="$(grep -m1 -E '^# Born ' "$baseline" || true)"
  fi
  [ -n "$born" ] || born="# Born $day at $sha: $total findings in $keys keys."
  {
    echo "# scripts/lint-baseline.txt: the lint gate's dated debt list"
    echo "# (openspec fix-lint-gate, design 5). One key a line, sorted:"
    echo "# <package directory> <linter> <count>. Written by the master only, at"
    echo "# landing, downward (scripts/lint-baseline.sh write). A lane never"
    echo "# edits it. The owner changes, by zone, drive the keys to zero:"
    echo "# fix-lint-mechanical, fix-lint-resources, fix-lint-context,"
    echo "# fix-lint-gosec; the last deletes this file and the script."
    echo "$born"
    if [ -f "$baseline" ]; then
      echo "# Regenerated $day at $sha: $total findings in $keys keys."
    fi
    [ -z "$grouped" ] || printf '%s\n' "$grouped"
  } > "$baseline.new"
  mv "$baseline.new" "$baseline"
  echo "lint-baseline: written: $(show_path "$baseline") ($day at $sha): $total findings in $keys keys"
  exit 0
fi

# Step 5, the verdict.
fdate="$(file_date "$baseline")"
if [ "$red_keys" -gt 0 ]; then
  red "$red_keys key(s) above the baseline ($(show_path "$baseline"), $fdate)"
  exit 1
fi
echo "lint-baseline: green: $total findings in $keys keys, none above the baseline ($(show_path "$baseline"), $fdate)"
