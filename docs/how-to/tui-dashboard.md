# Run the terminal dashboard

`testorama tui` is a full-screen terminal dashboard over a **running**
server's public v1 API — the same API and the same live SSE stream the
web UI uses. It is a pure client: no database access, no server-side
state, works against any reachable Testorama instance.

## Start it

```sh
testorama tui --api-url http://testorama:8080 --project acme
```

The connection surface mirrors every API command: `--api-url` (`-a`,
env `TESTORAMA_API_URL`), `--project` (`-p`, env `TESTORAMA_PROJECT`),
`--api-key` (`-k`, env `TESTORAMA_API_KEY`; omit it on auth-mode-none
loopback servers).

| Flag | Default | Meaning |
| ---- | ------- | ------- |
| `--theme` | `auto` | `auto` follows the terminal background; `light` / `dark` pin it |
| `--limit` | `50` | testrun page size (1–500) |
| `--timeout` | `15s` | per-request HTTP timeout |

The dashboard needs an interactive terminal — piped or CI stdout gets a
clear refusal (use `testorama test runs --json` for machine output).

## What you see

**Testrun list** — verdict-colored rows with the defect-aware verdict
vocabulary (`failed` / `unstable` / `passed`), the per-status counters
(passed/failed/broken/skipped/total), and the known/new fail split from
the finish snapshot. Live runs tick their counters in place as results
stream in.

**Run detail** — press `enter` on a row: verdict + lifecycle chips, the
counter line, the known/new fail split (with the *known resolved since
finish* badge when linked defects closed after the snapshot), wall
duration, and the executor provenance (`executor.*`, `build.*`,
`report.url` — the properties executor.json and `testo run` store).
Below it: the failing results table; `enter` again opens one failure's
full message in a scrollable pane.

**Live feed** — the right pane streams arrivals from
`GET /api/v1/events` (SSE): ingested results, testruns starting and
finishing with their verdicts. Reconnects are automatic with
`Last-Event-ID` resume; after a window overflow the dashboard refetches
state (the `resume:reset` contract). The connection dot in the header
is green when live, amber while reconnecting, red on errors.

## Keyboard

| Keys | Action |
| ---- | ------ |
| `j` `k` `↑` `↓` | move |
| `g` / `G` | top / bottom |
| `enter` / `l` | open selection (list → run, run → failure message) |
| `esc` / `h` | back |
| `1`–`4` | quick filter: all / failed / unstable / live |
| `r` | refresh now (a 30s ticker re-trues regardless) |
| `t` | theme: auto → dark → light |
| `?` | help overlay |
| `q` / `ctrl+c` | quit |

## Terminal friendliness

- Colors use the shared status palette; `NO_COLOR`, `TERM=dumb` and
  pipes degrade to plain text (the same law the CLI obeys).
- Narrow terminals drop columns (age, then the known/new split, then
  lifecycle) and hide the feed pane below 100 columns — nothing wraps
  or breaks; tmux panes work.
- `auto` theme detects the terminal background; force either side with
  `--theme` or cycle at runtime with `t`.

## Where the data comes from

Everything rides the public v1 API: `GET /testruns` (list),
`GET /testruns/{id}` (detail), `GET /testruns/{id}/results?filter=…`
(failures), and the multiplexed `GET /api/v1/events` SSE stream. The
dashboard is read-only v1 — triage actions (mute/assign) are a planned
follow-up; use `testorama triage` meanwhile.
