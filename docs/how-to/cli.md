# Use the CLI (`testo`)

The `testorama` binary (the `testo` alias/symlink runs the same thing) is
the one entrypoint: it wraps test commands for CI, reads the API for
humans, and carries the ops surface. Commands group by noun — `test`,
`defect`, `triage`, `set`, `admin` — with the CI family staying flat
because `testo run` is the primary entry and grouping would kill its
brevity.

```console
$ testo --help          # overview: five sections, one line per command
$ testo test -h         # full detail: subcommands, every flag, examples
$ testo admin -h        # every admin op with its flags
```

Help is two-level: the root shows the shape; each group's `-h` shows the
complete surface. Old flat spellings (`testo testruns`, `testorama
migrate`, bare `mute`/`unmute`/`job`) still dispatch identically as
**hidden aliases** — scripts keep working, help stays clean.

Everything here also works machine-first: every command takes `-j`/
`--json` (the API's own schema, passed through verbatim) and degrades
fully outside a terminal — piped output has no ANSI escapes and stays
greppable, with or without `NO_COLOR`.

## Log in once: `testo login`

Interactive commands don't need `--api-key` on every invocation: `testo
login` prompts for the server URL (skipped entirely when `--api-url` or
`TESTORAMA_API_URL` already names one — an explicit value is the
answer, not a pre-fill to re-confirm), then your login and your
password (never echoed), exchanges the password for a session token,
and stores **URL + token** in `~/.config/testorama/cli.json` (`0600`).
The password itself is used for exactly one request and never touches
disk — only tokens are stored.

```console
$ testo login
server URL: http://127.0.0.1:8080
login: dev.one
password:
logged in as dev.one — Dev One
stored a login session "cli-laptop" (kind: session, expires 2026-12-30)
```

From then on **every** command — `run`/`watch`/`upload`, the `test`/
`defect`/`triage`/`set` reads, `tui` and `mcp` — resolves its connection
as **flag > env > `[cli]` settings > stored login**. A stored token only
travels to *its own* server: when the resolved URL is a different
server, the stored login is skipped with a note telling you how to get a
credential for the server you are targeting (log in again with
`--api-url`, or pass `--api-key`).

```console
$ testo whoami          # who am I, and through which credential?
$ testo logout          # revoke the session (or clear a stored PAT) and remove the store
```

The store's location is overridable — mostly for tests and sandboxes:

| Env | Default | Meaning |
| --- | --- | --- |
| `TESTORAMA_CLI_STATE` | `~/.config/testorama/cli.json` | where the stored login lives (written `0600`) |

The file holds a **live bearer token**: a shared path is a shared
credential — never point `TESTORAMA_CLI_STATE` at a world-readable,
synced, or otherwise shared location.

Sessions expire (30 days by default). `testo login --pat NAME` mints a
**personal access token** named `NAME` right after the exchange and
stores *that* instead — long-lived, capped at your own effective
scopes, revocable in the sessions/token plane — then drops the bootstrap
session. `testo logout` on a stored PAT clears it locally with a note
(PATs cannot revoke themselves; the token stays valid on the server
until revoked).

On servers in `auth.mode none` there is nothing to log into — `testo
login` refuses with the server's own honest message (503
`login-unavailable`). CI and scripts keep using API keys
(`TESTORAMA_API_KEY` / `--api-key`) exactly as before; see
[Users, groups, and roles](users.md) for the login/PAT API surface.

## `testo run` — the primary CI entry

`testo run` mirrors Allure TestOps' `allurectl watch -- <cmd>`: it creates
a test run, watches your results directory with live uploads while the
command runs, then finishes the test run carrying the command's **exit code
and duration**. The wrapped command is opaque — uv, poetry, npm, pytest,
make, a shell script — and its environment is never touched (Testorama
never sources virtualenvs or injects toolchain variables).

```console
$ testo run -a http://testorama:8080 -p acme -R "ci#42" -d allure-results -- uv run pytest
$ testo run -a http://testorama:8080 -- npm test    # zero-config: project + results dir discovered
```

### Zero-config: project and results-dir autodiscovery

Both mandatory-looking flags are optional now. **Project** resolution
(run, watch and upload alike):

```text
-p  >  TESTORAMA_PROJECT  >  [cli] project (testorama.toml)  >  git repo name (slugified)  >  cwd name
```

The server URL resolves the same way, with the stored login as the last
layer: `-a` > `TESTORAMA_API_URL` > `[cli] api_url` > the
`testo login` store (URL and token travel as a pair — see
[Log in once](#log-in-once-testo-login)).

The git fallback slugifies the repository's directory name
(`Foo_Bar` → `foo-bar`) and the output always names the discovered
project and where it came from; the server's auto-create-projects
provisions it on first sight. `watch` resolves the same way; **`upload`
refuses the git/cwd guess** — an accidental project id on a one-shot
upload is worse than a required flag — and exits non-zero asking for
`--project` unless `--project-` explicitly opts into the discovered id.

**Results dir** (`run` only): without `-d`, the child starts
immediately and `run` watches for a directory *receiving fresh result
files* (`*-result.json`, `*-attachment.*`, mtime ≥ run start) at **any
depth** below the discovery root — `[cli] discovery_root`, default the
working directory. Hidden dot-dirs are NOT skipped (`.allure-results`
is a first-class candidate); `.git`, `node_modules`, `vendor`, `target`
and `.venv` are. The walk runs ~1/s for at most 60s, plus a short
post-exit window for adapters that flush their results when the process
exits:

- **Stale directories never win** — yesterday's `allure-results` has no
  fresh files, so a re-run in a dirty workspace latches the dir the new
  run actually writes.
- Ties resolve to the most fresh files, then the shallowest path; a
  second dir appearing later prints a notice (use `-d` to pin).
- Files that landed before the latch are picked up by the first scan —
  nothing is lost.
- Nothing discovered and no `-d` → non-zero exit **naming the stale
  candidates** it saw (pass `-d DIR` to pin; `-d .` pins the working
  directory itself).

**`[cli]` settings** (`testorama.toml`, either spelling — see
[the configuration how-to](configuration.md)) carry the team-shared
baseline: `project`, `api_url`, `discovery_root` and `env_file`; flags
always win. `env_file` points at a `KEY=VALUE` file whose entries ride
the testrun as properties and expand `{KEY}` placeholders in
`--testrun-ref` / `--title` (`ci-{VERSION}` → `ci-1.2.3`) — the same
semantics as the volume watcher's env file.

- Results upload **live** while the suite runs (`--live` is the default;
  `--live=false` batches everything at the end).
- The command's stdio streams through untouched — its own output, exit
  codes and signals behave exactly as without the wrapper.
- On exit, the test run is finished with the exit code and wall duration
  recorded as the test run properties `ci.exit_code` / `ci.duration_ms`
  (filterable like any test run property, e.g. `ci.exit_code!=0`).
- **`testo run` exits with the wrapped command's exit code** (128+signal
  when it was killed), so CI gates on the suite. `SIGINT`/`SIGTERM` are
  forwarded to the command, then the tail flushes and the finish preserves
  the code; a second signal aborts the graceful wait and kills the
  command immediately. The kill timer after a first signal is `--grace`
  (default 10s).
- A CI **retry reusing the same `--testrun-ref`** is detected: results
  append to the existing test run and the re-uploaded
  `environment.properties` **supersedes** attempt 1's `ci.exit_code`.
- `--format json` prints one event object per line (`test run`, `reuse`,
  `batch`, `tus`, `finish`, `exit`) for CI logging; every upload event
  carries its lane (`"via":"batch"` / `"via":"tus"`).

**Output volume**: per-batch upload lines are pipeline debugging, not
user-facing narration, so the default is quiet — on a terminal, ONE
in-place status line tracks the uploads
(`↷ uploading 34/45 · batch 3 · run total=14 verdict=failed`, redrawn in
place), and on pipes/CI the batch lines are replaced by a single final
`uploaded 45 files in 3 batches` summary next to the finish and exit
lines. Warnings, errors, offline-queue notices and the finish + exit
contract lines always print. Pass `-v` / `--verbose` (or set
`TESTORAMA_VERBOSE=1`) for today's full per-batch lines in both modes —
the debugging mode. `--format json` is unaffected: its event stream is
byte-stable.

Batch tuning (`--debounce`, `--settle`, `--batch-files`, `--batch-wait`,
`--poll`) and `--heartbeat` mirror `watch`.

**Large artifacts upload resumably**: files above `--tus-threshold`
(default `10MB`, env `TESTORAMA_TUS_THRESHOLD`; `0` = never) leave the
batch lane and upload via the tus protocol — byte-level resume across
retries, restarts and kills (a killed `testo` re-run continues at the
server's offset). Smaller files stay on the batch POST. The same flag
applies to `watch` and `upload`; see
[Resumable large-artifact uploads](tus-uploads.md).

Long transfers heartbeat: a multi-GB upload blocks the client's flow,
so the tus lane keeps the test run live on a side heartbeater — `watch`/
`run` reuse `--heartbeat` (default 60s); `upload` beats every 60s (env
`TESTORAMA_TUS_HEARTBEAT`). Per-request transport deadlines (dial/TLS
30s, response headers 120s) keep stalled peers from hanging the lane,
and `upload --retries` covers the tus attempt budget with batch-lane
exit-code semantics (1 = API failure, 2 = unreachable).

## `testo test …` — reads over the v1 API

| Command | What it shows |
| --- | --- |
| `testo test runs [list] [-f RSQL] [-l N]` | test run list with verdicts and counters |
| `testo test runs <id> [-r] [--failed-only] [-o]` | one test run; `-r` lists its results, `-o` the report view |
| `testo test cases [list] [-f] [--flaky] [--muted]` | case list with runs/status/stats |
| `testo test cases <name> [--history] [-w 30d]` | one case; history + flaky share |
| `testo test results <id> [--testrun ID]` | one result (single test occurrence) + report deep-link |
| `testo test properties [--keys]` | discovered test run properties (filter building) |

**There is no `testo test report` command** — the report is a *view* of a
run: `testo test runs <id> --open` prints the embedded report URL (and
opens it in a browser when stdout is a TTY; piped, it just prints).

`testo test results <id>` needs its test run to query results; the v1 API
has no global result-by-id endpoint, so the CLI scans the `--scan` most
recent runs (default 20) — pin it with `--testrun ID` to skip the scan.
The common case (a recent failure) hits on the first call.

Case names resolve by name, full name, stable key or id — whatever you
type. `--flaky`/`--muted` are shorthands for the equivalent RSQL
(`flaky==true`, `muted==true`); combine them with `--filter` (both AND).

```console
$ testo test runs -a http://localhost:8080 -p demo
test runs — project demo
test run            verdict  life      p/f/b/s/t  flaky  age
nightly#42        failed   finished  2/1/0/0/3  1      4m
nightly#41        passed   finished  3/0/0/0/3  0      1d

$ testo test cases "ShopTests.guest can check out" --history -w 7d
ShopTests.guest can check out — history 7d
flaky 1 of 12 results (8.3%) · status passed
...
```

Filters are the API's RSQL grammar — `verdict==failed`,
`current_status==broken`, `ci.exit_code!=0`, `created=ge=<epoch-ms>` — the
same expressions the web UI's filter bar produces. `testo test properties
--keys` lists the discovered keys so you can build filters against your
own CI metadata.

## `testo defect` and `testo triage`

`testo defect [list]` shows the defect queues (`-s new|known|fixed|
verified|invalid|open|all`, `-c product|test|env|known`); `testo defect
<id>` shows one defect with its case links, scopes, occurrences and
policy mutes.

`testo triage` lists the open suggestion queue (failure-signature
aggregates and scope links). The actions are subcommands:

```console
$ testo triage -a http://localhost:8080 -p demo
triage queue — project demo
id    kind        status  cat  sample                        occ  last
s91   fingerprint failed  product  AssertionError: cart total …  3    2h

$ testo triage confirm s91 -n "INFRA-41 infra flake"
confirmed s91 (queue updated)
```

Confirming a fingerprint suggestion creates the defect (state `known`)
with the case linked and policy mutes applied; dismiss drops it. `testo
triage mute <case> --reason <text>` / `testo triage unmute <case>` manage
case mutes directly (`-u 7d` sets the expiry; defect-driven mutes lift
automatically when the defect is fixed). The old flag-driven forms
(`testo triage --confirm s91`, top-level `mute`/`unmute`) still work.

## `testo set …` — the settings surface

| Command | What it does |
| --- | --- |
| `testo set chart <metric> -O '<json>'` | store a chart preference (ECharts option JSON; `--query-json` replaces the series query, otherwise the current one rides along) |
| `testo set dims --allow key:class … [-m auto]` | metric dim allowlist (`class`: `identity`\|`breakdown`; repeatable, replaces the list) + extraction mode `off\|auto\|strict` |
| `testo set project <id> --quota 10gb [--retention-days 90]` | writes `$TESTORAMA_CONFIG_DIR/projects/<id>.yaml` and validates the whole dir through the loader — the CLI is just a nicer editor |
| `testo set defect <id> -s known [-n note]` | defect state transition (new\|known\|fixed\|verified\|invalid) |

```console
$ testo set project acme --quota 10gb --retention-days 90
wrote /etc/testorama/projects/acme.yaml
  storage.quota_bytes: 10737418240
  retention.days: 90
```

## `testo admin …` — deployment and maintenance

`testo admin migrate` (apply DB migrations), `testo admin doctor
[-j]` (deployment health checks: bind guard, storage, migrations, config
drift), `testo admin reconcile [--repair]` (recompute + diff case
aggregates; `--repair` is the one-shot upgrade backfill, exit 1 when it
applied repairs), `testo admin openapi` (print the v1 OpenAPI document),
`testo admin job run <name> [-n]` / `job list` (the spec-09 job registry
for central scheduling; `-n`/`--dry-run` reports without deleting).

## Short flags — the curated table

Long flags are primary; the short forms are documented, collision-free
within every command, and identical across the commands that talk to the
API:

| Short | Long | Where |
| --- | --- | --- |
| `-a` | `--api-url` | every API command (`test`/`defect`/`triage`/`set`, `run`/`watch`/`upload`) |
| `-p` | `--project` | same |
| `-k` | `--api-key` | same |
| `-j` | `--json` | every command with JSON output |
| `-f` | `--filter` | `test runs list`, `test cases list` |
| `-l` | `--limit` | `test runs list`, `test cases list` |
| `-r` | `--results` | `test runs <id>` |
| `-o` | `--open` | `test runs <id>` |
| `-w` | `--window` | `test cases <name>` |
| `-R` | `--testrun` / `--testrun-ref` | `test results <id>` / `run`/`watch`/`upload` |
| `-d` | `--results-dir` | `run`/`watch`/`upload` |
| `-t` | `--title` | `run`/`watch`/`upload` |
| `-u` | `--until` | `triage mute` |
| `-n` | `--note` | `triage confirm`/`dismiss`, `set defect` |
| `-s` | `--state` | `defect list`, `triage queue`, `set defect` |
| `-c` | `--category` | `defect list` |
| `-e` | `--effective` | `config export` |
| `-1` | `--once` | `watch` |
| `-q` | `--quiet` | **every command** (global) |
| `-v` | `--verbose` (repeatable: `-v`, `-vv`, `-vvv`) | **every command** (global) |

`--name=value` works everywhere, `--` is preserved verbatim (`testo run --
<command…>` depends on it), and exit codes + `--json` behavior are
unchanged from the flat-flag era.

## Machine output and CI discipline

- `-j`/`--json` on any query command prints **the API's JSON verbatim** —
  the schema is the public v1 API, never a CLI re-encoding, so jq
  pipelines and version pinning behave predictably. `testo test runs <id>
  -r -j` prints `{"testrun": …, "results": …}`, both verbatim documents.
- Non-TTY output (pipes, files, CI) is plain: no colors, no borders,
  aligned columns. `NO_COLOR` produces byte-identical output to a pipe —
  assert it in your own scripts safely.
- Exit codes: `0` success, `1` runtime failure, `2` usage error (an
  unknown group subcommand prints the group help, exit 2). `testo run`
  instead exits with the wrapped command's code.

## Verbosity and log levels — one grammar, every command

Every command accepts the same three verbosity flags, before or after
the subcommand (`testorama -q test runs list` and
`testorama test runs list -q` are the same word):

| Flag | Meaning |
| --- | --- |
| `-q` / `--quiet` | warnings + errors only — the narration (headers, status lines, per-batch chatter) goes silent; **results still print** and `testo run`'s finish + exit contract lines stay (they are the contract) |
| `-v` / `--verbose` | the detail ladder, repeatable: `-v` per-batch upload lines + journal detail, `-vv` request/response summaries + retry decisions, `-vvv` wire payloads (truncated at 4 KB) |
| `--log-level NAME` | the explicit form: `error` \| `warn` \| `info` \| `verbose` \| `debug` \| `trace` |

Default (no flags, no env): `info` — today's output. Precedence when
several spellings collide:

```
--log-level  >  -v count  >  -q  >  TESTORAMA_LOG_LEVEL  >  TESTORAMA_VERBOSE  >  info
```

`TESTORAMA_VERBOSE` is a count (`2` = `-vv`; the truthy spellings `1`/
`true`/`yes` = `-v`) — the run command's old boolean env keeps working.
The run command's legacy `--verbose` flag **is** the global `-v` — one
grammar, no per-command escape hatch. `testo run -- pytest -v` still
hands `-v` to pytest: everything after `--` is the wrapped command's
argv, never ours to parse.

**Streams**: narration and log lines go to **stderr**; results (tables,
detail lines) and `--json` documents stay on **stdout** — pipes stay
clean, `testo run -- cmd | jq` never sees testo chatter. The one-line
TTY status line follows the level: quiet hides it entirely, `-v`
replaces it with the full per-batch lines. `testo set project --quota`
lost its `-q` shorthand to this grammar — spell the quota flag long
(`set project acme --quota 10gb`), `-q` is quiet everywhere.

## Server-side logging knobs (serve and friends)

The server and one-shot commands log through one central slog setup,
and the verbosity flags above drive it too — `testorama serve -v` flips
the server to verbose after parse (verbose shares slog's `info` rung;
`-vv` and `-vvv` map to slog `debug`):

| Env | Values | Default |
| --- | --- | --- |
| `TESTORAMA_LOG_FORMAT` | `auto` \| `pretty` \| `json` | `auto` (pretty on a TTY, json otherwise) |
| `TESTORAMA_LOG_LEVEL` | `error` \| `warn` \| `info` \| `verbose` \| `debug` \| `trace` | `info` |

`pretty` colors levels with the same status palette as the CLI
(passed=green, warn=amber, error=red) and honors `NO_COLOR`/`TERM=dumb`.
Collectors get structured JSON by default — no configuration needed.

## The thin client (`testo-client`) for CI

The `testorama` binary carries the whole platform — server, report
synthesizer, embedded viewer, query family — which is right on a
self-hosted box but heavy in a CI step that only wraps a test command.
`testo-client` is the **thin CI client** (~8 MB vs ~46 MB): the exact
same `run`, `watch` and `upload` implementations, same flags, same exit
codes, same `--` semantics — one commands package shared by both
binaries, so behavior cannot drift.

```console
$ testo-client run --testrun-ref ci#42 -- uv run pytest
$ testo-client upload --api-url https://testorama.internal --project acme \
    --testrun-ref nightly#7 --results-dir allure-results
```

What ships in the client — and what deliberately does not:

- **In**: `run`, `watch`, `upload`, `version`, `help`, and the
  `testo run` hidden alias. `[cli]` settings from `testorama.toml`
  (`--config` works identically), env fallbacks, project autodiscovery,
  the tus resumable lane, the offline journal — the full CI feature
  set.
- **Out**: everything else — `serve`, `mcp`, `admin`, `config`, `init`,
  `set`, the `test`/`defect`/`triage` reads, and `upload`'s URL-source
  lane (the remote-import registry pulls the server's ingest stack into
  the binary — exactly the weight the client sheds). Invoking any of
  those prints a usage error, exit 2, pointing at the fat binary.
- **Plain by construction**: the client builds with the `nostyle` tag —
  the charm/lipgloss stack is absent, not disabled. Its output is
  byte-identical to `testorama` piped into a file, which is what CI
  logs want anyway.

Build it locally with `just build thin` (release flags, plus a size and
dependency gate: the build fails if the binary reaches 10 MB or the
closure gains charm/server/db packages). Release artifacts ship both
binaries for every OS/arch target — same tarball naming, `testo-client`
prefix.

## Where to go next

- [Publish from CI](ci-upload.md) — the zero-dependency bash client and
  when to prefer it over `testo run`
- [Upload results](upload-results.md) — the one-shot batch lane
- The API these commands ride: `testo admin openapi`

## Minimal bash client: `testo.sh`

`scripts/testo.sh` is the no-binary escape hatch — plain `bash`
plus `curl` **or** `wget` (auto-detected) and `zip`. Two modes:

```sh
TESTORAMA_API_URL=http://testorama:8080 \
TESTORAMA_PROJECT=acme TESTORAMA_TESTRUN_REF=ci#42 \
TESTORAMA_API_KEY=tk_... \
  testo.sh upload allure-results        # one-shot; the run finishes

  testo.sh watch  allure-results        # poll; live uploads while tests
                                        # run; a final upload on exit
                                        # finishes the run
```

Optional env: `TITLE`, `QUIET` (debounce seconds), `POLL`. Auth is the
same `Authorization: Bearer` key as the CLI. It is safe to re-run:
uploads are idempotent (the server content-hash dedupes), and finished
runs simply grow their counters on later files — the same semantics the
full clients ride. The script ships in the release archive next to
`testo-client`.
