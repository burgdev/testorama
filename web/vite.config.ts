import { fileURLToPath, URL } from 'node:url'
import { defineConfig, type Plugin } from 'vite'
import vue from '@vitejs/plugin-vue'
import { readdirSync, readFileSync, rmSync, statSync } from 'node:fs'
import { basename, join } from 'node:path'
import { earlyRequest } from './scripts/early-request'
import { thirdPartyNotices } from './scripts/third-party-notices'

// Build provenance (the badge): the gitignored .buildstamp.json is
// written by scripts/gen-web-buildinfo.sh (just web build); the define
// bakes it into the bundle. Absent → the tracked buildInfo.ts defaults
// render 'dev' — no dirty tree, no merge conflicts.
let buildStamp: { sha?: string; ts?: string } = {}
try {
  buildStamp = JSON.parse(readFileSync(new URL('./.buildstamp.json', import.meta.url), 'utf8'))
} catch { /* no stamp → dev defaults */ }

const apiTarget = process.env.TOR_API_TARGET ?? 'http://127.0.0.1:8080'

/** style-route SHELLS that resolve to OUR SPA (report-styles.ts): when
 *  `just web dev` proxies /testruns to the Go server, a browser deep
 *  link to these paths would load the EMBEDDED (built) shell — killing
 *  HMR exactly where it matters. Document navigations (Accept:
 *  text/html) to these styles fall back to the dev SPA instead; every
 *  other /testruns request (the API, the per-result doc/data fetches,
 *  the vendored awesome mount and its assets) still proxies. */
const SPA_SHELL_STYLES = /\/report\/(testorama|compare-awesome-testorama)\/?($|\?)/

/** Binary diet (openspec add-binary-diet) — the web/dist font cut.
 *
 *  Before: 49 font files / 991 KiB shipped in dist/assets — the
 *  @fontsource imports declared EVERY subset (cyrillic, greek,
 *  vietnamese…) x woff2+woff, and the Allure web-components variable
 *  fonts each carried a legacy .woff twin. After: 10 woff2 files
 *  (~383 KiB) — the app faces live in src/styles/fonts.css (vendored
 *  latin+latin-ext woff2), the Allure vf faces keep their woff2.
 *
 *  Two halves, both fail-safe:
 *  1. transform: inside @font-face rules of the vendored
 *     @allurereport/web-components index.css, drop src entries whose URL
 *     ends in .woff — ONLY when the same face also declares a .woff2
 *     entry (a .woff-only face is left untouched). Note the vendor's
 *     PTRootUIWebVF rule lists its .woff URL FIRST with a woff2-variations
 *     format hint — without this strip, browsers can request the .woff
 *     before ever trying the .woff2.
 *  2. closeBundle: delete every .woff in dist that NO built css/js
 *     references (the strip above orphans them); a still-referenced
 *     .woff is kept and logged, so a vendor change can never 404 a
 *     font — it can only fail to shrink. */
const FONT_URL_IN_ENTRY = /\.woff\)/ // url ends '.woff)' — cannot match '.woff2)'

export function stripLegacyWoffEntries(css: string): { css: string; stripped: number } {
  let stripped = 0
  const out = css.replace(/@font-face\s*\{[^}]*\}/g, (block) => {
    const src = block.match(/src\s*:\s*([^;}]+)/)
    if (!src) return block
    const entries = src[1].split(',')
    // Only touch faces that declare both a .woff and a .woff2 source.
    const hasWoff = entries.some((e) => FONT_URL_IN_ENTRY.test(e))
    const hasWoff2 = entries.some((e) => /\.woff2\)/.test(e))
    if (!hasWoff || !hasWoff2) return block
    const kept = entries.filter((e) => {
      if (FONT_URL_IN_ENTRY.test(e)) {
        stripped += 1
        return false
      }
      return true
    })
    return block.replace(src[0], `src:${kept.join(',')}`)
  })
  return { css: out, stripped }
}

