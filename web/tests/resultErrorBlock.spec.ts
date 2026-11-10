import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import ResultErrorBlock from '../src/components/report/ResultErrorBlock.vue'

/**
 * ResultErrorBlock guard spec (V3-0 review MUST): the `message || trace`
 * presence guard moved INTO the component when the block was extracted —
 * nothing else pins it. A failed/broken result with no error message and
 * no trace must NOT render an empty tinted "Error" card (title with no
 * body). This spec also covers the defect-view consumers, which mount the
 * component directly and rely on the same guard.
 */
describe('ResultErrorBlock presence guard', () => {
  it('renders the block when a message exists', () => {
    const wrapper = mount(ResultErrorBlock, {
      props: { status: 'failed', message: 'assertion failed', trace: '' },
    })
    expect(wrapper.find('[data-testid="composed-error-block"]').exists()).toBe(true)
  })

  it('renders the block when only a trace exists', () => {
    const wrapper = mount(ResultErrorBlock, {
      props: { status: 'broken', message: '', trace: 'Traceback (most recent call last)' },
    })
    expect(wrapper.find('[data-testid="composed-error-block"]').exists()).toBe(true)
  })

  it('renders NOTHING when both message and trace are empty', () => {
    const wrapper = mount(ResultErrorBlock, {
      props: { status: 'failed', message: '', trace: '' },
    })
    expect(wrapper.find('[data-testid="composed-error-block"]').exists()).toBe(false)
    expect(wrapper.text()).toBe('')
  })
})
