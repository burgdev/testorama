/**
 * Third-party notices for the web bundle (openspec fix-deps-npm-web-2026-12-16):
 * the generator behind the Vite plugin — every production dependency with its
 * version, licence id, copyright line, source and FULL licence text; elkjs
 * under the EPL-2.0 arm with its copyright line and where its source lives;
 * the banner on every built JS/CSS asset pointing at the file's URL.
 *
 * Pins (the mutants they red):
 *  - the per-package entry carries every fact from the installed tree, and
 *    a licence file's own copyright line is used when present (dropping it
 *    reds the MIT entry), otherwise the entry SAYS the file carries none and
 *    gives the package metadata's author and source (a invented line reds);
 *  - a package that ships no licence file under an id the repository keeps
 *    gets that full text, named (removing the fallback reds the Apache entry);
 *  - the banner is prepended to .js and .css only, once, and never doubled;
 *  - the preamble states what the list IS — the production install tree, not
 *    the artifact (a package may reach no built asset; the bundler's own
 *    helpers are bundled unlisted) — and names the ONE package the owner
 *    admitted under a dual licence, never every dual-licensed package
 *    (fix-micro-2026-12-16: restoring "bundles" or the blanket election reds);
 *  - the installed tree really carries elkjs under EPL-2.0 (removing the
 *    package from the tree, or the owner's ruling's subject, reds the read).
 */
import { mkdtempSync, mkdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { afterEach, describe, expect, it } from 'vitest'
import {
  bannerFor,
  bannerAssets,
  flattenLicences,
  generate,
  NOTICES_FILE,
  NOTICES_URL,
  readLicences,
  readPackage,
  renderNotices,
  renderPackage,
  type LicencesEntry,
  type RenderedPackage,
} from '../scripts/third-party-notices'

const tmpDirs: string[] = []
afterEach(() => {
  for (const d of tmpDirs.splice(0)) rmSync(d, { recursive: true, force: true })
})
const tmp = () => {
  const d = mkdtempSync(join(tmpdir(), 'notices-'))
  tmpDirs.push(d)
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

describe('bannerAssets — the prominent notice on every built JS/CSS asset', () => {
  it('prepends the banner to .js and .css only, once, and never doubles it', () => {
    const dist = tmp()
    const assets = join(dist, 'assets')
    mkdirSync(assets)
    writeFileSync(join(assets, 'a.js'), 'console.log(1)\n')
    writeFileSync(join(assets, 'b.css'), '.x{color:red}\n')
    writeFileSync(join(assets, 'f.woff2'), 'font')
    writeFileSync(join(dist, 'index.html'), '<!doctype html>')
    const first = bannerAssets(dist)
    expect(first).toEqual({ bannered: 2, skipped: 0 })
    expect(readFileSync(join(assets, 'a.js'), 'utf8')).toBe(`${bannerFor()}\nconsole.log(1)\n`)
    expect(readFileSync(join(assets, 'b.css'), 'utf8')).toBe(`${bannerFor()}\n.x{color:red}\n`)
    expect(readFileSync(join(assets, 'f.woff2'), 'utf8')).toBe('font')
    expect(readFileSync(join(dist, 'index.html'), 'utf8')).toBe('<!doctype html>')
    expect(bannerAssets(dist)).toEqual({ bannered: 0, skipped: 2 })
    expect(readFileSync(join(assets, 'a.js'), 'utf8').split(bannerFor())).toHaveLength(2)
  })

  it('a dist without assets/ banners nothing and throws nothing', () => {
    expect(bannerAssets(tmp())).toEqual({ bannered: 0, skipped: 0 })
  })
})

describe('flattenLicences + generate — the build step', () => {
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

  it('writes dist/<NOTICES_FILE> from the injected readers and banners the assets', () => {
    const dist = tmp()
    mkdirSync(join(dist, 'assets'))
    writeFileSync(join(dist, 'assets', 'x.js'), '1\n')
    const entry: LicencesEntry = { name: 'elkjs', versions: ['0.12.2'], paths: [tmp()], license: 'EPL-2.0 OR GPL-3.0-or-later' }
    const rendered: RenderedPackage = {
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
    const r = generate(dist, {
      read: () => ({ 'EPL-2.0 OR GPL-3.0-or-later': [entry] }),
      readPkg: () => rendered,
      now: () => new Date('2026-12-16T00:00:00Z'),
    })
    expect(r.file).toBe(join(dist, NOTICES_FILE))
    expect(r).toMatchObject({ packages: 1, bannered: 1, skipped: 0 })
    const text = readFileSync(join(dist, NOTICES_FILE), 'utf8')
    expect(text).toContain('elkjs 0.12.2\nLicence: EPL-2.0 OR GPL-3.0-or-later')
    expect(text).toContain('# Eclipse Public License - v 2.0')
    expect(readFileSync(join(dist, 'assets', 'x.js'), 'utf8')).toBe(`${bannerFor()}\n1\n`)
    expect(NOTICES_URL).toBe(`/${NOTICES_FILE}`)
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
