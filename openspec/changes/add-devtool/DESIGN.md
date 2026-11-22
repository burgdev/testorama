# add-devtool: the design

## The shape

```
just dev <args>      just devtool <args>      (both recipes → go run ./cmd/devtool)
        │
   cmd/devtool        one Go binary, zero deps
        │
   ┌────┴────────────────────┐
   │ core (Go funcs)         │  the real work: recipe-delegate execs
   │                         │  + the native commands (examples first)
   ├─────────────────────────┤
   │ CLI frontend            │  flags (--quiet/--json/--dry-run), help
   └─────────────────────────┘
   (phase 2: MCP frontend over the same core — tools call the core
    directly, no process spawn)
```

## The core

- `RecipeRunner`: execs `just <recipe> <args>` in the background —
  streaming stdout/stderr (TTY passthrough when not --quiet), the
  exit code, wall duration; `--json` returns {ok, duration, tail,
  links}; `--dry-run` prints the command.
- `ExamplesRunner` (NATIVE from day one): loops runs=N — generate
  (invoking the generator binary directly or via the recipe with
  -run k), upload per run, collect per-run report links, print the
  summary table; --series passes through; resumable per-run (a failed
  run N doesn't lose N-1's links).
- `ReportLinks(runRef)`: resolves the base URL + the run/testrun
  links (reusing the demo_base/env resolution).

## The flags

`spf13/pflag` (ALREADY a direct dep — testo uses it; the owner,
2026-11-22: "user proper paramters (not stdlib) with two dats and a
short form (we have this dep already)"): POSIX long + short forms
for every flag — `--tier lane` / `-t lane`, `--runs 5` / `-r 5`,
`--quiet`/`-q`, `--json`, `--dry-run`/`-n`, `--series`/`-s`, the
recipe passthrough after `--`. NOT stdlib flag (single-dash only,
no short/long duality). The help output renders both forms.

## The command registry

One table: name → runner (recipe delegate | native) + flags + help
line + group. `dev help` renders it grouped; unknown → the closest
match + the menu. Recipes never hard-code paths — they call just,
just calls us (no cycles: our recipes are NOT recipes just depends
on; dev/devtool/dev-build names are reserved).

## The recipes

```
dev *args:
    go run ./cmd/devtool {{args}}
devtool *args: dev {{args}}
dev-build:
    go build -o devtool ./cmd/devtool
```

## Phase 2 sketch (MCP)

cmd/devtool --mcp (stdio): the tool list derived from the same
registry (typed params per command); long runners stream progress
notifications; destructive tools (demo clean) mirror DEMO_FORCE.

## Zone

cmd/devtool/** + the two/three justfile recipes + docs page. Nothing
else. internal/cli (testo) untouched.
