# Run the terminal dashboard

`testorama tui` is a full-screen, k9s-style terminal dashboard over a
**running** server's public v1 API — the same API and the same live SSE
stream the web UI uses. It is a pure client: no database access, no
server-side state, works against any reachable Testorama instance.

## Start it

```sh
testorama tui                       # wizard: prompt for server + project
testorama tui -a http://testorama:8080 -p acme   # flags win, no prompts
TESTORAMA_API_URL=… TESTORAMA_PROJECT=… testorama tui   # env fallbacks
```

Neither connection flag is required. Missing `-a`/`--api-url` opens a
**URL prompt** (prefilled with `http://127.0.0.1:8080`); missing
`-p`/`--project` opens a **project picker** over `GET /api/v1/projects`
(`/` filters the list while it is open). Both flags and the
`TESTORAMA_*` env vars still work verbatim for scripts.

**State persists across sessions**: the last server, project and theme
land in `~/.config/testorama/tui.json` (set `TESTORAMA_TUI_STATE` to
relocate it). Precedence is flag > env > saved state > wizard — after
one connected session, a bare `testorama tui` opens straight where you
left off. The API key is never written to disk.

| Flag | Default | Meaning |
| ---- | ------- | ------- |
| `--theme` | `auto` | `auto` follows the terminal background; `light` / `dark` pin it |
| `--limit` | `50` | list page size (1–500) |
| `--timeout` | `15s` | per-request HTTP timeout |
| `--api-key` / `-k` | env | bearer token (omit on auth-mode-none loopback servers) |

The dashboard needs an interactive terminal — piped or CI stdout gets a
clear refusal (use `testorama test runs --json` for machine output).

## Views

Every view lives in a rounded frame — the pane's title embedded in the
top border, the movement hints in the bottom border.

- **testruns** (default) — THE overview. Verdict-colored rows where each
  row carries its colored status counts right in the table:
  `✓9 ✗2 ✱1 ↷1` (passed / failed / broken / skipped, dim `·` for zeros),
  plus the verdict, lifecycle, the known/new fail split and age. Live
  runs tick their counts in place as results stream in (SSE works
  silently; there is no feed pane). The line under the frame shows the
  selected run's totals and modifiers:
  `✓9 ✗2 ✱1 ↷1  = 13  ⚑ 1  ★ 2  ✦ 1`
  (… total / known fails / new fails / flaky).
- **testrun detail** (`enter` on a run) — verdict + lifecycle chips, the
  legend line, the known/new split with the *known resolved since
  finish* badge, wall duration, executor provenance, and the results
  table with quick filters (`1` fails · `2` all · `3` failed ·
  `4` broken · `5` skipped; the failures view is the default).
- **result detail** (`enter` on a result) — the proper steps view: the
  three stage groups **SET UP / TEST BODY / TEAR DOWN** as collapsible
  roots with per-group rollups, status icons, per-step timing and
  parameters, the result's error block with trace, metadata (case,
  suite, parameters), attachments, and a **history strip** of the case's
  prior verdicts.
- **suites** (`:suites`) — the selected (or newest) testrun grouped into
  its testsuites, each group carrying the colored symbol counts of its
  subtree; `enter` expands a suite (children load lazily from the
  results-tree API), `enter` on a result opens its detail. The grouping
  is an argument: `:suites behaviors`, `:suites package`, `:suites file`
  or any label key.
- **testcases** (`:cases`) — the project's stable cases with current
  status, run count, flaky share, p50 and last-seen age. `enter` opens
  the case's **cross-run history**; `enter` again drills into that
  result's detail.
- **settings** (`:settings`) — the resolved connection (server, project,
  key/timeout/page size), theme, and the full keyboard map.
- **dashboards** (`:dashboards`) — placeholder pane; metric charts are
  web-only today, with the direct link shown.

## Keyboard

One law everywhere: **arrows and vim keys both work** (the same resolver
drives every pane — up/k, down/j, g/G = home/end, pgup/pgdn, b/f and
ctrl+u/d half-page).

| Keys | Action |
| ---- | ------ |
| `↑` `k` / `↓` `j` | move (also `pgup`/`pgdn`, `b`/`f`, `ctrl+u`/`ctrl+d`) |
| `g` / `G` | top / bottom |
| `enter` / `l` | open · expand (list → run → steps) |
| `esc` / `h` | back / clear |
| `/` | search the current table as you type (name/ref/verdict/status) |
| `n` / `N` | next / previous match |
| `:` | command mode (below) |
| `o` | open the attachment under the cursor (result detail) |
| `enter` / `space` | expand/collapse the step under the cursor |
| `e` / `c` | expand / collapse all steps |
| `1`–`4` | runs filter: all / failed / unstable / live |
| `1`–`5` | results filter: fails / all / failed / broken / skipped |
| `t` | theme: auto → dark → light |
| `r` | refresh now (a 30s ticker re-trues regardless) |
| `?` | help overlay · `q` back/quit · `ctrl+c` quit |

### Command mode (`:`)

k9s-style: opening `:` previews **every** command with its description
(dimmed); typing filters the preview, `tab` completes, `↑`/`↓` walk the
session history, prefix matching runs unique hits (`:te` → testcases or
testruns):

```
:projects                          switch project (re-roots every view)
:runs | :testruns                  the overview
:suites [behaviors|package|file|<label>]   testsuite tree
:cases | :testcases                testcase list
:settings    :dashboards           settings · placeholder dashboards
:theme [auto|light|dark]           no argument cycles
:q | :quit | :qa                   quit
```

`:projects` re-roots **every** view on the picked project — the runs
list, suites, cases, and the live stream all re-scope immediately.

### Mouse

Mouse reporting is all-motion: the **wheel** scrolls the focused pane,
**hovering** a column lays a very dim wash over it (a spotlight while
scanning), a **click** selects a row (clicking the already-selected row
activates it), **clicking a column header** sorts the table (click again
to reverse — the header shows `▴`/`▾`), and clicking the project segment
in the header bar opens the project picker. The selection itself is the
accent `❯` gutter marker — colored symbols keep their colors on the
selected row.

## Attachments

On an attachment row in the result detail, `o` (or `enter`, or a
re-click) downloads the blob through the server's attachment stream to a
temp file and opens it with the TUI **suspended** (`tea.Exec`):
`$EDITOR` for text (falls back to `$PAGER`, then `xdg-open`), `xdg-open`
for images and other binaries, and — when no opener exists — the temp
path is printed so it can still be copied. Pruned blobs say so honestly
(the server never fabricates bytes).

## Terminal friendliness

- Colors use the shared status palette (the same tokens as the CLI and
  web UI); `NO_COLOR`, `TERM=dumb` and pipes degrade to plain text —
  the same law the CLI obeys.
- Narrow terminals drop columns (age, then the known/new split, then
  lifecycle) — nothing wraps or breaks; tmux panes work.
- `auto` theme detects the terminal background; force either side with
  `--theme`, cycle at runtime with `t`, or pin with `:theme dark`.

## Where the data comes from

Everything rides the public v1 API: `GET /testruns` (list),
`GET /testruns/{id}` (detail), `GET /testruns/{id}/results` (results),
`GET /testcases` + `GET /testcases/{id}/results` (cases and history),
`GET /api/v1/projects` (picker), the report mount's per-result data
file (the steps tree, stage groups, parameters, error block, history
strip — the same synthesized document the embedded viewer renders) and
its attachment stream (downloads), plus the multiplexed
`GET /api/v1/events` SSE stream that silently ticks the runs table.
The dashboard is read-only v1 — triage actions (mute/assign) are a
planned follow-up; use `testorama triage` meanwhile.