function fontDiet(): Plugin {
  return {
    name: 'testorama-font-diet',
    // 'pre': rewrite the vendor css SOURCE before vite:css consumes it.
    enforce: 'pre',
    transform(code, id) {
      const normId = id.split('?')[0].replaceAll('\\', '/')
      if (!normId.endsWith('@allurereport/web-components/dist/index.css')) return null
      const { css, stripped } = stripLegacyWoffEntries(code)
      if (stripped > 0) this.info(`font-diet: stripped ${stripped} legacy .woff src entries from ${normId}`)
      return { code: css, map: null }
    },
    closeBundle() {
      const distDir = fileURLToPath(new URL('./dist', import.meta.url))
      const walk = (dir: string): string[] =>
        readdirSync(dir).flatMap((name) => {
          const p = join(dir, name)
          return statSync(p).isDirectory() ? walk(p) : [p]
        })
      let files: string[]
      try {
        files = walk(distDir)
      } catch {
        return // no dist (dev server) — nothing to diet
      }
      // Every font filename referenced by any built css or js chunk.
      const referenced = new Set<string>()
      for (const f of files.filter((f) => /\.(css|js|mjs)$/.test(f))) {
        for (const m of readFileSync(f, 'utf8').matchAll(/([A-Za-z0-9][A-Za-z0-9._-]*\.woff2?)\b/g)) {
          referenced.add(m[1])
        }
      }
      let deleted = 0
      for (const f of files.filter((f) => /\.woff$/.test(f))) {
        if (referenced.has(basename(f))) {
          this.warn(`font-diet: ${basename(f)} is still referenced by built css/js — kept (vendor CSS changed?)`)
          continue
        }
        rmSync(f)
        deleted += 1
      }
      if (deleted > 0) this.info(`font-diet: deleted ${deleted} unreferenced .woff file(s) from dist`)
    },
  }
}

/** Third-party notices (openspec fix-deps-npm-web-2026-12-16; hardened by
 *  fix-licence-notice-hardening).
 *
 *  elkjs — under @allurereport/web-components through mermaid — is used
 *  under the EPL-2.0 arm of its dual licence (the owner's ruling), and the
 *  Eclipse Public License asks for a prominent notice. The plugin lives in
 *  scripts/third-party-notices.ts (thirdPartyNotices): it reads the installed
 *  production tree (pnpm licenses list --prod), emits
 *  dist/third-party-notices.txt into the bundle (every package: version,
 *  licence id, copyright line, source, full licence text; never hand-written)
 *  and adds the banner to every built JS/CSS asset INSIDE the rollup, before
 *  the asset names are hashed — a post-ordered renderChunk hook for the
 *  scripts, a re-emission for the stylesheets — so an edited banner ships
 *  under new names (the banner's bytes are in the hash). Vite prepends its
 *  module-preload helper to the chunks that dynamically import chunks after
 *  the hash: there the banner is the second line, everywhere else the first.
 *  No source maps are emitted (build.sourcemap: false — the plugin refuses
 *  a build with it on: its hook returns no map). The plugin stays a NORMAL
 *  plugin (never enforce: 'post'): its generateBundle must run ahead of
 *  vite:build-html, which writes the stylesheet links it re-points. The Go
 *  binary embeds dist; GET /third-party-notices.txt is pinned by
 *  internal/server/it_ui_test.go; the build-level pins are in
 *  web/tests/thirdPartyNotices.spec.ts. */

