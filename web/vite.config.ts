import { fileURLToPath, URL } from 'node:url'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// Build provenance (the badge): the gitignored .buildstamp.json is
// written by scripts/gen-web-buildinfo.sh (just web build); the define
// bakes it into the bundle. Absent → the tracked buildInfo.ts defaults
// render 'dev' — no dirty tree, no merge conflicts.
import { readFileSync } from 'node:fs'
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

// Dev server: HMR on :5173 (bound to every interface — shared dev boxes
// reach it by host), API + report viewer proxied to the Go server
// spawned by `just web-dev` (DEMO_PORT default 8080; TOR_API_TARGET for a
// server started another way).
export default defineConfig({
  define: {
    __BUILD_SHA__: JSON.stringify(buildStamp.sha ?? 'dev'),
    __BUILD_TS__: JSON.stringify(buildStamp.ts ?? ''),
  },
  plugins: [vue()],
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
    // NOTE: no manualChunks — splitting vendor/naive-ui into separate chunks
    // caused a circular-import TDZ crash ("Cannot access 'X' before
    // initialization") in production only. One app chunk + route-level
    // lazy chunks is boring and correct.
  },
})
