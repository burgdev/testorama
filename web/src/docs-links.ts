/**
 * The docs link registry (redo-docs task 13): every UI surface that
 * points into the documentation resolves through this map, so a docs
 * reorg is a one-file rename instead of a repo-wide grep for docs
 * hrefs (the earlier restructure silently broke the in-app links).
 *
 * Laws:
 *  - Values are site paths of the docs deployment, root-absolute with
 *    the trailing slash (the Docusaurus site serves the handbook at its
 *    root — /quick-start/, /guides/testruns/ — since the
 *    migrate-docs-docusaurus lane; /docs/… prefixes are gone).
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
