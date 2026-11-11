/**
 * The docs link registry (redo-docs task 13): every UI surface that
 * points into the documentation resolves through this map, so a docs
 * reorg is a one-file rename instead of a repo-wide grep for /docs/
 * hrefs (the earlier restructure silently broke the in-app links).
 *
 * Laws:
 *  - Values are site paths: root-absolute, starting /docs/, always
 *    with the trailing slash (the docs site builds directory URLs;
 *    /docs/developers/mcp without it is a redirect every click pays).
 *  - Every value MUST resolve to a page. tests/docsLinks.spec.ts maps
 *    each entry to its markdown source under docs/ and fails the web
 *    suite when a docs change strands a UI link (the "build-time check"
 *    of the design; the committed include wrappers stand in for the
 *    gitignored generated pages).
 *  - Components never hardcode /docs/... hrefs: the same spec walks
 *    web/src and fails on any /docs/ literal outside this file.
 *
 * Keys name the UI surface (screen or hint), not the docs page: a page
 * can move tabs without touching the UI, and a surface switches pages
 * in one line here.
 */
export const DOCS_LINKS = {
  // Get started
  quickStart: '/docs/quick-start/',
  concepts: '/docs/concepts/',
  // Guides: one page per UI screen (the deep-link targets)
  guidesOverview: '/docs/guides/',
  testruns: '/docs/guides/testruns/',
  compare: '/docs/guides/compare/',
  testcases: '/docs/guides/testcases/',
  defects: '/docs/guides/defects/',
  dashboards: '/docs/guides/dashboards/',
  requirements: '/docs/guides/requirements/',
  issueTrackers: '/docs/guides/issue-trackers/',
  notifications: '/docs/guides/notifications/',
  projectsSettings: '/docs/guides/projects-settings/',
  tui: '/docs/guides/tui/',
  // Send results
  sendResults: '/docs/send-results/',
  sendResultsCli: '/docs/send-results/cli/',
  sendResultsCi: '/docs/send-results/ci/',
  sendResultsImport: '/docs/send-results/import/',
  sendResultsVolume: '/docs/send-results/volume/',
  // Settings hints
  myTokensMcp: '/docs/developers/mcp/',
  // Error hints
  troubleshooting: '/docs/self-hosting/troubleshooting/',
  // Reference
  apiReference: '/docs/reference/api/',
  queryLanguage: '/docs/reference/query-language/',
} as const

export type DocsLinkKey = keyof typeof DOCS_LINKS
