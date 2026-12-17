# Proposal: fix-licence-notice-hardening

## Why

The source is the owner's word of Dec 17, carried verbatim. The owner
(Dec 17, verbatim): "Do next what Opus recommends .." Its reading (the
ledger's beat of 00:05 that day): Opus's standing items are taken in its
order, and this change is the second of them — the licence notice's
hardening. The order it executes is the train confirmation of Dec 16
(`_work/briefs/train-confirmation-1216-opus.md`, its §4 "Residual risks",
items 1 and 2): two hardenings of what PR #14 shipped
(`fix-deps-npm-web-2026-12-16`: the web build's third-party notice, the
licence gate's exception for `elkjs`), both recorded there as "NOT in the
ledger — queue it". PR #14's own code review had seen both and let them
stand as the brief's design (its items 4 and 5); the confirmation ranked
them the top two risks on `main`. This change closes both.

The two defects, as the code reads them (symbols, no line numbers):

1. **THE GATE's EXCEPTION IS KEYED ON THE NAME ONLY.** The pnpm leg of
   `_sec-licenses` (the justfile) reads `pnpm licenses list --json` — an
   object keyed by licence string, each holding its packages — and reds
   on `lic not in ALLOWED and PKG_EXCEPTIONS.get(name) is None`.
   `PKG_EXCEPTIONS["elkjs"]` is its reason in prose; the exception
   therefore admits `elkjs` under ANY licence string. A future `elkjs`
   that dropped its EPL arm (`GPL-3.0-or-later` alone, or none declared)
   passes the gate silently — the opposite of the reason's own words
   ("the licence string stays out of ALLOWED: any OTHER package under it
   reds"): the same string under the same package is never looked at.
   The tree's one pin on the fact is the unit spec's installed-tree cell
   (`web/tests/thirdPartyNotices.spec.ts`, "the installed tree"), which
   asserts what the tree carries today, not what the gate would do the
   day it changes.
2. **THE BANNER IS ADDED AFTER THE ASSET NAMES ARE HASHED.** The
   `thirdPartyNotices` plugin (`web/vite.config.ts`) works in
   `closeBundle`: after Vite has hashed, named and written `dist/`,
   `generate()` calls `bannerAssets()`, which prepends
   `/*! Testorama third-party licence notices: /third-party-notices.txt */`
   to every `.js` and `.css` under `dist/assets` on disk (202 files at
   the last build: 117 scripts, 85 stylesheets). Each file's name was
   computed from the bytes BEFORE the banner, and `serveUIFile`
   (`internal/server/routes_ui.go`) serves everything under `assets/` as
   `Cache-Control: public, max-age=31536000, immutable` on the stated
   promise "bytes never change under a name". The banner's text has never
   changed, so no name has lied yet. An edit to it would ship new bytes
   under old `immutable` names: a browser holding the old copy would keep
   the old banner for a year.

## The two hardenings, with their measures

**H1 — a NAME-level exception names the licence it admits.** In
`_sec-licenses`, each entry of `PKG_EXCEPTIONS` becomes the licence
string it admits beside its reason — `elkjs`:
`EPL-2.0 OR GPL-3.0-or-later`; `khroma`: `Unknown`, pnpm's own word for a
package whose metadata declares none — and the gate reds on an excepted
package declared under any other string, as it reds on a package without
a ruling. `ALLOWED` is untouched: fifteen strings, none of them the EPL
one. Measured, three readings of the one string: the registry's metadata
for `elkjs@0.12.2` (`registry.npmjs.org`: `"license": "EPL-2.0 OR
GPL-3.0-or-later"`), the installed `package.json` under
`web/node_modules/.pnpm/elkjs@0.12.2`, and the key pnpm groups the
package under (`pnpm licenses list --prod --json`: twelve keys, `elkjs`
alone under that one, `khroma` alone under `"Unknown"`). The red line
gains the package's versions: pnpm's entry carries `versions`, a list,
so today's line reads `elkjs@?` for every package — one token on the
line this change rewrites anyway, named here for the reviewer to return
if it is judged out of scope. THE PIN: a Go test reads the gate AS
SHIPPED (the recipe's Python block, cut from the justfile text) and runs
it on inventories: the real string greens; `elkjs` under
`GPL-3.0-or-later` reds, under `Unknown` reds; another package under
`EPL-2.0 OR GPL-3.0-or-later` reds; `khroma` under `Unknown` greens; and
the allowlist literal is the committed fifteen. At the landing the real
gate runs green on the real tree, and one by-hand control is recorded: a
copy of the real inventory with `elkjs`'s string rewritten reds naming
`elkjs@0.12.2`.

**H2 — the banner goes inside the rollup, before the hashes.** The
plugin leaves `closeBundle`: a `renderChunk` hook prepends the banner to
every JavaScript chunk and the hook is ordered AFTER Vite's chunk
minifier (measured: a normal-order hook's banner is stripped from every
chunk — Vite resolves `esbuild.legalComments` to `"none"`, and esbuild
drops even a `/*!` comment under it: 0 of 2 chunks kept it; post-ordered,
2 of 2). Rollup hashes each chunk as it leaves the last `renderChunk`
hook, so the banner's bytes are in the hash. CSS files are assets, not
chunks, and `vite:css-post` fixes an asset's hashed name the moment it
emits it (a second source is refused), so the plugin re-emits each
stylesheet with the banner in `generateBundle`, deletes the old entry and
re-points the chunk metadata Vite's own hooks read for the page's
stylesheet links and the preload list. Measured on a small build through
the real Vite (the probe under this spec's logs dir; Vite 7.3.8, Rollup
4.67.4): every script and stylesheet carries the banner exactly once;
the same text builds identical names twice; an edited text moves every
script name, every stylesheet name and the page's stylesheet link; every
asset the built page or a chunk names exists. THE PIN: a unit spec builds
a small project through the real plugin — the same assertions, plus the
guard below. THE CONSEQUENCES, measured and stated in `design.md` §4:
the banner is the SECOND line of every chunk that dynamically imports
chunks — five on the build of 2026-12-18, the entry among them: Vite's
module-preload helper is prepended there after the hash, standing Vite
behaviour, now ahead of the banner — and the first line of every other
asset; under
source maps a `null` map from the hook shifts every mapping by one line
SILENTLY (0 warnings), so the plugin refuses a build with
`build.sourcemap` on by name — the setting stays off, now guarded.

## What does NOT change

- **The notice's contents**: `web/scripts/third-party-notices.ts` renders
  the same file from the same source (`pnpm licenses list --prod`): the
  preamble, 282 package versions at #14's landing, `elkjs` under the
  EPL-2.0 arm. Its text, its banner and the by-hand command keep their
  shape; the by-hand command writes the file ONLY (it must never rewrite
  a built asset — that is the hazard this change removes).
- **The served URL**: `/third-party-notices.txt` (`NOTICES_URL`), the
  banner's text, and the Go pin `TestUIThirdPartyNotices`
  (`internal/server/it_ui_test.go`) unchanged.
- **The file's serving law** — the `no-cache` IS the law; a hashed name
  is not owed. Measured on `serveUIFile`: everything under `assets/` is
  `immutable`; everything else — the shell, the notice, `env.js`, the
  icons — is `Cache-Control: no-cache`, with `Content-Type: text/plain;
  charset=utf-8`, `X-Content-Type-Options: nosniff`,
  `Referrer-Policy: strict-origin-when-cross-origin`, and no validator
  (no `ETag`, no `Last-Modified` on this plane). A stored copy is
  therefore revalidated on every use, and with no validator the
  revalidation is a full fetch: new text is picked up on the next load,
  never served stale. The URL is a published contract — the banner names
  it and the notice's preamble quotes the banner — so a hashed name would
  put the notice's own hash into its own banner, and it would buy nothing
  the `no-cache` has not already bought.
- **The `ALLOWED` set**, `go-licenses`' allowlist, the third leg (the
  vendored viewer's inventory and its own notice — a different file at a
  different URL), and `build.sourcemap: false`.
- **No pixel moves**: `web/src` is untouched (an empty diff under it is
  the A18 proof; no UI review is owed). The built bytes change in two
  ways, neither visible: EVERY asset's hashed name changes once at this
  landing (the hash input grew by the banner line), and the five chunks
  that dynamically import chunks begin with Vite's helper line where
  they began with the banner.

## Queued (returned to the master, not absorbed — A16)

- Vite 7's own `build.license` option (resolved default `false`) would
  write `.vite/license.md`: an inventory of the packages whose modules
  actually reach the chunks — the artifact-level complement of the
  tree-level notice, i.e. the confirmation's D3 converse gap (Vite's
  runtime helpers bundled unlisted). Noticed while reading the build's
  plugin order; the owner's call, its own change.
- Vite resolves `esbuild.legalComments` to `"none"`, so the minifier
  strips every vendor `/*!` and `@license` comment from the shipped
  chunks and stylesheets. The notice file is what the repository ships
  instead; whether vendor legal comments should also be kept is a
  licence-policy question for the owner, not this change's.

## The gates this spec owes (evidence under `/home/tobias/.tmp-ci/licence-hardening-spec-logs/`)

The rooted assembler `build-deltas.py --check --root` rc 0, 0 lost words;
`openspec validate fix-licence-notice-hardening --strict`;
`bash scripts/check-vocabulary.sh`; `./devtool typos` — recorded in
`tasks.md`.
