/**
 * errorText spec (ux-overhaul lane F, major #6): the ONE error-copy
 * helper — message + guidance extraction, the never-empty fallback, and
 * the one-sentence join the toast composer builds (no mashed joins, no
 * doubled periods).
 */
import { describe, expect, it } from 'vitest'
import { errorLine, errorStatus, errorText, failText, readFilterRefusal } from '@/lib/errorText'
import { ApiError } from '@/api/client'

describe('errorText', () => {
  it('carries message + guidance from an ApiError', () => {
    const err = new ApiError(409, 'conflict', 'Milestone has assigned runs', 'merge it instead to keep history')
    expect(errorText(err)).toEqual({
      message: 'Milestone has assigned runs',
      guidance: 'merge it instead to keep history',
    })
  })

  it('a plain Error keeps its message and gains no guidance', () => {
    expect(errorText(new Error('boom'))).toEqual({ message: 'boom', guidance: undefined })
  })

  it('a thrown string reads as the message', () => {
    expect(errorText('nope')).toEqual({ message: 'nope', guidance: undefined })
  })

  it('null / undefined / empty never render empty: the honest fallback', () => {
    expect(errorText(null).message).toBe('Something went wrong')
    expect(errorText(undefined).message).toBe('Something went wrong')
    expect(errorText('').message).toBe('Something went wrong')
    expect(errorText(new Error('   ')).message).toBe('Something went wrong')
  })

  it('whitespace-only guidance drops to undefined (never a blank hint)', () => {
    expect(errorText(new ApiError(400, 'bad', 'refused', '   ')).guidance).toBeUndefined()
  })

  it('ErrorState props shape: { message, guidance } destructures directly', () => {
    const c = errorText(new ApiError(0, 'network', 'Testorama is unreachable', 'Check the server is running and reload.'))
    expect(c.message).toBe('Testorama is unreachable')
    expect(c.guidance).toBe('Check the server is running and reload.')
  })
})

describe('errorStatus (the missing-resource signal — fix-one-shell C2)', () => {
  it('an ApiError carries its HTTP status: 404 is the not-found mode', () => {
    expect(errorStatus(new ApiError(404, 'not-found', 'no such test run'))).toBe(404)
    expect(errorStatus(new ApiError(500, 'boom', 'exploded'))).toBe(500)
  })

  it('a network-level failure carries 0, never a fake 404', () => {
    expect(errorStatus(new ApiError(0, 'network', 'unreachable'))).toBe(0)
  })

  it('strings, plain Errors and null carry no status', () => {
    expect(errorStatus(null)).toBeNull()
    expect(errorStatus(undefined)).toBeNull()
    expect(errorStatus('boom')).toBeNull()
    expect(errorStatus(new Error('boom'))).toBeNull()
    expect(errorStatus({ message: 'duck-typed, no status' })).toBeNull()
    expect(errorStatus({ status: NaN })).toBeNull()
    expect(errorStatus({ status: '404' })).toBeNull()
  })
})

describe('failText (the toast one-liner)', () => {
  it('what happened: message. what to do: guidance — one sentence', () => {
    const err = new ApiError(409, 'conflict', '3 runs are assigned', 'merge it instead to keep history')
    expect(failText('Milestone not deleted', err)).toBe(
      'Milestone not deleted: 3 runs are assigned. Merge it instead to keep history.',
    )
  })

  it('a message that already ends in a period never doubles it', () => {
    const err = new ApiError(0, 'network', 'Testorama is unreachable.', 'Check the server is running and reload.')
    expect(failText('List did not load', err)).toBe(
      'List did not load: Testorama is unreachable. Check the server is running and reload.',
    )
  })

  it('no guidance: just the what + message', () => {
    expect(failText('Not saved', new Error('name taken'))).toBe('Not saved: name taken')
  })

  it('unknown input still says something actionable-honest', () => {
    expect(failText('Scan failed', null)).toBe('Scan failed: Something went wrong')
  })

  it('a guidance that opens with a technical token is never capitalized (minor #5)', () => {
    const path = new ApiError(400, 'bad', 'scope refused', '/api/v1/settings/scopes lists your effective scopes')
    expect(failText('Not saved', path)).toBe(
      'Not saved: scope refused. /api/v1/settings/scopes lists your effective scopes.',
    )
    const colon = new ApiError(400, 'bad', 'refused', 'read:write exceeds your grants')
    expect(failText('Not saved', colon)).toBe('Not saved: refused. read:write exceeds your grants.')
    const snake = new ApiError(400, 'bad', 'refused', 'feature_flags must be enabled first')
    expect(failText('Not saved', snake)).toBe('Not saved: refused. feature_flags must be enabled first.')
    const digit = new ApiError(400, 'bad', 'refused', '2FA is required for this action')
    expect(failText('Not saved', digit)).toBe('Not saved: refused. 2FA is required for this action.')
  })
})

