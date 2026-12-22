/**
 * The docs link registry (redo-docs task 13): every UI surface that
 * points into the documentation resolves through this map, so a docs
 * reorg is a one-file rename instead of a repo-wide grep for docs
 * hrefs (the earlier restructure silently broke the in-app links).
 *
 * Laws:
 *  - Values are SITE-RELATIVE PATHS under the docs base: root-absolute
 *    with the trailing slash, never an absolute URL (the Docusaurus site
 *    serves the handbook at its root, /quick-start/, /guides/testruns/;
 *    /docs/… prefixes are gone since the migrate-docs-docusaurus lane).
 *  - A SURFACE RESOLVES THROUGH `docsHref`, never a value: the docs live
 *    on ANOTHER ORIGIN than the app (GitHub Pages), so a site path bound
 *    as an href resolves against the app's own origin and answers its 404
 *    (the owner's report of Dec 22, fix-in-app-docs-links-origin).
 *    Outside this module no file under web/src names `DOCS_LINKS`
 *    (tests/docsLinks.spec.ts walks for the identifier) and the module's
 *    runtime exports are the base, the registry and the resolver alone.
 *  - THE BASE IS ONE CONSTANT: `DOCS_BASE_URL`, equal to the docs
 *    deployment's `url` joined to its `baseUrl` as
 *    docs-site/docusaurus.config.ts declares them (the same spec reads the
 *    config offline). The precedent is `SchemaBaseURL`
 *    (internal/config/schema.go), the tree's other hard-coded public base
 *    on the same docs site: a custom docs domain is a one-constant flip
 *    here, and a per-instance base waits for a landed demand.
 *  - Every value MUST resolve to a page. tests/docsLinks.spec.ts maps
 *    each entry to its markdown source under docs-site/docs/ and fails
 *    the web suite when a docs change strands a UI link (the
 *    "build-time check" of the design; generated pages are stood in
 *    for by their committed sources — see the spec for the API entry).
 *  - Components never hardcode docs hrefs: the same spec walks
 *    web/src and fails on any docs-path literal outside this file.
 *
 * Keys name the UI surface (screen or hint), not the docs page: a page
 * can move tabs without touching the UI, and a surface switches pages
 * in one line here. The few guides pages no surface names yet are
 * keyed by their subject (the deep-link contract is page for page:
 * tests/docsLinks.spec.ts); a surface that links one renames its key
 * here, never a raw href.
 */

/**
 * The docs deployment's origin and base path, ONE constant: `url` joined
 * to `baseUrl` as docs-site/docusaurus.config.ts declares them (pinned by
 * tests/docsLinks.spec.ts against that config, read offline). The docs are
 * not served by the app: an in-app docs link resolves through `docsHref`
 * against THIS origin.
 */
export const DOCS_BASE_URL = 'https://burgdev.github.io/testorama/'

export const DOCS_LINKS = {
  // Get started
  quickStart: '/quick-start/',
  concepts: '/concepts/',
  // Guides: one page per UI screen (the deep-link targets)
  guidesOverview: '/guides/',
  testruns: '/guides/testruns/',
  compare: '/guides/compare/',
  testcases: '/guides/testcases/',
  defects: '/guides/defects/',
  dashboards: '/guides/dashboards/',
  requirements: '/guides/requirements/',
  issueTrackers: '/guides/issue-trackers/',
  notifications: '/guides/notifications/',
  projectsSettings: '/guides/projects-settings/',
  // the JS detector authoring guide (Settings > Detectors: the activation
  // result links to its "Add the detector to a policy" section)
  jsDetectors: '/guides/js-detectors/',
  tui: '/guides/tui/',
  // the guides pages no surface names yet (openspec fix-web-red-set,
  // task 11: the deep-link contract holds page for page). Titles:
  // "Metrics", "Quality gates", "Spaces and virtual projects",
  // "Web navigation: open, Back, Esc"
  metrics: '/guides/metrics/',
  qualityGates: '/guides/quality-gates/',
  spaces: '/guides/spaces/',
  webNavigation: '/guides/web-navigation/',
  // Send results
  sendResults: '/send-results/',
  sendResultsCli: '/send-results/cli/',
  sendResultsCi: '/send-results/ci/',
  sendResultsImport: '/send-results/import/',
  sendResultsVolume: '/send-results/volume/',
  // Settings hints
  myTokensMcp: '/developers/mcp/',
  // Error hints
  troubleshooting: '/self-hosting/troubleshooting/',
  // Reference — the internal OpenAPI reference (the DEFAULT API
  // surface since migrate-docs-docusaurus; no trailing slash: it is a
  // page route in the dedicated /api instance, not a handbook section)
  apiReference: '/api/testorama-api',
  queryLanguage: '/reference/query-language/',
} as const

export type DocsLinkKey = keyof typeof DOCS_LINKS

/**
 * The resolver, the ONLY door from a surface to a docs page: the docs
 * base (its trailing slash normalized) joined to the key's site path,
 * then `#` and the anchor when one is given (the anchor comes bare:
 * `POLICY_GUIDE_ANCHOR` does; an empty anchor is none). An unknown key
 * throws: a mistyped key fails its pin at the first render, never an href
 * ending in `undefined`. The answer is absolute, so the browser resolves
 * it against the docs origin, whatever origin serves the app.
 */
export function docsHref(key: DocsLinkKey, anchor?: string): string {
  if (!Object.hasOwn(DOCS_LINKS, key)) {
    throw new Error(`docsHref: no docs link named "${String(key)}"`)
  }
  const base = DOCS_BASE_URL.endsWith('/') ? DOCS_BASE_URL : `${DOCS_BASE_URL}/`
  const sitePath: string = DOCS_LINKS[key].replace(/^\//, '')
  return anchor ? `${base}${sitePath}#${anchor}` : `${base}${sitePath}`
}
