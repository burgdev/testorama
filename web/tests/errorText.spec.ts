/**
 * errorText spec (ux-overhaul lane F, major #6): the ONE error-copy
 * helper — message + guidance extraction, the never-empty fallback, and
 * the one-sentence join the toast composer builds (no mashed joins, no
 * doubled periods).
 */
import { describe, expect, it } from 'vitest'
import { errorLine, errorStatus, errorText, failText } from '@/lib/errorText'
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
