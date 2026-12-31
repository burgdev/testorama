# Terminal dashboard

`testorama tui` is a full-screen, k9s-style terminal dashboard over a
running server's public API: the same API and live event stream the
web UI uses. It is a pure client (no database access), works against
any reachable instance, and needs an interactive terminal (piped
stdout gets a clear refusal; use `testo test runs --json` for
machines).

## Start it

```console
$ testorama tui                                  # wizard: server + project
$ testorama tui -a http://testorama:8080 -p acme # flags win, no prompts
$ TESTORAMA_API_URL=… TESTORAMA_PROJECT=… testorama tui   # env fallbacks
```

The last server, project and theme persist to
`~/.config/testorama/tui.json`; after one connected session a bare
`testorama tui` opens where you left off. The API key never touches
disk. Useful flags: `--theme auto|light|dark`, `--limit` (page size),
`--timeout`, `--api-key`.

## Views

Every view lives in a rounded frame, title in the top border, key
hints in the bottom.

- **testruns** (default): the overview. Verdict-colored rows, each
  carrying its status counts right in the table (`✓9 ✗2 ✱1 ↷1`),
  verdict, lifecycle, known/new split, age. Live runs tick in place
  as results stream in.
- **run detail** (`enter`): verdict and lifecycle chips, the
  known/new split, wall duration, executor provenance, run-level
  globals (`[a]`), and the results table with quick filters
  (`1` fails, `2` all, `3` failed, `4` broken, `5` skipped).
- **result detail** (`enter`): the steps view. Set up / Test body /
  Tear down as collapsible roots with per-step timing, the error
  block with trace, metadata, attachments, and a history strip of the
  case's prior verdicts.
- **suites** (`:suites`): the selected run grouped into suites
  (or `:suites behaviors`, `:suites package`, `:suites file`, or any
  label key); children load lazily, `enter` on a result opens detail.
- **testcases** (`:cases`): the stable cases with current status, run
  count, flaky share, p50 and last-seen age; `enter` opens cross-run
  history, `enter` again drills into that result.
- **settings** (`:settings`): the resolved connection and the full
  keyboard map.
- **storage** (`:storage`): the project's storage card: usage, quota
  and retention figures, read-only. It needs an admin key or a
  `usage:read` grant (a plain key says so), and `r` refetches.
- **dashboards** (`:dashboards`): the read-only boards screen: the
  project's boards, KPI tiles and sparklines. `enter` opens a board's
  widgets, `r` refreshes, `O` jumps to the board's web route (building
  and editing boards is web-only). A pass rate is rounded down to its
  one decimal, as on the web: 100.0% means every test passed.

## Keyboard

One rule everywhere: **arrows and vim keys both work** (up/k, down/j,
g/G home/end, pgup/pgdn, b/f and ctrl+u/d half-page).

| Keys | Action |
| --- | --- |
| `↑` `k` / `↓` `j` | move |
| `enter` / `l` | open, expand |
| `esc` / `h` | back, clear |
| `/` then `n`/`N` | search the table, next/previous match |
| `:` | command mode |
| `o` | open the attachment under the cursor |
| `enter` / `space` | expand/collapse the step under the cursor |
| `e` / `c` | expand/collapse all steps |
| `1`-`4` / `1`-`5` | runs filter / results filter (per view) |
| `t` `r` | theme cycle, refresh now |
| `?` `q` | help overlay, back/quit |

Command mode previews every command with its description while you
type; `tab` completes. The essentials: `:projects` (switch project;
re-roots every view), `:runs`, `:suites`, `:cases`, `:dashboards`,
`:storage`, `:settings`, `:theme`, `:q`.

## Mouse and terminal friendliness

Wheel scrolls the focused pane; clicking selects (a second click
activates); clicking a column header sorts. The `auto` theme follows
the terminal background. `NO_COLOR`, `TERM=dumb` and pipes degrade to
plain text, and narrow terminals drop columns (age, then the
known/new split) instead of wrapping: tmux panes work.

## Attachments

`o` on an attachment row downloads the blob and opens it with the TUI
suspended: `$EDITOR` (or `$PAGER`, then `xdg-open`) for text,
`xdg-open` for binaries; with no opener the temp path is printed.
Pruned blobs are shown as pruned.
