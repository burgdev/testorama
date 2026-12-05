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
- `docs/` holds two INERT legacy wrapper files nothing reads and the
  machine-local generated directory the docs build embeds: a pipeline
  artifact, not a docs home; `docs-site/docs/` is the home.
- `plugins/` holds the shipped plugins and their kit AND four examples
  (`plugins/examples/`), while two older examples sit in
  `examples/plugins/`: one home for examples.
- `sdk/go/` is a Go module holding a two-line doc file, the
  `add-plugins-actions` placeholder never filled; nothing imports it
  (the protocol types live in `internal/plugin`, the JSON schema is
  generated from there), but it has live users beyond two comments:
  the justfile's recipes, the Dependabot entry and the security spec
  name it, and they break when it is deleted.

## What changes

- The two screenshot directories untracked and ignored, their files
  moved under `_work/shots/`; `.serena/` deleted; `.semgrep/` kept.
- `cmd/gendocs-cli` stages into `docs-site/.generated/docs-cli/`; the
  two HAND-WRITTEN docs-site wrappers' snippet line follows; the
  generator's `writeWrapper` and its test deleted; `docs/` deleted.
- The four `plugins/examples/*` moved to `examples/plugins/*`; every
  living reference follows (docs, recipes, workflows, scripts, the
  three server tests that build them by path); the tracked example
  binary `git rm`'d rather than moved.
- `sdk/` deleted (the empty module and its README); every justfile
  recipe, the dependabot entry, the
  security spec's two requirements and the files that name it drop
  `sdk/go`; the docs that name it say the SDK is not shipped; the
  licence lines (NOTICE, README, SECURITY) wait for the owner's
  wording.

## Impact

Repository layout and references; no product behaviour; the docs
generator's staging path moves. The lint baseline's keys are package
directories: none names `plugins/examples` or `examples/plugins`
today, and the master confirms it at landing (design R-RL6).
