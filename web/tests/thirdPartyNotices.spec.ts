/**
 * Third-party notices for the web bundle (openspec fix-deps-npm-web-2026-12-16;
 * hardened by fix-licence-notice-hardening): the generator behind the Vite
 * plugin — every production dependency with its version, licence id, copyright
 * line, source and FULL licence text; elkjs under the EPL-2.0 arm with its
 * copyright line and where its source lives; the banner on every built JS/CSS
 * asset pointing at the file's URL, added by the build BEFORE the asset names
 * are hashed.
 *
 * Pins (the mutants they red):
 *  - the per-package entry carries every fact from the installed tree, and
 *    a licence file's own copyright line is used when present (dropping it
 *    reds the MIT entry), otherwise the entry SAYS the file carries none and
 *    gives the package metadata's author and source (an invented line reds);
 *  - a package that ships no licence file under an id the repository keeps
 *    gets that full text, named (removing the fallback reds the Apache entry);
 *  - the by-hand command writes the notice file ONLY — never a built asset
 *    (a `bannered` count, or a banner on the file it did not write, reds);
 *  - the preamble states what the list IS — the production install tree, not
 *    the artifact (a package may reach no built asset; the bundler's own
 *    helpers are bundled unlisted) — and names the ONE package the owner
 *    admitted under a dual licence, never every dual-licensed package
 *    (fix-micro-2026-12-16: restoring "bundles" or the blanket election reds);
 *  - the installed tree really carries elkjs under EPL-2.0 (removing the
 *    package from the tree, or the owner's ruling's subject, reds the read);
 *  - P1 the banner, once, a whole line, ahead of the application's own code,
 *    on every script and stylesheet of a small project built through the REAL
 *    plugin (the notice file beside them under its fixed name); the fonts and
 *    the page carry none (M1 a normal-order hook — Vite's minifier strips it
 *    from the scripts; M2 the stylesheet re-emission dropped; M4 the old
 *    stylesheet left behind, bannerless);
 *  - P2 the hash covers it: the same text names every script and stylesheet
 *    identically twice; an edited text moves every script name, every
 *    stylesheet name and the page's stylesheet link; the banner went in BEFORE
 *    the hash — Vite's module-preload helper, prepended after it, sits ahead of
 *    the banner in the chunk that dynamically imports one (M1, M2, M3 — the
 *    page's link keeps the pre-banner name — and M6, the hook moved back
 *    to a post-write rewrite, which P1 alone cannot see: a banner written
 *    after the hash is still on every file, only first);
 *  - P3 every asset the built page or a script names exists in the build (M3
 *    the stylesheets re-emitted but the chunk metadata not re-pointed: the
 *    page names a deleted file);
 *  - P4 the guard: a build with source maps on — `true`, `'inline'`, `'hidden'`
 *    — is refused by name and writes nothing; the refusal is the BUILD's (a
 *    serve with the same setting starts) (M5 the guard removed; `'inline'` is
 *    the leg a guard written `=== true` lets through).
 *
 * The build cells run in Node (no window): Vite's build is Node's.
 *
 * @vitest-environment node
 */
