# Design: fix-in-app-docs-links-origin

THE LAWS THIS DESIGN KEEPS: A4 (behaviour and acceptance, code cited by
symbol, test mechanics the implementer's); the pipeline law (hard rule
2: this spec is reviewed before any implementation); rule 8 (the
`testorama-design` process: every visual decision's basis cited; this
change moves no pixel at rest); A18 (the UI review's cheap form: the
click's destination changes, the settled screen does not); A16 (an
item that outgrows this change returns to the queue). The defect is
§1, the eight decisions §2 to §9, the pins and mutants §6, the zone
§11, the rulings §12, the returns §13.

## 1. The defect as it stands (by symbol)

`DOCS_LINKS` (`web/src/docs-links.ts`) is a registry of the docs
deployment's paths: every value a site path of the docs site
(`/developers/mcp/`, `/send-results/cli/`, `/guides/js-detectors/`,
…), by its header's own law "root-absolute with the trailing slash".
Three surfaces bind a value DIRECTLY as an `href`:

- `MyTokens.vue`: `<a :href="DOCS_LINKS.myTokensMcp">agent guide</a>`
  in the MCP hint paragraph, shown only when the tokens read answered
  (`v-if="!unavailable"`: hidden under auth none, where the read
  answers 503 `login-unavailable`).
- `TestRunsView.vue`: `<a class="tor-verb" :href="DOCS_LINKS.sendResultsCli">See
  the upload guide</a>` in the empty state
  (`data-testid="testruns-empty-upload"`).
- `DetectionPolicyForm.vue`: `const helpHref` interpolating
  `${DOCS_LINKS.jsDetectors}#${POLICY_GUIDE_ANCHOR}`, bound to
  `data-testid="detection-policy-help"` (the one of the three that
  already carries `target="_blank" rel="noopener noreferrer"` and the
  external glyph: its comment calls it "the docs-link law").

A root-absolute `href` resolves against the page's origin: the app's.
The docs are deployed at `https://burgdev.github.io/testorama/`
(`docs-site/docusaurus.config.ts`: `url: 'https://burgdev.github.io'`,
`baseUrl: '/testorama/'`). The app knows no docs origin.
`web/tests/docsLinks.spec.ts` checks the value shape, each value's
markdown source and the deep-link contract page for page, and walks
`web/src` for docs-path literals; the ORIGIN is never checked. Two
cells pin the defect's value in place:
`testrunsEmptyUploadCommand.spec.ts` finds the link BY
`a[href="/send-results/cli/"]`; `detectionPolicyForm.spec.ts` asserts
the `href` equals `/guides/js-detectors/#add-the-detector-to-a-policy`.

THE LIVE TRUTH (read by hand on Dec 22 by the spec lane; never by a
pin): `/testorama/developers/mcp/`, `/testorama/send-results/cli/` and
`/testorama/guides/js-detectors/` answer 200 on
`https://burgdev.github.io`; the built guide page carries
`id="add-the-detector-to-a-policy"`; `/developers/mcp/` at the Pages
root answers 404.

## 2. THE ORIGIN (decision 1)

ONE constant in the registry module: `DOCS_BASE_URL` in
`web/src/docs-links.ts`, `'https://burgdev.github.io/testorama/'`.

Why a constant, and not a build-time variable with that default, and
not a per-instance setting:

- No landed demand. The docs are one public deployment; nothing in the
  tree (a setting, an environment variable, a follow-up) asks for
  another. The tree's one runtime override (`web/src/lib/runtimeEnv.ts`:
  `apiUrl`, `reportUrl`) exists for the split deployment's OWN server
  addresses; the docs are not the deployment's.