/** SPA code splitting (openspec add-ci-speed): vendor chunks separate
 *  from app code.
 *
 *  HISTORY — why this looks over-engineered: a previous manualChunks
 *  attempt (id-substring buckets like 'vue', 'naive-ui') crashed in
 *  production only, with a circular-import TDZ error ("Cannot access
 *  'X' before initialization"). Root cause class: substring matching
 *  splits a vendor family that has INTERNAL cycles across chunk
 *  boundaries ('vueuc' contains 'vue' — pulling naive-ui's render
 *  companions out of the naive-ui bucket), and chunk boundaries then
 *  force an execution order the cycle cannot satisfy. The design here
 *  makes that impossible by construction:
 *
 *  1. The vendor set is the ENTRY's static-import closure over
 *     node_modules: if a vendor module statically imports another
 *     node_modules module, that module is vendor too — so every static
 *     edge out of the vendor set lands inside it, and no static cycle
 *     can cross a chunk boundary. Dynamic-import-only families
 *     (@sentry/vue → errors, echarts → metricCharts, the allure report
 *     chunk) are never assigned and keep rollup's automatic lazy
 *     chunks — the split can never make lazy code eager.
 *  2. Package identity comes from the LAST node_modules path segment
 *     (pnpm nests), never from substrings.
 *  3. Fail-safe: if a vendor module ever statically imports app code
 *     (today only possible through an alias like node:crypto →
 *     src/lib/nodeShims), the walker returns null and every module
 *     falls back to rollup's automatic chunking — boring and correct,
 *     never cyclic.
 *
 *  Two chunks: 'vendor-vue' (vue, @vue/*, vue-router, pinia — the
 *  framework DAG nothing in vendor imports back) and 'vendor' (the
 *  rest of the entry's static closure: naive-ui + its companions,
 *  which must stay in one bucket because their import graph is
 *  cyclic). vendor-vue loads before vendor; both load before the app
 *  entry — a clean DAG, fetched in parallel on first paint.
 */
type ManualChunkApi = {
  getModuleIds: () => IterableIterator<string>
  getModuleInfo: (id: string) => { isEntry: boolean; importedIds: readonly string[] } | null
}

const VUE_FAMILY = new Set(['vue', 'vue-router', 'pinia'])

// Last node_modules/<pkg> segment of a module id — pnpm nests
// (…/node_modules/.pnpm/vue@x/node_modules/vue/…), so the LAST match is
// the package; '.pnpm' itself never matches a real package name.
function nodeModulesPkg(id: string): string | null {
  let pkg: string | null = null
  for (const m of id.matchAll(/(?:^|\/)node_modules\/((?:@[^/]+\/)?[^/]+)/g)) {
    if (m[1] !== '.pnpm') pkg = m[1]
  }
  return pkg
}

function isVueFamily(id: string): boolean {
  const pkg = nodeModulesPkg(id)
  return pkg !== null && (VUE_FAMILY.has(pkg) || pkg.startsWith('@vue/'))
}

// Virtual rollup ids (\0…) and style modules are not chunkable app
// code; anything ELSE outside node_modules that vendor code statically
// imports is the guard case (an alias pointing back into src/).
function isNonCodeModule(id: string): boolean {
  return id.startsWith('\0') || /\.css(\?|$)/.test(id)
}

// Browser-safe polyfills for node builtins (the node:crypto alias for
// the vendored allure dist): vendor-layer code by role — a vendor module
// may statically import these WITHOUT tripping the guard; they join the
// vendor chunk and the walk continues THROUGH them (a shim importing
// further app code still trips the guard).
function isNodeShim(id: string): boolean {
  return id.replaceAll('\\', '/').includes('/src/lib/nodeShims/')
}

