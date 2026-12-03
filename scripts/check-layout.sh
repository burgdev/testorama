#!/usr/bin/env bash
# check-layout.sh — the repository-layout pin behind openspec change
# fix-repo-layout (design R-RL7; the owner's ruling of 2026-12-03,
# "Yes to fix repo layout").
#
# Law (every violation is named with its path; a red names ALL of them):
#   1. .captures/ and .lane-screenshots/ are ABSENT from the index and
#      IGNORED by the tree's own .gitignore files (R-RL1: lane evidence
#      lives untracked under _work/shots/);
#   2. .serena/ is absent (R-RL2: a disabled MCP server's config);
#   3. docs/ is absent (R-RL3: one docs home, docs-site/ — the
#      generator stages into docs-site/.generated/docs-cli/);
#   4. plugins/examples/ is absent and examples/plugins/ holds the six
#      examples (R-RL4: one home for examples);
#   5. sdk/ is absent (R-RL5: the SDK is not shipped; the contract is
#      internal/plugin/protocol.go);
#   6. no ELF is tracked under examples/plugins/ (a build output is
#      never committed; txt-report/txt-report is a shell script and
#      stays).
#
# It reads the INDEX, never a checkout's disk: existing checkouts keep
# the machine-local docs/_docs-cli/ and .captures/ on disk, and a disk
# check would red every one of them. Two listings, as
# scripts/check-vocabulary.sh does:
#   - in a repository (`just _ci`, a lane's run): `git ls-files` is the
#     tracked set, the index blob (`git cat-file -p :<path>`) the
#     content, `git check-ignore --no-index` the rules;
#   - in `just _check-committed-full`'s `git archive` extract there is
#     no .git (`git ls-files` and `git check-ignore` exit 128 there): the
#     tree walk is the tracked set at the sha (.gitattributes has no
#     export-ignore) and the file itself the content; a throwaway
#     `git init -q` lets `git check-ignore --no-index` read the extract's
#     own .gitignore files (the .git it makes is removed again on exit).
# An empty file list is a BROKEN GATE, never a clean one.
#
# Usage: bash scripts/check-layout.sh   (exit 0 = clean; 1 = violations)
set -euo pipefail

in_repo=1
if git rev-parse --show-toplevel >/dev/null 2>&1; then
  cd "$(git rev-parse --show-toplevel)"
  # core.quotePath=false: a non-ASCII name would otherwise print
  # C-quoted (".captures/\303\274ber.png") and match no prefix below —
  # a tracked file the pin never sees (the review's I1).
  list_files() { git -c core.quotePath=false ls-files; }
  # The first bytes of the content as INDEXED (a checkout's copy may
  # differ from the index; the index is the tracked truth).
  content_head() { git cat-file -p ":$1" 2>/dev/null | head -c 4 || true; }
else
  # No git repository (the committed-tree battery's `git archive`
  # extract): the tree IS the tracked set at the sha. Two refusals
  # before anything is walked or made: a .git that is already here
  # while rev-parse fails is a broken repository, not an extract (never
  # remove what this script did not make); and this script must be the
  # tree's own scripts/ copy, or the walk would read the wrong root.
  self="$(cd "$(dirname "$0")" && pwd -P)/$(basename "$0")"
  cd "$(dirname "$0")/.."
  if [ -e .git ]; then
    echo "layout: a .git is here but git rev-parse fails — a broken repository, not an archive extract; refusing to touch it" >&2
    exit 1
  fi
  if [ ! "$self" -ef "$PWD/scripts/$(basename "$0")" ]; then
    echo "layout: this copy ($self) is not the tree's scripts/$(basename "$0") — the walk would read the wrong root; run it as scripts/$(basename "$0") from the tree's root, or from a repository" >&2
    exit 1
  fi
  in_repo=0
  list_files() { find . \( -type f -o -type l \) -not -path './.git/*' | sed 's|^\./||' | sort; }
  content_head() { head -c 4 -- "$1" 2>/dev/null || true; }
fi
mapfile -t files < <(list_files)

