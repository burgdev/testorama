#!/usr/bin/env bash
# lane-workspace.sh — THE LANE WORKSPACE COMMAND (openspec
# lane-workspaces-workz): the only caller of workz and of the Paseo CLI in
# the repository.
#
# Usage:
#   bash scripts/lane-workspace.sh new <change> [<base>] [<box>]
#       The master's: a Paseo worktree workspace on branch <change>, cut
#       from <base> (origin/main by default), provisioned below, with the
#       lane's time box in minutes (60 by default, 180 at most). It runs
#       from the repository's main checkout or any of its worktrees.
#   bash scripts/lane-workspace.sh provision <path>
#       The steps, in this order and each once: the port block (workz sync
#       --isolated --no-install), the link to the shared install, the type
#       check's seed, the journey world's snapshot, the base's build, the
#       record (_work/lane.json). The cure of a workspace made without it.
#   bash scripts/lane-workspace.sh box <change> <minutes>
#       The master's: the next lane's time box in the same workspace; the
#       earlier ones stay in the record. A box is a clock the lane reads:
#       nothing is stopped when it ends.
#   bash scripts/lane-workspace.sh seeds
#       The master's, after a merge and at a beat that finds the journey
#       world older than 12 hours: the standing workspace on branch
#       lane-base comes to origin/main and makes the base build, the type
#       check's seed and, when it is old or its inputs moved, the journey
#       world. Nothing waits for it.
#   bash scripts/lane-workspace.sh release <change>
#       After Paseo archived the workspace: the registry entry goes
#       (workz done --no-reap --no-compose-down --force, for the registry
#       alone), a merged branch goes with it (its tip in origin/main, or
#       the head of a merged pull request), nothing is signalled.
#   bash scripts/lane-workspace.sh show <change>
#       What the registry, the branch and the record say.
#   just lane-new | lane-provision | lane-box | lane-seeds | lane-release | lane-show
#   dev lane <new | provision | box | seeds | release | show>
#
# WHAT IT NEVER CALLS: workz reap, doctor, run or start (a reap reaches ANY
# listener of a block, the lanes' servers included; doctor walks every
# allocation of the machine; run and start are refused by design), and it
# never syncs without --no-install (nothing in the flow installs). The pin
# is TestLaneWorkspaceScriptNeverCalls (cmd/devtool/lane_workspace_test.go).
#
# THE STREAMS. stdout carries ONE line on success: what was made or
# released. Every note, every warning and every failure is on stderr, and a
# failure ends non-zero: a refusal before anything is made names its cure; a
# failure after Paseo made the workspace names the step, the workspace id,
# its path and `just lane-provision <path>`, prints no success line and
# leaves the workspace as it is. Only the three seeds may be refused without
# failing the command (one line each).
#
# THE BOUND. `new` aims at ten seconds and ends within thirty; past thirty
# it still succeeds, and one line names its slowest step.
#
# WHO OWNS WHAT. workz owns the port blocks and their registry (a JSON file
# under the XDG config dir, else ~/.config, keyed <repo>/<branch slug>: the
# slug is src/isolation.rs's branch_to_slug); Paseo owns the worktree's life;
# the three seed scripts own their seeds, run from THIS script's tree and
# pointed at the workspace (the workspace may be cut from an older main).
# `seeds` alone runs the base workspace's OWN copies, at origin/main.

set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
root="$(cd "$here/.." && pwd)"
ceiling=9129 # the lane band's last port: the evidence pairs' bands start at 9130
box_default=60 box_max=180 # a lane's time box, in minutes
bound=30                   # the seconds `new` ends within

usage() {
    sed -n '/^# Usage:/,/^# WHAT IT NEVER CALLS/p' "$0" | sed '$d; s/^# \{0,1\}//' >&2
    exit 2
}

fail() { printf 'lane-workspace: %s\n' "$*" >&2; exit 1; }
note() { printf 'lane-workspace: %s\n' "$*" >&2; }

# lap <step>: the step that just ended; the slowest one is kept for the line
# `new` owes past its bound.
step_at="" slow_step="" slow_seconds=0
since() { awk -v a="$1" -v b="$2" 'BEGIN { printf "%.1f", b - a }'; }
lap() {
    local now took
    now="$(date +%s.%N)"
    took="$(since "${step_at:-$now}" "$now")"
    if awk -v a="$took" -v b="$slow_seconds" 'BEGIN { exit !(a > b) }'; then
        slow_step="$1"
        slow_seconds="$took"
    fi
    step_at="$now"
}

# The run's scratch directory, removed by any exit.
work=""
cleanup() { if [ -n "$work" ]; then rm -rf "$work"; fi; }
trap cleanup EXIT
scratch() { if [ -z "$work" ]; then work="$(mktemp -d "${TMPDIR:-/tmp}/lane-workspace.XXXXXX")"; fi; }

