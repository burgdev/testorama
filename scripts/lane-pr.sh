#!/usr/bin/env bash
# lane-pr.sh — THE MASTER'S PULL REQUEST COMMAND (openspec add-pr-workflow,
# design section 3): the only caller of GitHub's merge and commit-status
# calls in the repository.
#
# Usage:
#   bash scripts/lane-pr.sh open <change>
#       Pushes the branch <change> and opens the draft from the workspace's
#       _work/pr.md: a `Title:` line (the changelog line, no em dash), a
#       `Labels:` line (exactly one type: label, or INTERNAL; domain: labels
#       beside it), an empty line, then the body, with the owner's request
#       verbatim under a heading that says `owner's request`.
#   bash scripts/lane-pr.sh approve <change> <reviewed commit> [--folds <path>...]
#       Sets lane-review on the pull request's head. It carries over from the
#       reviewed commit only when the head, openspec/ left out, is what was
#       read, or that with main merged into it without a conflict; a named
#       verbatim fold is excepted.
#   bash scripts/lane-pr.sh merge <change> [--cure <the red it cures>]
#       Arms the squash for the exact head it read. GitHub merges when ci,
#       lane-review and the security gates are green.
#   bash scripts/lane-pr.sh disarm <change>
#       Cancels an armed merge.
#   just lane-pr <verb> ...
#   dev lane pr <verb> ...
#
# It acts as the bot's app and refuses under any other identity: a required
# check bound to the app is not met by a user's token. stdout carries ONE
# line on success; every failure is on stderr and ends non-zero.

set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
root="$(cd "$here/.." && pwd)"
bot='tbxy-agent[bot]'
required=(ci lane-review 'just security (all gates)')

usage() {
    sed -n '/^# Usage:/,/^# It acts as/p' "$0" | sed '$d; s/^# \{0,1\}//' >&2
    exit 2
}

fail() { printf 'lane-pr: %s\n' "$*" >&2; exit 1; }
note() { printf 'lane-pr: %s\n' "$*" >&2; }

work=""
cleanup() { if [ -n "$work" ]; then rm -rf "$work"; fi; }
trap cleanup EXIT

# py <program> [args...]: python3 with `d` bound to the JSON on stdin; the
# program rides -c.
py() {
    python3 -c 'import json, sys
d = json.load(sys.stdin)
exec(sys.argv.pop(1))' "$@"
}

# identity: gh acts as the bot's app, or nothing is done.
identity() {
    local out login
    out="$(gh api graphql -f query='query{viewer{login}}')" ||
        fail "refused: gh's identity could not be read (above): every verb acts as $bot. Nothing was done"
    login="$(printf '%s' "$out" | py 'print(d["data"]["viewer"]["login"])')" ||
        fail "refused: gh's answer names no identity: every verb acts as $bot. Nothing was done"
    [ "$login" = "$bot" ] ||
        fail "refused: gh acts as $login, not as $bot, the bot's app (a shell's own token is a user's). Nothing was done"
}

# pull <verb> <change>: the open pull request of the branch against main;
# sets number and head.
pull() {
    local out state base
    out="$(gh pr view "$2" --json number,headRefOid,state,baseRefName)" ||
        fail "$1: no pull request of $2 could be read (above)"
    read -r number head state base < <(printf '%s' "$out" |
        py 'print(d["number"], d["headRefOid"], d["state"], d["baseRefName"])') ||
        fail "$1: gh's answer for the pull request of $2 could not be read"
    [ "$state" = OPEN ] || fail "$1: the pull request #$number of $2 is $state, not open"
    [ "$base" = main ] || fail "$1: the pull request #$number of $2 is against $base, not main"
}

open_draft() {
    local change="$1" ws md title label url repo
    local labels=()
    ws="$(git -C "$root" worktree list --porcelain |
        awk -v r="branch refs/heads/$change" '$1 == "worktree" { w = substr($0, 10) } $0 == r { print w; exit }')"
    [ -n "$ws" ] || fail "open: no worktree is on branch $change. Nothing was done"
    md="$ws/_work/pr.md"
    [ -f "$md" ] || fail "open: there is no _work/pr.md at $md (Title:, Labels:, an empty line, the body). Nothing was done"
    # the title and the labels on stdout, the body into a file of its own
    python3 - "$md" "$work/body.md" >"$work/head" <<'PY' || fail "open: $md is refused (above). Nothing was pushed or opened"
import re, sys

lines = open(sys.argv[1], encoding="utf-8").read().splitlines()
fields, at = {}, 0
while at < len(lines) and lines[at].strip():
    m = re.match(r"(Title|Labels):\s*(.*?)\s*$", lines[at])
    if not m:
        break
    fields[m.group(1)] = m.group(2)
    at += 1
body = lines[at:]
labels = [l.strip() for l in fields.get("Labels", "").split(",") if l.strip()]
types = [l for l in labels if l.startswith("type:")]

wrong = []
if not fields.get("Title"):
    wrong.append("there is no Title: line (the changelog line, in plain words)")
elif "\u2014" in fields["Title"]:
    wrong.append("the title holds an em dash")