- The precedent is exact: `SchemaBaseURL`
  (`internal/config/schema.go`) is a hard-coded public base on the SAME
  docs site, and its comment rules the future the same way ("A future
  custom domain is a one-constant flip here").
- A variable is two places (the default and the variable) with a
  doubled test matrix and no reader; and it invites pointing the
  in-app help at a docs fork whose tree may not carry the pages the
  deep-link contract verifies against THIS tree.
- Why in the registry module: the base and the paths are read
  together, and the origin pin imports once.

The base is pinned to the deployment (§6, P3): the pin reads `url` and
`baseUrl` from `docs-site/docusaurus.config.ts` and asserts the
constant equals their join. A per-instance base is a separate change
the day a demand lands (§13).

## 3. THE RESOLVER (decision 2)

`docsHref(key: DocsLinkKey, anchor?: string): string`, exported from
`web/src/docs-links.ts`:

- the answer: `DOCS_BASE_URL` (its trailing slash normalized) joined
  to `DOCS_LINKS[key]`, then `#` and the anchor only when an anchor was
  given (the anchor is given bare: `POLICY_GUIDE_ANCHOR` is);
- an unknown key throws (never an href ending in `undefined`);
- the registry's values STAY site paths, so the deep-link contract
  holds unchanged: the shape cell's words change from "root-absolute
  site paths" to "site-relative paths under the docs base"; its regex
  does not change (the API reference's page route excepted, as today).

The resolver is the ONLY door: outside the registry module no file
under `web/src` names `DOCS_LINKS` (§6, P4). The registry module's
header comment is reworded to state the three laws it now carries:
values are site-relative paths under the docs base; a surface resolves
through `docsHref`, never a value; the base is one constant equal to
the deployment's `url` joined to its `baseUrl`.

## 4. THE SURFACES (decision 3)

| surface | today | after |
|---|---|---|
| `MyTokens.vue` | `:href="DOCS_LINKS.myTokensMcp"` | `:href="docsHref('myTokensMcp')"` and `target="_blank" rel="noopener noreferrer"` |
| `TestRunsView.vue` | `:href="DOCS_LINKS.sendResultsCli"` | `:href="docsHref('sendResultsCli')"` and the two attributes |
| `DetectionPolicyForm.vue` | `helpHref` interpolating `${DOCS_LINKS.jsDetectors}#${POLICY_GUIDE_ANCHOR}` | `helpHref = docsHref('jsDetectors', POLICY_GUIDE_ANCHOR)`; its two attributes and glyph stay |

Each drops its `DOCS_LINKS` import. Whether the template calls the
resolver or reads a computed is the implementer's (the form's `helpHref`
const may stay, holding the resolver's answer).

## 5. OFF-SITE BEHAVIOUR (decision 4)

Follow the convention: `target="_blank"` with
`rel="noopener noreferrer"`. The evidence is the brief's grep: eighteen
`target="_blank"` under `web/src`, eighteen `rel="noopener noreferrer"`,
one under each. DESIGN.md and `web/STYLEGUIDE.md` are SILENT on the
off-site anchor (neither names `_blank`, `noopener`, a new tab or an
external glyph; the STYLEGUIDE has no link section): the convention is
the tree's, not a document's, and this spec records it as such rather
than inventing a citation.

What the convention does NOT carry uniformly: a cue. Of the eighteen,
some carry the external glyph (`TorIcon name="external"`:
`DetectionPolicyForm.vue`, `CaseLinksTab.vue`, `LinksTab.vue`,
`EntityCard.vue`), some
a `title` saying the link opens elsewhere (the build and commit links
of `TestRunReportView.vue`), some the words themselves ("Open external
report"), and the inline sentence links carry none
(`DetectorActivateDialog.vue`'s follow-up link inside a `<p>`,
`SettingsView.vue`'s `/api/v1/health`, `ComposedResultDetail.vue`'s
link chips). The two links this change adds the attributes to are
inline sentence links of that last class, and the brief rules their
words stay; so the two attributes are the WHOLE of their change: no
glyph, no title, no style; the settled screen stays pixel-identical
(A18's cheap form, §8). A uniform new-tab cue across the tree's
off-site anchors is a class of its own and returns to the queue (§13),
never swollen into this change (A16).

## 6. THE PINS AND THE MUTANTS (decision 5)

A pin must not pass a tree that carries the defect it names: every pin
below but P5 is red on `main` (`9787ea4d`) and green under the cure
(P5's values are right at the base and unchanged by the cure: green
there, red under its M5 alone); each named mutant is applied by hand
(a byte-recorded edit, restored), run, and its red logged under the
lane's logs dir.

P1, the surfaces' mount pins (one per surface):

- P1a `MyTokens`, mounted signed in with `/api/v1/me/tokens` answered
  (the hint renders only then): the "agent guide" anchor's `href` is
  `https://burgdev.github.io/testorama/developers/mcp/`, its `target`
  `_blank`, its `rel` `noopener noreferrer`, its text "agent guide".
  (`web/tests/prefsTokensNote.spec.ts` mounts the section both ways; its
  signed-in cell or a new file is the implementer's.)
- P1b `TestRunsView`'s empty state (`web/tests/testrunsEmptyUploadCommand.spec.ts`,
  RE-CUT: the link found by the absolute `href`, never by
  `/send-results/cli/` again): `https://burgdev.github.io/testorama/send-results/cli/`,
  the two attributes, "See the upload guide".
- P1c `DetectionPolicyForm` (`web/tests/detectionPolicyForm.spec.ts`,
  RE-CUT): `https://burgdev.github.io/testorama/guides/js-detectors/#add-the-detector-to-a-policy`,
  the two attributes (the `target` assertion exists; `rel` is added).
- Mutants: M1-a a surface binds its registry value directly (the
  resolver's call replaced by `DOCS_LINKS.<key>`): that surface's P1
  reds and P4 reds; M1-b the two attributes dropped on a surface: its
  P1 reds.

P2, the resolver's unit pin (`web/tests/docsLinks.spec.ts`): for every
key, `docsHref(key)` is an absolute `https:` URL that starts with
`DOCS_BASE_URL`, and the pathname of `new URL(docsHref(key))` starts
with `/testorama/`; `docsHref('jsDetectors', 'x')` ends with `#x` and
`docsHref('jsDetectors')` carries no `#`; an unknown key throws.
Mutants: M2-a the base removed (the resolver answers the site path):
every answer is root-absolute and P2 reds, the mutant the brief names;
M2-b the anchor dropped: red; M2-c the throw removed (`…/undefined`):
red.

P3, the origin pin (`web/tests/docsLinks.spec.ts`): `DOCS_BASE_URL`
equals `url` joined to `baseUrl` as `docs-site/docusaurus.config.ts`
declares them (the deploy config's two literals: `url`, and the
top-level `baseUrl` beside it, never the OpenAPI plugin's nor the
per-version one `apiVersions()` builds). Mutants:
M3-a the registry's base edited alone: red; M3-b the config's
`baseUrl` edited alone: red.

P4, the identifier walk (`web/tests/docsLinks.spec.ts`): no file under
`web/src` other than `docs-links.ts` contains the token `DOCS_LINKS`
(the identifier as a whole word). Blind spots, stated in the spec:
(i) a re-export from the registry module under another name (the
exemption allows it; closed at rest by the export-list pin below);
(ii) a dynamic or aliased access (`import * as docs` then
`docs.DOCS_LINKS`, a destructured alias, a string index through
`import()`): each spells the identifier and is caught; (iii) a
literal path: the STANDING literal walk (the `docsPath` regex over
the known sections) catches the sections it lists and misses a
section it does not list and any concatenation. Neither walk reads a
template's semantics; both are lexical. Mutant: M4-a a component
binds `DOCS_LINKS.x` (the import and the binding restored in one
surface): P4 reds naming the file and the line. THE EXPORT LIST (the
review's Q1, adopted): the same cell pins the registry module's
runtime export list, `import * as registry from '@/docs-links'` and
`Object.keys(registry).sort()` equal to `['DOCS_BASE_URL',
'DOCS_LINKS', 'docsHref']` (a type export is no runtime name), so a
value leaves the module under no name but its own. Mutant: M4-b a
re-export of `DOCS_LINKS` under another name in the registry module:
red.

P5, the registry shape pin (`web/tests/docsLinks.spec.ts`, renamed):
"values are site-relative paths under the docs base (the API route
excepted)", the regex unchanged; the standing cells beside it (every
value maps to a page; the deep-link contract page for page) unchanged.
Mutant: M5 a value rewritten as an absolute URL: the shape pin reds
(and the page mapping reds with it).

P6, the built app read in a browser (`web/tests/journey/docsLinks.e2e.ts`,
new; the evidence recipe of §8 and A18's first-named form): against
the journey server, the cell stages the three states by itself (the
detection policy form by a URL walk-in, the
`settings-detection-policy.e2e.ts` shape; a project with no testrun:
the seed's when it carries one, else one the cell creates through the
public API under a name it recognizes again and reuses, for no route
removes a project and it stays on the scratch server, the
`milestone-picker-keyboard-model.e2e.ts` shape; the signed-in tokens
section by network fixtures, the `product-follow-ups-batch-3.e2e.ts` J5
and `prefs-after-capture.mjs` precedent: the `/me` probe answered
kind=user and the tokens read answered by the route layer), reads each
of the three links' `href` PROPERTY (the browser's resolved absolute
URL, not the attribute string), asserts it equals the docs URL with
`target` `_blank` and `rel` carrying `noopener noreferrer`, and asserts
that no anchor on any of the three surfaces resolves to a docs path on
the app's own origin. SHOT BEFORE ASSERTED: the base's cell reds on
its assertion, so each clip is written first (A18: "the base's cell
reds, so a cell that asserts first leaves no picture"). Mutant: M6 the
resolver's base removed: the property reads
`http://127.0.0.1:<port>/developers/mcp/`: red.

## 7. THE LIVE TRUTH, PINNED OFFLINE (decision 6)

No pin touches the network. A target's truth:

- the page: the standing cell "every registered href resolves to a
  docs page" (`pageFor`: `/a/b/` to `docs-site/docs/a/b.md` or
  `a/b/index.md`; the API entry by its spec artifact);
- the anchor: `web/tests/jsDetectorsCopy.spec.ts`, "the registry names
  the guide, and the anchor is its own heading id (the Docusaurus
  slug)": the guide's `## Add the detector to a policy` heading,
  slugified, equals `POLICY_GUIDE_ANCHOR`, and where a local
  `docs-site/build` exists the built page carries
  `id="add-the-detector-to-a-policy"`. Both cells EXIST: this change
  cites them and adds nothing there;
- the live answers (§1) are read once, by hand, into the evidence
  manifest (§8): a record, never a pin.

## 8. THE UI REVIEW OWED (decision 7; A18)

The click's destination changes (an interaction), and for the two
links that opened in the app's own tab the tab changes too: the UI
review is owed in the cheap form. The settled screen does not change:
the words stay, no glyph, no title, no style.

THE EVIDENCE, never committed (R-RL1: lane shots live untracked), in the
lane's `_work/shots/fix-in-app-docs-links-origin/manifest.json` beside
its shots, its paths named in the handoff:

1. per surface, the before and after `href` property as the built app
   resolves it (P6's read on both sides), with the two attributes;
2. the docs site's answer, read ONCE by hand: each of the three
   absolute URLs with its HTTP status (200 today) and the anchor id
   found on the built guide page;
3. the pair: the before shot at the change's base on `main`
   (`9787ea4d`) and the after at the reviewed tip, both by ONE
   committed recipe (P6's cell: a clip of each link's own block, the
   empty state's link line, the tokens section's hint paragraph and the
   policy form's help line, written before the assertion), each side's
   log naming its commit
   and every shot's sha256; the pair is pixel-identical when the
   sha256s are equal; where they differ (a font's raster across
   runs), the reviewer opens both and names the difference;
4. axe over each shot's surface: no violation at the link (the journey
   battery's standing axe shape).

Both builds by the recipe's own steps by hand with the install left
out (the symlinked `web/node_modules` law); every server started in
the background, its pid recorded, stopped by its own pid at the end
(the lane-worker's exe-checked stop).

## 9. THE LAW'S HOME (decision 8)

No standing spec names the registry. The nearest capability by its
requirements is `web-ui-shell`: its purpose names "the button, token
and glyph laws every surface inherits"; it hosts the sibling
walk-the-tree laws ("The button vocabulary law walks every file",
"Design-system law gate with ratchet", "One copy behavior"); and its
requirement "The empty testruns state shows the ready-to-run upload
command" is the one standing text that names an in-app docs link
("plus a link to the CLI how-to documentation"). `docs` owns the
site's build and content and names no link from the app;
`web-ui-settings` owns one of the three surfaces alone. So ONE ADDED
requirement, "In-app docs links resolve against the docs origin", under
`web-ui-shell`, and no standing requirement MODIFIED: the testruns
scenario's words stay true (the link is still a link to the CLI
how-to documentation; the new requirement says where it resolves).

## 10. The cells that pin the defect today

Two cells assert the broken value and are RE-CUT in the same change
(left alone they are red on the cure, the right direction, but red is
red): `web/tests/testrunsEmptyUploadCommand.spec.ts` (the selector
`a[href="/send-results/cli/"]`) and `web/tests/detectionPolicyForm.spec.ts`
(the `href` equality). The third surface has no cell on its link
today: P1a is new.

## 11. The zone (the implementation's files)

`web/src/docs-links.ts`, `web/src/components/preferences/MyTokens.vue`,
`web/src/views/TestRunsView.vue`,
`web/src/components/settings/DetectionPolicyForm.vue`,
`web/tests/docsLinks.spec.ts`, `web/tests/testrunsEmptyUploadCommand.spec.ts`,
`web/tests/detectionPolicyForm.spec.ts`, the MyTokens link pin
(`web/tests/prefsTokensNote.spec.ts` or a new
`web/tests/myTokensDocsLink.spec.ts`), `web/tests/journey/docsLinks.e2e.ts`
(new), and this change's own
`openspec/changes/fix-in-app-docs-links-origin/`. No Go; no SQL; no
shared file: the journey cell needs no vocabulary-allowlist entry (the
harness starts the browser), where a hand-run capture script of the
`*-capture.mjs` class would need one in
`scripts/check-vocabulary.sh`: the reason P6 is a cell (§12, ruling
6).

## 12. Rulings (the spec lane's; each with its why; for the reviewer)

1. One constant in the registry module, not a build-time variable with
   a default, not a setting: §2.
2. The resolver's name and shape: `docsHref(key, anchor?)`, the anchor
   given bare, the `#` the resolver's. Why: one place composes the
   URL; a caller passing `#x` would double it.
3. An unknown key throws. Why: a mistyped key fails its pin at the
   first render, never renders `…/undefined`.
4. The identifier walk forbids `DOCS_LINKS` outside the registry module
   entirely, rather than grepping `:href="…DOCS_LINKS…"`. Why: the
   `href`-binding grep misses the very form `DetectionPolicyForm.vue`
   uses today (a const interpolating the value, bound under another
   name); the identifier has no such blind spot, and the resolver
   becomes the only door by construction.
5. The two attributes alone on the two links: no glyph, no title: §5.
   Why: the brief rules the words stay; the convention's constant is
   the two attributes (eighteen of eighteen) while its cue varies by
   link class; a glyph is a pixel move of its own class and returns to
   the queue.
6. The evidence recipe is a journey cell (P6), not a hand-run capture
   script: §8, §11. Why: A18 names "the surface's own journey cells"
   first; a committed cell needs no allowlist entry in a shared file
   and stands as a pin after the review.
7. The law under `web-ui-shell`, ADDED only: §9.
8. The two cells pinning the broken value are re-cut in this change
   (§10), not left red for the landing to find.
9. `apiReference`'s resolved target
   (`https://burgdev.github.io/testorama/api/testorama-api`) is
   asserted by the resolver pin's shape alone (absolute, under the
   base); its live truth is not read: no surface links it today (§13).
10. The registry module's export list is pinned beside the walk (the
    review's Q1, adopted; §6, P4): three lines that close blind spot
    (i) at rest, a re-export under another name being the one way a
    value leaves the module without the identifier appearing
    elsewhere. The delta's blind-spot sentence stays the walk's own,
    as the review's F2 leaves it: it is true of the walk; the pin is
    the design's.
11. The returned cue carries its why (the review's ruling on the
    lane's first unsure; §13): the cue is a product choice, not a
    gate.

## 13. Returned to the queue (A16: an item that outgrows this change returns, never swells it)

- A uniform new-tab cue for the tree's anchors that leave the app's
  pages (so the three docs links read as one class): the external
  glyph (a pixel change) or a native `title` (none; lawful today,
  DESIGN.md having no tooltip law): its own change and its own UI
  review, carrying its why (WCAG G201, the new-window warning, is
  advisory, and 3.2.5 is AAA: the cue is a product choice, not a
  gate).
- `apiReference`: a surface that links it, and its live target's truth.
- A per-instance docs base: waits for a landed demand (§2).