# json_of <statement over d>: python3 over stdin with `d` bound to the first
# JSON value found in it (a CLI may print a line before its object); exit 3
# when there is none. The program rides -c: stdin is the JSON's alone.
json_of() {
    python3 -c '
import json, sys
text = sys.stdin.read()
decoder = json.JSONDecoder()
d = None
for i, ch in enumerate(text):
    if ch in "{[":
        try:
            d, _ = decoder.raw_decode(text, i)
            break
        except ValueError:
            pass
if d is None:
    sys.exit(3)
exec(sys.argv[1])
' "$1"
}

# ls_field_of <field> <value> <wanted>: from `paseo workspace ls --json` on
# stdin, the wanted field of the entry whose <field> is <value> (a path is
# compared resolved on both sides); nothing when there is none.
ls_field_of() {
    LANE_FIELD="$1" LANE_VALUE="$2" LANE_WANTED="$3" python3 -c '
import json, os, sys
d = json.load(sys.stdin)
if isinstance(d, dict):
    d = d.get("workspaces") or []
field, wanted = os.environ["LANE_FIELD"], os.environ["LANE_WANTED"]
value = os.environ["LANE_VALUE"]
if field == "cwd":
    value = os.path.realpath(value)
for entry in d:
    got = entry.get(field) or ""
    if field == "cwd":
        got = os.path.realpath(got)
    if got == value:
        print(entry.get(wanted) or "")
        break
'
}

# slug <name>: workz's branch_to_slug (src/isolation.rs): lower case, every
# run of other characters one underscore, none at either end.
slug() { printf '%s' "$1" | tr '[:upper:]' '[:lower:]' | sed -E 's/[^a-z0-9]+/_/g; s/^_+//; s/_+$//'; }

# registry_file: where workz 0.15.0 keeps its allocations (dirs::config_dir:
# XDG_CONFIG_HOME when it is absolute, else ~/.config).
registry_file() {
    if [ -n "${XDG_CONFIG_HOME:-}" ] && [ "${XDG_CONFIG_HOME#/}" != "$XDG_CONFIG_HOME" ]; then
        echo "$XDG_CONFIG_HOME/workz/ports.json"
    else
        echo "$HOME/.config/workz/ports.json"
    fi
}

# registry_entry <key>: workz's entry as
# `branch<TAB>worktree_path<TAB>port<TAB>port_count<TAB>allocated_at`, or
# nothing and status 1 (no file, no entry).
registry_entry() {
    local file
    file="$(registry_file)"
    [ -f "$file" ] || return 1
    LANE_KEY="$1" python3 - "$file" <<'PY' || return 1
import json, os, sys
try:
    with open(sys.argv[1]) as f:
        registry = json.load(f)
except (OSError, ValueError):
    sys.exit(1)
entry = (registry.get("allocations") or {}).get(os.environ["LANE_KEY"])
if not entry:
    sys.exit(1)
print("\t".join(str(entry.get(k, "")) for k in ("branch", "worktree_path", "port", "port_count", "allocated_at")))
PY
}

# main_checkout: the parent of the common directory, from any worktree.
main_checkout() {
    local common
    common="$(git -C "$root" rev-parse --path-format=absolute --git-common-dir 2>/dev/null)" ||
        fail "not inside a git repository ($root): run this from the repository"
    dirname "$common"
}

need() { command -v "$1" >/dev/null 2>&1 || fail "$1 is not on PATH ($2)"; }

