# web-ui-shell Specification (delta)

## ADDED Requirements

### Requirement: In-app docs links resolve against the docs origin

Every link the web app renders into the documentation SHALL resolve
through the docs link registry (`DOCS_LINKS`, `web/src/docs-links.ts`)
against the documentation's own origin and base, never against the
app's: the registry's values stay site-relative paths under that base
(the deep-link contract, every value mapping to a markdown source under
`docs-site/docs/` as `web/tests/docsLinks.spec.ts` reads it, holds page
for page), and a surface SHALL turn a key, with an optional anchor,
into an absolute URL through the registry's resolver (`docsHref`), never
by binding a registry value as an `href`. THE BASE IS ONE CONSTANT:
`DOCS_BASE_URL` in the registry module, equal to the docs deployment's
`url` and `baseUrl` as `docs-site/docusaurus.config.ts` declares them
(`https://burgdev.github.io` joined to `/testorama/`), the shape the
hard-coded public base `SchemaBaseURL` (`internal/config/schema.go`)
is the precedent for; a build-time or per-instance override is no part
of this contract (a custom docs domain is a one-constant flip, and a
per-instance base waits for a landed demand). THE SURFACES:
`MyTokens.vue`'s "agent guide" (`myTokensMcp`), `TestRunsView.vue`'s
"See the upload guide" (`sendResultsCli`) and
`DetectionPolicyForm.vue`'s policy help (`jsDetectors`, anchored at
`POLICY_GUIDE_ANCHOR`) SHALL render the absolute URL, the anchor after
a `#` where there is one, and open it in a new tab under the app's
convention for an anchor that leaves the app's pages
(`target="_blank"` with `rel="noopener noreferrer"`, eighteen such
anchors in `web/src` today, `CaseLinksTab.vue` and `LinksTab.vue` among
them); their visible words do not change. NO
PIN TOUCHES THE NETWORK: a target's truth is its markdown source and,
for an anchor, the heading whose slug it is (`web/tests/jsDetectorsCopy.spec.ts`
reads the guide's heading and, where a local build exists, the built
page's id).

#### Scenario: The three surfaces render the docs origin
- **WHEN** each surface is mounted in the state that shows its link:
  `MyTokens` signed in with the tokens read answered; a project's
  testruns page with no testrun and no filter; the detection policy
  form loaded
- **THEN** the rendered `href` is
  `https://burgdev.github.io/testorama/developers/mcp/`,
  `https://burgdev.github.io/testorama/send-results/cli/` and
  `https://burgdev.github.io/testorama/guides/js-detectors/#add-the-detector-to-a-policy`
  respectively, each carrying `target="_blank"` and
  `rel="noopener noreferrer"`, and the words "agent guide", "See the
  upload guide" and the help link's own unchanged; a surface binding
  its registry value directly (`DOCS_LINKS.myTokensMcp` and its like in
  place of the resolver's answer) reds its pin and the walk, and a
  surface dropping the two attributes reds its pin

#### Scenario: The resolver joins the base, the site path and the anchor
- **WHEN** the resolver is asked for every registry key, with and
  without an anchor
- **THEN** every answer is an absolute `https:` URL that begins with
  `DOCS_BASE_URL`, carries the key's site path whole and ends with
  `#<anchor>` only when an anchor was given, and a key the registry
  does not carry throws (never an href ending in `undefined`); with the
  base removed from the resolver every answer is a root-absolute path
  and the pin reds (the registry pin that reds on a root-absolute value
  reaching an `href`), and with the anchor dropped the anchored answers
  red

#### Scenario: The base is the docs deployment's
- **WHEN** `DOCS_BASE_URL` is read beside the `url` and the `baseUrl`
  the docs deployment declares, offline
- **THEN** the base equals the one joined to the other; the registry's
  base edited alone reds the pin, and so does the deployment's
  `baseUrl` edited alone

#### Scenario: No component names a registry value
- **WHEN** `web/src` is walked, the registry module alone excepted
- **THEN** the identifier `DOCS_LINKS` appears in no file (a surface
  names its key to the resolver, never the value) and no docs-path
  literal appears (the standing walk over the docs sections); a
  component that binds `DOCS_LINKS.<key>` as its `href` reds the walk
  naming the file and the line's text. The walk is lexical and says so:
  a value re-exported from the registry module under another name, or a
  path built by concatenation in a section the literal walk does not
  list, escapes it

#### Scenario: A registry value stays a site path
- **WHEN** the registry's values are read
- **THEN** each is a site-relative path under the docs base: a leading
  slash, lowercase letters, digits, hyphens and slashes, and a trailing
  slash (the API reference's page route excepted, which carries none);
  never an absolute URL, never a bare word; a value rewritten as an
  absolute URL reds the shape pin
