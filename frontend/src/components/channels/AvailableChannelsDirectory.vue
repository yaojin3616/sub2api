<template>
  <div :aria-busy="loading" class="space-y-7">
    <div v-if="loading || rows.length === 0" class="card px-6 py-12 text-center text-sm text-[var(--dsh-muted)]" role="status">
      <Icon
        :name="loading ? 'refresh' : 'inbox'"
        size="lg"
        class="mx-auto mb-3"
        :class="{ 'animate-spin': loading }"
        aria-hidden="true"
      />
      {{ loading ? t('common.loading') : t(searchActive ? 'availableChannels.noMatches' : 'availableChannels.empty') }}
    </div>

    <section v-for="(channel, index) in rows" v-else :key="`${channel.name}-${index}`" class="channel-section">
      <header class="channel-header">
        <span class="channel-mark"><Icon name="server" size="md" aria-hidden="true" /></span>
        <div class="min-w-0">
          <div class="flex flex-wrap items-center gap-x-3 gap-y-1">
            <h2 class="text-xl font-semibold leading-tight [overflow-wrap:anywhere]">{{ channel.name }}</h2>
            <span class="channel-platform-count">{{ t('availableChannels.platformCount', channel.platforms.length) }}</span>
          </div>
          <p v-if="channel.description" class="mt-1 text-sm text-[var(--dsh-muted)] [overflow-wrap:anywhere]">
            {{ channel.description }}
          </p>
        </div>
      </header>

      <div class="platform-grid">
        <article
          v-for="section in channel.platforms"
          :key="section.platform"
          :data-platform="section.platform"
          class="platform-card"
        >
          <header class="platform-header">
            <span class="platform-mark" aria-hidden="true">
              <PlatformIcon :platform="section.platform as GroupPlatform" size="md" />
            </span>
            <h3 class="min-w-0 flex-1 text-sm font-semibold [overflow-wrap:anywhere]" :title="section.platform">
              {{ platformLabel(section.platform) }}
            </h3>
            <span class="platform-model-count">{{ t('availableChannels.modelCount', section.supported_models.length) }}</span>
          </header>

          <div class="platform-content">
            <div class="group-section">
              <h4 class="section-label">{{ t('availableChannels.columns.groups') }}</h4>
              <p v-if="!section.groups.length" class="mt-2 text-xs text-[var(--dsh-muted)]">—</p>
              <div
                v-for="bucket in groupBuckets(section)"
                v-else
                :key="bucket.visibility"
                class="mt-2 flex flex-wrap items-center gap-2"
              >
                <span
                  class="group-visibility"
                  :class="{ 'group-visibility-exclusive': bucket.visibility === 'exclusive' }"
                  :title="t(`availableChannels.${bucket.visibility}Tooltip`)"
                >
                  <Icon :name="bucket.visibility === 'exclusive' ? 'shield' : 'globe'" size="xs" aria-hidden="true" />
                  {{ t(`availableChannels.${bucket.visibility}`) }}
                </span>
                <div v-for="group in bucket.groups" :key="group.id" class="inline-flex min-w-0 max-w-full flex-wrap items-center gap-1.5">
                  <GroupBadge
                    :name="group.name"
                    :platform="group.platform as GroupPlatform"
                    :subscription-type="(group.subscription_type || 'standard') as SubscriptionType"
                    :rate-multiplier="group.rate_multiplier"
                    :user-rate-multiplier="userGroupRates[group.id] ?? null"
                    :truncate="false"
                    tone="neutral"
                    always-show-rate
                  />
                  <span
                    v-if="hasPeakRate(group)"
                    class="inline-flex items-center gap-1 text-[11px] font-medium text-[var(--dsh-warning)]"
                    :title="t('common.peakRateTooltip', { window: peakRateLabel(group) }) + t('common.peakRateImageNote')"
                  >
                    <Icon name="clock" size="xs" aria-hidden="true" />
                    {{ peakRateLabel(group) }}
                  </span>
                </div>
              </div>
            </div>

            <SupportedModelsList
              :models="section.supported_models"
              :platform="section.platform"
              pricing-key-prefix="availableChannels.pricing"
              :no-pricing-label="t('availableChannels.noPricing')"
              :no-models-label="t('availableChannels.noModels')"
              :expand-models="searchActive"
            />
          </div>
        </article>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import GroupBadge from '@/components/common/GroupBadge.vue'