# holds_type_check <install>: the two packages the type seed keys on, their
# versions read as scripts/web-types-seed.sh reads them.
holds_type_check() {
    local pkg version
    [ -d "$1" ] || return 1
    for pkg in typescript vue-tsc; do
        version="$(sed -n 's/^[[:space:]]*"version":[[:space:]]*"\([^"]*\)".*/\1/p' "$1/$pkg/package.json" 2>/dev/null)" || return 1
        [ -n "$version" ] || return 1
    done
}

# shared_install: TESTORAMA_SHARED_WEB_MODULES, else the first tree in `git
# worktree list` whose web/node_modules is a real directory (not a link)
# holding a type check; its absolute, resolved path.
shared_install() {
    local line dir
    if [ -n "${TESTORAMA_SHARED_WEB_MODULES:-}" ]; then
        holds_type_check "$TESTORAMA_SHARED_WEB_MODULES" ||
            fail "the shared install: TESTORAMA_SHARED_WEB_MODULES=$TESTORAMA_SHARED_WEB_MODULES holds no installed type check (typescript and vue-tsc under it): point it at the shared install, or unset it to let the worktrees be read. Nothing was made"
        realpath "$TESTORAMA_SHARED_WEB_MODULES"
        return 0
    fi
    while IFS= read -r line; do
        dir="$line/web/node_modules"
        if [ -d "$dir" ] && [ ! -L "$dir" ] && holds_type_check "$dir"; then
            realpath "$dir"
            return 0
        fi
    done < <(git -C "$root" worktree list --porcelain | sed -n 's/^worktree //p')
    fail "the shared install: TESTORAMA_SHARED_WEB_MODULES is unset and no worktree's web/node_modules is a real directory holding a type check (the master's worktree holds one once its install ran there). Nothing was made. Cure: TESTORAMA_SHARED_WEB_MODULES=<that web/node_modules>"
}

# valid_name <change>: a name a branch and a workspace slug share.
valid_name() {
    printf '%s' "$1" | grep -Eq '^[A-Za-z0-9][A-Za-z0-9._-]*$' || return 1
    git -C "$root" check-ref-format "refs/heads/$1" 2>/dev/null
}

# name_taken <change>: why the name is taken, or nothing and status 1.
name_taken() {
    local change="$1" path
    if git -C "$root" rev-parse --verify --quiet "refs/heads/$change" >/dev/null; then
        echo "the branch $change exists"
        return 0
    fi
    while IFS= read -r path; do
        if [ "${path##*/}" = "$change" ]; then
            echo "a worktree named $change is at $path"
            return 0
        fi
    done < <(git -C "$root" worktree list --porcelain | sed -n 's/^worktree //p')
    if git -C "$root" worktree list --porcelain | grep -qx "branch refs/heads/$change"; then
        echo "a worktree has $change checked out"
        return 0
    fi
    return 1
}

# held_in_block <port> <end>: each port of the block a listener holds, as
# `port (pid N)`, or `port` when the holder is another user's, one per line
# (a port held on two addresses is named once, with its pid where one line
# carries it); `no-ss` when ss is not installed. The listeners are read
# without -p first (a tenth of a second); -p, which walks every process's
# sockets (a quarter of a second a call here), runs once, and only when a
# port of the block is held.
held_in_block() {
    local out="" port line pid held=""
    command -v ss >/dev/null 2>&1 || { echo "no-ss"; return 0; }
    out="$(ss -Htln 2>/dev/null | awk -v lo="$1" -v hi="$2" '$1 == "LISTEN" { n = split($4, a, ":"); p = a[n] + 0; if (p >= lo && p <= hi) print p }' | sort -n | uniq)" || out=""
    [ -n "$out" ] || { printf '%s' "$held"; return 0; }
    out="$(ss -Htlnp 2>/dev/null | awk -v lo="$1" -v hi="$2" '
        $1 == "LISTEN" {
            n = split($4, a, ":"); p = a[n] + 0
            if (p >= lo && p <= hi) {
                if (!(p in best) || ($0 ~ /pid=/ && best[p] !~ /pid=/)) best[p] = $0
            }
        }
        END { for (p in best) print p "\t" best[p] }' | sort -n)" || out=""
    while IFS=$'\t' read -r port line; do
        [ -n "$port" ] || continue
        pid=""
        if [[ "$line" =~ pid=([0-9]+) ]]; then pid=" (pid ${BASH_REMATCH[1]})"; fi
        held="$held$port$pid"$'\n'
    done <<<"$out"
    printf '%s' "$held"
}

# valid_box <minutes>: a whole number from 1 to box_max.
valid_box() {
    printf '%s' "$1" | grep -Eq '^[0-9]{1,3}$' || return 1
    [ "$((10#$1))" -ge 1 ] && [ "$((10#$1))" -le "$box_max" ]
}

# seed_step <script> <workspace> <what follows a silent failure>: one seed
# copied into the workspace; its lines pass through, and a refusal is one
# line, never a failure.
seed_step() {
    local out
    if ! out="$(bash "$here/$1" apply "$2" 2>&1)"; then
        if [ -z "$out" ]; then note "$1 apply ended non-zero and said nothing: $3"; fi
    fi
    if [ -n "$out" ]; then printf '%s\n' "$out" >&2; fi
}

# provision_workspace <path> [<box>]: the steps, each once; sets LANE_LINE, LANE_ID,
# LANE_PATH, LANE_PORT and LANE_PORT_END. A failing step ends the command,
# naming the step, the id, the path and the cure.
provision_workspace() {
    local given="$1" box="${2:-}" path real main common shared id out code branch port port_end held existed=""
    if [ -z "$step_at" ]; then step_at="$(date +%s.%N)"; fi
    [ -d "$given" ] || fail "provision: $given is not a directory"
    path="$(cd "$given" && pwd)"
    real="$(cd "$given" && pwd -P)"
    main="$(main_checkout)"
    common="$(git -C "$main" rev-parse --path-format=absolute --git-common-dir)"
    [ "$real" != "$(cd "$main" && pwd -P)" ] || fail "provision: $path is the main checkout: a lane workspace is a worktree of it"
    [ "$(git -C "$path" rev-parse --path-format=absolute --git-common-dir 2>/dev/null || true)" = "$common" ] ||
        fail "provision: $path is not a worktree of the repository at $main. Nothing was made"
    need workz "the port blocks are workz's"
    need paseo "the workspace's id is Paseo's"
    need python3 "the answers of workz and Paseo are JSON"
    shared="$(shared_install)"
    scratch

    # the workspace's id, read from Paseo by the path
    if ! id="$(paseo workspace ls --json --background 2>"$work/ls.err" | ls_field_of cwd "$real" workspaceId)"; then
        cat "$work/ls.err" >&2
        fail "the workspace's id: paseo workspace ls --json --background failed (its lines are above). Nothing was made at $path. Cure: read the daemon (paseo workspace ls --json --background), then just lane-provision $path"
    fi
    if [ -z "$id" ]; then
        cat "$work/ls.err" >&2
        fail "the workspace's id: paseo workspace ls --json --background names no workspace at $path (archived already, or another project's). Nothing was made there. Cure: a live workspace of another project is not provisioned from here; one that was archived is made anew (just lane-new)"
    fi

    lap "the workspace's id"

    # 1. the port block (workz owns it; the allocator reads its registry and
    #    no listener, so the block is read back and its listeners named)
    out="$(cd "$main" && workz sync --isolated --no-install --json "$path" 2>"$work/sync.err")" || {
        code=$?
        if [ -s "$work/sync.err" ]; then cat "$work/sync.err" >&2; fi
        if [ -n "$out" ]; then printf '%s\n' "$out" >&2; fi
        fail "the port block: workz's sync ended $code (workspace $id at $path). Cure: read its lines above, then just lane-provision $path"
    }
    if [ -s "$work/sync.err" ]; then cat "$work/sync.err" >&2; fi
    port="$(printf '%s' "$out" | json_of "print(d['isolation']['port'])" 2>/dev/null)" || port=""
    port_end="$(printf '%s' "$out" | json_of "e = d['isolation']; print(e['port_end'] if e.get('port_end') is not None else e['port'] + e.get('port_count', 10) - 1)" 2>/dev/null)" || port_end=""
    case "$port" in
        '' | *[!0-9]*)
            fail "the port block: workz's answer names no first port for the workspace $id at $path (its lines are above). Cure: read $path/.env.local, then just lane-provision $path"
            ;;
    esac
    case "$port_end" in
        '' | *[!0-9]*)
            fail "the port block: workz's answer names no last port for the workspace $id at $path (its lines are above). Cure: read $path/.env.local, then just lane-provision $path"
            ;;
    esac
    if [ "$port_end" -gt "$ceiling" ]; then
        branch="$(git -C "$path" symbolic-ref --short HEAD 2>/dev/null || echo "<its branch>")"
        fail "the port block: $port-$port_end ends above $ceiling, the ceiling of the lane band (the evidence pairs' bands start at $((ceiling + 1))): the workspace $id at $path was provisioned no further. Cure: paseo workspace archive $id, then just lane-release $branch, and make the workspace anew (just lane-provision $path would keep this block: a second sync reuses the registry's entry)"
    fi
    held="$(held_in_block "$port" "$port_end")"
    if [ "$held" = "no-ss" ]; then
        note "ss is not installed: the listeners of the block $port-$port_end were not read (scripts/wait-own-server.sh still guards every serve)"
    elif [ -n "$held" ]; then
        note "the block $port-$port_end already has a listener: $(printf '%s' "$held" | paste -sd, -). Nothing is signalled: scripts/wait-own-server.sh guards every serve, and JOURNEY_PORT overrides the block"
    fi

    lap "the port block"

    # 2. the link to the shared install, where the workspace has none
    if [ ! -d "$path/web" ]; then
        fail "the link: $path/web is missing, not a Testorama tree (workspace $id). Cure: check the path, then just lane-provision $path"
    elif [ -L "$path/web/node_modules" ]; then
        note "the link: $path/web/node_modules is a link already (to $(readlink "$path/web/node_modules")): left as it is"
    elif [ -d "$path/web/node_modules" ]; then
        note "the link: $path/web/node_modules is a real directory, a private install: left alone"
    elif [ -e "$path/web/node_modules" ]; then
        fail "the link: $path/web/node_modules exists and is neither a link nor a directory (workspace $id at $path). Cure: remove it, then just lane-provision $path"
    else
        ln -s "$shared" "$path/web/node_modules" ||
            fail "the link: ln -s $shared $path/web/node_modules failed (workspace $id at $path). Cure: just lane-provision $path"
    fi

    lap "the link"

    # 3. to 5. the three seeds, from this script's tree into the workspace
    seed_step web-types-seed.sh "$path" "no seed copied, the first check is a full one"
    lap "the type check's seed"
    seed_step journey-world-seed.sh "$path" "no world, the journey recipes seed themselves (just journey-world-seed make)"
    lap "the journey world"
    seed_step lane-base-seed.sh "$path" "no build copied, the lane builds (just lane-seeds for the next one)"
    lap "the base build"

    # 6. the record
    branch="$(git -C "$path" symbolic-ref --short HEAD 2>/dev/null)" ||
        fail "the record: $path is on no branch (a detached HEAD): a lane workspace is its change's branch. Cure: check the branch out there, then just lane-provision $path"
    if [ -f "$path/_work/lane.json" ]; then existed=1; fi
    mkdir -p "$path/_work/logs" ||
        fail "the record: mkdir $path/_work/logs failed (workspace $id at $path). Cure: just lane-provision $path"
    write_record "$path/_work/lane.json" "$branch" "$id" "$path" "$port" "$port_end" "$shared" "${box:-$box_default}" ||
        fail "the record: writing $path/_work/lane.json failed (workspace $id at $path). Cure: just lane-provision $path"
    lap "the record"

    LANE_ID="$id"
    LANE_PATH="$path"
    LANE_PORT="$port"
    LANE_PORT_END="$port_end"
    LANE_LINE="lane-workspace: provisioned $branch${existed:+ again} at $path: workspace $id, ports $port-$port_end, install $shared"
}

