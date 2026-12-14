## Context

internal/config is env-only today (`TESTORAMA_*`, ~40 knobs). The demo (add-demo-examples)
and the docs quickstart both want one-file startup.

## Goals / Non-Goals

**Goals:** file+env precedence, discovery, strict validation, export round-trip, zero secret
fields in file (struct tags reject key/token/password fields with a helpful error).
**Non-Goals:** hot-reload (restart required, documented); YAML/JSON (TOML only); remote config.

## Decisions

- burntsushi/toml (MIT, de-facto standard) — decode into a mirror struct with explicit
  `toml:"..."` tags; never into Config directly (keeps env mapping untouched).
- Env wins unconditionally: file sets the baseline, env override applies after decode.
  Rationale: CI injects env into a container that also mounts a file.
- Unknown-key error includes nearest-match suggestion (edit distance over known keys).
- `config export --format toml|json|env` (env = shell-export lines, existing behavior stays).

### Implementation decisions (added during build)

- **TOML stays (YAML rejected).** dir.go's config dir is YAML and go.yaml.in/yaml/v3 is
  already a dependency, so YAML parity was considered. Rejected: the capability's file
  names/paths are TOML-baked (`testorama.toml`, `config.toml`), TOML is the Go-tool DX
  the proposal targets, burntsushi/toml supplies exactly the two primitives needed
  (`ParseError.Position.Line` for file:line errors, `MetaData.Undecoded()` for unknown
  keys), and a second YAML schema would invite drift confusion with the dir's overlapping
  keys (db/storage/auth/limits/base_url). One extra small MIT dep is the cost.
- **Full chain: defaults < file < config dir < env < DB.** The file folds into the env
  view (FromEnv overlays env over defaults+file), so the Manager's dir overlay naturally
  sits above the file — no change to the env-wins/dir-wins semantics. Manager Sources
  label file-provided overlay keys `"file"` (doctor/export visibility).
- **Schema scope: no `[retention]` section.** TESTORAMA_RETENTION_*/ZSTD/GC knobs are read
  directly by internal/ops+storage (other lanes) and are not Config fields; they stay
  env/config-dir only and the docs page says so. Proposal's section list amended to the
  real sections (server, db, storage, ingest, auth, observability, jobs, limits).
- **Persistent `--config` is stripped pre-dispatch in main**, any position, both
  `--config path` and `--config=path` spellings — every subcommand resolves through it
  without each parser needing the flag. An explicit-but-missing path is a startup error.
- **`auth.anonymous_read` pointer fix:** AuthFile.AnonymousRead became `*bool` so a config
  dir that omits the key no longer clobbers a file-set value (absent = keep lower layer).
- **Export secrecy policy:** toml/json/env exports redact credentialed DSNs (REDACTED,
  same as the YAML export) and omit secrets entirely — the round-trip boot re-provisions
  credentials from the secret store; the file itself boots structurally clean.
