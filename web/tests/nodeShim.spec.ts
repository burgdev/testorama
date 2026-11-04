/**
 * node:crypto shim spec: the vendored allure dist's node:crypto import
 * resolves to OUR shim (vite resolve.alias — the externalization spam
 * fix). The browser-safe primitives work; node-only APIs throw a CLEAR
 * error naming the API — never a silent degrade.
 */
import { describe, expect, it } from 'vitest'
import shim from '@/lib/nodeShims/crypto'

describe('node:crypto browser shim', () => {
  it('getRandomValues fills the buffer (WebCrypto when present)', () => {
    const a = new Uint8Array(8)
    const out = shim.getRandomValues(a)
    expect(out).toBe(a)
    // a filled 8-byte buffer is all-but-never all zeros
    expect(a.some((x) => x !== 0)).toBe(true)
  })

  it('randomUUID answers an RFC4122 v4 shape', () => {
    const u = shim.randomUUID()
    expect(u).toMatch(/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/)
  })

  it('node-only APIs throw the clear unavailable error, naming the API', () => {
    expect(() => (shim as unknown as { createHash: (a: string) => unknown }).createHash('sha256')).toThrowError(
      /node:crypto unavailable in browser: "createHash"/,
    )
    expect(() => (shim as unknown as { createHmac: (a: string, b: string) => unknown }).createHmac('sha256', 'k')).toThrowError(
      /node:crypto unavailable in browser: "createHmac"/,
    )
  })
})