if len(types) > 1 or (not types and "INTERNAL" not in labels):
    wrong.append("the labels hold %d type: labels: exactly one, or INTERNAL" % len(types))
request, said = False, False
for line in body:
    if re.match(r"#{1,6}\s", line):
        request = re.search(r"owner.s request", line, re.I) is not None
    elif request and line.strip():
        said = True
if not said:
    wrong.append("the body lacks the owner's request: a heading that says `owner's request`, the words verbatim under it")
if wrong:
    for w in wrong:
        print("lane-pr: " + w, file=sys.stderr)
    sys.exit(1)
with open(sys.argv[2], "w", encoding="utf-8") as f:
    f.write("\n".join(body).strip("\n") + "\n")
print(fields["Title"])
for label in labels:
    print(label)
PY
    {
        IFS= read -r title
        while IFS= read -r label; do labels+=(--label "$label"); done
    } <"$work/head"

    # the push is the bot's too: over https git asks gh for the credential
    # (over SSH it asks nothing and pushes under the box's own key)
    repo="$(gh repo view --json url | py 'print(d["url"])')" ||
        fail "open: the repository's https address could not be read (above): nothing was pushed or opened"
    git -C "$ws" -c credential.helper= -c 'credential.helper=!gh auth git-credential' \
        -c remote.origin.pushurl= -c "remote.origin.pushurl=$repo.git" \
        push -u origin "refs/heads/$change:refs/heads/$change" >&2 ||
        fail "open: git push of $change failed (above): nothing was opened"
    url="$(gh pr create --draft --base main --head "$change" --title "$title" --body-file "$work/body.md" "${labels[@]}")" ||
        fail "open: gh pr create failed (above); the branch $change is pushed"
    echo "lane-pr: opened the draft of $change: $url"
}