import SupportedModelsList from './SupportedModelsList.vue'
import type { UserAvailableChannel, UserAvailableGroup, UserChannelPlatformSection } from '@/api/channels'
import type { GroupPlatform, SubscriptionType } from '@/types'
import { useAppStore } from '@/stores/app'
import { hasPeakRate, formatPeakRateWindow, serverTimezoneLabel } from '@/utils/peak-rate'
import { platformLabel } from '@/utils/platformColors'

defineProps<{
  rows: UserAvailableChannel[]
  loading: boolean
  searchActive: boolean
  userGroupRates: Record<number, number>
}>()

const { t } = useI18n()
const appStore = useAppStore()

function groupBuckets(section: UserChannelPlatformSection) {
  return [
    { visibility: 'exclusive', groups: section.groups.filter((group) => group.is_exclusive) },
    { visibility: 'public', groups: section.groups.filter((group) => !group.is_exclusive) }
  ].filter(({ groups }) => groups.length)
}

function peakRateLabel(group: UserAvailableGroup) {
  return formatPeakRateWindow(group, serverTimezoneLabel(appStore.cachedPublicSettings?.server_utc_offset))
}
</script>

<style scoped>
.channel-header {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  margin-bottom: 0.875rem;
  color: var(--dsh-text);
}

.channel-mark,
.platform-mark {
  display: grid;
  width: 2.25rem;
  height: 2.25rem;
  flex: none;
  place-items: center;
  border-radius: 0.55rem;
}

.channel-mark {
  border: 1px solid var(--dsh-line);
  background: var(--dsh-raised);
  color: var(--dsh-accent);
}

.channel-platform-count {
  color: var(--dsh-muted);
  font-size: 0.75rem;
}

.platform-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 24rem), 1fr));
  gap: 0.875rem;
  align-items: start;
}

.platform-card {
  --platform-ink: var(--dsh-accent);
  --platform-tint: color-mix(in srgb, var(--platform-ink) 9%, var(--dsh-panel));
  min-width: 0;
  border: 1px solid var(--dsh-line);
  border-radius: 0.75rem;
  background: var(--dsh-panel);
}

.platform-card[data-platform='openai'] { --platform-ink: var(--dsh-success); }
.platform-card[data-platform='anthropic'] { --platform-ink: var(--dsh-warning); }

.platform-header {
  display: flex;
  align-items: center;
  gap: 0.65rem;
  padding: 0.875rem 1rem;
  border-bottom: 1px solid color-mix(in srgb, var(--platform-ink) 17%, var(--dsh-line));
  border-radius: 0.7rem 0.7rem 0 0;
  background: linear-gradient(105deg, var(--platform-tint), var(--dsh-panel));
  color: var(--dsh-text);
}

.platform-mark {
  border: 1px solid color-mix(in srgb, var(--platform-ink) 22%, var(--dsh-line));
  background: color-mix(in srgb, var(--platform-ink) 12%, var(--dsh-panel));
  color: var(--platform-ink);
}

.platform-model-count {
  flex: none;
  padding: 0.25rem 0.5rem;
  border-radius: 0.35rem;
  background: var(--platform-tint);
  color: var(--platform-ink);
  font-size: 0.6875rem;
  font-variant-numeric: tabular-nums;
}

.platform-content { padding: 0.9rem 1rem 1rem; }

.group-section {
  padding-bottom: 0.75rem;
  margin-bottom: 0.65rem;
  border-bottom: 1px solid var(--dsh-line);
}

.section-label,
.group-visibility {
  color: var(--dsh-muted);
  font-size: 0.75rem;
  font-weight: 500;
}

.group-visibility {
  display: inline-flex;
  align-items: center;
  gap: 0.25rem;
  font-size: 0.6875rem;
}

.group-visibility-exclusive { color: var(--dsh-accent); }
</style>
