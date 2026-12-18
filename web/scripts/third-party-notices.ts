// Third-party notices for the web bundle (openspec fix-deps-npm-web-2026-12-16;
// hardened by fix-licence-notice-hardening).
//
// GENERATED from the installed tree, never hand-written: every production
// dependency (pnpm licenses list --prod: the `dependencies` closure of
// web/package.json) with its version, licence identifier, copyright line,
// source location and the FULL licence text. `elkjs` — pulled in by
// @allurereport/web-components through mermaid — is used under the EPL-2.0
// arm of its dual licence (the owner's ruling of 2026-12-16), and the
// Eclipse Public License asks for a prominent notice: the Vite plugin
// below (thirdPartyNotices, installed by vite.config.ts) emits this file
// into the bundle as dist/third-party-notices.txt and banners every built
// JS and CSS asset with its URL INSIDE the rollup, before the asset names
// are hashed (a post-ordered renderChunk hook for the scripts, a
// re-emission for the stylesheets): the banner's bytes are covered by
// every bannered asset's hashed name, so an edited banner ships under new
// names and the same banner builds the same names. In the chunks that
// dynamically import chunks, Vite prepends its module-preload helper after
// the hash, so the banner is the second line there and the first line
// everywhere else. The Go binary embeds dist and serves the file at
// NOTICES_URL as an unhashed bundle file (no-cache: revalidated on every
// use; internal/server/it_ui_test.go pins the GET).
//
// By hand (Node 24 strips the types; the build does this itself):
//   node scripts/third-party-notices.ts [distDir]
// writes the notice file ONLY — never a built asset (a banner written
// after the names are hashed would ship new bytes under old immutable
// names; the build adds the banner before the hash, and the pins in
// web/tests/thirdPartyNotices.spec.ts keep it so).
import { execFileSync } from 'node:child_process'
import { existsSync, readdirSync, readFileSync, statSync, writeFileSync } from 'node:fs'
import { basename, join, relative } from 'node:path'
import { fileURLToPath } from 'node:url'
import type { Plugin } from 'vite'

/** The file's name in dist/ and its stable URL once the Go binary serves it. */
export const NOTICES_FILE = 'third-party-notices.txt'
export const NOTICES_URL = `/${NOTICES_FILE}`

/** The banner on every built JS/CSS asset (a comment in both languages). */
export function bannerFor(url: string = NOTICES_URL): string {
  return `/*! Testorama third-party licence notices: ${url} */`
}

// ── the data source ────────────────────────────────────────────────────────

/** One licence group's package as `pnpm licenses list --prod --json` prints it. */
export interface LicencesEntry {
  name: string
  versions: string[]
  paths: string[]
  license: string
  author?: string
  homepage?: string
}

export type Licences = Record<string, LicencesEntry[]>

/** web/ — from this module's file URL under Node (the build), else from the working
 *  directory (vitest serves the module under a non-file URL; both run from web/). */
const webDir = (): string => {
  try {
    return fileURLToPath(new URL('..', import.meta.url))
  } catch {
    return process.cwd()
  }
}

/** `pnpm licenses list --prod --json` — the license gate's own source. */
export function readLicences(cwd: string = webDir()): Licences {
  const out = execFileSync('pnpm', ['licenses', 'list', '--prod', '--json'], {
    cwd,
    encoding: 'utf8',
    maxBuffer: 64 * 1024 * 1024,
  })
  return JSON.parse(out) as Licences
}

// ── the licence files ──────────────────────────────────────────────────────

const LICENCE_NAME = /^(licen[sc]e|copying)([._-].*)?$/i
const NOTICE_NAME = /^notice([._-].*)?$/i

/** One package's licence files: the licence text first, its NOTICE (Apache-2.0 §4(d)) after. */
export function findLicenceFiles(pkgDir: string): { licence?: string; notice?: string } {
  let names: string[]
  try {
    names = readdirSync(pkgDir).filter((n) => statSync(join(pkgDir, n)).isFile())
  } catch {
    return {}
  }
  const licence = names.find((n) => /^licen[sc]e$/i.test(n)) ?? names.find((n) => LICENCE_NAME.test(n))
  const notice = names.find((n) => NOTICE_NAME.test(n))
  return { licence, notice }
}

