# Design: fix-licence-notice-hardening

Short by intent: two cures, the consequences of moving one hook, the
pins. Versions the measures were taken on: Vite 7.3.8, Rollup 4.67.4,
esbuild 0.28.2 (the version Vite 7.3.8 resolves), pnpm 10.28.2, read from
the installed sources under `web/node_modules` and measured by the probe
(`probe/probe.mjs` and `probe-result.json` under this spec's logs dir: a
six-file project — an entry with a stylesheet, a dynamic import whose
chunk has its own stylesheet — built through Vite's JavaScript API with
the production settings: `minify: 'esbuild'`, `sourcemap: false`).

## 1. The two laws (the delta's sentences, as they will read)

- `security :: Selection criteria for new dependencies`: "A NAME-level
  exception SHALL name the licence it admits: the exact string `pnpm
  licenses list` groups the package under (`EPL-2.0 OR GPL-3.0-or-later`
  for `elkjs`; `Unknown`, pnpm's own word, for a package whose metadata
  declares none). The gate SHALL red on an excepted package declared
  under any other string, as it reds on a package without a ruling. A
  pin SHALL prove it: a copy of the inventory with the package's licence
  string changed reds, the real string stays green."
- `security :: Mechanical dependency gates`: "The banner SHALL be added
  by the build before asset names are hashed: its bytes SHALL be covered
  by every bannered asset's hashed name, so an edited banner ships under
  new names and the same banner builds the same names. The notice file
  itself SHALL keep its stable, unhashed name and be served as every
  unhashed bundle file is (`Cache-Control: no-cache`, revalidated on
  every use), so its reader always receives the current text."

The banner's letter lives in the same requirement as the gate's; both
deltas are MODIFIED blocks of `openspec/specs/security/spec.md`, derived
by the rooted assembler from `c9f19c48` (0 lost words). No other main
spec states the web build's banner (`web-ui-reports` states the vendored
viewer's notice — another file, another URL — and is untouched).

## 2. Cure 1 — the exception names the licence it admits

The pnpm leg of `_sec-licenses`, today and after (the Python block the
recipe runs; the allowlist untouched):

```python
    PKG_EXCEPTIONS = {
        "khroma": {"licence": "Unknown", "reason": "…the committed reason…"},
        "elkjs": {"licence": "EPL-2.0 OR GPL-3.0-or-later", "reason": "…the committed reason…"},
    }
    …
        for lic, pkgs in data.items():
            for p in pkgs:
                name = p.get("name", "?")
                admitted = PKG_EXCEPTIONS.get(name)
                if lic not in ALLOWED and (admitted is None or admitted["licence"] != lic):
                    bad.append("%s@%s: %s" % (name, ",".join(p.get("versions", [])) or "?", lic or "(none)"))
```

- The two reasons are the committed ones, moved under `reason` unchanged
  in substance. The licence is the KEY pnpm groups the package under —
  the same string three ways: the registry's `license` field for
  `elkjs@0.12.2`, the installed `package.json`, pnpm's JSON. For a
  package that declares none pnpm writes the key `Unknown` (measured:
  `khroma` sits under it), so that class of exception names `Unknown`
  too — one shape for both classes, nothing left implicit.
- `ALLOWED` keeps its fifteen strings; `EPL-2.0 OR GPL-3.0-or-later` and
  `Unknown` stay out of it. The gate still reds on any other package
  under the EPL string (the closed-string law) and now also on the
  excepted package under another string.
- The red line names the versions: pnpm's entry carries `versions` (a
  list; no `version` key), so the line read `elkjs@?` for every package
  since the leg was written. The pin asserts the line, so the line is
  made true on the token it touches anyway (flagged in the proposal).
