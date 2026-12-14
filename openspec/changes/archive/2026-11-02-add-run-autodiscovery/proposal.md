# Run autodiscovery — zero-config `testo run`

## Why

`testo run` demands two flags that the machine usually knows:
`--project` (the repo has a name) and `--results-dir` (the allure adapter
announces its output dir the moment the first result file lands — before
that, nothing can be uploaded anyway). Removing both makes the happy path
`testo run -a URL -- <cmd>`: point at a server, run the suite, done.

## What Changes

- **Project autodiscovery** — resolution order:
  `-p` > `TESTORAMA_PROJECT` > `[cli]` section of `testorama.toml`
  (client-side read, new; written by `testo init`, see add-config-ux) >
  git repo name (`git rev-parse --show-toplevel` basename, slugified) >
  cwd basename (with a printed notice). The server's existing
  auto-create-projects handles first sight; slugification (lowercase,
  `[^a-z0-9-]` → `-`) keeps ids valid.
- **`[cli]` settings feed the whole family** — the new section carries:
  `project`, `api_url`, `discovery_root` (where results-dir discovery
  starts walking; default cwd — the results dir may be ANY subdirectory
  below it), and `env_file` (KEY=VALUE lines uploaded as testrun
  properties — volume-watcher parity — and usable as `{VAR}` refs in
  `testrun_ref`/`title` templates). Flags always win; settings are the
  team-shared baseline a repo can commit.
- **Results-dir autodiscovery** — when `-d` is not given, `run` enters
  discovery mode instead of assuming `allure-results`:
  - The child starts immediately; discovery never delays it.
  - Bounded recursive walk of the discovery root — `[cli]`
    `discovery_root`, default cwd; the results dir may sit at any depth
    below it (~1s cadence, ≤60s, skipping
    `.git/`, `node_modules/`, `vendor/`, `target/`, `.venv/` — hidden
    dirs are NOT skipped: `.allure-results` is hidden) looking for a
    directory receiving files matching the ingest patterns
    (`*-result.json`, `*-attachment.*`).
  - **Fresh-file ranking**: only files with mtime ≥ run start count as
    signals — a stale `allure-results/` from a previous run never wins
    over a dir actively receiving files; if only stale dirs exist,
    discovery keeps waiting (re-runs in a dirty workspace latch correctly
    once new files land).
  - Multiple candidates: most fresh matching files wins; tie → shallowest
    path; if a second dir appears later, print a notice (use `-d` to pin).
  - On latch: the dir becomes the watched root; the scanner naturally
    covers files that landed pre-latch (nothing is lost). Discovery may
    also latch during the post-exit tail-flush window.
  - Child exits, nothing discovered, no `-d` → exit non-zero naming the
    stale candidates found (actionable error, not a silent empty run).
- `watch` and `upload` gain the same project resolution (flag > env >
  settings > git); `upload` errors on the git fallback (it uploads an
  existing dir — an accidental project id is worse than a required flag),
  unless `--project-` explicitly opts in.

## Capabilities

| Capability | Effect |
|---|---|
| Zero-config run | `testo run -a URL -- cmd` works in any repo |
| Adapter-agnostic dir | `.allure-results`, `allure-results`, custom names all latch |
| Stale-workspace safe | fresh-file ranking ignores yesterday's results |
| Settings-sourced baseline | `[cli]` carries project, api_url, discovery_root, env_file |
| Rooted discovery | results dir found at any depth under the configured root |
| Env-file properties | KEY=VALUE file rides the testrun as properties + `{VAR}` refs |

Blocked-by: `cmd/` (dogfood slice A) — natural pairing: one lane with
add-config-ux (the `[cli]` section + `testo init` writing it).
