import { fileURLToPath, URL } from 'node:url'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

const apiTarget = process.env.TOR_API_TARGET ?? 'http://127.0.0.1:8080'

// Dev server: HMR on :5173, API + report viewer proxied to the Go server
// spawned by `just web-dev` (DEMO_PORT default 8080; TOR_API_TARGET for a
// server started another way).
export default defineConfig({
  plugins: [vue()],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  server: {
    port: 5173,
    proxy: {
      '/api': { target: apiTarget, changeOrigin: false },
      '/report-viewer': { target: apiTarget, changeOrigin: false },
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
