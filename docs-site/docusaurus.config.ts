/**
 * Testorama docs — Docusaurus 3 site config (the Zensical migration).
 *
 * Shape:
 *  - The classic preset's docs instance carries the handbook at the
 *    site root with NATIVE versioning: `lastVersion: 'current'` keeps
 *    the rolling docs on the default paths and every released SEMVER
 *    cut on /<semver>/ (no version exists yet — dated names belong to
 *    the API axis only). The handbook index lives at /docs (slug) and
 *    the site root / is the product landing (src/pages/index.tsx).
 *  - A dedicated @docusaurus/plugin-content-docs instance (id "api")
 *    carries the OpenAPI-plugin-generated API reference at /api — the
 *    DEFAULT API surface — versioned by the plugin's own version set
 *    (openapi-specs/, one DATED artifact per registry version).
 *  - The Scalar standalone (static/api-reference/) stays the linked
 *    full-screen explorer: /api-reference/, linked prominently from the
 *    API sidebar and the handbook's reference pages.
 *  - Strictness mirrors the old `zensical build --strict`: broken
 *    links/markdown links throw, and remark/snippets fails the build on
 *    missing snippet files or sections.
 */
import { readFileSync, readdirSync } from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import type * as Preset from '@docusaurus/preset-classic'
import type { Config } from '@docusaurus/types'
import type * as Plugin from '@docusaurus/types/src/plugin'
import snippetsPlugin from './remark/snippets.mjs'

const here = path.dirname(fileURLToPath(import.meta.url))
const repoRoot = path.resolve(here, '..')
// pathname:/// keeps static-file footer links baseUrl-relative at runtime
// while bypassing the strict link checker (they are not routes)
const explorerHref = 'pathname:///api-reference/'

/** The handbook's native version config: `current` (the rolling edge)
 *  plus every released SEMVER snapshot in versions.json — read
 *  dynamically so the config stays valid before the first
 *  `docusaurus docs:version <semver>` cut and grows with every release
 *  after it. (The dated 2026-11-09 snapshot was a category error —
 *  dated names belong to the API axis only;
 *  scripts/docs-versions-check.mjs enforces the semver law.) */
function handbookVersions(): Record<string, { label: string; banner: 'none' }> {
  const out: Record<string, { label: string; banner: 'none' }> = {
    current: { label: 'Latest', banner: 'none' },
  }
  try {
    const released = JSON.parse(readFileSync(path.join(here, 'versions.json'), 'utf8')) as string[]
    for (const code of released) out[code] = { label: code, banner: 'none' }
  } catch {
    // versions.json not written yet — current is the only version
  }
  return out
}

/** One released API version in the plugin's version set (the shape of
 *  docusaurus-plugin-openapi-docs' APIVersionOptions — the package root
 *  does not re-export the interface, so it is mirrored here). */
interface ApiVersionOptions {
  specPath: string
  outputDir: string
  label: string
  baseUrl: string
  downloadUrl?: string
}

/** The API version set from openapi-specs/: every committed dated
 *  artifact becomes one plugin version (the apiversion registry is the
 *  truth — scripts/docs-versions-check.mjs gates the artifacts against
 *  the Go registry's dated codes). current.json is the rolling edge,
 *  generated from api/openapi-v1.json by `just docs api`. */
function apiVersions(): Record<string, ApiVersionOptions> {
  const out: Record<string, ApiVersionOptions> = {}
  for (const f of readdirSync(path.join(here, 'static', 'openapi-specs')).sort()) {
    if (!f.endsWith('.json') || f === 'current.json') continue
    const code = f.replace(/\.json$/, '')
    out[code] = {
      specPath: `static/openapi-specs/${f}`,
      outputDir: `api/${code}`,
      label: code,
      baseUrl: `/api/${code}/testorama-api`,
      downloadUrl: `/openapi-specs/${f}`,
    }
  }
  return out
}

