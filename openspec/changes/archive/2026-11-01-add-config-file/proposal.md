# Config file: testorama.toml with defaults < file < env precedence

## Why

Config today is env-var spray (TESTORAMA_*) plus the settings DB. A local demo needs ~8 env
vars in every just target; a self-hoster needs the same in their systemd unit. A single
`testorama.toml` is the standard Go-tool DX (and matches the docs-site stack). Secrets stay
out of the file — keys/passwords remain env or settings-DB only.

## What Changes

TOML config file loading: explicit `--config path`, auto-discovery (`./testorama.toml`,
`$XDG_CONFIG_HOME/testorama/config.toml`, `/etc/testorama/testorama.toml` — first hit wins,
missing = fine). Precedence: **defaults < file < env** (env always wins; 12-factor, CI-safe).
Sections map 1:1 to the existing Config struct: server, db, storage, ingest, auth,
observability, jobs, limits (retention stays env/config-dir — owned by the ops/storage
lanes). Strict validation: unknown keys = startup error with the
likely-correct name. `testorama config export --format toml` round-trips (secrets elided,
commented placeholders). `testorama doctor` reports which file (if any) was loaded.

## Capabilities

### New Capabilities
- `config-file`: TOML config file with env override
