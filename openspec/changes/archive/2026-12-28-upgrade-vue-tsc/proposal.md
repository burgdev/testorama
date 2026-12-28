# vue-tsc 3.4.5, under a 2.6 GB bar

A change in the small class (A20): one lane writes the spec and the change,
one review follows. Zero `web/src`, zero product Go, zero migrations. No
pixel and no interaction moves, so no UI review is owed (A18). No design is
owed.

## Why

`improve-build-time` set the bar for a newer type checker at 2.4 GB of peak
memory on the full forced check, and stayed on 3.4.2 (3.5 GB). `vue-tsc`
3.4.5, measured on 2026-12-28, peaked at 2.53 to 2.55 GB: about 1 GB under
3.4.2 and over the bar. THE OWNER's ruling of 2026-12-28 13:05, verbatim:

> Raise the bar.

The bar is now 2.6 GB.

## What Changes

- `web/package.json`: `vue-tsc` `^3.4.2` to `^3.4.5`; the lockfile as pnpm
  wrote it.
- `web/tests/typeCheckCache.spec.ts`: one pin, the floor read from
  `package.json`.
- The type check requirement states the floor and the 2.6 GB bar, which
  replaces the build-time design's 2.4 GB. The archived design is not edited.

What the lockfile moves besides `vue-tsc` and `@vue/language-core`:

- `@volar/*` 2.4.33 to **2.5.0-alpha.3**, a pre-release.
- `vscode-languageserver-protocol` **down** from 3.18.7 to 3.17.5, with
  `vscode-jsonrpc` 10.0.2 to 8.2.0 and `vscode-languageserver-types` 3.18.6
  to 3.17.5.
- `@vue/language-core` gains an `entities` dependency.

## Impact

- The seed's key names the installed vue-tsc version and the path to the
  install, so the old seed is refused: the master refreshes the shared
  install, then the lander runs `scripts/web-types-seed.sh make` in a clone
  linked to it.
- The margin under the bar is small (about 40 MB on the usual reading), and
  one run of eleven read 2.85 GB (`measurements.md`).
