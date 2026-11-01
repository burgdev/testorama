## Context

add-agent-publishing ships `testo watch` (watch+upload+heartbeat+finish) and
scripts/ci-upload.sh. add-config-file ships testorama.toml. This change composes them into a
demo with zero new server surface.

## Goals / Non-Goals

**Goals:** `just demo-all` = one command → live server + suite uploading live + finished
launch visible in query API + report viewer renders it; deterministic-ish data (seeded
randomness where flaky); every status/retry/attachment type present.
**Non-Goals:** CI integration of the demo; other languages (structure allows adding
examples/node etc. later); `testo run` (lives in add-cli-logging).

## Decisions

- uv project (pyproject + uv.lock) — deps: pytest, allure-pytest, pytest-rerunfailures.
- Flaky via seeded `random.random() < 0.3` with reruns=2 → retries visible in the viewer;
  a `--seed` env (DEMO_SEED) forces deterministic runs for snapshot testing.
- PNG attachment written with stdlib struct+zlib (no pillow) — proves binary attachments.
- v1 justfile targets pass env vars for server config (names from internal/config);
  task 4 swaps to `--config testorama.toml` after add-config-file lands.
- Auth for the demo: localhost auth-free mode if config supports it, else bootstrap admin +
  ephemeral key created in the just target (agent reads real flag names from agent.go).