# An empty (or near-empty) file list is a BROKEN GATE, not a clean one:
# `git ls-files` prints nothing in a repository-less directory and the
# checks below would walk nothing while printing OK.
if [[ ${#files[@]} -lt 100 ]]; then
  echo "layout: only ${#files[@]} file(s) walked — the file source is broken (git missing? run from the repository or an extract), refusing to pass" >&2
  exit 1
fi

# The rules, in the extract mode only: a throwaway repository whose
# .gitignore files are the extract's own (git reads them from the work
# tree). Made after the listing above, removed on every exit path.
if [[ $in_repo -eq 0 ]]; then
  git init -q .
  trap 'rm -rf .git' EXIT
fi

status=0
viol() { echo "layout: $*" >&2; status=1; }

# under <dir>: the tracked paths under <dir>/ (no trailing slash), one a line.
under() { printf '%s\n' "${files[@]}" | grep -E "^${1//./\\.}/" || true; }

# ignored_by_tree <path>: exit 0 when one of the tree's OWN .gitignore
# files ignores <path>. git check-ignore -v names the file the deciding
# pattern comes from: a .gitignore under the root, never .git/info/exclude
# or a machine-global file — a rule that is not committed is not the
# tree's, and green on one machine would be red on the next.
ignored_by_tree() {
  local src
  src=$(git check-ignore -v --no-index -- "$1" 2>/dev/null) || return 1
  src=${src%%$'\t'*} # the source:line:pattern half
  src=${src%%:*}
  case "$src" in
    /*|.git/info/exclude|*/info/exclude) return 1 ;;
    *.gitignore) return 0 ;;
    *) return 1 ;;
  esac
}

# named <paths>: up to ten paths, space-joined, and the count of the rest.
named() {
  local n=$#
  if ((n > 10)); then
    printf '%s … (+%d more; git ls-files in a checkout lists them)' "${*:1:10}" "$((n - 10))"
  else
    printf '%s' "$*"
  fi
}

# 1. The screenshot directories (R-RL1).
for d in .captures .lane-screenshots; do
  mapfile -t tracked < <(under "$d")
  parts=()
  if (( ${#tracked[@]} > 0 )); then
    parts+=("tracked (${#tracked[@]} file(s): $(named "${tracked[@]}"))")
  fi
  if ! ignored_by_tree "$d/x.png"; then
    parts+=("a hypothetical $d/x.png is ignored by no .gitignore of the tree")
  fi
  if (( ${#parts[@]} > 0 )); then
    msg=${parts[0]}
    (( ${#parts[@]} < 2 )) || msg+=" and ${parts[1]}"
    viol "$d/: $msg — R-RL1: lane evidence lives untracked under _work/shots/ (git rm --cached it; the root .gitignore carries the rule)"
  fi
done

# 2, 3, 5. The deleted trees.
for entry in \
  ".serena|R-RL2: deleted (a disabled MCP server's config)" \
  "docs|R-RL3: one docs home, docs-site/ (cmd/gendocs-cli stages into docs-site/.generated/docs-cli/)" \
  "plugins/examples|R-RL4: the examples live under examples/plugins/" \
  "sdk|R-RL5: deleted (the SDK is not shipped; the contract is internal/plugin/protocol.go)"; do
  d=${entry%%|*}
  why=${entry#*|}
  mapfile -t tracked < <(under "$d")
  if (( ${#tracked[@]} > 0 )); then
    viol "$d/: tracked (${#tracked[@]} file(s): $(named "${tracked[@]}")) — $why"
  fi
done

# 4. The six examples under one home (R-RL4).
six=(ai-verdict ci-feedback defect-automation email hello txt-report)
missing=()
for name in "${six[@]}"; do
  # under, never `... | grep -q`: -q exits at the first match, the
  # writer dies of SIGPIPE, and under pipefail the MATCH reads as a miss.
  if [[ -z $(under "examples/plugins/$name") ]]; then
    missing+=("$name")
  fi
done
if (( ${#missing[@]} > 0 )); then
  viol "examples/plugins/: holds $(( ${#six[@]} - ${#missing[@]} )) of the six (missing: ${missing[*]}) — R-RL4: the six examples live under examples/plugins/"
fi

# 6. No tracked ELF under examples/plugins/ (R-RL4: the committed build
# output was removed rather than moved; the magic bytes, read from the
# index blob in a repository and from the file in an extract).
while IFS= read -r f; do
  if [[ "$(content_head "$f")" == $'\x7fELF' ]]; then
    viol "examples/plugins/: a tracked ELF: $f — a build output is never committed (git rm it; txt-report/txt-report is a shell script and stays)"
  fi
done < <(under examples/plugins)

if [[ $status -ne 0 ]]; then
  echo "layout: the repository layout drifted — fix-repo-layout (design R-RL1 to R-RL5) is the law; every violation above names its path" >&2
  exit 1
fi
if [[ $in_repo -eq 1 ]]; then whence="the index"; else whence="the tree"; fi
echo "layout: OK — ${#files[@]} files walked ($whence): .captures/ and .lane-screenshots/ untracked and ignored; .serena/, docs/, plugins/examples/ and sdk/ absent; examples/plugins/ holds the six; no ELF tracked under it"
