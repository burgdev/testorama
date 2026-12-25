/**
 * TorErrorState's `actions` slot (openspec simplify-filter-field, "TorErrorState
 * takes its host's actions"): the host's verbs stand in Retry's place; without
 * the slot the state is as before.
 */
import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import TorErrorState from '@/components/ui/TorErrorState.vue'

describe('TorErrorState: the actions slot', () => {
  it('with the slot empty it holds Retry and nothing else', async () => {
    const w = mount(TorErrorState, { props: { message: 'Test runs unavailable' } })
    expect(w.findAll('button').map((b) => b.text())).toEqual(['Retry'])
    await w.get('button').trigger('click')
    expect(w.emitted('retry')).toHaveLength(1)
  })

  it('a host\'s verbs replace Retry, inside the alert', () => {
    const w = mount(TorErrorState, {
      props: { message: 'This filter cannot be read' },
      slots: { actions: '<button type="button">Edit filter</button><button type="button">Clear filter</button>' },
    })
    expect(w.get('[role="alert"]').findAll('button').map((b) => b.text())).toEqual(['Edit filter', 'Clear filter'])
  })
})
