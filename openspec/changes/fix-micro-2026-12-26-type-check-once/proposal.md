# The type check runs once per lane

A micro in the small class (A20): one lane writes the spec and the code, one
fresh-context review gives the two verdicts. Zero `web/src`, zero product Go,
zero migrations. No pixel and no interaction moves, so no UI review is owed
(A18): the code review alone. No design is owed.

## Why

THE OWNER's ruling of 2026-12-26, verbatim, answering the master's question
about the middle way of `improve-build-time` ("For the owner's decision"):

> Yes, improve type check

The master's reading, as put to the owner: the implementer checks types once
before the handoff and again after a fix round; reviewers, evidence pairs and
journey rebuilds build the web app with Vite alone, their commit being checked
already; the lander runs the full forced check in the landing train; CI's web
job keeps its check.

The saving is small, and the owner ruled for it knowing that: since
`improve-build-time` a check costs 0.3 s to about a minute in most clones.

## What Changes

- `web/package.json`: one new script, `build:bundle`, which is `vite build`.
  The name sits beside `build`, which it is one half of. `build` and `check`
  do not change.
- `dev web bundle` (`just web bundle`, the recipes `_web-bundle` and
  `_web-bundle-steps`): the build stamp, the bundle, the embed and the binary,
  under the web gate, with no install and no type check. `dev web build`
  keeps its install and its check: the unchecked form is the new verb.
- The five evidence-pair builds (the four scripts under `scripts/` and the
  viewer-cookie recipe's `capture-before`, with its header's hand build of
  the tip) build with `pnpm exec vite build`. They name
  the bundler and not the new script because the before clone sits at a base
  that may not have the script.
- The lane law: the `lane-worker`, `lane-master`, `lane-code-reviewer` and
  `lane-ui-reviewer` skills; A9 in `AGENTS.md`, which gains "The lane's logged
  type check is one of the gates read; a handoff without it is returned.";
  `DEVELOPMENT.md`, "The lane caches".

## The requirement

`ci-release`, "The web type check is incremental and never trusts a
timestamp", MODIFIED and carried whole in `specs/ci-release/spec.md`: two
paragraphs and four scenarios are added, nothing else moves.

## The pins and the mutants

The cells are static reads of the scripts and the recipes, in `cmd/devtool`:
they need no `node_modules`, so they run wherever the Go tests do. That a
planted type error passes the bundle and fails the check was run once by hand
and is in the lane's log, not in a cell.

| Cell | Pins | Reds under |
| --- | --- | --- |
| `TestTheBundleScriptRunsNoTypeCheck` | `build:bundle` is `vite build` alone; `build` is the wrapper then that; `check` is the wrapper | the wrapper put into `build:bundle`; dropped from `build`; `check` replaced |
| `TestTheBundleRecipeInstallsAndChecksNothing` | the recipe accepts a linked `node_modules`, installs and checks nothing, bundles, embeds, builds the binary; `just web bundle` runs it | `run build` for `run build:bundle`; an install; the guard that refuses a link; the embed dropped; `just web bundle` mapped to `_web-build`; `just _web-types` in the steps |
| `TestEveryWebBuildAndCheckGoesThroughTheGate` | the new steps are reached once, through the web gate | the gate dropped from `_web-bundle` |
| `TestTheEvidencePairScriptsBundleOnly` | each of the five builds bundles with the command of `build:bundle` and checks nothing | any one of them back on `pnpm run build` |
| `TestWebGates` | `dev web bundle` is `_web-bundle` | the verb mapped to `web build` |

## The small class's entry list (A20)

- Files outside `openspec/`: the four skills, `AGENTS.md`, `DEVELOPMENT.md`,
  `web/package.json`, `justfile`, `cmd/devtool` (the verb, its help and its
  cells), the four evidence-pair scripts and the viewer-cookie recipe. No
  product file.
- No migration.
- No new or changed route, response field, permission or storage format.
- No security surface.
- No new screen or control.
- The acceptance fits one page: the table above.

## Not in this change

- `just demo rebuild`, the release tail and CI keep `just web build`, with
  its check.
