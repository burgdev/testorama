# Tasks: fix-in-app-docs-links-origin

The implementer's map (A4: the spec states the pins and the mutants;
the mechanics are yours). Work in your clone on the lane's branch; logs
under the lane's logs dir; never commit (the master lands by pathspec);
`dev lint` ONCE, at the end; the focused cells by hand, the devtool
wrapping the whole vitest suite and the whole web gate alone (`cd web &&
pnpm exec vitest run <file> --maxWorkers=2`; `just` direct only for
what it does not wrap); never a raw `pnpm`/`npx` otherwise; never an
install through the
symlinked `web/node_modules`. Every pin but P5 is RED on `main`
(`9787ea4d`): run each with the cure absent (at the base, or by the
mutant that restores the base's form) and log the red; P5 alone is
green at the base (its values unchanged by the cure) and reds under
M5; every mutant is a byte-recorded edit, run, logged red, restored
byte for byte.

## 1. The registry: the base and the resolver (design §2, §3)

- [ ] 1.1 `web/src/docs-links.ts` gains `DOCS_BASE_URL`
  (`'https://burgdev.github.io/testorama/'`) and `docsHref(key:
  DocsLinkKey, anchor?: string): string`: the base (trailing slash
  normalized) joined to `DOCS_LINKS[key]`, then `#` and the anchor only
  when one is given; an unknown key throws.
- [ ] 1.2 The module's header comment states the three laws: values
  are site-relative paths under the docs base; a surface resolves
  through `docsHref`, never a value; the base is one constant equal to
  the deployment's `url` joined to its `baseUrl` (the `SchemaBaseURL`
  precedent named).
  Evidence: the module's text; `dev build` (vue-tsc) green.

## 2. The three surfaces (design §4, §5)

- [ ] 2.1 `MyTokens.vue`: `:href="docsHref('myTokensMcp')"`,
  `target="_blank"`, `rel="noopener noreferrer"`; the `DOCS_LINKS`
  import dropped; the words "agent guide" and the hint's text byte
  unchanged.
- [ ] 2.2 `TestRunsView.vue`: `:href="docsHref('sendResultsCli')"` and
  the two attributes; the import dropped; "See the upload guide" and
  the `tor-verb` class unchanged.
- [ ] 2.3 `DetectionPolicyForm.vue`: `helpHref` holds
  `docsHref('jsDetectors', POLICY_GUIDE_ANCHOR)`; the import dropped;
  the attributes, the glyph and `COPY.helpLink` unchanged.
  Evidence: `git diff` of the three files (attributes and the one
  binding each; no style, no copy); `grep -rn DOCS_LINKS web/src`
  names `docs-links.ts` alone.

## 3. The pins and the mutants (design §6)

- [ ] 3.1 P2, P3, P4, P5 in `web/tests/docsLinks.spec.ts`: the shape
  cell renamed ("site-relative paths under the docs base", the regex
  unchanged); the resolver's cells (every key absolute under the base,
  the pathname under `/testorama/`, the anchor appended, an unknown key
  throws); the origin pin reading `url` and the top-level `baseUrl` of
  `docs-site/docusaurus.config.ts`; the identifier walk (no
  `DOCS_LINKS` outside the registry module), its blind spots in a
  comment; the export list pinned beside it (`import * as registry
  from '@/docs-links'`: `Object.keys(registry).sort()` equals
  `['DOCS_BASE_URL', 'DOCS_LINKS', 'docsHref']`; the review's Q1,
  adopted, design §6 P4). Mutants, each logged red then restored:
  M2-a the base removed; M2-b the anchor dropped; M2-c the throw
  removed; M3-a the registry's base edited alone; M3-b the config's
  `baseUrl` edited alone; M4-a a component re-binding `DOCS_LINKS.x`;
  M4-b a re-export of `DOCS_LINKS` under another name in the registry
  module; M5 a value rewritten as an absolute URL.
- [ ] 3.2 P1b: `web/tests/testrunsEmptyUploadCommand.spec.ts` RE-CUT:
  the link found by the absolute `href` (never `/send-results/cli/`
  again), its `target` and `rel` asserted, the words asserted. Mutant
  M1-a on this surface (the resolver's call replaced by
  `DOCS_LINKS.sendResultsCli`): red; M1-b the attributes dropped: red.
