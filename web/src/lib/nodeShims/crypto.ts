/**
 * Browser stub for node:crypto — aliases the vendored
 * @allurereport/web-components dist imports (Vite resolve.alias) so the
 * dev server and builds stop printing "Module 'node:crypto' has been
 * externalized for browser compatibility".
 *
 * The dist only ever CALLS the browser-safe primitives on the happy path
 * (random UUIDs for identity keys); everything node-only (createHash,
 * createHmac, …) is dead code in the browser — reached, it throws a
 * clear error instead of silently degrading.
 */

function unavailable(name: string): never {
  throw new Error(`node:crypto unavailable in browser: "${name}" is not implemented by the web shim`)
}

/** the ONE browser-safe fill the dist uses (identity keys, cache salts) */
function getRandomValues<T extends ArrayBufferView>(array: T): T {
  const c = globalThis.crypto
  if (c?.getRandomValues) return c.getRandomValues(array)
  // last-ditch (ancient jsdom): non-crypto fill — only ever used for
  // display identity, never security
  const view = new Uint8Array(array.buffer, array.byteOffset, array.byteLength)
  for (let i = 0; i < view.length; i++) view[i] = Math.floor(Math.random() * 256)
  return array
}

function randomUUID(): string {
  const c = globalThis.crypto
  if (c?.randomUUID) return c.randomUUID()
  // RFC4122 v4 shape from getRandomValues
  const b = new Uint8Array(16)
  getRandomValues(b)
  b[6] = (b[6] & 0x0f) | 0x40
  b[8] = (b[8] & 0x3f) | 0x80
  const h = [...b].map((x) => x.toString(16).padStart(2, '0')).join('')
  return `${h.slice(0, 8)}-${h.slice(8, 12)}-${h.slice(12, 16)}-${h.slice(16, 20)}-${h.slice(20)}`
}

const base = { getRandomValues, randomUUID }

/** named exports work; anything node-only answers a clear throw */
export default new Proxy(base, {
  get(target, prop: string) {
    if (prop in target) return (target as Record<string, unknown>)[prop]
    if (prop === '__esModule' || typeof prop === 'symbol') return undefined
    return () => unavailable(prop)
  },
})

export { getRandomValues, randomUUID }