# write_record <file> <change> <id> <path> <port> <port_end> <install> <box>:
# the record, by a rename (a reader never sees half a file). The time box a
# record already holds stays, with its end and the earlier boxes; <box>
# starts one where there is none.
write_record() {
    python3 - "$@" <<'PY' || return 1
import datetime, json, sys
path, change, id_, ws, port, end, shared, box = sys.argv[1:9]
now = datetime.datetime.now(datetime.timezone.utc)
stamp = "%Y-%m-%dT%H:%M:%SZ"
try:
    with open(path) as f:
        old = json.load(f)
except (OSError, ValueError):
    old = {}
record = {
    "change": change,
    "workspace_id": id_,
    "path": ws,
    "port": int(port),
    "port_end": int(end),
    "shared_web_modules": shared,
    "provisioned_at": now.strftime(stamp),
    "box_minutes": old.get("box_minutes") or int(box),
    "box_ends_at": old.get("box_ends_at") or (now + datetime.timedelta(minutes=int(box))).strftime(stamp),
    "boxes": old.get("boxes") or [],
}
with open(path + ".tmp", "w") as f:
    json.dump(record, f, indent=2)
    f.write("\n")
PY
    mv -f "$1.tmp" "$1"
}

# new_workspace <change> <base> <box>: the checks, the create, the read-back,
# the provisioning, one line.
new_workspace() {
    local change="$1" base="${2:-origin/main}" box="${3:-$box_default}" t0 main shared why out code id cwd branch head base_commit seconds cure
    t0="$(date +%s.%N)"
    step_at="$t0"
    need git "the tree is read with git"
    need python3 "the answers of workz and Paseo are JSON"
    valid_name "$change" ||
        fail "new: $change is not a name a branch and a workspace slug share (a letter or a digit, then letters, digits, dots, underscores and hyphens). Nothing was made"
    valid_box "$box" ||
        fail "new: the time box $box is not a whole number of minutes from 1 to $box_max. Nothing was made, the Paseo CLI was not called"
    need workz "the port blocks are workz's (cargo install workz)"
    need paseo "the workspaces are Paseo's (the Paseo CLI)"
    main="$(main_checkout)"
    shared="$(shared_install)"
    if ! grep -Eq '^[[:space:]]*\[isolation\]' "$main/.workz.toml" 2>/dev/null; then
        fail "new: $main carries no .workz.toml with an [isolation] section (workz reads it from the main checkout alone, and no default base port is invented). Cure: fast-forward that checkout to main (git -C $main merge --ff-only origin/main), then run this again. Nothing was made, the Paseo CLI was not called"
    fi
    if why="$(name_taken "$change")"; then
        fail "new: $change is taken: $why. A live workspace of it: just lane-provision <its path>. A dead one: remove the branch (git branch -D $change) and the worktree (git worktree remove <its path>), then run this again. Nothing was made, the Paseo CLI was not called"
    fi
    scratch

    lap "the checks"

    # the create (Paseo fetches the base first, 15 s at most, and takes the
    # cached ref when the fetch fails: the line names the commit it cut from)
    out="$(cd "$root" && paseo workspace create --json --isolation worktree --mode branch-off --new-branch "$change" --base "$base" --worktree-slug "$change" 2>"$work/create.err")" || {
        code=$?
        if [ -s "$work/create.err" ]; then cat "$work/create.err" >&2; fi
        if [ -n "$out" ]; then printf '%s\n' "$out" >&2; fi
        fail "new: paseo workspace create ended $code ($change from $base): its lines are above, and no step of the provisioning ran"
    }
    id="$(printf '%s' "$out" | json_of "print(d.get('workspaceId') or d.get('id') or '')" 2>/dev/null)" || id=""
    cwd="$(printf '%s' "$out" | json_of "print(d.get('cwd') or d.get('path') or '')" 2>/dev/null)" || cwd=""
    if [ -z "$cwd" ] && [ -n "$id" ]; then
        cwd="$(paseo workspace ls --json --background 2>/dev/null | ls_field_of workspaceId "$id" cwd)" || cwd=""
    fi
    if [ -z "$cwd" ]; then
        printf '%s\n' "$out" >&2
        fail "new: paseo workspace create answered no path${id:+ for workspace $id} (its answer is above): nothing was provisioned. Find the workspace with paseo workspace ls --json --background; if it was made, paseo workspace archive <id> and remove the branch $change"
    fi
    cure="paseo workspace archive ${id:-<id>}, then remove the branch Paseo made (git branch -D $change)"
    if [ ! -d "$cwd" ]; then
        fail "new: the workspace${id:+ $id} was made at $cwd, which does not exist: nothing was provisioned. Cure: $cure"
    fi

    # the read-back: the branch is the change's and HEAD is the base's commit,
    # the base resolved after the create
    branch="$(git -C "$cwd" symbolic-ref --short HEAD 2>/dev/null || echo "(a detached HEAD)")"
    head="$(git -C "$cwd" rev-parse HEAD 2>/dev/null || echo "(none)")"
    base_commit="$(git -C "$root" rev-parse --verify --quiet "$base^{commit}" 2>/dev/null)" || base_commit=""
    if [ "$branch" != "$change" ] || [ -z "$base_commit" ] || [ "$head" != "$base_commit" ]; then
        fail "new: the workspace${id:+ $id} at $cwd is on $branch at ${head:0:12}, not $change at ${base_commit:-a $base that does not resolve here}: Paseo cut it from another branch or commit. Nothing was provisioned. Cure: paseo workspace archive ${id:-<id>}, then remove the branch Paseo made (git branch -D $branch)"
    fi

    lap "the create"

    provision_workspace "$cwd" "$((10#$box))"
    seconds="$(since "$t0" "$(date +%s.%N)")"
    if awk -v a="$seconds" -v b="$bound" 'BEGIN { exit !(a > b) }'; then
        note "new took $seconds s, past the $bound s bound: the slowest step was $slow_step ($slow_seconds s)"
    fi
    echo "lane-workspace: made $change: workspace $LANE_ID at $LANE_PATH, ports $LANE_PORT-$LANE_PORT_END ($((LANE_PORT_END - LANE_PORT + 1)) ports), base $base_commit, $seconds s"
}

