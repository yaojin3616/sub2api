import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import SiteBrandMark from '@/components/common/SiteBrandMark.vue'
import { useAppStore } from '@/stores/app'

describe('site brand mark', () => {
  it('renders the bundled DSH mark with the accessible label supplied by the layout', () => {
    setActivePinia(createPinia())
    const mark = mount(SiteBrandMark, { attrs: { alt: 'DSH' } })
    expect(mark.get('img').attributes()).toMatchObject({
      src: '/dsh-desktop-mark.svg',
      alt: 'DSH',
    })
  })

  it.each(['https://example.com/logo.png', '/custom-logo.svg', 'data:image/png;base64,YQ=='])('renders configured logo %s without the default filter', (logo) => {
    setActivePinia(createPinia())
    useAppStore().siteLogo = logo
    const image = mount(SiteBrandMark).get('img')
    expect(image.attributes('src')).toBe(logo)
    expect(image.classes()).not.toContain('site-brand-mark-default')
  })

  it.each(['javascript:alert(1)', '//example.com/logo.svg'])('falls back for unsafe logo %s', (logo) => {
    setActivePinia(createPinia())
    useAppStore().siteLogo = logo
    const image = mount(SiteBrandMark).get('img')
    expect(image.attributes('src')).toBe('/dsh-desktop-mark.svg')
    expect(image.classes()).toContain('site-brand-mark-default')
  })
})
