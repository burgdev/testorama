/**
 * THE MOTION PROBE'S OWN UNIT CELL (openspec improve-web-performance, P21):
 * a slow frame outside the interactions is not counted, one inside is.
 */
import { describe, expect, it } from 'vitest'
import { metricOf, readWindows, type Frame, type Loaf } from './visual/perfWindows'

const interactions = [
  { label: 'card-open', start: 1000, end: 1500 },
  { label: 'flip-sort', start: 2000, end: 2600 },
]
const calm: Frame[] = [1010, 1027, 2010, 2027].map((start) => ({ start, dur: 16.7 }))

describe('the probe reads its own windows', () => {
  it('a slow frame before the first interaction, between two and after the last is not counted', () => {
    const outside = [500, 1700, 3000]
    const frames: Frame[] = [...calm, ...outside.map((start) => ({ start, dur: 250 }))]
    const loaf: Loaf[] = outside.map((start) => ({ start, dur: 250, sl: 200 }))
    const read = readWindows(interactions, frames, loaf, 4)
    expect(read).toEqual({
      [metricOf('card-open', 'frame')]: 0,
      [metricOf('card-open', 'styleAndLayout')]: 0,
      [metricOf('card-open', 'dropped')]: 16.7,
      [metricOf('flip-sort', 'frame')]: 0,
      [metricOf('flip-sort', 'styleAndLayout')]: 0,
      [metricOf('flip-sort', 'dropped')]: 16.7,
    })
  })

  it('a slow frame inside an interaction is that interaction\'s, by its readings', () => {
    const read = readWindows(
      interactions,
      [...calm, { start: 1050, dur: 100 }],
      [{ start: 1050, dur: 100, sl: 80 }],
      4,
    )
    expect(read[metricOf('card-open', 'frame')]).toBe(25)
    expect(read[metricOf('card-open', 'styleAndLayout')]).toBe(20)
    expect(read[metricOf('card-open', 'dropped')], 'wall time, held against a wall limit').toBe(100)
    expect(read[metricOf('flip-sort', 'frame')]).toBe(0)
    expect(read[metricOf('flip-sort', 'dropped')]).toBe(16.7)
  })
})
