# Proposal: fix-in-app-docs-links-origin

<change type="fix" scope="web/src/docs-links.ts, web/src/components/preferences/MyTokens.vue, web/src/views/TestRunsView.vue, web/src/components/settings/DetectionPolicyForm.vue, web/tests/docsLinks.spec.ts, web/tests/testrunsEmptyUploadCommand.spec.ts, web/tests/detectionPolicyForm.spec.ts, web/tests/journey/docsLinks.e2e.ts">THE OWNER's report of Dec 22: a link inside the app sent the browser to a documentation path on the APP's origin, and the app answered 404. The cause is the docs link registry's blindness to the origin: every value of `DOCS_LINKS` (`web/src/docs-links.ts`) is a site path of the docs deployment, and three surfaces bind a value directly as an `href`, which the browser resolves against the page's own origin. The docs live on another origin (`https://burgdev.github.io/testorama/`), and the app knows no docs origin. This change gives the registry ONE base (`DOCS_BASE_URL`, pinned to the docs deployment's own `url` and `baseUrl`) and ONE resolver (`docsHref`), moves the three surfaces onto it under the app's off-site convention, re-cuts the two cells that pin the broken value, adds the identifier walk that makes the resolver the only door, and writes the law (no standing spec named the registry) under `web-ui-shell`. The visible words do not change; the UI review is owed in A18's cheap form (the click's destination changes).</change>

## Why

THE OWNER's words (Dec 22, 10:30 CET; the whole message, verbatim):

> 404 — not found
> No page lives at /developers/mcp/ on this server.
>
> {"error":"not-found","message":"no such path; the web app lives at /, /login, /projects/{project}/… and /settings","status":404}

THE MASTER's verification (Dec 22, 10:30 to 10:40 CET, read-only; the
record `~/.tmp-ci/docs-links-logs/user-report-1222-docs-links.md`):

- THE ANSWER REPRODUCED on the demo
  (`http://127.0.0.1:8670/developers/mcp/`): the web app's own 404 page
  carrying the server's JSON.
