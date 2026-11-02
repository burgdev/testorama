# Config UX — testo init + dotted config file

## Why

Config-file onboarding has two friction points: starting from nothing (a
user has to know which keys exist and copy an example by hand) and file
naming (dotfile users expect `.testorama.toml`; the tool only discovers
`testorama.toml`). Both are small, but they are the first five minutes of
every deployment.

## What Changes

- **`testo init`** — writes a starter config to the working directory:
  - Generates from the loader's default struct (the same single source of
    truth as the JSON Schema), with every section commented (what it
    does, what the default is, when to change it) — not a static template
    that drifts from the loader.
  - Sensible active defaults for a first run: loopback bind, SQLite, fs
    storage, auth=none (the safe-by-construction defaults the server
    already ships) — commented sections for Postgres/S3/auth=keys/TLS.
  - Refuses to overwrite: an existing `testorama.toml` /
    `.testorama.toml` is an error unless `--force` (prints which file).
  - `--print` writes to stdout instead of a file (script-friendly,
    pipeable into an editor).
  - Prints the next step after writing (the `serve` command + the URL
    banner behavior, `docs/how-to/configuration`).
- **`.testorama.toml` discovery** — the config search accepts both names
  in every discovery location (cwd and the config dir). Precedence when
  both exist in the SAME directory: `testorama.toml` wins and the
    duplicate is reported as a validation warning (loud, not silent);
  `--config` still pins one file explicitly.

## Capabilities

| Capability | Effect |
|---|---|
| Config scaffolding | `testo init` generates a commented, valid starter config |
| Dotfile support | `.testorama.toml` discovered everywhere `testorama.toml` is |
| No silent clobber | init refuses existing configs unless `--force` |

Blocked-by: `cmd/` free (dogfood slice A in flight) and `internal/config`
free (plugin slice 1 in flight) — one lane once both land.
