import { createPinia } from 'pinia'
import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import AvailableChannelsDirectory from '../AvailableChannelsDirectory.vue'
import type { UserAvailableChannel } from '@/api/channels'

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({ t: (key: string) => key }),
  }
})

const rows: UserAvailableChannel[] = [
  {
    name: 'Primary channel',
    description: 'Fast and reliable access',
    platforms: [
      {
        platform: 'anthropic',
        groups: [
          {
            id: 1,
            name: 'Exclusive Pro',
            platform: 'anthropic',
            subscription_type: 'standard',
            rate_multiplier: 1.2,
            peak_rate_enabled: true,
            peak_start: '08:00',
            peak_end: '10:00',
            peak_rate_multiplier: 1.5,
            is_exclusive: true,
          },
          {
            id: 2,
            name: 'Public',
            platform: 'anthropic',
            subscription_type: 'standard',
            rate_multiplier: 1,
            peak_rate_enabled: false,
            peak_start: '',
            peak_end: '',
            peak_rate_multiplier: 1,
            is_exclusive: false,
          },
        ],
        supported_models: [{ name: 'claude-test', platform: 'anthropic', pricing: null }],
      },
    ],
  },
]

const baseProps = {
  rows,
  loading: false,
  searchActive: false,
  userGroupRates: { 1: 0.8 },
}

function mountDirectory(props = {}) {
  return mount(AvailableChannelsDirectory, {
    props: { ...baseProps, ...props },
    global: {
      plugins: [createPinia()],
      stubs: {
        Icon: { props: ['name'], template: '<i :data-icon="name" />' },
        PlatformIcon: { template: '<i data-platform-icon />' },
        GroupBadge: {
          props: ['name', 'rateMultiplier', 'userRateMultiplier'],
          template:
            '<span data-group-badge>{{ name }}:{{ rateMultiplier }}:{{ userRateMultiplier }}</span>',
        },
        SupportedModelChip: {
          props: ['model', 'noPricingLabel'],
          template: '<span data-model-chip>{{ model.name }}:{{ noPricingLabel }}</span>',
        },
      },
    },
  })
}

describe('AvailableChannelsDirectory', () => {
  it('presents the channel description, provider, access groups, rates and model pricing', () => {
    const wrapper = mountDirectory()
    const platform = wrapper.get('article[data-platform="anthropic"]')

    expect(wrapper.get('h2').text()).toBe('Primary channel')
    expect(wrapper.text()).toContain('Fast and reliable access')
    expect(platform.get('h3').text()).toBe('Anthropic')
    expect(platform.text()).toContain('availableChannels.exclusive')
    expect(platform.text()).toContain('availableChannels.public')
    expect(platform.get('[data-group-badge]').text()).toBe('Exclusive Pro:1.2:0.8')
    expect(platform.findAll('[data-group-badge]')).toHaveLength(2)
    expect(platform.get('[data-icon="clock"]')).toBeTruthy()
    expect(platform.text()).toContain('08:00')
    expect(platform.text()).toContain('10:00')
    expect(platform.text()).toContain('×1.5')
    expect(platform.get('[data-model-chip]').text()).toBe('claude-test:availableChannels.noPricing')
  })

  it('reveals long model lists on demand and shows all candidates during search', async () => {
    const models = Array.from({ length: 10 }, (_, index) => ({
      name: `model-${index + 1}`,
      platform: 'anthropic',
      pricing: null,
    }))
    const wrapper = mountDirectory({
      rows: [{
        ...rows[0],
        platforms: [{ ...rows[0].platforms[0], supported_models: models }],
      }],
    })
    const toggle = wrapper.get('button[aria-expanded]')

    expect(wrapper.findAll('[data-model-chip]')).toHaveLength(8)
    await toggle.trigger('click')
    expect(toggle.attributes('aria-expanded')).toBe('true')
    expect(wrapper.findAll('[data-model-chip]')).toHaveLength(10)
    await toggle.trigger('click')
    await wrapper.setProps({ searchActive: true })
    expect(wrapper.findAll('[data-model-chip]')).toHaveLength(10)
    expect(wrapper.find('button[aria-expanded]').exists()).toBe(false)
  })

  it('provides placeholders for missing groups and models', () => {
    const wrapper = mountDirectory({
      rows: [{
        name: 'Fallback channel',
        description: '',
        platforms: [{ platform: 'openai', groups: [], supported_models: [] }],
      }],
    })

    expect(wrapper.text()).toContain('Fallback channel')
    expect(wrapper.text()).toContain('OpenAI')
    expect(wrapper.text()).toContain('availableChannels.noModels')
    expect(wrapper.text()).toContain('—')
  })

  it('distinguishes loading, empty results and no search matches', async () => {
    const wrapper = mountDirectory({ loading: true, rows: [] })
    expect(wrapper.get('[role="status"]').text()).toContain('common.loading')

    await wrapper.setProps({ loading: false })
    expect(wrapper.get('[role="status"]').text()).toContain('availableChannels.empty')

    await wrapper.setProps({ searchActive: true })
    expect(wrapper.get('[role="status"]').text()).toContain('availableChannels.noMatches')
  })
})