/** The licence file's own copyright line (the first one), or null when it carries none. */
export function copyrightLine(text: string): string | null {
  const line = text.split('\n').find((l) => /^\s*[*#-\s]*(copyright|\(c\)|©)\b.*\d{4}/i.test(l))
  return line ? line.trim().replace(/^\s*[*#-\s]+/, '') : null
}

// ── the rendering ──────────────────────────────────────────────────────────

/** One package version as the notice states it — every fact read from the installed tree. */
export interface RenderedPackage {
  name: string
  version: string
  license: string
  copyright: string | null
  author: string | null
  source: string | null
  licenceFile: string | null
  licenceText: string | null
  /** A package that ships no licence file under an id whose full text the repository keeps (licenses/). */
  fallback: { file: string; text: string } | null
  noticeFile: string | null
  noticeText: string | null
}

export type PackageReader = (entry: LicencesEntry, version: string, pkgDir: string) => RenderedPackage

/** Licence ids whose full text this repository keeps under licenses/ (the root NOTICE's
 *  attribution files) — the fallback for a package that ships no licence file (the
 *  Allure packages, Apache-2.0 per metadata, carry none in their tarballs). */
const REPO_LICENCE_TEXTS: Record<string, string> = { 'Apache-2.0': 'licenses/apache-2.0.txt', 'OFL-1.1': 'licenses/ofl-1.1.txt' }
const repoRoot = join(webDir(), '..')

function repoLicenceText(license: string): { file: string; text: string } | null {
  const rel = REPO_LICENCE_TEXTS[license]
  if (!rel) return null
  const abs = join(repoRoot, rel)
  return existsSync(abs) ? { file: rel, text: readFileSync(abs, 'utf8').trim() } : null
}

/** Reads one installed package dir into its rendered facts (text from the files, never guessed). */
export const readPackage: PackageReader = (entry, version, pkgDir) => {
  const files = findLicenceFiles(pkgDir)
  const text = (f?: string): string | null => (f ? readFileSync(join(pkgDir, f), 'utf8').trim() : null)
  const licenceText = text(files.licence)
  return {
    name: entry.name,
    version,
    license: entry.license,
    copyright: licenceText ? copyrightLine(licenceText) : null,
    author: entry.author ?? null,
    source: entry.homepage ?? null,
    licenceFile: files.licence ?? null,
    licenceText,
    fallback: licenceText ? null : repoLicenceText(entry.license),
    noticeFile: files.notice ?? null,
    noticeText: text(files.notice),
  }
}

function block(file: string, text: string): string {
  return `----- ${file} -----\n${text}\n`
}

/** One entry as the notice prints it. */
export function renderPackage(p: RenderedPackage): string {
  const out: string[] = []
  out.push(`${p.name} ${p.version}`)
  out.push(`Licence: ${p.license || '(none declared in the package metadata)'}`)
  out.push(
    p.copyright
      ? `Copyright: ${p.copyright}`
      : p.licenceFile
        ? `Copyright: the licence file (${p.licenceFile}) carries no separate copyright line`
        : 'Copyright: none stated — the published package ships no licence file',
  )
  if (p.author) out.push(`Author (package metadata): ${p.author}`)
  if (p.source) out.push(`Source: ${p.source}`)
  out.push('')
  if (p.licenceText && p.licenceFile) out.push(block(p.licenceFile, p.licenceText))
  else if (p.fallback) out.push(`(the published package ships no licence file; the full text of its declared licence follows from this repository's ${p.fallback.file})\n`, block(p.fallback.file, p.fallback.text))
  else out.push(`(the published package ships no licence file; the identifier above is its package.json "license" field)\n`)
  if (p.noticeText && p.noticeFile) out.push(block(p.noticeFile, p.noticeText))
  return out.join('\n')
}

/** The whole file: the preamble (static policy, reviewed code) + one entry per package version. */
export function renderNotices(packages: RenderedPackage[], generatedAt: Date = new Date()): string {
  const sorted = [...packages].sort((a, b) => a.name.localeCompare(b.name) || a.version.localeCompare(b.version))
  const head = [
    'Testorama — third-party notices (web application)',
    '',
    `Generated by web/scripts/third-party-notices.ts from the installed tree`,
    `(pnpm licenses list --prod) on ${generatedAt.toISOString()}; never hand-written.`,
    `Every built JavaScript and CSS asset carries the banner "${bannerFor()}".`,
    '',
    'The packages listed below are the production install tree this web',
    'application is built from, each under its own licence; not every one',
    'reaches a built asset (elkjs, installed through mermaid, reaches none,',
    "as measured on 2026-12-16), and the bundler's own runtime helpers (Vite,",
    'MIT) are bundled without being listed. Each entry carries the package',
    'name, version, licence identifier, copyright line, source location and',
    'the full licence text. elkjs, the one package the owner admitted under a',
    'dual licence, is used unmodified under the Eclipse Public License 2.0',
    "(the owner's ruling of 2026-12-16).",
    '',
    `${sorted.length} package versions follow.`,
    '',
  ]
  return head.join('\n') + '\n' + sorted.map((p) => renderPackage(p) + '\n').join('\n')
}

// ── the build step ─────────────────────────────────────────────────────────

/** The readers the build step and the plugin read the installed tree through
 *  (the tests inject fixed ones; every default reads the real tree). */
export interface NoticeReaders {
  read?: () => Licences
  readPkg?: PackageReader
  now?: () => Date
}

/** pnpm's by-licence map flattened to one (entry, version, dir) per installed version. */
export function flattenLicences(licences: Licences): Array<{ entry: LicencesEntry; version: string; pkgDir: string }> {
  const out: Array<{ entry: LicencesEntry; version: string; pkgDir: string }> = []
  for (const group of Object.values(licences))
    for (const entry of group)
      entry.versions.forEach((version, i) => {
        const pkgDir = entry.paths[i]
        if (pkgDir && existsSync(pkgDir)) out.push({ entry, version, pkgDir })
      })
  return out
}

/** The file's text and its package count from the installed tree (or the
 *  injected readers): what the build emits and the by-hand command writes. */
export function noticesText(deps: NoticeReaders = {}): { text: string; packages: number } {
  const packages = flattenLicences((deps.read ?? readLicences)()).map(({ entry, version, pkgDir }) =>
    (deps.readPkg ?? readPackage)(entry, version, pkgDir),
  )
  return { text: renderNotices(packages, (deps.now ?? (() => new Date()))()), packages: packages.length }
}

export interface GenerateResult {
  file: string
  packages: number
  bytes: number
}

/** The by-hand step: write dist/<NOTICES_FILE> from the installed tree — the
 *  file ONLY. It never touches a built asset: the banner is the build's,
 *  added inside the rollup before the asset names are hashed (the plugin
 *  below), and a banner written after the hash would ship new bytes under
 *  old `immutable` names. */
export function generate(distDir: string, deps: NoticeReaders = {}): GenerateResult {
  const { text, packages } = noticesText(deps)
  const file = join(distDir, NOTICES_FILE)
  writeFileSync(file, text)
  return { file, packages, bytes: Buffer.byteLength(text) }
}

// ── the Vite plugin ─────────────────────────────────────────────────────────

export interface NoticesPluginOptions extends NoticeReaders {
  /** The banner's URL; the default is the served notice's (NOTICES_URL). */
  url?: string
}

const PLUGIN_NAME = 'testorama-third-party-notices'

/** The plugin: the banner inside the rollup, ahead of the hashes (openspec
 *  fix-licence-notice-hardening, design §3–§4; Vite 7.3.8 / Rollup 4.67.4
 *  measured). Three hooks, no on-disk rewrite:
 *
 *  - renderChunk, post-ordered: prepends the banner to every JavaScript
 *    chunk AFTER Vite's chunk minifier (vite:esbuild-transpile, whose resolved
 *    legalComments is "none" and strips a normal-order banner) and BEFORE
 *    Rollup hashes the chunk — the hash covers the banner's bytes. Only the
 *    hook carries the order: the plugin itself stays a normal one (never
 *    enforce: 'post'), so its generateBundle runs ahead of vite:build-html.
 *  - generateBundle: (i) each stylesheet — an asset whose hashed name Vite
 *    fixed at emit (vite:css-post) — is re-emitted with the banner under the
 *    same [name] (Rollup hashes it from the bannered source), the old entry
 *    deleted, and every chunk's viteMetadata.importedCss re-pointed (the set
 *    vite:build-html, vite:build-import-analysis and vite:manifest read);
 *    (ii) the notice file, emitted under its fixed, unhashed name (its URL is
 *    a published contract and it is served no-cache, so it is never hashed).
 *  - configResolved: the guard — a BUILD with build.sourcemap on is refused
 *    by name before anything is written: the hook prepends a line and
 *    returns a null map, which Rollup does not push to the chain and warns
 *    nothing about, so under source maps every mapping would sit one line
 *    off, silently. build.sourcemap stays false (vite.config.ts); the day
 *    source maps are wanted, the hook gets a real map and this guard goes. */
export function thirdPartyNotices(opts: NoticesPluginOptions = {}): Plugin {
  const url = opts.url ?? NOTICES_URL
  const banner = bannerFor(url) + '\n'
  let chunksBannered = 0
  let stylesheetsReemitted = 0
  return {
    name: PLUGIN_NAME,
    configResolved(config) {
      if (config.command === 'build' && config.build.sourcemap) {
        throw new Error(
          `[${PLUGIN_NAME}] build.sourcemap is ${JSON.stringify(config.build.sourcemap)} — refused. ` +
            'The renderChunk hook prepends the banner line and returns no map, so under source maps every mapping would sit one line off, silently. ' +
            'Keep build.sourcemap off (vite.config.ts does); give the hook a real map before turning it on.',
        )
      }
    },
    renderChunk: {
      order: 'post',
      handler(code) {
        chunksBannered += 1
        return { code: banner + code, map: null }
      },
    },
    generateBundle(_options, bundle) {
      // (i) the stylesheets: re-emitted bannered, the old entry deleted, the
      // chunk metadata re-pointed from the old name to the new. Every `.css`
      // asset is one a chunk imports as a stylesheet here (`web/src` has no
      // `?url` stylesheet, whose URL the chunk's code would keep — design §8
      // R2).
      const renames = new Map<string, string>()
      for (const [fileName, file] of Object.entries(bundle)) {
        if (file.type !== 'asset' || !fileName.endsWith('.css')) continue
        const source = typeof file.source === 'string' ? file.source : Buffer.from(file.source).toString('utf8')
        const refId = this.emitFile({
          type: 'asset',
          name: file.names?.[0] ?? file.name,
          originalFileName: file.originalFileNames[0],
          source: banner + source,
        })
        renames.set(fileName, this.getFileName(refId))
        delete bundle[fileName]
        stylesheetsReemitted += 1
      }
      for (const file of Object.values(bundle)) {
        if (file.type !== 'chunk' || !file.viteMetadata?.importedCss) continue
        for (const [oldName, newName] of renames) {
          if (file.viteMetadata.importedCss.has(oldName)) {
            file.viteMetadata.importedCss.delete(oldName)
            file.viteMetadata.importedCss.add(newName)
          }
        }
      }
      // (ii) the notice file, under its fixed name: never hashed (an unhashed
      // bundle file, served no-cache, revalidated on every use).
      const { text, packages } = noticesText(opts)
      this.emitFile({ type: 'asset', fileName: NOTICES_FILE, source: text })
      this.info(
        `third-party-notices: wrote ${NOTICES_FILE} (${packages} package versions, ${Buffer.byteLength(text)} bytes); ` +
          `bannered ${chunksBannered} chunk(s); re-emitted ${stylesheetsReemitted} stylesheet(s) with the banner`,
      )
    },
  }
}

// ── the by-hand entry ──────────────────────────────────────────────────────

if (process.argv[1] && basename(process.argv[1]) === basename(fileURLToPath(import.meta.url))) {
  const distDir = process.argv[2] ?? fileURLToPath(new URL('../dist', import.meta.url))
  const r = generate(distDir)
  console.log(`third-party-notices: wrote ${relative(process.cwd(), r.file)} (${r.packages} package versions, ${r.bytes} bytes) — the file only; the build banners the assets before their names are hashed`)
}