approve() {
    local change="$1" reviewed="$2" read_at base code path fold hand="" moved=""
    shift 2
    local folds=()
    if [ "$#" -gt 0 ]; then
        if [ "$1" != --folds ] || [ "$#" -lt 2 ]; then usage; fi
        shift
        folds=("$@")
        for fold in "${folds[@]}"; do
            [[ "$fold" != -* ]] || fail "approve: --folds takes paths, and $fold is a flag. Nothing was set"
        done
    fi
    pull approve "$change"
    git -C "$root" fetch -q origin main "$change" >&2 ||
        fail "approve: git fetch origin main $change failed (above): nothing was set"
    git -C "$root" cat-file -e "$head^{commit}" 2>/dev/null ||
        fail "approve: the head $head of #$number is not here after the fetch: nothing was set"
    # a ref's name would resolve to a head nobody read
    [[ "$reviewed" =~ ^[0-9a-f]{7,40}$ ]] ||
        fail "approve: $reviewed is no commit id: name the commit the reviewers read. Nothing was set"
    read_at="$(git -C "$root" rev-parse --verify --quiet "$reviewed^{commit}")" ||
        fail "approve: $reviewed is no commit here: name the commit the reviewers read. Nothing was set"
    base="$(git -C "$root" merge-base refs/remotes/origin/main "$head")" ||
        fail "approve: the head of #$number and origin/main share no commit: nothing was set"

    # What was read, with the main the head holds merged into it: where that
    # merge is clean, the head must be that tree; where it conflicts, the
    # head was resolved by hand and those files were never read.
    code=0
    git -C "$root" merge-tree --write-tree -z --name-only --no-messages "$read_at" "$base" >"$work/merged" || code=$?
    [ "$code" -le 1 ] || fail "approve: git merge-tree ended $code: nothing was set"
    {
        IFS= read -r -d '' tree
        while IFS= read -r -d '' path; do
            case "$path" in openspec/* | '') continue ;; esac
            printf '%s\0' "$path"
        done
    } <"$work/merged" >"$work/hand"
    git -C "$root" diff --name-only --no-renames -z "$tree" "$head" -- . ':(exclude)openspec' >"$work/differs" ||
        fail "approve: git diff failed: nothing was set"

    # excepted <path>: a named fold
    excepted() {
        for fold in ${folds[@]+"${folds[@]}"}; do [ "$1" != "$fold" ] || return 0; done
        return 1
    }
    while IFS= read -r -d '' path; do
        excepted "$path" || hand="$hand $path"
    done <"$work/hand"
    while IFS= read -r -d '' path; do
        case " $hand " in *" $path "*) continue ;; esac
        excepted "$path" || moved="$moved $path"
    done <"$work/differs"
    if [ -n "$hand$moved" ]; then
        fail "approve: refused: the head ${head:0:12} of #$number is not what was read at ${read_at:0:12}.${hand:+ Resolved by hand:$hand.}${moved:+ Changed since:$moved.} These files owe a re-check: approve the commit that is then read, or name a verbatim fold (--folds <path>...). Nothing was set"
    fi

    gh api --method POST "repos/{owner}/{repo}/statuses/$head" -f state=success -f context=lane-review -f "description=reviewed at ${read_at:0:12}" >/dev/null ||
        fail "approve: the status could not be set on $head (above)"
    echo "lane-pr: lane-review is green on ${head:0:12} of #$number (read at ${read_at:0:12})"
}

# main_is_green <cure>: main's newest ci run that completed and was not
# cancelled; a red one refuses, unless the cure names it.
main_is_green() {
    local cure="$1" out newest conclusion id sha
    out="$(gh run list --workflow ci.yaml --branch main --status completed --limit 50 --json conclusion,createdAt,databaseId,event,headSha)" ||
        fail "merge: refused: main's ci runs could not be read (above): nothing was armed"
    # a pull request whose branch is named main is no run of main
    newest="$(printf '%s' "$out" | py '
runs = [r for r in d if r["event"] in ("push", "workflow_dispatch", "schedule") and r["conclusion"] not in ("cancelled", "skipped")]
if runs:
    r = max(runs, key=lambda r: r["createdAt"])
    print(r["conclusion"], r["databaseId"], r["headSha"])
')" || fail "merge: refused: gh's answer for main's ci runs could not be read: nothing was armed"
    read -r conclusion id sha <<<"$newest" || true
    if [ "$conclusion" = success ]; then
        if [ -n "$cure" ]; then note "main is green: --cure changes nothing"; fi
    elif [ -n "$cure" ]; then
        note "main: ${id:+ci run $id ended $conclusion; }merging as the cure of: $cure"
    elif [ -z "$newest" ]; then
        fail "merge: refused: no ci run on main completed without being cancelled among the newest 50: main's state is unknown. Nothing was armed"
    else
        fail "merge: refused: main is red: ci run $id on ${sha:0:12} ended $conclusion. Only its cure merges: --cure \"<the red it cures>\". Nothing was armed"
    fi
}

# main_requires_the_checks: on a branch with no required check gh merges at
# once.
main_requires_the_checks() {
    local out missing
    out="$(gh api "repos/{owner}/{repo}/rules/branches/main")" ||
        fail "merge: refused: the rules of main could not be read (above): nothing was armed"
    missing="$(printf '%s' "$out" | py '
named = {c["context"] for r in d if r.get("type") == "required_status_checks" for c in r["parameters"]["required_status_checks"]}
print(", ".join(c for c in sys.argv[1:] if c not in named))
' "${required[@]}")" || fail "merge: refused: gh's answer for the rules of main could not be read: nothing was armed"
    [ -z "$missing" ] ||
        fail "merge: refused: main does not require $missing by name. Cure: the settings of main (add-pr-workflow, design section 7); until then merge by hand after reading all three checks. Nothing was armed"
}

merge() {
    local change="$1" cure="" out
    shift
    if [ "$#" -gt 0 ]; then
        [ "$1" = --cure ] || usage
        cure="${2:-}"
        if [ "$#" -ne 2 ] || [ -z "$cure" ]; then fail "merge: --cure takes one word or one quoted name: the red it cures"; fi
    fi
    pull merge "$change"
    out="$(gh api "repos/{owner}/{repo}/commits/$head/statuses?per_page=100")" ||
        fail "merge: refused: the statuses of $head could not be read, so no lane-review (above): nothing was armed"
    # GitHub answers the newest first
    printf '%s' "$out" | py '
newest = next((s for s in d if s["context"] == "lane-review"), None)
sys.exit(0 if newest and newest["state"] == "success" else 1)
' || fail "merge: refused: the head ${head:0:12} of #$number carries no green lane-review (just lane-pr approve $change <reviewed commit>). Nothing was armed"
    main_is_green "$cure"
    main_requires_the_checks
    gh pr merge "$number" --squash --auto --match-head-commit "$head" >&2 ||
        fail "merge: gh did not arm the merge of #$number at ${head:0:12} (above)"
    echo "lane-pr: armed the squash of #$number at ${head:0:12}: GitHub merges when ci, lane-review and the security gates are green"
}

disarm() {
    pull disarm "$1"
    gh pr merge "$number" --disable-auto >&2 ||
        fail "disarm: gh did not cancel the armed merge of #$number (above): read the pull request"
    echo "lane-pr: disarmed #$number: it merges no more by itself"
}

verb="${1:-}"
case "$verb" in
    open | disarm) [ "$#" -eq 2 ] || usage ;;
    approve) [ "$#" -ge 3 ] || usage ;;
    merge) [ "$#" -ge 2 ] || usage ;;
    *) usage ;;
esac
shift

for tool in git gh python3; do
    command -v "$tool" >/dev/null 2>&1 || fail "$tool is not on PATH"
done
printf '%s' "$1" | grep -Eq '^[A-Za-z0-9][A-Za-z0-9._-]*$' || fail "$verb: $1 is not a change's name"
work="$(mktemp -d "${TMPDIR:-/tmp}/lane-pr.XXXXXX")"
# gh reads {owner}/{repo} from the repository it stands in
cd "$root"
identity

case "$verb" in
    open) open_draft "$@" ;;
    approve) approve "$@" ;;
    merge) merge "$@" ;;
    disarm) disarm "$@" ;;
esac