import { existsSync, mkdtempSync, mkdirSync, readFileSync, readdirSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { afterAll, afterEach, describe, expect, it } from 'vitest'
import { build, createLogger, createServer, type BuildOptions, type InlineConfig, type Plugin } from 'vite'
import {
  bannerFor,
  flattenLicences,
  generate,
  NOTICES_FILE,
  NOTICES_URL,
  noticesText,
  readLicences,
  readPackage,
  renderNotices,
  renderPackage,
  thirdPartyNotices,
  type LicencesEntry,
  type RenderedPackage,
} from '../scripts/third-party-notices'

/** the per-cell scratch (a pkg dir, a by-hand dist): gone after every cell. */
const tmpDirs: string[] = []
afterEach(() => {
  for (const d of tmpDirs.splice(0)) rmSync(d, { recursive: true, force: true })
})
/** the build pins' fixtures: they live for the file (a describe builds once, its cells read). */
const fixtureDirs: string[] = []
afterAll(() => {
  for (const d of fixtureDirs) rmSync(d, { recursive: true, force: true })
})
const tmp = (life: 'cell' | 'file' = 'cell') => {
  const d = mkdtempSync(join(tmpdir(), 'notices-'))
  ;(life === 'cell' ? tmpDirs : fixtureDirs).push(d)
  return d
}

/** an installed-package shape: the dir with its licence files, the pnpm entry. */
function pkg(dir: string, files: Record<string, string>, over: Partial<LicencesEntry> = {}): { entry: LicencesEntry; dir: string } {
  for (const [name, text] of Object.entries(files)) writeFileSync(join(dir, name), text)
  return {
    dir,
    entry: { name: 'pkg', versions: ['1.0.0'], paths: [dir], license: 'MIT', author: 'A. Uthor', homepage: 'https://example.test/pkg', ...over },
  }
}

const MIT = 'MIT License\n\nCopyright (c) 2020 A. Uthor\n\nPermission is hereby granted, free of charge, to any person obtaining a copy\nof this software and associated documentation files (the "Software"), to deal\nin the Software without restriction.\n'

describe('renderPackage — the facts, from the installed tree only', () => {
  it('uses the licence file own copyright line and prints the full text under the file name', () => {
    const dir = join(tmp(), 'mit-pkg')
    mkdirSync(dir)
    const { entry, dir: d } = pkg(dir, { LICENSE: MIT })
    const out = renderPackage(readPackage(entry, '1.0.0', d))
    expect(out).toContain('pkg 1.0.0\nLicence: MIT\nCopyright: Copyright (c) 2020 A. Uthor\n')
    expect(out).toContain('Author (package metadata): A. Uthor\nSource: https://example.test/pkg\n')
    expect(out).toContain('----- LICENSE -----\nMIT License\n\nCopyright (c) 2020 A. Uthor\n')
    expect(out).toContain('Permission is hereby granted, free of charge')
  })

  it('a NOTICE file rides after the licence (Apache-2.0 §4(d))', () => {
    const dir = join(tmp(), 'notice-pkg')
    mkdirSync(dir)
    const { entry, dir: d } = pkg(dir, { LICENSE: MIT, NOTICE: 'Example Product\nCopyright 2020 Example' }, { license: 'Apache-2.0' })
    const out = renderPackage(readPackage(entry, '1.0.0', d))
    expect(out.indexOf('----- LICENSE -----')).toBeLessThan(out.indexOf('----- NOTICE -----'))
    expect(out).toContain('----- NOTICE -----\nExample Product\n')
  })

  it('elkjs shape: a dual licence whose file carries no copyright line — says so, gives author and source, prints the EPL text', () => {
    const dir = join(tmp(), 'elkjs')
    mkdirSync(dir)
    const { entry, dir: d } = pkg(
      dir,
      { 'LICENSE.md': '# Eclipse Public License - v 2.0\n\nTHE ACCOMPANYING PROGRAM IS PROVIDED UNDER THE TERMS OF THIS ECLIPSE\nPUBLIC LICENSE ("AGREEMENT").' },
      { name: 'elkjs', license: 'EPL-2.0 OR GPL-3.0-or-later', author: 'Ulf Rüegg', homepage: 'https://github.com/kieler/elkjs#readme' },
    )
    const out = renderPackage(readPackage(entry, '0.12.2', d))
    expect(out).toContain('elkjs 0.12.2\nLicence: EPL-2.0 OR GPL-3.0-or-later\n')
    expect(out).toContain('Copyright: the licence file (LICENSE.md) carries no separate copyright line\n')
    expect(out).toContain('Author (package metadata): Ulf Rüegg\nSource: https://github.com/kieler/elkjs#readme\n')
    expect(out).toContain('----- LICENSE.md -----\n# Eclipse Public License - v 2.0\n')
  })

  it('a package that ships no licence file under an id the repository keeps gets that full text, named', () => {
    const dir = join(tmp(), 'allure')
    mkdirSync(dir)
    const { entry, dir: d } = pkg(dir, {}, { name: '@allurereport/web-components', license: 'Apache-2.0' })
    const out = renderPackage(readPackage(entry, '3.34.1', d))
    expect(out).toContain("(the published package ships no licence file; the full text of its declared licence follows from this repository's licenses/apache-2.0.txt)")
    expect(out).toContain('----- licenses/apache-2.0.txt -----\n')
    expect(out).toContain('Apache License')
    expect(out).toContain('Version 2.0, January 2004')
  })

  it('a package that ships no licence file under an id the repository keeps no text for says exactly that', () => {
    const dir = join(tmp(), 'bare')
    mkdirSync(dir)
    const { entry, dir: d } = pkg(dir, {}, { license: 'MIT' })
    const out = renderPackage(readPackage(entry, '1.0.0', d))
    expect(out).toContain('(the published package ships no licence file; the identifier above is its package.json "license" field)')
    expect(out).not.toContain('----- ')
  })
})

describe('renderNotices — the whole file', () => {
  const one = (name: string, license: string): RenderedPackage => ({
    name,
    version: '1.0.0',
    license,
    copyright: null,
    author: null,
    source: null,
    licenceFile: null,
    licenceText: null,
    fallback: null,
    noticeFile: null,
    noticeText: null,
  })

  it('names the banner URL, the install tree (not the artifact), the one admitted package, the count, and sorts by name', () => {
    const text = renderNotices([one('zebra', 'MIT'), one('alpha', 'MIT'), one('elkjs', 'EPL-2.0 OR GPL-3.0-or-later')], new Date('2026-12-16T00:00:00Z'))
    expect(text).toContain(`on 2026-12-16T00:00:00.000Z; never hand-written.`)
    expect(text).toContain(`Every built JavaScript and CSS asset carries the banner "${bannerFor()}".`)
    // the list is the install tree, never a claim that every package ships
    expect(text).toContain('are the production install tree this web')
    expect(text).toContain('reaches a built asset (elkjs, installed through mermaid, reaches none,')
    expect(text).toContain('as measured on 2026-12-16), and the bundler\'s own runtime helpers (Vite,')
    expect(text).toContain('MIT) are bundled without being listed.')
    // the election is the owner's for ONE named package
    expect(text).toContain('elkjs, the one package the owner admitted under a')
    expect(text).toContain('dual licence, is used unmodified under the Eclipse Public License 2.0')
    expect(text).toContain("(the owner's ruling of 2026-12-16).")
    expect(text).not.toContain('bundles the third-party packages')
    expect(text).not.toContain('Where a package offers a choice of licences')
    expect(text).not.toContain('non-GPL arm')
    expect(text).toContain('3 package versions follow.')
    expect(text.indexOf('alpha 1.0.0')).toBeLessThan(text.indexOf('elkjs 1.0.0'))
    expect(text.indexOf('elkjs 1.0.0')).toBeLessThan(text.indexOf('zebra 1.0.0'))
  })
})

// ── the fixture and the harness of the build pins ───────────────────────────
//
// A six-file project — an entry with a stylesheet and a font, a dynamic import
// whose chunk has its own stylesheet (the spec lane's probe) — built through
// Vite's JavaScript API with the production settings (esbuild minify, no source
// maps) and the REAL plugin, its readers injected so the notice file comes from
// a fixed inventory and no build shells out to pnpm.

// the installed dir the flattened entry names: any existing directory (the
// injected readPkg never opens it; flattenLicences only asks that it exists)
const elkjsEntry: LicencesEntry = { name: 'elkjs', versions: ['0.12.2'], paths: [tmpdir()], license: 'EPL-2.0 OR GPL-3.0-or-later' }
const elkjsRendered: RenderedPackage = {
  name: 'elkjs',
  version: '0.12.2',
  license: 'EPL-2.0 OR GPL-3.0-or-later',
  copyright: null,
  author: 'Ulf Rüegg',
  source: 'https://github.com/kieler/elkjs#readme',
  licenceFile: 'LICENSE.md',
  licenceText: '# Eclipse Public License - v 2.0',
  fallback: null,
  noticeFile: null,
  noticeText: null,
}
const fixedReaders = { read: () => ({ 'EPL-2.0 OR GPL-3.0-or-later': [elkjsEntry] }), readPkg: () => elkjsRendered, now: () => new Date('2026-12-16T00:00:00Z') }

/** the fixture's source tree: index.html, src/main.js (+ style.css, font), src/lib.js, src/lazy.js (+ lazy.css). */
function fixture(): string {
  const root = tmp('file')
  mkdirSync(join(root, 'src'))
  writeFileSync(join(root, 'index.html'), '<!doctype html><html><head></head><body><div id="app"></div><script type="module" src="/src/main.js"></script></body></html>')
  writeFileSync(join(root, 'src', 'lib.js'), 'export const lazyValue = 41\n')
  writeFileSync(
    join(root, 'src', 'main.js'),
    "import './style.css'\nimport { lazyValue } from './lib.js'\ndocument.getElementById('app').textContent = 'main ' + (lazyValue + 1)\nsetTimeout(() => import('./lazy.js'), 0)\n",
  )
  writeFileSync(join(root, 'src', 'style.css'), "@font-face { font-family: Probe; src: url(./font.woff2) format('woff2'); }\n.app { font-family: Probe, sans-serif; color: red; }\n")
  writeFileSync(join(root, 'src', 'font.woff2'), Buffer.alloc(5000, 7)) // over the inline limit even without the setting below
  writeFileSync(join(root, 'src', 'lazy.js'), "import './lazy.css'\nexport const lazy = 'lazy'\nwindow.__lazy = lazy\n")
  writeFileSync(join(root, 'src', 'lazy.css'), '.lazy { color: blue; }\n')
  return root
}

/** ANSI colour escapes (ESC by definition, built without a literal control character). */
const ANSI = new RegExp(`${String.fromCharCode(27)}\\[[0-9;]*m`, 'g')

/** a logger that records every line Vite would print (the plugin's own line is read back). */
function recorder(logs: string[]): InlineConfig['customLogger'] {
  const logger = createLogger('info')
  for (const level of ['info', 'warn', 'warnOnce', 'error'] as const) {
    logger[level] = (msg: string) => {
      logs.push(`[${level}] ${String(msg).replace(ANSI, '')}`)
    }
  }
  return logger
}

/** one production build of the fixture through the given plugin; returns the outDir. */
async function buildFixture(root: string, outDir: string, plugin: Plugin, over: BuildOptions = {}, logs: string[] = []): Promise<string> {
  await build({
    configFile: false,
    root,
    logLevel: 'silent',
    customLogger: recorder(logs),
    plugins: [plugin],
    build: { outDir, emptyOutDir: true, target: 'es2022', minify: 'esbuild', sourcemap: false, assetsInlineLimit: 0, ...over },
  })
  return outDir
}

const EDITED_URL = '/third-party-notices-edited.txt'

interface Built {
  outDir: string
  /** everything under assets/, sorted. */
  assets: string[]
  scripts: string[]
  stylesheets: string[]
  others: string[]
  html: string
  logs: string[]
}
const read = (dir: string, name: string): string => readFileSync(join(dir, name), 'utf8')

function built(outDir: string, logs: string[] = []): Built {
  const assets = existsSync(join(outDir, 'assets')) ? readdirSync(join(outDir, 'assets')).sort() : []
  return {
    outDir,
    assets,
    scripts: assets.filter((n) => n.endsWith('.js')),
    stylesheets: assets.filter((n) => n.endsWith('.css')),
    others: assets.filter((n) => !/\.(js|css)$/.test(n)),
    html: read(outDir, 'index.html'),
    logs,
  }
}

/** what the built page and the scripts NAME under assets/ (the names a browser fetches). */
interface Named {
  scripts: Set<string>
  stylesheets: Set<string>
  pageScripts: string[]
  pageStylesheets: string[]
  all: Set<string>
}
function named(b: Built): Named {
  const n: Named = { scripts: new Set(), stylesheets: new Set(), pageScripts: [], pageStylesheets: [], all: new Set() }
  for (const m of b.html.matchAll(/(?:src|href)="\/assets\/([A-Za-z0-9_.-]+)"/g)) {
    n.all.add(m[1])
    if (m[1].endsWith('.css')) {
      n.stylesheets.add(m[1])
      n.pageStylesheets.push(m[1])
    } else if (m[1].endsWith('.js')) {
      n.scripts.add(m[1])
      n.pageScripts.push(m[1])
    }
  }
  for (const s of b.scripts) {
    for (const m of read(b.outDir, join('assets', s)).matchAll(/assets\/([A-Za-z0-9_.-]+\.(?:js|css))/g)) {
      n.all.add(m[1])
      if (m[1].endsWith('.css')) n.stylesheets.add(m[1])
      else n.scripts.add(m[1])
    }
  }
  return n
}

/** a hashed name without its hash: index-HJ1lacEt.js → index.js, lazy-BU-0MSFe.js → lazy.js (Rollup's
 *  default hash: exactly 8 base64url characters, `-` and `_` included, before the extension). */
function stem(name: string): string {
  const m = /^(.+)-[A-Za-z0-9_-]{8}(\.\w+)$/.exec(name)
  return m ? `${m[1]}${m[2]}` : name
}
const byStem = (names: Set<string>): Record<string, string> => Object.fromEntries([...names].map((n) => [stem(n), n]))

const bannerLine = bannerFor()

describe('P1 — the banner, once, a whole line, ahead of the code, on every built script and stylesheet', () => {
  const root = fixture()
  const out = join(root, 'dist-p1')
  const logs: string[] = []
  let b: Built
  it('builds the small project through the real plugin', async () => {
    await buildFixture(root, out, thirdPartyNotices(fixedReaders), {}, logs)
    b = built(out, logs)
    expect(b.scripts.length).toBeGreaterThan(0)
    expect(b.stylesheets.length).toBeGreaterThan(0)
    expect(b.others.length).toBeGreaterThan(0) // the font
  }, 60_000)

  it('every script and stylesheet under assets/ carries the banner exactly once, as a whole line, with no application code ahead of it', () => {
    for (const name of [...b.scripts, ...b.stylesheets]) {
      const text = read(out, join('assets', name))
      const lines = text.split('\n')
      expect(lines.filter((l) => l === bannerLine), `${name}: the banner as a whole line, exactly once`).toHaveLength(1)
      expect(text.split(bannerLine).length - 1, `${name}: the banner's text exactly once`).toBe(1)
      // ahead of the application's own code: only Vite's module-preload helper may precede it
      const ahead = lines.slice(0, lines.indexOf(bannerLine))
      expect(ahead.filter((l) => !l.startsWith('const __vite__mapDeps')), `${name}: application code ahead of the banner`).toEqual([])
    }
  })

  it('the fonts and the page carry none; no source map is written', () => {
    for (const name of b.others) expect(readFileSync(join(out, 'assets', name)).includes(bannerLine), `${name} carries the banner`).toBe(false)
    expect(b.html).not.toContain(bannerLine)
    expect(b.assets.filter((n) => n.endsWith('.map'))).toEqual([])
    expect(readdirSync(out).filter((n) => n.endsWith('.map'))).toEqual([])
  })

  it('the notice file is emitted under its fixed name beside the assets, from the injected tree, and the plugin’s line names it', () => {
    const text = read(out, NOTICES_FILE)
    expect(text).toContain('elkjs 0.12.2\nLicence: EPL-2.0 OR GPL-3.0-or-later')
    expect(text).toContain('# Eclipse Public License - v 2.0')
    expect(readdirSync(out)).toContain(NOTICES_FILE)
    // (the line's counts — chunks bannered, stylesheets re-emitted — are read back on the real build)
    expect(b.logs.find((l) => l.includes(`third-party-notices: wrote ${NOTICES_FILE} (1 package versions, ${Buffer.byteLength(text)} bytes)`))).toBeDefined()
  })
})

describe('P2 — the hash covers it: same text, same names; edited text, every name moves', () => {
  const root = fixture()
  const a1 = join(root, 'dist-a1')
  const a2 = join(root, 'dist-a2')
  const e = join(root, 'dist-edited')
  it('builds twice with one text and once with an edited one', async () => {
    await buildFixture(root, a1, thirdPartyNotices(fixedReaders))
    await buildFixture(root, a2, thirdPartyNotices(fixedReaders))
    await buildFixture(root, e, thirdPartyNotices({ ...fixedReaders, url: EDITED_URL }))
  }, 120_000)

  it('the same text names every script and stylesheet identically, the page’s stylesheet link included', () => {
    const x = built(a1)
    const y = built(a2)
    expect(x.scripts).toEqual(y.scripts)
    expect(x.stylesheets).toEqual(y.stylesheets)
    expect(named(x).pageStylesheets).toEqual(named(y).pageStylesheets)
  })

  it('an edited text moves every script name, every stylesheet name and the page’s stylesheet link', () => {
    const x = named(built(a1))
    const y = named(built(e))
    expect(x.scripts.size).toBeGreaterThan(0)
    expect(x.stylesheets.size).toBeGreaterThan(0)
    expect(Object.keys(byStem(x.scripts)).sort()).toEqual(Object.keys(byStem(y.scripts)).sort())
    expect(Object.keys(byStem(x.stylesheets)).sort()).toEqual(Object.keys(byStem(y.stylesheets)).sort())
    for (const [s, name] of Object.entries(byStem(x.scripts))) expect(byStem(y.scripts)[s], `script ${s}`).not.toBe(name)
    for (const [s, name] of Object.entries(byStem(x.stylesheets))) expect(byStem(y.stylesheets)[s], `stylesheet ${s}`).not.toBe(name)
    expect(y.pageStylesheets).not.toEqual(x.pageStylesheets)
    expect(y.pageStylesheets.length).toBe(x.pageStylesheets.length)
    // and the moved files are the bannered ones
    for (const name of y.stylesheets) expect(read(e, join('assets', name)).startsWith(`${bannerFor(EDITED_URL)}\n`)).toBe(true)
  })

  it('the banner went in before the hash: Vite’s preload helper — prepended after the hash — sits ahead of it in the chunk that dynamically imports one, so the banner is second there and first everywhere else', () => {
    const x = built(a1)
    const n = named(x)
    expect(n.pageScripts).toHaveLength(1)
    const entry = n.pageScripts[0]
    const lines = read(a1, join('assets', entry)).split('\n')
    expect(lines[0].startsWith('const __vite__mapDeps')).toBe(true)
    expect(lines[1]).toBe(bannerLine)
    for (const name of [...n.scripts, ...n.stylesheets].filter((s) => s !== entry)) {
      expect(read(a1, join('assets', name)).startsWith(`${bannerLine}\n`), `${name} begins with the banner`).toBe(true)
    }
  })
})

describe('P3 — every asset the built page or a script names exists in the build', () => {
  it('resolves every reference of the healthy build (and the fonts the stylesheets name)', async () => {
    const root = fixture()
    const out = join(root, 'dist-p3')
    await buildFixture(root, out, thirdPartyNotices(fixedReaders))
    const b = built(out)
    const n = named(b)
    expect(n.all.size).toBeGreaterThan(0)
    expect(n.pageStylesheets.length).toBeGreaterThan(0)
    for (const name of n.all) expect(b.assets, `${name} is named and built`).toContain(name)
    for (const css of b.stylesheets) {
      for (const m of read(out, join('assets', css)).matchAll(/\/assets\/([A-Za-z0-9_.-]+\.(?:woff2?|png|svg))/g)) {
        expect(b.assets, `${css} names ${m[1]}`).toContain(m[1])
      }
    }
  }, 60_000)
})

describe('P4 — the guard: source maps on are refused by name, nothing written; the refusal is the build’s', () => {
  it.each([true, 'inline', 'hidden'] as const)('a build with build.sourcemap = %j is refused by name and writes nothing', async (sourcemap) => {
    const root = fixture()
    const out = join(root, `dist-p4-${typeof sourcemap === 'string' ? sourcemap : 'true'}`)
    const logs: string[] = []
    const refusal = `[testorama-third-party-notices] build.sourcemap is ${JSON.stringify(sourcemap)} — refused`
    await expect(buildFixture(root, out, thirdPartyNotices(fixedReaders), { sourcemap }, logs)).rejects.toThrow(refusal)
    expect(existsSync(out)).toBe(false)
  }, 60_000)

  it('a serve with build.sourcemap on starts: the guard refuses the BUILD alone', async () => {
    const root = fixture()
    const server = await createServer({
      configFile: false,
      root,
      logLevel: 'silent',
      plugins: [thirdPartyNotices(fixedReaders)],
      server: { middlewareMode: true, hmr: false, watch: null },
      optimizeDeps: { noDiscovery: true },
      build: { sourcemap: true },
    })
    await server.close()
  }, 60_000)
})

describe('flattenLicences + generate — the by-hand step writes the file only', () => {
  it('flattens one entry per installed version and skips versions whose dir is gone', () => {
    const a = tmp()
    const b = tmp()
    const gone = join(a, 'gone')
    const entry: LicencesEntry = { name: 'p', versions: ['1.0.0', '2.0.0', '3.0.0'], paths: [a, b, gone], license: 'MIT' }
    const flat = flattenLicences({ MIT: [entry] })
    expect(flat.map((f) => [f.version, f.pkgDir])).toEqual([
      ['1.0.0', a],
      ['2.0.0', b],
    ])
  })

  it('writes dist/<NOTICES_FILE> from the injected readers and leaves the built assets untouched', () => {
    const dist = tmp()
    mkdirSync(join(dist, 'assets'))
    writeFileSync(join(dist, 'assets', 'x.js'), '1\n')
    writeFileSync(join(dist, 'assets', 'y.css'), '.y{}\n')
    const entry = { ...elkjsEntry, paths: [tmp()] }
    const r = generate(dist, { ...fixedReaders, read: () => ({ 'EPL-2.0 OR GPL-3.0-or-later': [entry] }) })
    expect(r.file).toBe(join(dist, NOTICES_FILE))
    expect(r).toEqual({ file: join(dist, NOTICES_FILE), packages: 1, bytes: Buffer.byteLength(readFileSync(r.file, 'utf8')) })
    expect(r).not.toHaveProperty('bannered')
    expect(r).not.toHaveProperty('skipped')
    const text = readFileSync(join(dist, NOTICES_FILE), 'utf8')
    expect(text).toContain('elkjs 0.12.2\nLicence: EPL-2.0 OR GPL-3.0-or-later')
    expect(text).toContain('# Eclipse Public License - v 2.0')
    expect(readFileSync(join(dist, 'assets', 'x.js'), 'utf8')).toBe('1\n')
    expect(readFileSync(join(dist, 'assets', 'y.css'), 'utf8')).toBe('.y{}\n')
    expect(NOTICES_URL).toBe(`/${NOTICES_FILE}`)
  })

  it('noticesText renders the same text generate writes', () => {
    const { text, packages } = noticesText(fixedReaders)
    expect(packages).toBe(1)
    expect(text).toContain('elkjs 0.12.2\nLicence: EPL-2.0 OR GPL-3.0-or-later')
    expect(text).toContain(`Every built JavaScript and CSS asset carries the banner "${bannerFor()}".`)
  })
})

describe('the installed tree', () => {
  it('carries elkjs under EPL-2.0 with its source — the owner\'s ruling of 2026-12-16 made visible', () => {
    const flat = flattenLicences(readLicences())
    const elk = flat.find((f) => f.entry.name === 'elkjs')
    expect(elk, 'elkjs is in the production tree (@allurereport/web-components → mermaid → elkjs)').toBeDefined()
    const out = renderPackage(readPackage(elk!.entry, elk!.version, elk!.pkgDir))
    expect(out).toContain(`elkjs ${elk!.version}\nLicence: EPL-2.0 OR GPL-3.0-or-later\n`)
    expect(out).toContain('Source: https://github.com/kieler/elkjs')
    expect(out).toContain('Eclipse Public License - v 2.0')
  })
})