describe('errorLine (the inline-error one-liner — fix-round MUST 1)', () => {
  it('message + guidance join: never the mashed "msg guidance" the hand-rolled sites shipped', () => {
    const err = new ApiError(409, 'conflict', 'Milestone is archived', 'reopen it before assigning runs')
    expect(errorLine(err)).toBe('Milestone is archived. Reopen it before assigning runs.')
  })

  it('no guidance: the message alone, no stray period', () => {
    expect(errorLine(new Error('could not reach server'))).toBe('could not reach server')
  })

  it('the fallback replaces the honest default when the error carries no message', () => {
    expect(errorLine(null, 'Could not load milestones')).toBe('Could not load milestones')
    expect(errorLine(new Error('  '), 'Preview failed')).toBe('Preview failed')
    // a real message always wins over the fallback
    expect(errorLine(new Error('real message'), 'Preview failed')).toBe('real message')
  })

  it('technical guidance keeps its case (minor #5 — same join as failText)', () => {
    const err = new ApiError(400, 'bad', 'type refused', 'version_major needs the int type')
    expect(errorLine(err)).toBe('type refused. version_major needs the int type.')
  })
})

// --- the copy by failure kind (fix-alpha3-key-and-error-contract, P5 to P7) ---
// The two projects-list states wore ONE literal hint whatever the failure;
// now the kind decides. The unit spec that reads the copy pins every cell
// of the design's table with its exact sentence.
import {
  QUOTE_ID_HINT,
  REACHABILITY_HINT,
  RETRY_AND_REPORT_HINT,
  correlationIdOf,
  failureKind,
  loadFailureCopy,
} from '@/lib/errorText'

/** the three writers' shared sentence, as the server answers an opaque 500 */
const SENTENCE = 'internal error; quote correlation id 4895250ed57b when reporting this'
const WHAT = 'Projects unavailable'

describe('failureKind (the kind test — by the HTTP status the error carries)', () => {
  it('P5: a network failure (status 0) is network; 401 and 403 are auth', () => {
    expect(failureKind(new ApiError(0, 'network', 'Testorama is unreachable'))).toBe('network')
    expect(failureKind(new ApiError(401, 'unauthorized', 'missing bearer'))).toBe('auth')
    expect(failureKind(new ApiError(403, 'forbidden', 'missing scope results:write'))).toBe('auth')
  })

  it('P5: 500 and up is server (500, 502, 503 alike); any other 4xx is client', () => {
    for (const status of [500, 502, 503, 504, 599]) expect(failureKind(new ApiError(status, 'x', 'm'))).toBe('server')
    for (const status of [400, 404, 409, 422]) expect(failureKind(new ApiError(status, 'x', 'm'))).toBe('client')
  })

  it('P5: no numeric status is unknown — null, a string, a plain Error, a non-numeric status', () => {
    expect(failureKind(null)).toBe('unknown')
    expect(failureKind('boom')).toBe('unknown')
    expect(failureKind(new Error('boom'))).toBe('unknown')
    expect(failureKind({ status: NaN, message: 'm' })).toBe('unknown')
    expect(failureKind({ status: '404', message: 'm' })).toBe('unknown')
  })
})

