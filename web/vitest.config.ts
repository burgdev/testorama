import { defineConfig } from 'vitest/config'
import vue from '@vitejs/plugin-vue'
import { fileURLToPath, URL } from 'node:url'

export default defineConfig({
  plugins: [vue()],
  resolve: {
    alias: { '@': fileURLToPath(new URL('./src', import.meta.url)) },
  },
  test: {
    setupFiles: ['tests/setup.ts'],
    environment: 'jsdom',
    include: ['tests/**/*.spec.ts'],
    // 5s defaults flake on loaded machines and CI-class runners (the
    // view mounts pull naive-ui + the router; the Go side carries the
    // same fix as -timeout 20m — see the root justfile's test recipe).
    testTimeout: 20_000,
    hookTimeout: 20_000,
  },
})
