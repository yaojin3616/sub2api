import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import SiteBrandMark from '@/components/common/SiteBrandMark.vue'

describe('site brand mark', () => {
  it('renders the bundled DSH mark with the accessible label supplied by the layout', () => {
    const mark = mount(SiteBrandMark, { attrs: { alt: 'DSH' } })
    expect(mark.get('img').attributes()).toMatchObject({
      src: '/dsh-desktop-mark.svg',
      alt: 'DSH',
    })
  })
})