// The entry's static node_modules closure, or null when the guard
// trips (vendor statically imports app code → do not split at all).
function vendorClosure(api: ManualChunkApi): Set<string> | null {
  const vendor = new Set<string>()
  const seen = new Set<string>()
  const stack: string[] = []
  for (const mid of api.getModuleIds()) {
    if (api.getModuleInfo(mid)?.isEntry) stack.push(mid)
  }
  while (stack.length > 0) {
    const mid = stack.pop() as string
    if (seen.has(mid)) continue
    seen.add(mid)
    if (isNonCodeModule(mid)) continue
    const info = api.getModuleInfo(mid)
    if (!info) continue
    const isVendor = nodeModulesPkg(mid) !== null
    if (isVendor) {
      vendor.add(mid)
      for (const dep of info.importedIds) {
        if (isNonCodeModule(dep)) continue
        if (nodeModulesPkg(dep) === null && !isNodeShim(dep)) return null // guard: vendor → app code
        vendor.add(dep) // node module… or an absorbed node shim
        stack.push(dep)
      }
    } else {
      // app code: traverse through it, never collect it
      for (const dep of info.importedIds) stack.push(dep)
    }
  }
  return vendor
}

function makeManualVendorChunks(): (id: string, api: ManualChunkApi) => string | undefined {
  let cache: Set<string> | null | undefined
  return (id, api) => {
    if (cache === undefined) cache = vendorClosure(api)
    if (cache === null || isNonCodeModule(id)) return undefined
    if (!cache.has(id)) return undefined
    return isVueFamily(id) ? 'vendor-vue' : 'vendor'
  }
}

// Dev server: HMR on :5173 (bound to every interface — shared dev boxes
// reach it by host), API + report viewer proxied to the Go server
// spawned by `just web-dev` (DEMO_PORT default 8080; TOR_API_TARGET for a
// server started another way).
export default defineConfig({
  define: {
    __BUILD_SHA__: JSON.stringify(buildStamp.sha ?? 'dev'),
    __BUILD_TS__: JSON.stringify(buildStamp.ts ?? ''),
  },
  plugins: [
    vue(),
    fontDiet(),
    thirdPartyNotices(),
    // a view's own files, asked for with the document (ruling R9)
    earlyRequest({ routes: fileURLToPath(new URL('./src/router/routes.ts', import.meta.url)) }),
  ],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
      // the vendored @allurereport/web-components dist imports node:crypto
      // (node-conditional code, dead in the browser). Without an alias Vite
      // externalizes it and spams every dev/build log; the shim serves the
      // browser-safe primitives and throws clearly for node-only APIs.
      'node:crypto': fileURLToPath(new URL('./src/lib/nodeShims/crypto.ts', import.meta.url)),
    },
  },
  server: {
    host: true,
    port: 5173,
    // the dev box is reached by host name from other machines (e.g.
    // http://home:5173) — vite's DNS-rebinding guard would block any
    // non-localhost Host header. Dev-only server on a trusted box; the
    // backend it proxies to stays loopback-bound.
    allowedHosts: true,
    proxy: {
      '/api': { target: apiTarget, changeOrigin: false },
      '/testruns': {
        target: apiTarget,
        changeOrigin: false,
        bypass: (req) => {
          const html = (req.headers.accept ?? '').includes('text/html')
          if (html && SPA_SHELL_STYLES.test(req.url ?? '')) return '/index.html'
          return null
        },
      },
      '/files': { target: apiTarget, changeOrigin: false },
    },
  },
  build: {
    target: 'es2022',
    // Off, and GUARDED: the notices plugin's renderChunk hook prepends the
    // banner line and returns no map, so a source map would sit one line off
    // silently — the plugin refuses a build with this on (its configResolved).
    sourcemap: false,
    // Fonts are ALWAYS emitted as files (never base64-inlined into css —
    // a small future subset must not silently grow the css by +33%).
    assetsInlineLimit: (filePath) => (/\.woff2?$/.test(filePath) ? false : undefined),
    rollupOptions: {
      output: {
        // The closure-based vendor split documented above makeManualVendorChunks():
        // 'vendor-vue' + 'vendor' carry the entry's static node_modules
        // closure; every lazy family keeps its automatic chunk. The old
        // NOTE ("no manualChunks — TDZ crash") referred to substring-bucket
        // splitting; this design cannot split a static cycle across
        // chunks (see the comment block for the full argument).
        manualChunks: makeManualVendorChunks(),
      },
    },
  },
})