# box_workspace <change> <minutes>: the next lane's time box in the change's
# workspace; the box the record holds joins the earlier ones.
box_workspace() {
    local change="$1" box="$2" main key entry entry_branch entry_path rest record said
    need python3 "the registry is JSON"
    valid_name "$change" || fail "box: $change is not a branch name"
    valid_box "$box" ||
        fail "box: $box is not a whole number of minutes from 1 to $box_max: nothing changed"
    main="$(main_checkout)"
    key="$(slug "$(basename "$main")")/$(slug "$change")"
    entry="$(registry_entry "$key")" || entry=""
    IFS=$'\t' read -r entry_branch entry_path rest <<<"$entry"
    if [ -z "$entry" ] || [ "$entry_branch" != "$change" ]; then
        fail "box: the registry ($(registry_file)) holds no entry of this repository ($main) for branch $change: nothing changed"
    fi
    record="$entry_path/_work/lane.json"
    [ -f "$record" ] || fail "box: no record at $record: nothing changed. Cure: just lane-provision $entry_path"
    said="$(python3 - "$record" "$((10#$box))" <<'PY'
import datetime, json, os, sys
path, minutes = sys.argv[1], int(sys.argv[2])
stamp = "%Y-%m-%dT%H:%M:%SZ"
with open(path) as f:
    record = json.load(f)
boxes = record.get("boxes") or []
if record.get("box_minutes"):
    boxes.append({"box_minutes": record["box_minutes"], "box_ends_at": record.get("box_ends_at")})
end = (datetime.datetime.now(datetime.timezone.utc) + datetime.timedelta(minutes=minutes)).strftime(stamp)
record.update(box_minutes=minutes, box_ends_at=end, boxes=boxes)
with open(path + ".tmp", "w") as f:
    json.dump(record, f, indent=2)
    f.write("\n")
os.replace(path + ".tmp", path)
print("%d minutes, ends %s (%d before it)" % (minutes, end, len(boxes)))
PY
)" || fail "box: the record $record could not be rewritten: read it"
    echo "lane-workspace: the box of $change: $said"
}

# seeds_workspace: the standing workspace on branch lane-base comes to
# origin/main and makes the seeds; a step that fails is named and the others
# still run.
seeds_workspace() {
    local base dirty tip world="fresh" failed=""
    need git "the tree is read with git"
    need flock "two runs never share the base workspace"
    base="$(git -C "$root" worktree list --porcelain |
        awk '$1 == "worktree" { w = substr($0, 10) } $0 == "branch refs/heads/lane-base" { print w; exit }')"
    if [ -z "$base" ] || [ ! -d "$base" ]; then
        fail "seeds: no workspace is on branch lane-base: make it once (just lane-new lane-base). Nothing ran"
    fi
    mkdir -p "$base/_work"
    exec 9>"$base/_work/seeds.lock"
    if ! flock -n 9; then
        echo "lane-workspace: seeds: another run holds $base: nothing to do"
        return 0
    fi
    dirty="$(git -C "$base" status --porcelain --untracked-files=all)"
    if [ -n "$dirty" ]; then
        printf '%s\n' "$dirty" >&2
        fail "seeds: $base has changes (above): the base workspace holds none. Nothing ran"
    fi
    git -C "$base" fetch -q origin main 9>&- ||
        note "seeds: git fetch origin main failed: the seeds are of the origin/main that is here"
    git -C "$base" merge -q --ff-only origin/main >&2 9>&- ||
        fail "seeds: lane-base at $base does not fast-forward to origin/main: nothing was made"
    tip="$(git -C "$base" rev-parse --short=12 HEAD)"
    scratch

    (cd "$base" && bash scripts/lane-base-seed.sh make) >&2 9>&- || failed="the base build"
    (cd "$base" && bash scripts/web-types-seed.sh make) >&2 9>&- || failed="${failed:+$failed, }the type check's seed"
    # the world's own apply, into a scratch directory, says whether the
    # newest snapshot is under 12 hours old and of these inputs
    if ! (cd "$base" && JOURNEY_DIR="$work/world" TESTORAMA_JOURNEY_WORLD_MAX_AGE_HOURS=12 bash scripts/journey-world-seed.sh apply "$base") >&2 9>&-; then
        world="remade"
        (cd "$base" && just journey-clean && just journey-world-seed make) >&2 9>&- || failed="${failed:+$failed, }the journey world"
    fi
    [ -z "$failed" ] || fail "seeds: failed at $tip in $base: $failed (the lines are above)"
    echo "lane-workspace: seeds at $tip in $base: the base build and the type check's seed made, the journey world $world"
}

