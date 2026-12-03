# Proposal: fix-repo-layout

## Why

The owner asked (2026-12-03) about seven top-level entries; the master
read each and the owner ruled "Yes to fix repo layout":

- `.captures/` (6 files) and `.lane-screenshots/` (8 files) are lane
  screenshot evidence of two archived changes, tracked by mistake;
  every lane's evidence lives untracked under `_work/shots/` today.
- `.serena/project.yml` configures the Serena MCP server, which is
  disabled on this machine: unused.
- `.semgrep/` holds the security workflow's rules: config, kept.
- `docs/` holds two wrapper files the docs build embeds and a
  machine-local generated directory: a pipeline artifact, not a docs
  home; `docs-site/docs/` is the home.
- `plugins/` holds the shipped plugins and their kit AND four examples
  (`plugins/examples/`), while two older examples sit in
  `examples/plugins/`: one home for examples.
- `sdk/go/` is a Go module holding a two-line doc file, the
  `add-plugins-actions` placeholder never filled; nothing imports it
  (the protocol types live in `internal/plugin`, the JSON schema is
  generated from there).

## What changes

- The two screenshot directories untracked and ignored, their files
  moved under `_work/shots/`; `.serena/` deleted; `.semgrep/` kept.
- The docs wrappers generated under `docs-site/docs/reference/` and
  the machine-local output under `docs-site/.generated/`; `docs/`
  deleted.
- The four `plugins/examples/*` moved to `examples/plugins/*`; every
  living reference follows (docs, recipes, workflows, scripts, the
  lint zone maps, the demo's seed).
- `sdk/go/` deleted; the security scan list and the justfile's comments
  drop it; the docs that name it say the SDK is not shipped.

## Impact

Repository layout and references; no behaviour. The lint baseline's
keys are package directories: the moved packages' keys are renamed
with their counts unchanged (the master's landing step, design R-RL6).
