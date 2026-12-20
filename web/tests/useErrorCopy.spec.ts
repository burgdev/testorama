/**
 * useErrorCopy (openspec fix-error-copy-by-kind-everywhere, P1): the ONE
 * shape a failed load's copy takes — the thrown value kept, the copy derived
 * by failure kind through the landed table (`loadFailureCopy`), the operation
 * named once as the `what`. The composable is the projects store's getter at
 * a component's own lifetime; the mutant M3 (a host flattening its message
 * before the helper) is the loss of the id line under a 500, and M4 (a
 * module-level holder shared between instances) is the independence leg.
 */
import { describe, expect, it } from 'vitest'
import { ApiError } from '@/api/client'
import { QUOTE_ID_HINT, REACHABILITY_HINT } from '@/lib/errorText'
import { useErrorCopy } from '@/composables/useErrorCopy'

const SENTENCE = 'internal error; quote correlation id 4895250ed57b when reporting this'
const WHAT = 'Test runs unavailable'

describe('useErrorCopy (P1: the shape)', () => {
  it('P1: no failure, no copy; a cleared failure, no copy again', () => {
    const s = useErrorCopy(WHAT)
    expect(s.failure.value).toBeNull()
    expect(s.copy.value).toBeNull()
    s.fail(new ApiError(500, 'internal', SENTENCE))
    expect(s.copy.value).not.toBeNull()
    s.clear()
    expect(s.failure.value).toBeNull()
    expect(s.copy.value).toBeNull()
  })

  it('P1: a recorded 500 derives the server kind — the title, the id whole, the quote hint, no API key', () => {
    const s = useErrorCopy(WHAT)
    s.fail(new ApiError(500, 'internal', SENTENCE))
    expect(s.copy.value).toEqual({
      message: 'Test runs unavailable: server error (500)',
      guidance: QUOTE_ID_HINT,
      correlationId: '4895250ed57b',
    })
    expect(JSON.stringify(s.copy.value)).not.toContain('API key')
    expect(s.copy.value?.message).not.toContain('internal error;')
  })

  it('P1: a network failure and a 401 derive the reachability hint; a 403 too', () => {
    const s = useErrorCopy(WHAT)
    s.fail(new ApiError(0, 'network', 'Testorama is unreachable', 'Check the server is running and reload.'))
    expect(s.copy.value).toEqual({ message: 'Test runs unavailable: Testorama is unreachable', guidance: REACHABILITY_HINT })
    s.fail(new ApiError(401, 'unauthorized', 'missing bearer'))
    expect(s.copy.value).toEqual({ message: 'Test runs unavailable: missing bearer', guidance: REACHABILITY_HINT })
    s.fail(new ApiError(403, 'forbidden', 'missing scope results:read', 'ask an admin'))
    expect(s.copy.value).toEqual({ message: 'Test runs unavailable: missing scope results:read', guidance: REACHABILITY_HINT })
  })

  it('P1: a 404 derives the client kind — the server\'s message and guidance, no reachability hint', () => {
    const s = useErrorCopy(WHAT)
    s.fail(new ApiError(404, 'not-found', 'no such project "x"', 'create it first'))
    expect(s.copy.value).toEqual({ message: 'Test runs unavailable: no such project "x"', guidance: 'create it first' })
    expect(JSON.stringify(s.copy.value)).not.toContain('API key')
  })

  it('P1: the holder keeps the THROWN value whole (an ApiError reaches the helper with its status)', () => {
    const s = useErrorCopy(WHAT)
    const thrown = new ApiError(500, 'internal', SENTENCE)
    s.fail(thrown)
    // the very instance, not a proxy and not a message (reactive leaves an Error raw)
    expect(s.failure.value).toBe(thrown)
    expect((s.failure.value as ApiError).status).toBe(500)
    // an empty string reads as no failure, as the projects store's getter reads it
    s.fail('')
    expect(s.copy.value).toBeNull()
  })

  it('P1 (M4): two instances share nothing — each keeps its own failure and its own `what`', () => {
    const list = useErrorCopy('Custom patterns unavailable')
    const switches = useErrorCopy('Plugin switches unavailable')
    list.fail(new ApiError(500, 'internal', SENTENCE))
    expect(list.copy.value?.message).toBe('Custom patterns unavailable: server error (500)')
    expect(switches.copy.value).toBeNull()
    switches.fail(new ApiError(0, 'network', 'Testorama is unreachable'))
    expect(switches.copy.value).toEqual({ message: 'Plugin switches unavailable: Testorama is unreachable', guidance: REACHABILITY_HINT })
    list.clear()
    expect(list.copy.value).toBeNull()
    expect(switches.copy.value).not.toBeNull()
    expect(switches.copy.value?.message).not.toContain('Custom patterns')
  })
})
