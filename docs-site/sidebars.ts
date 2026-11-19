/**
 * The handbook sidebar — a faithful remap of the old Zensical nav
 * (docs/zensical.toml): seven sections, category-linked index pages
 * (the navigation.indexes equivalent), and the two URL items (the
 * Scalar full-screen explorer and the GitHub changelog) as link items.
 */
import type { SidebarsConfig } from '@docusaurus/plugin-content-docs'

const sidebars: SidebarsConfig = {
  handbook: [
    {
      type: 'category',
      label: 'Get started',
      link: { type: 'doc', id: 'index' },
      collapsed: false,
      items: ['quick-start', 'concepts'],
    },
    {
      type: 'category',
      label: 'Guides',
      link: { type: 'doc', id: 'guides/index' },
      collapsed: false,
      items: [
        'guides/testruns',
        'guides/compare',
        'guides/testcases',
        'guides/defects',
        'guides/dashboards',
        'guides/requirements',
        'guides/issue-trackers',
        'guides/notifications',
        'guides/projects-settings',
        'guides/tui',
      ],
    },
    {
      type: 'category',
      label: 'Send results',
      link: { type: 'doc', id: 'send-results/index' },
      collapsed: false,
      items: ['send-results/cli', 'send-results/ci', 'send-results/import', 'send-results/volume'],
    },
    {
      type: 'category',
      label: 'Self-hosting',
      link: { type: 'doc', id: 'self-hosting/install' },
      collapsed: false,
      items: [
        'self-hosting/configuration',
        'self-hosting/database-storage',
        'self-hosting/auth',
        'self-hosting/organizations',
        'self-hosting/reverse-proxy',
        'self-hosting/serverless',
        'self-hosting/plugins',
        'self-hosting/monitoring',
        'self-hosting/upgrade',
        'self-hosting/how-it-works',
        'self-hosting/troubleshooting',
      ],
    },
    {
      type: 'category',
      label: 'Developers',
      link: { type: 'doc', id: 'developers/index' },
      collapsed: false,
      items: ['developers/api', 'developers/write-a-plugin', 'developers/mcp'],
    },
    {
      type: 'category',
      label: 'Reference',
      link: { type: 'doc', id: 'reference/index' },
      collapsed: false,
      items: [
        // The HTTP API surface lives in the dedicated /api instance (the
        // OpenAPI-plugin internal reference); the Scalar standalone
        // stays the linked full-screen alternative.
        { type: 'link', href: '/api/testorama-api', label: 'HTTP API', className: 'menu__link--external' },
        // pathname:/// keeps the link baseUrl-relative at runtime while bypassing
        // the strict checker (the standalone is a static file, not a route)
        { type: 'link', href: 'pathname:///api-reference/', label: 'Full-screen API explorer', className: 'menu__link--external' },
        'reference/cli',
        'reference/config',
        'reference/plugins',
        'reference/query-language',
        'reference/formats',
        'reference/glossary',
      ],
    },
    {
      type: 'category',
      label: 'Changelog',
      link: { type: 'doc', id: 'changelog/api' },
      collapsed: false,
      items: [
        {
          type: 'link',
          href: 'https://github.com/burgdev/testorama/blob/main/CHANGELOG.md',
          label: 'Full changelog',
          className: 'menu__link--external',
        },
        'changelog/api',
        'changelog/cli',
        'changelog/plugin',
        'changelog/web',
      ],
    },
  ],
}

export default sidebars
