/**
 * ECharts shape-probe hot-fix pin: the detection contract.
 * An attachment with MIME application/json + series-array content IS an
 * echarts option — the server normalizes vnd.echarts+json to bare json,
 * so the shape-probe in loadText() is the upgrade path.
 */
import { describe, expect, it } from 'vitest'
import { looksLikeEchartsOption } from '@/lib/attachmentTypes'

const ECHARTS_OPTION = {
  xAxis: { type: 'category', data: ['A', 'B', 'C'] },
  yAxis: { type: 'value' },
  series: [{ type: 'bar', data: [1, 2, 3] }],
}

const PLAIN_JSON = { name: 'test', value: 42 }

describe('echarts shape-probe (the exact user scenario)', () => {
  it('application/json + series-array → looksLikeEchartsOption returns true (the upgrade path)', () => {
    expect(looksLikeEchartsOption(ECHARTS_OPTION)).toBe(true)
    expect(looksLikeEchartsOption(PLAIN_JSON)).toBe(false)
  })

  it('looksLikeEchartsOption: the detection contract', () => {
    expect(looksLikeEchartsOption(ECHARTS_OPTION)).toBe(true)
    expect(looksLikeEchartsOption(PLAIN_JSON)).toBe(false)
    expect(looksLikeEchartsOption(null)).toBe(false)
    expect(looksLikeEchartsOption([1, 2])).toBe(false) // arrays are not options
    expect(looksLikeEchartsOption({ series: [] })).toBe(false) // empty series + no axis marker
    expect(looksLikeEchartsOption({ series: [{}], legend: {} })).toBe(true) // legend counts
    expect(looksLikeEchartsOption({ series: [{}], dataset: {} })).toBe(true) // dataset counts
    expect(looksLikeEchartsOption('not an object')).toBe(false)
  })
})