- THE SOURCE: `DOCS_LINKS`, born Nov 11 in `ee2ddf19`: every value a
  root-absolute path of the DOCS deployment; the three surfaces bind
  the value DIRECTLY as the `href`: `MyTokens.vue` ("agent guide":
  `DOCS_LINKS.myTokensMcp`), `TestRunsView.vue` ("See the upload
  guide": `DOCS_LINKS.sendResultsCli`), `DetectionPolicyForm.vue`
  (`helpHref`: `${DOCS_LINKS.jsDetectors}#${POLICY_GUIDE_ANCHOR}`). A
  root-absolute `href` resolves against the page's origin: the app's.
- THE SERVED BUNDLE carries it (`web/dist/assets/docs-links-*.js`:
  `myTokensMcp:"/developers/mcp/"`).
- THE DOCS DEPLOYMENT lives at `https://burgdev.github.io/testorama/`
  (`docs-site/docusaurus.config.ts`: `url`, `baseUrl: '/testorama/'`):
  `/testorama/developers/mcp/` answers 200; `/developers/mcp/` at the
  Pages root answers 404.
- THE APP KNOWS NO DOCS ORIGIN: no setting, no build-time variable, no
  runtime value names it (the one hard-coded public base in the tree
  is `internal/config/schema.go`'s `SchemaBaseURL`).
- THE PIN THAT HOLDS THE DEFECT IN PLACE:
  `web/tests/docsLinks.spec.ts` ("values are root-absolute site
  paths") checks each value against its markdown source (the path is
  right; the ORIGIN is never checked). Two more cells assert the
  broken value outright (design §10).
- SINCE WHEN: from the registry's first version (Nov 11): no version
  ever carried an absolute URL; every alpha (1 to 5) ships it. Not on
  Sentry (the repository is not instrumented).
- NO STANDING LAW names the registry under `openspec/specs/`: this
  change writes it.

THE IMPACT, in one breath: every in-app link into the documentation is
broken on any deployment where the docs are not served at the app's
own origin root, which is every deployment (the docs are on GitHub
Pages). Three surfaces today.

THE LIVE TRUTH, read by hand on Dec 22 by the spec lane (a record for
the evidence manifest, never a pin): `/testorama/developers/mcp/`,
`/testorama/send-results/cli/` and `/testorama/guides/js-detectors/`
answer 200 on `https://burgdev.github.io`; the built guide page
carries `id="add-the-detector-to-a-policy"`.

## What Changes

- **THE ORIGIN** (design §2): `DOCS_BASE_URL` in the registry module,
  `'https://burgdev.github.io/testorama/'`, ONE constant, pinned to
  the docs deployment's `url` joined to its `baseUrl` as
  `docs-site/docusaurus.config.ts` declares them (the `SchemaBaseURL`
  precedent for a hard-coded public base). No build-time variable, no
  per-instance setting: no landed demand (ruling 1).
- **THE RESOLVER** (design §3): `docsHref(key, anchor?)` in
  `web/src/docs-links.ts`: the base, the key's site path, then `#` and
  the anchor when one is given; an unknown key throws. The registry's
  values STAY site paths (the deep-link contract holds page for page);
  the shape cell's words change to "site-relative paths under the docs
  base", its regex unchanged.
- **THE SURFACES** (design §4): the three call the resolver and drop
  their `DOCS_LINKS` import; `MyTokens.vue` and `TestRunsView.vue`
  gain `target="_blank" rel="noopener noreferrer"` (the app's off-site
  convention, eighteen of eighteen; design §5); the words, the glyph
  and the styles do not change.
- **THE PINS AND MUTANTS** (design §6): P1a to P1c the three mount
  pins on the absolute `href` and the attributes (two of the three
  RE-CUT from the cells that pin the broken value); P2 the resolver's
  unit pin (the mutant "the base removed"); P3 the origin pin against
  the deployment's config; P4 the identifier walk (no `DOCS_LINKS`
  outside the registry module: the mutant "a component binds
  `DOCS_LINKS.x` directly"); P5 the renamed shape pin; P6 the journey
  cell that reads the built app's resolved `href` property and shoots
  the pair. Every pin but P5 red on `main` (`9787ea4d`), green under
  the cure (P5's values are right at the base and unchanged: green
  there, red under its M5 alone); every mutant red under the cure.
- **THE LIVE TRUTH** (design §7): no pin touches the network; the
  page's truth is its markdown source (the standing cell), the
  anchor's is the guide's heading (`web/tests/jsDetectorsCopy.spec.ts`,
  both cells existing); the live answers are read once by hand into
  the evidence manifest.
- **THE UI REVIEW** (design §8): the cheap form (A18): the rendered
  `href` property read from the built app on both sides, the docs
  site's answer once by hand, a pixel-identical pair shot by ONE
  committed recipe (the journey cell P6), axe over each surface.
- **THE LAW** (design §9): `web-ui-shell` gains ONE ADDED requirement,
  "In-app docs links resolve against the docs origin"; no standing
  requirement is modified.

## The zone (the implementation's files)

`web/src/docs-links.ts`, `web/src/components/preferences/MyTokens.vue`,
`web/src/views/TestRunsView.vue`,
`web/src/components/settings/DetectionPolicyForm.vue`,
`web/tests/docsLinks.spec.ts`, `web/tests/testrunsEmptyUploadCommand.spec.ts`,
`web/tests/detectionPolicyForm.spec.ts`, the MyTokens link pin
(`web/tests/prefsTokensNote.spec.ts` or a new
`web/tests/myTokensDocsLink.spec.ts`), `web/tests/journey/docsLinks.e2e.ts`
(new), and this change's own directory. No Go; no SQL; no shared file.
The evidence pair (the shots and the manifest) is NEVER committed
(R-RL1): it lives untracked under the lane's
`_work/shots/fix-in-app-docs-links-origin/`, its paths, commits and
sha256s named in the handoff.

## Decisions the brief was silent on (recorded for the review; design §12)

1. One constant in the registry module, over a build-time variable
   with that default (the brief left both open): no landed demand, the
   `SchemaBaseURL` precedent, one place read with the paths.
2. The resolver's shape: the anchor is given bare and the `#` is the
   resolver's.
3. An unknown key throws, never an href ending in `undefined`.
4. The walk forbids the identifier `DOCS_LINKS` outside the registry
   module, rather than grepping `href` bindings: the binding grep is
   blind to the const-then-bind form `DetectionPolicyForm.vue` uses
   today.
5. The two attributes alone on the two links, no glyph and no title:
   the brief rules the words stay and models a pixel-identical pair;
   the convention's constant is the attributes, its cue varies by link
   class; a uniform cue is returned to the queue.
6. The evidence recipe is a journey cell (P6), not a hand-run capture
   script: A18's first-named recipe, no allowlist entry in a shared
   file, a standing pin after the review.
7. The law lives under `web-ui-shell` (the sibling walk laws and the
   one standing text that names an in-app docs link), ADDED only.
8. The two cells that pin the broken value are re-cut in this change.
9. `apiReference`'s live target is not read: no surface links it.
10. The registry module's export list is pinned beside the walk (the
    review's Q1, adopted): a re-export of `DOCS_LINKS` under another
    name reds the list, closing the walk's blind spot (i) at rest.
11. The returned cue carries its why: the cue is a product choice, not
    a gate.

## Returned to the queue (design §13)

- A uniform new-tab cue across the tree's anchors that leave the app's
  pages (the glyph a pixel change, a native `title` none; its own
  change and its own UI review, its why carried: design §13).
- `apiReference`: a surface that links it, and its target's truth.
- A per-instance docs base, the day a demand lands.

## Impact

- Spec deltas: `web-ui-shell` (ADDED "In-app docs links resolve
  against the docs origin").
- Pixels: none at rest; the click's destination and tab change (the
  UI review's cheap form, design §8).
- Web gates at the landing (the lane-worker's law): the token lint and
  the LAW specs by file (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts`,
  `reportTypeFloor.spec.ts`); the journey gate runs P6.
- No migration, no API change, no Go.