- [ ] 3.3 P1c: `web/tests/detectionPolicyForm.spec.ts` RE-CUT: the
  absolute `href` with the anchor, `target` and `rel` asserted.
  Mutants M1-a and M1-b on this surface: red each.
- [ ] 3.4 P1a: the MyTokens link pin (in `web/tests/prefsTokensNote.spec.ts`'s
  signed-in cell or a new `web/tests/myTokensDocsLink.spec.ts`):
  mounted signed in with the tokens read answered, the "agent guide"
  anchor's `href`, `target`, `rel` and text asserted. Mutants M1-a and
  M1-b: red each.
- [ ] 3.5 P6: `web/tests/journey/docsLinks.e2e.ts` (new): the three
  states staged (the detection policy form by a URL walk-in; a project
  with no testrun: the seed's, else one created through the public API
  under a name the cell recognizes and reuses, for no route removes a
  project; the signed-in tokens section by network fixtures, the
  `product-follow-ups-batch-3.e2e.ts` J5 and `prefs-after-capture.mjs`
  precedent), each of the three links' `href` PROPERTY asserted equal
  to the docs URL with the attributes, no anchor on any of the three
  surfaces resolving to a docs path on the app's origin; each
  clip SHOT BEFORE the assertion (the base's cell reds on its
  assertion). Mutant M6 the base removed: the property reads the app's
  origin: red. Grep `web/tests/journey/` for the old grammar (a
  selector on `/send-results/cli/` or `DOCS_LINKS`) and re-pin any cell
  that names it.
  Evidence: the unit pins' focused tails by hand; P6's focused run by
  hand on the lane's own scratch port (the archived ds-defects-look
  precedent: `TOR_JOURNEY_BASE=http://127.0.0.1:<port> pnpm exec
  playwright test -c tests/journey/playwright.config.ts
  docsLinks.e2e.ts`), the battery itself once through `dev web
  journey` in the quiet window the master names; the mutants' reds
  under the logs dir.

## 4. The evidence pair for the UI review (design §8; A18's cheap form)

- [ ] 4.1 The BEFORE side at `main` (`9787ea4d`): a clone or a stash
  at the base, the web built by the recipe's own steps by hand (the
  install left out), the server started in the background with its pid
  recorded and its standard streams closed, P6's clip step run alone
  (its assertion red, as the base's is): the three `href` properties
  and attributes read, the three clips written; the log names the commit
  and each shot's sha256. The server stopped by its own pid.
- [ ] 4.2 The AFTER side at the tip: the same steps, P6 green; the
  same reads and clips; the log names the commit and the sha256s.
- [ ] 4.3 The docs site's answer, ONCE by hand: each of the three
  absolute URLs with its HTTP status, the anchor id on the built guide
  page; recorded in the manifest.
- [ ] 4.4 The manifest beside its shots, never committed (R-RL1):
  `_work/shots/fix-in-app-docs-links-origin/manifest.json`:
  per surface the before and after `href` property and attributes, the
  live answers, each shot's path, commit and sha256 (pixel-identical
  where equal; where they differ, both kept for the reviewer to open
  and the difference named), and axe's result per surface. Every server
  the lane started is stopped by its recorded pid, the cwd and the exe
  read.

## 5. The gates (the lane's; the heavy ones once, in order)

- [ ] 5.1 The focused cells green under the cure: `docsLinks.spec.ts`,
  `testrunsEmptyUploadCommand.spec.ts`, `detectionPolicyForm.spec.ts`,
  the MyTokens pin, `jsDetectorsCopy.spec.ts` (its registry assertion
  stays `/guides/js-detectors/`: the value is still a site path).
- [ ] 5.2 `bash scripts/token-lint.sh` and the LAW specs by file
  (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts`,
  `reportTypeFloor.spec.ts`): green.
- [ ] 5.3 `./devtool build`; `dev lint` ONCE, at the end.
- [ ] 5.4 The handoff (the lane-worker's report): the files-touched
  list COMPLETE (the master's pathspec), each pin's red on `main` (P5's
  under M5) and green under the cure with its tail, each mutant's red,
  the evidence
  pair's logs and manifest, the web surfaces named for the landing's
  gates, what the spec was silent on and your decision.
