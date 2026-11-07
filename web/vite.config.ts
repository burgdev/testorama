import { fileURLToPath, URL } from 'node:url'
import { defineConfig, type Plugin } from 'vite'
import vue from '@vitejs/plugin-vue'
import { readdirSync, readFileSync, rmSync, statSync } from 'node:fs'
import { basename, join } from 'node:path'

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


// Dev server: HMR on :5173 (bound to every interface — shared dev boxes
// reach it by host), API + report viewer proxied to the Go server
// spawned by `just web-dev` (DEMO_PORT default 8080; TOR_API_TARGET for a
// server started another way).
export default defineConfig({
  define: {
    __BUILD_SHA__: JSON.stringify(buildStamp.sha ?? 'dev'),
    __BUILD_TS__: JSON.stringify(buildStamp.ts ?? ''),
  },
  plugins: [vue(), fontDiet()],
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
    sourcemap: false,
    // Fonts are ALWAYS emitted as files (never base64-inlined into css —
    // a small future subset must not silently grow the css by +33%).
    assetsInlineLimit: (filePath) => (/\.woff2?$/.test(filePath) ? false : undefined),
    // NOTE: no manualChunks — splitting vendor/naive-ui into separate chunks
    // caused a circular-import TDZ crash ("Cannot access 'X' before
    // initialization") in production only. One app chunk + route-level
    // lazy chunks is boring and correct.
  },
})