const config: Config = {
  title: 'Testorama',
  tagline: 'Self-hosted, Allure-native test results platform',
  url: 'https://burgdev.github.io',
  baseUrl: '/testorama/',
  favicon: 'img/favicon.svg',
  organizationName: 'burgdev',
  projectName: 'testorama',

  // the strict gates (zensical --strict equivalent). The markdown-links
  // gate lives under markdown.hooks (fix-micro-2026-12-04): the top-level
  // onBrokenMarkdownLinks is deprecated and removed in Docusaurus v4
  // (the framework's own build warning; configValidation.js migrates it
  // to markdown.hooks for v3)
  onBrokenLinks: 'throw',
  onDuplicateRoutes: 'throw',

  presets: [
    [
      'classic',
      {
        docs: {
          routeBasePath: '/',
          path: 'docs',
          sidebarPath: './sidebars.ts',
          editUrl: 'https://github.com/burgdev/testorama/tree/main/docs-site/docs',
          showLastUpdateTime: true,
          // Native versioning: the rolling docs stay the default (the
          // apiversion model — "latest" is the canonical edge); released
          // handbook versions are SEMVER cuts (/0.1.0/-style subpaths),
          // cut with `docusaurus docs:version <semver>` at each release.
          lastVersion: 'current',
          versions: handbookVersions(),
          remarkPlugins: [[snippetsPlugin, { baseDirs: [here, repoRoot] }]],
        },
        blog: false,
        theme: { customCss: './src/css/custom.css' },
      } satisfies Preset.Options,
    ],
  ],

  plugins: [
    // DEV LIMITATION (upstream): docusaurus-theme-openapi-docs 5.2 ships
    // plain CJS (lib/, no exports map) and Docusaurus 3.10's dev server
    // mishandles it ("exports is not defined" on /api pages). PRODUCTION
    // BUNDLES ARE UNAFFECTED (verified against the built site). To preview
    // the API pages: just docs build, then serve docs-site/build (the
    // release artifact serves them the same way). Revisit when the theme
    // ships an ESM build.
    // The internal API reference: a dedicated docs instance at /api so
    // the handbook's native versioning and the API's plugin versioning
    // stay independent (the OpenAPI docs' recommended shape).
    [
      '@docusaurus/plugin-content-docs',
      {
        id: 'api',
        path: 'api',
        routeBasePath: 'api',
        sidebarPath: './api/sidebars.ts',
        docItemComponent: '@theme/ApiItem',
        showLastUpdateTime: false,
        remarkPlugins: [[snippetsPlugin, { baseDirs: [here, repoRoot] }]],
      },
    ],
    [
      'docusaurus-plugin-openapi-docs',
      {
        id: 'openapi',
        docsPluginId: 'api',
        config: {
          testorama: {
            specPath: 'static/openapi-specs/current.json',
            outputDir: 'api',
            version: 'latest',
            label: 'Latest',
            baseUrl: '/api/testorama-api',
            downloadUrl: '/assets/explorer/openapi-v1.json',
            sidebarOptions: {
              groupPathsBy: 'tag',
              categoryLinkSource: 'tag',
            },
            versions: apiVersions(),
          },
        },
      } satisfies Plugin.PluginOptions,
    ],
    // Local offline search (the zensical built-in search replacement)
    [
      '@easyops-cn/docusaurus-search-local',
      {
        hashed: true,
        indexDocs: true,
        indexBlog: false,
        indexPages: false,
        docsRouteBasePath: ['/', 'api'],
      },
    ],
  ],

  themes: ['docusaurus-theme-openapi-docs', '@docusaurus/theme-mermaid'],

  // The OpenAPI theme ships plain CJS (lib/, no exports map); the dev
  // server's ESM loader mishandles it ("exports is not defined" on every
  // api page). Prod bundles fine either way — this inline plugin restores
  // webpack's CJS interop for the theme's lib in dev.
  markdown: {
    mermaid: true,
    hooks: {
      // the strict markdown-links gate, at its v3.10+ key (see the strict
      // gates above)
      onBrokenMarkdownLinks: 'throw',
    },
  },

  themeConfig: {
    colorMode: {
      defaultMode: 'light',
      respectPrefersColorScheme: true,
    },
    navbar: {
      title: 'Testorama',
      logo: { alt: 'Testorama', src: 'img/logo.svg' },
      items: [
        { type: 'doc', docId: 'index', position: 'left', label: 'Docs' },
        { type: 'doc', docId: 'guides/index', position: 'left', label: 'Guides' },
        { type: 'doc', docsPluginId: 'api', docId: 'testorama-api', position: 'left', label: 'HTTP API' },
        // no handbook version dropdown: versions.json carries no semver
        // cut yet (the dated snapshot is gone; the API's dated versions
        // have their own selector in the /api sidebar) — it comes back
        // with the first `docusaurus docs:version <semver>` release.
        {
          href: 'https://github.com/burgdev/testorama',
          position: 'right',
          className: 'navbar-github-link',
          'aria-label': 'GitHub repository',
        },
      ],
    },
    footer: {
      style: 'dark',
      links: [
        {
          title: 'Docs',
          items: [
            { label: 'Documentation', to: '/docs' },
            { label: 'Quick start', to: '/quick-start' },
            { label: 'Guides', to: '/guides' },
            { label: 'Self-hosting', to: '/self-hosting/install' },
          ],
        },
        {
          title: 'API',
          items: [
            { label: 'HTTP API reference', to: '/api/testorama-api' },
            { label: 'Full-screen explorer', href: explorerHref },
            { label: 'OpenAPI spec', href: 'pathname:///assets/explorer/openapi-v1.json' },
          ],
        },
        {
          title: 'Project',
          items: [
            { label: 'GitHub', href: 'https://github.com/burgdev/testorama' },
            { label: 'Changelog', href: 'https://github.com/burgdev/testorama/blob/main/CHANGELOG.md' },
          ],
        },
      ],
      // the design's footer copy (2.6): factual, short, the AGPL +
      // Allure trademark line said once where legal text belongs
      copyright: `Copyright © ${new Date().getFullYear()} Testorama contributors. Testorama is AGPL-3.0 with a plugin exception. Allure is a trademark of Qameta Software; Testorama is Allure-compatible and not affiliated.`,
    },
    prism: {
      additionalLanguages: ['bash', 'json', 'toml', 'yaml', 'go', 'python', 'protobuf', 'sql'],
    },
  } satisfies Preset.ThemeConfig,
}

export default config