describe('loadFailureCopy (the copy by kind — the projects list)', () => {
  it('P6: a network failure keeps today\'s hint verbatim', () => {
    const err = new ApiError(0, 'network', 'Testorama is unreachable', 'Check the server is running and reload.')
    expect(loadFailureCopy(err, WHAT)).toEqual({
      message: 'Projects unavailable: Testorama is unreachable',
      guidance: REACHABILITY_HINT,
    })
    expect(REACHABILITY_HINT).toBe('Check the server is reachable and your API key is valid (Settings).')
  })

  it('P6: a 403 keeps today\'s hint over the server\'s message; a 401 too', () => {
    const forbidden = new ApiError(403, 'forbidden', 'missing scope results:write', 'ask an admin for results:write')
    expect(loadFailureCopy(forbidden, WHAT)).toEqual({
      message: 'Projects unavailable: missing scope results:write',
      guidance: REACHABILITY_HINT,
    })
    const unauthorized = new ApiError(401, 'unauthorized', 'missing bearer')
    expect(loadFailureCopy(unauthorized, WHAT).guidance).toBe(REACHABILITY_HINT)
  })

  it('P6: a 500 with a correlation id reads "server error (500)", the id whole, the quote hint, and no API key', () => {
    const copy = loadFailureCopy(new ApiError(500, 'internal', SENTENCE), WHAT)
    expect(copy).toEqual({
      message: 'Projects unavailable: server error (500)',
      guidance: QUOTE_ID_HINT,
      correlationId: '4895250ed57b',
    })
    expect(QUOTE_ID_HINT).toBe('Quote the correlation id when reporting this.')
    expect(JSON.stringify(copy)).not.toContain('API key')
    expect(copy.message).not.toContain('quote correlation id') // the opaque sentence is not echoed
  })

  it('P6: a 503 without an id keeps the server\'s own guidance (what to do next is never dropped)', () => {
    const busy = new ApiError(503, 'storage-busy', 'storage is under heavy write load; retry shortly', 'safe to retry the same batch (ingest is idempotent)')
    const copy = loadFailureCopy(busy, WHAT)
    expect(copy).toEqual({
      message: 'Projects unavailable: server error (503)',
      guidance: 'safe to retry the same batch (ingest is idempotent)',
    })
    expect(JSON.stringify(copy)).not.toContain('API key')
  })

  it('P6: a 502 with the client\'s fallback message and no guidance reads the fallback hint verbatim', () => {
    // client.ts on a non-JSON error body: code http-502, message "Request failed with status 502"
    const proxy = new ApiError(502, 'http-502', 'Request failed with status 502')
    const copy = loadFailureCopy(proxy, WHAT)
    expect(copy).toEqual({ message: 'Projects unavailable: server error (502)', guidance: RETRY_AND_REPORT_HINT })
    expect(RETRY_AND_REPORT_HINT).toBe('Retry in a moment. If the error stays, report it to whoever runs this Testorama.')
    expect(copy.guidance).not.toBe('')
    expect(JSON.stringify(copy)).not.toContain('API key')
  })

  it('P6: a 500 carrying both an id and a guidance reads the id\'s hint, never the guidance', () => {
    const both = new ApiError(500, 'internal', SENTENCE, 'a guidance that must not win')
    expect(loadFailureCopy(both, WHAT).guidance).toBe(QUOTE_ID_HINT)
    expect(loadFailureCopy(both, WHAT).correlationId).toBe('4895250ed57b')
  })

  it('P6: a plain Error (no status) keeps its message and wears NO hint', () => {
    expect(loadFailureCopy(new Error('boom'), WHAT)).toEqual({ message: 'Projects unavailable: boom' })
  })

  it('P6: a 404 keeps its own message and its own guidance; no path names the API key outside the network and auth kinds', () => {
    const missing = new ApiError(404, 'project-not-found', 'no such project "x"', 'create it first')
    const copy = loadFailureCopy(missing, WHAT)
    expect(copy).toEqual({ message: 'Projects unavailable: no such project "x"', guidance: 'create it first' })
    for (const status of [400, 404, 409, 422, 500, 502, 503]) {
      const c = loadFailureCopy(new ApiError(status, 'x', status >= 500 ? SENTENCE : 'm', 'a server guidance'), WHAT)
      expect(JSON.stringify(c), `status ${status}`).not.toContain('API key')
    }
  })

  // P12 (the fix round, R7 — the master's ruling): the unknown kind keeps a
  // guidance the thrown value carries, in its own words, and wears no
  // invented hint otherwise. `main`'s full unit suite found the regression on
  // the defects registry's standing pin (a dead feed's own guidance dropped:
  // defectsWorkflows.spec.ts, "an outage never reads as an empty registry");
  // the cells here are the helper's, table-driven over the thrown values that
  // reach a host with no status (a feed's, a parser's — never an ApiError,
  // which always stamps one). M-A: the arm dropping the carried guidance reds
  // the first table (and the standing pin); M-B: the arm wearing an invented
  // hint when none is carried reds the second.
  describe('P12: the unknown kind and a carried guidance (the fix round, R7)', () => {
    const CARRIED = 'Check the server is running and reload.'
    const INVENTED = [REACHABILITY_HINT, QUOTE_ID_HINT, RETRY_AND_REPORT_HINT]

    it.each([
      // the standing pin's own thrown value: a feed's failure, no status, its own guidance
      ["a feed: a plain Error with its own guidance", Object.assign(new Error('server unreachable'), { guidance: CARRIED }), 'server unreachable', CARRIED],
      ['a parser: a SyntaxError with its own guidance', Object.assign(new SyntaxError('unexpected token < in JSON'), { guidance: 'Re-upload the report; its body is not JSON.' }), 'unexpected token < in JSON', 'Re-upload the report; its body is not JSON.'],
      ['duck-typed: an object with a message and a guidance, no status', { message: 'feed stalled', guidance: CARRIED }, 'feed stalled', CARRIED],
    ])('keeps the carried guidance verbatim, under no invented hint: %s', (_shape, err, message, guidance) => {
      const copy = loadFailureCopy(err, WHAT)
      expect(copy).toEqual({ message: `${WHAT}: ${message}`, guidance })
      expect(copy.guidance).toBe(guidance) // verbatim: never re-cased, never re-cut
      expect(copy.correlationId).toBeUndefined()
      for (const hint of INVENTED) expect(copy.guidance, hint).not.toBe(hint)
      expect(JSON.stringify(copy)).not.toContain('API key')
    })

    it.each([
      ['a plain Error', new Error('boom'), 'boom'],
      ['a thrown string', 'feed stalled', 'feed stalled'],
      ['null', null, 'Something went wrong'],
      ['an object with a message alone', { message: 'feed stalled' }, 'feed stalled'],
      ['an object whose guidance is whitespace only (never a blank hint)', { message: 'feed stalled', guidance: '   ' }, 'feed stalled'],
    ])('wears no invented hint when none is carried: %s', (_shape, err, message) => {
      const copy = loadFailureCopy(err, WHAT)
      expect(copy).toEqual({ message: `${WHAT}: ${message}` })
      expect(copy.guidance).toBeUndefined()
      expect(copy.correlationId).toBeUndefined()
      for (const hint of INVENTED) expect(JSON.stringify(copy), hint).not.toContain(hint)
      expect(JSON.stringify(copy)).not.toContain('API key')
    })
  })
})