# merged_head <main> <branch> <tip>: GitHub names a merged pull request of the
# branch whose head is that tip. A gh that is missing, fails or answers no
# list is no proof.
merged_head() {
    local out
    command -v gh >/dev/null 2>&1 || return 1
    out="$(cd "$1" && gh pr list --state merged --head "$2" --json headRefOid,number)" || return 1
    printf '%s' "$out" | LANE_TIP="$3" python3 -c '
import json, os, sys
merged = json.load(sys.stdin)
sys.exit(0 if any(pr.get("headRefOid") == os.environ["LANE_TIP"] for pr in merged) else 1)
' 2>/dev/null
}

# delete_branch <change>
delete_branch() {
    git -C "$root" branch -D "$1" >/dev/null 2>&1 ||
        fail "release: the entry is gone but git branch -D $1 failed: remove it by hand"
}

# release_workspace <change>: the registry's path and branch, verified
# before and after; workz done for the registry alone; the branch.
release_workspace() {
    local change="$1" main key entry entry_branch entry_path entry_port entry_count entry_at path code tip main_ref verdict
    need git "the tree is read with git"
    need python3 "the registry is JSON"
    need workz "the entry is workz's to release"
    valid_name "$change" || fail "release: $change is not a branch name"
    main="$(main_checkout)"
    key="$(slug "$(basename "$main")")/$(slug "$change")"
    entry="$(registry_entry "$key")" || entry=""
    if [ -z "$entry" ]; then
        fail "release: the registry ($(registry_file)) holds no entry of this repository ($main) for branch $change: nothing to release, and workz done was not called"
    fi
    IFS=$'\t' read -r entry_branch entry_path entry_port entry_count entry_at <<<"$entry"
    if [ "$entry_branch" != "$change" ]; then
        fail "release: the registry's entry $key is the branch $entry_branch's, not $change's: no entry of $change, nothing to release, and workz done was not called"
    fi
    if [ -e "$entry_path" ]; then
        fail "release refused: the workspace of $change is live at $entry_path (ports $entry_port-$((entry_port + entry_count - 1))): archive it first (paseo workspace archive <id>; the id is in $entry_path/_work/lane.json, or paseo workspace ls --json --background names it). The registry entry stands, and workz done was not called"
    fi
    path="$(git -C "$root" worktree list --porcelain |
        awk -v r="refs/heads/$change" '$1 == "worktree" { w = $2 } $1 == "branch" && $2 == r { print w }')" || path=""
    path="${path%%$'\n'*}"
    if [ -n "$path" ]; then
        fail "release refused: a worktree has $change checked out, at $path: it is live there (a landing's, or a workspace Paseo did not archive). The registry entry stands, and workz done was not called"
    fi

    # the registry's release, from the main checkout: --no-reap keeps every
    # listener of the block alive, --no-compose-down touches no container
    code=0
    (cd "$main" && workz done --no-reap --no-compose-down --force "$change") >&2 || code=$?
    entry="$(registry_entry "$key")" || entry=""
    if [ -n "$entry" ]; then
        fail "release: workz done ended $code and the registry still holds $key ($entry_path): run it by hand from $main (workz done --no-reap --no-compose-down --force $change), then just lane-release $change again. The branch was left as it is"
    fi
    if [ "$code" -ne 0 ]; then note "workz done ended $code; the registry no longer names $change"; fi

    # the branch: deleted when its tip is an ancestor of origin/main or the
    # head of a merged pull request (a squash leaves it outside origin/main),
    # else kept and named
    if ! git -C "$root" rev-parse --verify --quiet "refs/heads/$change" >/dev/null; then
        verdict="no local branch $change"
    else
        tip="$(git -C "$root" rev-parse "refs/heads/$change")"
        main_ref="$(git -C "$root" rev-parse --verify --quiet refs/remotes/origin/main)" || main_ref=""
        if [ -n "$main_ref" ] && git -C "$root" merge-base --is-ancestor "$tip" "$main_ref"; then
            delete_branch "$change"
            verdict="branch $change deleted (its tip is in origin/main)"
        elif merged_head "$main" "$change" "$tip"; then
            delete_branch "$change"
            verdict="branch $change deleted (its tip ${tip:0:12} is the head of a merged pull request)"
        elif [ -z "$main_ref" ]; then
            verdict="branch $change kept (its tip ${tip:0:12}; origin/main does not resolve here, and no merged pull request with it as its head was read)"
        else
            verdict="branch $change kept (its tip ${tip:0:12} is not in origin/main, and no merged pull request with it as its head was read)"
        fi
    fi
    echo "lane-workspace: released $change: ports $entry_port-$((entry_port + entry_count - 1)) free again; $verdict"
}

