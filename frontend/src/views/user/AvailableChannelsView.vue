<template>
  <AppLayout>
    <div class="mx-auto max-w-[84rem] space-y-6">
      <div class="channel-toolbar">
        <div class="flex min-w-0 flex-wrap items-baseline gap-x-2.5 gap-y-1">
          <p class="text-sm font-semibold text-[var(--dsh-text)]">{{ t('availableChannels.directory') }}</p>
          <span v-if="!loading" class="text-xs tabular-nums text-[var(--dsh-muted)]" role="status">
            {{ t('availableChannels.channelCount', filteredChannels.length) }}
          </span>
        </div>
        <div class="flex w-full items-center gap-2.5 sm:w-auto">
          <label class="relative min-w-0 flex-1 sm:w-72">
            <Icon name="search" size="sm" class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-[var(--dsh-muted)]" aria-hidden="true" />
            <input
              v-model="searchQuery"
              type="search"
              :aria-label="t('availableChannels.searchPlaceholder')"
              :placeholder="t('availableChannels.searchPlaceholder')"
              class="input pl-9"
            />
          </label>
          <button
            type="button"
            :disabled="loading"
            class="btn btn-secondary shrink-0"
            :aria-label="t('common.refresh')"
            :title="t('common.refresh')"
            @click="loadChannels"
          >
            <Icon name="refresh" size="md" :class="{ 'animate-spin': loading }" aria-hidden="true" />
          </button>
        </div>
      </div>

      <AvailableChannelsDirectory
        :rows="filteredChannels"
        :loading="loading"
        :search-active="Boolean(searchQuery.trim())"
        :user-group-rates="userGroupRates"
      />
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import AvailableChannelsDirectory from '@/components/channels/AvailableChannelsDirectory.vue'
import userChannelsAPI, { type UserAvailableChannel } from '@/api/channels'
import userGroupsAPI from '@/api/groups'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'

const { t } = useI18n()
const appStore = useAppStore()

const channels = ref<UserAvailableChannel[]>([])
const userGroupRates = ref<Record<number, number>>({})
const loading = ref(false)
const searchQuery = ref('')

/**
 * 搜索过滤：
 * - 命中渠道名/描述 → 整个渠道（所有 platforms）都保留
 * - 否则按 platform/group/model 维度在 sections 里过滤，保留有匹配的 section
 * - 所有 sections 都不匹配时，渠道本身被过滤掉
 */
const filteredChannels = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  if (!q) return channels.value
  return channels.value
    .map((ch) => {
      const nameHit = ch.name.toLowerCase().includes(q)
      const descHit = (ch.description || '').toLowerCase().includes(q)
      if (nameHit || descHit) return ch
      const matchingSections = ch.platforms.filter(
        (p) =>
          p.platform.toLowerCase().includes(q) ||
          p.groups.some((g) => g.name.toLowerCase().includes(q)) ||
          p.supported_models.some((m) => m.name.toLowerCase().includes(q)),
      )
      if (matchingSections.length === 0) return null
      return { ...ch, platforms: matchingSections }
    })
    .filter((ch): ch is UserAvailableChannel => ch !== null)
})

async function loadChannels() {
  loading.value = true
  try {
    // 渠道列表和用户专属倍率并发拉取。专属倍率失败不阻塞渠道展示——
    // 失败时只是无法渲染专属倍率角标，降级为仅显示默认倍率。
    const [list, rates] = await Promise.all([
      userChannelsAPI.getAvailable(),
      userGroupsAPI.getUserGroupRates().catch((err: unknown) => {
        console.error('Failed to load user group rates:', err)
        return {} as Record<number, number>
      }),
    ])
    channels.value = list
    userGroupRates.value = rates
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, t('common.error')))
  } finally {
    loading.value = false
  }
}

onMounted(loadChannels)
</script>

<style scoped>
.channel-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  padding: 0.75rem 1rem;
  border: 1px solid var(--dsh-line);
  border-radius: 0.75rem;
  background: var(--dsh-table-head);
}
</style>
