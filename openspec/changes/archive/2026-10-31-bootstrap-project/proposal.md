# Bootstrap project: Go skeleton, just tasks, SHA-pinned CI, distroless image, Zensical docs skeleton

## Why

testorama has reviewed architecture (docs/architecture.md) and a 13-part spec suite
(docs/specs/) but no code. Everything else builds on a correct foundation: Go module,
task runner, container, CI, docs site skeleton, plugin scaffolding.

## What Changes

Create the repository skeleton: Go module + cmd/internal layout, `just` task runner,
multi-stage Dockerfile (CGO-free static binary), GitHub Actions CI (build/test/lint),
Zensical docs skeleton (Diátaxis structure per docs/specs/13), plugin + SDK package
scaffolding, config-as-code examples, conventional commits baseline.

## Capabilities

### New Capabilities
- `project-scaffolding`: repository layout, task runner, build, container, CI, docs skeleton

### Modified Capabilities
(none)