# show_workspace <change>: the registry's entry, the branch and the record.
show_workspace() {
    local change="$1" main key entry entry_branch entry_path entry_port entry_count entry_at tip
    need git "the tree is read with git"
    need python3 "the registry is JSON"
    main="$(main_checkout)"
    key="$(slug "$(basename "$main")")/$(slug "$change")"
    entry="$(registry_entry "$key")" || entry=""
    if [ -z "$entry" ]; then
        fail "show: the registry ($(registry_file)) holds no entry of this repository ($main) for branch $change"
    fi
    IFS=$'\t' read -r entry_branch entry_path entry_port entry_count entry_at <<<"$entry"
    if [ "$entry_branch" != "$change" ]; then
        fail "show: the registry's entry $key is the branch $entry_branch's, not $change's: no entry of $change"
    fi
    echo "change        $change"
    echo "ports         $entry_port-$((entry_port + entry_count - 1)), allocated $entry_at"
    if [ -e "$entry_path" ]; then
        echo "path          $entry_path (exists)"
    else
        echo "path          $entry_path (gone)"
    fi
    if git -C "$root" rev-parse --verify --quiet "refs/heads/$change" >/dev/null; then
        tip="$(git -C "$root" rev-parse --short=12 "refs/heads/$change")"
        if git -C "$root" rev-parse --verify --quiet refs/remotes/origin/main >/dev/null &&
            git -C "$root" merge-base --is-ancestor "refs/heads/$change" refs/remotes/origin/main; then
            echo "branch        $change at $tip (its tip is in origin/main)"
        else
            echo "branch        $change at $tip (not in origin/main)"
        fi
    else
        echo "branch        none"
    fi
    if [ -f "$entry_path/_work/lane.json" ]; then
        echo "record        $entry_path/_work/lane.json"
        sed 's/^/              /' "$entry_path/_work/lane.json"
    else
        echo "record        none at $entry_path/_work/lane.json"
    fi
}

LANE_LINE=""
LANE_ID=""
LANE_PATH=""
LANE_PORT=""
LANE_PORT_END=""

case "${1:-}" in
    new)
        if [ "$#" -lt 2 ] || [ "$#" -gt 4 ]; then usage; fi
        new_workspace "$2" "${3:-origin/main}" "${4:-$box_default}"
        ;;
    box)
        [ "$#" -eq 3 ] || usage
        box_workspace "$2" "$3"
        ;;
    seeds)
        [ "$#" -eq 1 ] || usage
        seeds_workspace
        ;;
    provision)
        [ "$#" -eq 2 ] || usage
        provision_workspace "$2"
        echo "$LANE_LINE"
        ;;
    release)
        [ "$#" -eq 2 ] || usage
        release_workspace "$2"
        ;;
    show)
        [ "$#" -eq 2 ] || usage
        show_workspace "$2"
        ;;
    *) usage ;;
esac