describe('correlationIdOf (the id as the server sent it)', () => {
  it('P7: the shared sentence yields its id, untouched (lowercase hex, twelve characters)', () => {
    expect(correlationIdOf(new ApiError(500, 'internal', SENTENCE))).toBe('4895250ed57b')
    // a longer or shorter or upper-cased id passes as sent, never re-cased or re-cut
    expect(correlationIdOf(new ApiError(500, 'internal', 'internal error; quote correlation id 4895250ed57babcdef when reporting this'))).toBe('4895250ed57babcdef')
    expect(correlationIdOf(new ApiError(500, 'internal', 'internal error; quote correlation id 4895250ED57B when reporting this'))).toBe('4895250ED57B')
  })

  it('P7: a 503\'s message, a proxy\'s fallback message and a 403\'s carry none', () => {
    expect(correlationIdOf(new ApiError(503, 'storage-busy', 'storage is under heavy write load; retry shortly'))).toBeUndefined()
    expect(correlationIdOf(new ApiError(502, 'http-502', 'Request failed with status 502'))).toBeUndefined()
    expect(correlationIdOf(new ApiError(403, 'forbidden', 'missing scope results:write'))).toBeUndefined()
    expect(correlationIdOf(null)).toBeUndefined()
  })
})

describe('simplify-filter-field: a filter the server cannot read is a kind of failure', () => {
  const BAD = 'malformed filter: invalid value "broken" for field "verdict" (want one of passed|failed) near "broken" at position 1'
  const REASON = 'Invalid value "broken" for field "verdict" (want one of passed|failed) near "broken"'
  const UNKNOWN = 'unknown filter field "flavor"'

  it('P6: the two codes are the filter kind, with its title and the server\'s reason without lead or position', () => {
    for (const [code, message, reason] of [
      ['bad-filter', BAD, REASON],
      ['unknown-field', UNKNOWN, 'Unknown filter field "flavor"'],
    ] as const) {
      const err = new ApiError(400, code, message)
      expect(failureKind(err), code).toBe('filter')
      expect(loadFailureCopy(err, 'Test runs unavailable'), code).toEqual({ message: 'This filter cannot be read', guidance: reason })
    }
  })

  it('P6: the code decides: any other 400, a list too large and a 500 wearing the code keep their kinds', () => {
    expect(failureKind(new ApiError(400, 'invalid-request', BAD))).toBe('client')
    expect(failureKind(new ApiError(413, 'in-list-too-large', 'too many values'))).toBe('client')
    expect(failureKind(new ApiError(500, 'bad-filter', BAD))).toBe('server')
    expect(loadFailureCopy(new ApiError(400, 'invalid-request', 'bad page size'), 'Test runs unavailable').message).toBe('Test runs unavailable: bad page size')
  })

  it('P17: the helper reads the server\'s two sentence forms as refusals and no other text', () => {
    expect(readFilterRefusal('malformed filter: invalid value "nope" for field "status" (want one of new|known) near "nope" at position 1'))
      .toBe('Invalid value "nope" for field "status" (want one of new|known) near "nope"')
    expect(readFilterRefusal('malformed filter: expected a closing parenthesis at position 13')).toBe('Expected a closing parenthesis')
    expect(readFilterRefusal(UNKNOWN)).toBe('Unknown filter field "flavor"')
    expect(readFilterRefusal('invalid filter')).toBeNull()
  })
})
