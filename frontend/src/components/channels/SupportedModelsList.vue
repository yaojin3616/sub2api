<template>
  <div class="min-w-0 space-y-2">
    <div class="flex min-h-6 flex-wrap items-center justify-between gap-x-3">
      <h4 class="text-xs font-medium text-[var(--dsh-muted)]">
        {{ t('availableChannels.columns.supportedModels') }}
      </h4>
      <button
        v-if="hasMore && !expandModels"
        type="button"
        class="model-disclosure"
        :aria-controls="listId"
        :aria-expanded="expanded"
        @click="expanded = !expanded"
      >
        {{ expanded ? t('availableChannels.collapseModels') : t('availableChannels.moreModels', { count: models.length - previewCount }) }}
        <Icon :name="expanded ? 'chevronUp' : 'chevronDown'" size="xs" aria-hidden="true" />
      </button>
    </div>
    <div v-if="models.length" :id="listId" class="flex min-w-0 flex-wrap gap-1.5">
      <SupportedModelChip
        v-for="model in visibleModels"
        :key="model.name"
        :model="model"
        :pricing-key-prefix="pricingKeyPrefix"
        :no-pricing-label="noPricingLabel"
        :show-platform="false"
        :platform-hint="platform"
      />
    </div>
    <p v-else class="text-xs text-[var(--dsh-muted)]">{{ noModelsLabel }}</p>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import type { UserSupportedModel } from '@/api/channels'
import Icon from '@/components/icons/Icon.vue'
import SupportedModelChip from './SupportedModelChip.vue'

const props = defineProps<{
  models: UserSupportedModel[]
  platform: string
  pricingKeyPrefix: string
  noPricingLabel: string
  noModelsLabel: string
  expandModels?: boolean
}>()

const { t } = useI18n()
const listId = useId()
const previewCount = 8
const expanded = ref(false)
const hasMore = computed(() => props.models.length > previewCount)
const visibleModels = computed(() =>
  expanded.value || props.expandModels ? props.models : props.models.slice(0, previewCount)
)
</script>

<style scoped>
.model-disclosure {
  display: inline-flex;
  align-items: center;
  gap: 0.25rem;
  padding: 0.125rem 0.375rem;
  border-radius: 0.25rem;
  color: var(--dsh-accent);
  font-size: 0.75rem;
  font-weight: 500;
}

.model-disclosure:hover {
  background: var(--dsh-accent-soft);
}
</style>