- The block stays IN the justfile ("the allowlists live here, one
  home"): the spec's own citation (`PKG_EXCEPTIONS` in `just
  _sec-licenses`) stays true and no second home is opened.

## 3. Cure 2 — the banner inside the rollup

The plugin (`testorama-third-party-notices`), today one `closeBundle`
hook that writes the notice file and rewrites the built files on disk.
After, three hooks and no on-disk rewrite:

1. `renderChunk`, object form with `order: 'post'`: returns `{ code:
   banner + '\n' + code, map: null }` for every chunk. Post-ordered
   because Vite's chunk minifier (`vite:esbuild-transpile`, a normal-order
   hook in Vite's own post group) runs after every normal-order user hook
   and strips the banner (§4, fact a). Rollup hashes the chunk after the
   last `renderChunk` hook (fact b).
2. `generateBundle`: (i) the notice file, emitted as a bundle asset with
   its explicit, unhashed `fileName` (`NOTICES_FILE`) — Vite writes it
   with the rest of the bundle, so no post-write mutation remains in the
   config for the notices; (ii) each `.css` asset in the bundle
   re-emitted with the banner under the same `[name]` (Rollup hashes it
   from the bannered source), the old entry deleted, and every chunk's
   `viteMetadata.importedCss` (the set of stylesheet names each chunk
   imports — declared in Vite's public types, `vite/types/metadata.d.ts`)
   re-pointed from the old name to the new. This hook runs before
   Vite's name-consuming hooks (`vite:build-html` writes the page's
   stylesheet links; `vite:build-import-analysis` the preload list,
   `vite:manifest` its manifest; all read that set), because the plugin
   stays a NORMAL plugin: in Vite's order every normal user plugin
   precedes `vite:build-html` (itself a normal plugin) and Vite's post
   group. Measured: the page's link moved with the stylesheet's name.
   THE TRAP, named: `enforce: 'post'` on the plugin would put this hook
   BEHIND `vite:build-html` — the links would name deleted files (P3
   reds). Only the `renderChunk` hook is post-ordered, through the
   hook's own `order`; the plugin itself never moves.
3. `configResolved`: the guard — a BUILD with `build.sourcemap` on is
   refused by name before anything is written (fact c).

Retired: `bannerAssets` (the on-disk post-hash rewriter) and the banner
half of `generate` (its result keeps `file`, `packages`, `bytes`). The
plugin function is exported beside the generator (one module, or a
sibling under `web/scripts/`), never left private in `vite.config.ts`,
so a unit spec builds a fixture through the REAL plugin with an edited
banner; the config installs it. `build.sourcemap: false` stays.

## 4. The hook's move, measured (each fact read from the installed source and seen in the probe)

a. **The minifier.** `vite:esbuild-transpile` spreads the resolved
   `config.esbuild` into the chunk transform, and that resolution
   defaults `legalComments` to `"none"` (`resolveConfig`); esbuild drops
   a `/*!` comment under it. Probe: a normal-order `renderChunk` banner
   left 0 of 2 chunks bannered; post-ordered, 2 of 2, once each. The
   hook's order is therefore part of the law, pinned by P1 (mutant M1).
b. **The hash.** `transformChunksAndGenerateContentHashes` runs every
   `renderChunk` hook, then `getChunkHash` over the resulting code.
   Probe: the same text built identical names twice; an edited text moved
   every script name, every stylesheet name and the page's link. (Vite's
   `augmentChunkHash` also folds each chunk's stylesheet names into its
   hash, at hash time — the pre-banner stylesheet name. Sound: both
   names are functions of the same inputs, so a name still determines
   its bytes; the change neither adds nor removes that indirection.)
c. **Source maps.** Rollup does not push a `null` map to a chunk's
   sourcemap chain and logs nothing; with `sourcemap: true` every
   mapping is then one line off. Probe: 0 warnings, and the lazy chunk's
   map mapped the banner line to `lazy.js`. (An `undefined` map draws
   Rollup's "Sourcemap is likely to be incorrect" warning — 2 lines —
   and still builds.) `build.sourcemap` is `false`, so today's hook is
   harmless; the guard makes it stay so. A real map would need
   `magic-string`, not a direct dependency — the "Need" criterion says
   no; the day source maps are wanted, that change gives the hook a map
   and drops the guard.
d. **The helper's chunks.** `vite:build-import-analysis` prepends the
   module-preload helper (`const __vite__mapDeps=…;`) in
   `generateBundle` — after every hook of ours and after the hash — to
   EVERY chunk whose dynamic imports carry file deps (`if
   (fileDeps.length > 0) s.prepend(…)`): five on the build of 2026-12-18
   (the entry, 195 deps in a 7,097-byte line; `SettingsView`, 1,522;
   `TestRunReportView`, 562; `LoginView`, `ComposedResultDetail`, 192
   each). There the banner is the second line; every other script (112
   of 117) and every stylesheet begins with it. Probe: the entry chunk
   begins with the helper line and the banner is its second line. The
   letter says "a one-line banner on every built
   JavaScript and CSS asset"; it never said first. P1 pins "exactly once,
   ahead of the application's own code". The helper's own bytes were
   never in the entry chunk's hash (standing Vite behaviour, not this
   change's to cure).
e. **CSS assets.** `vite:css-post` (a normal-order plugin) emits each
   stylesheet as an ASSET in its own `renderChunk`, after URL rewriting
   and minification, and Rollup fixes an asset's hashed name from its
   source at that moment (`FileEmitter.setAssetSource` →
   `generateAssetFileName`); a second source for an emitted asset is
   refused (Rollup 4.67.4: "Unable to set the source for asset …,
   source already set."). No hook can add the banner to
   a stylesheet before its hash by touching the asset; the re-emission
   in `generateBundle` is the cure, and it must come before Vite's
   name-consuming hooks (it does: §3, the plugin stays a normal one).
   Probe: references all resolved.
f. **The file list.** Unchanged: the same chunks, stylesheets, fonts,
   the shell and the notice file under their (new) names; no `.map`; the
   public dir's copy and `fontDiet`'s deletion of unreferenced `.woff`
   files are not bytes under a name and stay as they are. The notice
   file's own name is fixed, so its bytes are never hashed — by design
   (§6).
g. **The by-hand path.** `node scripts/third-party-notices.ts [distDir]`
   writes the file only. A by-hand run on a built `dist/` after a banner
   edit would re-create the hazard this change removes; the command
   loses the ability. `DEVELOPMENT.md`'s paragraph says so.
h. **The build log.** The plugin's line keeps its counts and gains the
   split: package versions, bytes, chunks bannered, stylesheets
   re-emitted (117 and 85 at the last build — their sum is today's
   "bannered 202").

## 5. What a test pins (A4: behaviour, never mechanics)

**G1 — the gate's pin (a Go test; recommended home `cmd/devtool`, whose
tests already read the justfile as text and run repository scripts
directly).** It reads the pnpm leg AS SHIPPED — the recipe's Python
block cut from the justfile between its two anchor lines (the anchors
not found reds the pin by name: fail-closed; the block is dedented as
`just` hands it to Python, so a uniform re-indentation changes nothing)
— and runs it on
inventories in pnpm's own JSON shape:

- the real shape greens: `elkjs` under `EPL-2.0 OR GPL-3.0-or-later`,
  `khroma` under `Unknown`, packages under `MIT` (exit 0, "within the
  allowlist");
- M-G1 `elkjs` under `GPL-3.0-or-later` → red, the line names `elkjs`
  and the string; M-G2 `elkjs` under `Unknown` → red; M-G3 another
  package under `EPL-2.0 OR GPL-3.0-or-later` → red (the string stays
  closed); the line names the version (`elkjs@0.12.2`, never `@?`);
- the allowlist literal in the block is the committed fifteen strings.

python3 absent → the counted skip by name (`exec.LookPath`), as the
slot script's pin does for `flock`. At the landing: the real gate green
(`just _sec-licenses`), and the by-hand control recorded — a copy of the
real inventory with `elkjs`'s string rewritten to `GPL-3.0-or-later`
reds naming `elkjs@0.12.2`.

**P1 — the banner, once, ahead of the code (the small build; the
successor of the `bannerAssets` cells' assertions).** Every `.js` and
`.css` under the built `assets/` carries the banner exactly once, as a
whole line, and no line of the application's own code precedes it
(Vite's preload helper may); the fonts and `index.html` carry none.
Mutants: M1 the hook normal-ordered (scripts lose it); M2 the CSS
re-emission dropped (stylesheets never gain it); M4 the old stylesheet
entry left in the bundle (a second, bannerless stylesheet).

**P2 — the hash covers it.** Built twice with the same banner: every
script and stylesheet name identical. Built with an edited banner (the
plugin's `url` option): every script name AND every stylesheet name
different, the page's stylesheet link included. Mutants: M1 (the banner
stripped: script names do not move); M2 (stylesheet names do not move);
M3 (the metadata not re-pointed: the page's link keeps the pre-banner
stylesheet's name, a hash of the un-bannered CSS, and does not move with
an edited banner — of necessity, beside P3); M6 the hook moved back to a
post-write rewrite — P1 stays green and P2 reds, which is why P2 is the
pin that matters.

**P3 — references resolve.** Every `assets/<name>` the built
`index.html` or any script names exists in the build. Mutant: M3 the
stylesheets re-emitted but the chunk metadata not re-pointed (the page
names a deleted file; P2 reds with it — the page's link does not cover
the banner, so an edited banner leaves it unmoved).

**P4 — the guard.** A build with `sourcemap: true` and one with
`sourcemap: 'inline'` are each refused by name and write nothing (Rollup
collapses a map for every truthy setting — `true`, `'inline'`,
`'hidden'`; the inline map shifted silently too: measured). Mutant: M5
the guard removed (the `'inline'` build is the leg a guard written
`=== true` lets through).

**P5 — the Go pin, unchanged.** `TestUIThirdPartyNotices` green on the
built binary: the file at its URL, `no-cache`, `nosniff`, text/plain.

The cells of `thirdPartyNotices.spec.ts` that state facts still true
(the per-package rendering, the preamble, the installed tree) stay as
they are; the three that carry the post-build rewrite — the two
`bannerAssets` cells and the `generate` cell's banner half — are
replaced or re-pointed by P1–P4 above — stated in the proposal, for the
reviewer.

## 6. The notice file's serving law (restated truly)

`serveUIFile` sets, for every bundle file: `Content-Type` from the
suffix allowlist (`text/plain; charset=utf-8` for `.txt`),
`X-Content-Type-Options: nosniff`,
`Referrer-Policy: strict-origin-when-cross-origin`, and `Cache-Control`:
`public, max-age=31536000, immutable` under `assets/`, `no-cache`
everywhere else. No `ETag` and no `Last-Modified` are set on this plane.
So the notice file — an unhashed name — is stored but revalidated on
every use, and each revalidation is a full request (597,639 bytes on
the build of 2026-12-18; nothing in the application requests the URL —
it is fetched when a reader opens it): a reader always receives the
current text. That is the contract for every unhashed
bundle file (the shell too), and it is the law here. A hashed name is
not owed: the URL is a published contract (the banner names it, the
notice's preamble quotes the banner, `NOTICES_URL` and the Go pin hold
it), a hash would make the notice's name depend on a text that quotes
the banner that names it, and the staleness hashes exist to prevent is
already prevented. The `immutable` promise is the one this change makes
true for the bannered assets.

## 7. Alternatives considered and rejected

- **A normal-order `renderChunk`** (the naive move): the minifier strips
  the banner (fact a). Rejected; the order is the law.
- **Rollup's `output.banner`**: applied before `renderChunk`, so the
  same minifier strips it; and it never reaches assets (stylesheets).
- **A banner per CSS module in `transform`**: one banner per module, so
  several per stylesheet; and its survival would ride on the CSS
  minifier's comment policy. Rejected.
- **A post-order `generateBundle` with a textual rename** of every
  stylesheet reference: Vite-internal-free, but it runs after Vite's
  reporter and manifest, which would record names that no longer exist.
  Rejected for the metadata re-point, which runs before them.
- **Setting `esbuild.legalComments` to keep the banner**: it would also
  keep every vendor legal comment — a licence-policy change in a
  hardening. Queued for the owner (the proposal).
- **A real map from the hook**: needs a new dependency for a setting
  that is off. The guard instead (fact c).
- **Hashing the notice file**: §6 — not owed.
- **The gate's Python as a script file**: testable directly, but it
  moves the allowlist out of its one home and falsifies the spec's own
  citation. The as-shipped extraction keeps both.

## 8. Risks and their bounds

- R1 — the hook's order rides Rollup's `order: 'post'` (after every
  normal-order hook of every plugin). A regression reds P1, never ships.
- R2 — the stylesheet half rides `viteMetadata.importedCss` and the
  order of Vite's hooks (declared types; measured in 7.3.8), and on the
  plugin staying a normal one (§3's trap). A Vite upgrade that moves
  either reds P3 (a dangling reference) and the landing's web gates and
  journey battery read the built app. The stylesheet half covers
  `build.cssCodeSplit`'s default (a stylesheet per chunk, emitted as an
  asset before this hook): a single-bundle stylesheet (`false`) or
  `build.lib`'s inlined CSS is emitted by `vite:css-post`'s own
  `generateBundle`, after this hook, and would carry no banner — no
  configuration this repository builds. Nor is a stylesheet a chunk
  imports by URL (`?url`) one: emitted before this hook but named in the
  chunk's CODE, which no later hook re-points — the re-emission would
  leave that name dangling (measured in the code review: named
  `extra-Z3_xj-8j.css`, built `extra-DbS-Vfmv.css`); `web/src` carries
  no `?url` import. Queued: re-emit only the stylesheets a chunk's
  `importedCss` names.
- R3 — every asset's name changes once at this landing, by construction;
  the demo is rebuilt after it (the master's step). No pixel moves.
- R4 — the banner is the second line of the five helper-carrying chunks
  (7,098 bytes into the entry chunk; 193 to 1,523 into the other four):
  a whole line, ahead of the application's code, and the first line of
  every other script and stylesheet. The letter's word is "banner", not
  "first".
- R5 — the gate's pin needs python3 where Go tests run; counted skip by
  name where it is absent; the gate itself needs python3 already.

## 9. The zone

Owned: `justfile` (`_sec-licenses`'s pnpm leg alone — a SHARED file: the
master's zone map hands it to this lane for the leg's lines);
`web/vite.config.ts` (the plugin's doc comment; the function moves out);
`web/scripts/third-party-notices.ts` (the plugin, the retired rewriter,
the by-hand entry); `web/tests/thirdPartyNotices.spec.ts` (P1–P4, the two
re-pointed cells); one new Go test file (G1 — its package per the zone
map); `DEVELOPMENT.md` (the notices paragraph's banner and by-hand
sentences); this change's directory. Untouched: `web/src/**` (the A18
proof: an empty diff), `internal/**` (the Go pin as it stands),
`openspec/specs/**` (archived by the master).
