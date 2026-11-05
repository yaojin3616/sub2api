<template>
  <AppLayout class="dashboard-page">
    <div class="dashboard-content space-y-5">
      <section class="dashboard-intro">
        <div>
          <h2>{{ t('dashboard.title') }}</h2>
          <p>{{ t('dashboard.welcomeMessage') }}</p>
        </div>
        <div class="dashboard-actions">
          <button type="button" class="btn btn-secondary" :disabled="loadingCharts" @click="refreshAll">
            {{ t('common.refresh') }}
          </button>
          <router-link to="/keys" class="btn btn-primary">
            {{ t('dashboard.createApiKey') }}
          </router-link>
        </div>
      </section>
      <div v-if="loading" class="flex items-center justify-center py-12"><LoadingSpinner /></div>
      <template v-else-if="stats">
        <UserDashboardStats :stats="stats" :balance="user?.balance || 0" :is-simple="authStore.isSimpleMode" :platform-quotas="platformQuotas" />
        <UserDashboardCharts v-model:startDate="startDate" v-model:endDate="endDate" v-model:granularity="granularity" :loading="loadingCharts" :trend="trendData" :models="modelStats" @dateRangeChange="loadCharts" @granularityChange="loadCharts" />
        <div class="grid grid-cols-1 gap-6 lg:grid-cols-3">
          <div class="lg:col-span-2"><UserDashboardRecentUsage :data="recentUsage" :loading="loadingUsage" /></div>
          <div class="lg:col-span-1"><UserDashboardQuickActions /></div>
        </div>
      </template>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'; import { useAuthStore } from '@/stores/auth'; import { usageAPI, type UserDashboardStats as UserStatsType } from '@/api/usage'
import AppLayout from '@/components/layout/AppLayout.vue'; import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import UserDashboardStats from '@/components/user/dashboard/UserDashboardStats.vue'; import UserDashboardCharts from '@/components/user/dashboard/UserDashboardCharts.vue'
import UserDashboardRecentUsage from '@/components/user/dashboard/UserDashboardRecentUsage.vue'; import UserDashboardQuickActions from '@/components/user/dashboard/UserDashboardQuickActions.vue'
import type { UsageLog, TrendDataPoint, ModelStat, PlatformQuotaItem } from '@/types'
import { useI18n } from 'vue-i18n'
import { getMyPlatformQuotas } from '@/api/user'
import { formatDateLocalInput } from '@/utils/format'

const { t } = useI18n()
const authStore = useAuthStore(); const user = computed(() => authStore.user)
const stats = ref<UserStatsType | null>(null); const loading = ref(false); const loadingUsage = ref(false); const loadingCharts = ref(false)
const trendData = ref<TrendDataPoint[]>([]); const modelStats = ref<ModelStat[]>([]); const recentUsage = ref<UsageLog[]>([])
const platformQuotas = ref<PlatformQuotaItem[] | null>(null)

const startDate = ref(formatDateLocalInput(new Date(Date.now() - 6 * 86400000))); const endDate = ref(formatDateLocalInput(new Date())); const granularity = ref('day')

const loadStats = async () => { loading.value = true; try { await authStore.refreshUser(); stats.value = await usageAPI.getDashboardStats() } catch (error) { console.error('Failed to load dashboard stats:', error) } finally { loading.value = false } }
const loadCharts = async () => { loadingCharts.value = true; try { const res = await Promise.all([usageAPI.getDashboardTrend({ start_date: startDate.value, end_date: endDate.value, granularity: granularity.value as any }), usageAPI.getDashboardModels({ start_date: startDate.value, end_date: endDate.value })]); trendData.value = res[0].trend || []; modelStats.value = res[1].models || [] } catch (error) { console.error('Failed to load charts:', error) } finally { loadingCharts.value = false } }
const loadRecent = async () => { loadingUsage.value = true; try { const res = await usageAPI.getByDateRange(startDate.value, endDate.value); recentUsage.value = res.items.slice(0, 5) } catch (error) { console.error('Failed to load recent usage:', error) } finally { loadingUsage.value = false } }
const loadPlatformQuotas = async () => { try { const data = await getMyPlatformQuotas(); platformQuotas.value = data.platform_quotas ?? [] } catch (error) { console.warn('Failed to load platform quotas:', error); platformQuotas.value = [] } }
const refreshAll = () => { loadStats(); loadCharts(); loadRecent(); loadPlatformQuotas() }

onMounted(() => { refreshAll() })
</script>

<style scoped>
.dashboard-page :deep(.app-header h1) { font-size: 14px; }
.dashboard-page :deep(.app-header h1 + p) { display: none; }
.dashboard-content { max-width: 1440px; margin-inline: auto; min-width: 0; }
.dashboard-intro { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 16px; }
.dashboard-intro h2 {
  color: var(--dsh-text);
  font-size: clamp(24px, 3vw, 30px);
  font-weight: 600;
  letter-spacing: -.035em;
}
.dashboard-intro p { margin-top: 4px; color: var(--dsh-muted); font-size: 13px; }
.dashboard-actions { display: flex; flex-wrap: wrap; gap: 8px; }
.dashboard-content :deep(.dashboard-stat > div) {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  align-items: start;
  gap: 6px;
}
.dashboard-content :deep(.dashboard-stat > div > div:first-child) {
  grid-area: 1 / 2;
  padding: 0;
  background: transparent;
}
.dashboard-content :deep(.dashboard-stat > div > div:first-child svg) {
  width: 15px;
  height: 15px;
  color: var(--dsh-muted);
}
.dashboard-content :deep(.dashboard-stat > div > div:last-child) {
  grid-area: 1 / 1;
  min-width: 0;
  overflow-wrap: anywhere;
}
.dashboard-content :deep(.dashboard-stat .text-xl) {
  margin-block: 4px;
  color: var(--dsh-text);
  font-size: 23px;
  font-weight: 550;
  font-variant-numeric: tabular-nums;
  letter-spacing: -.03em;
}
.dashboard-content :deep(.dashboard-stat .text-xs) { color: var(--dsh-muted); }
.dashboard-content :deep(.dashboard-stat .text-purple-600) { color: var(--dsh-accent); }
.dashboard-content :deep(.dashboard-chart-toolbar) { padding: 10px 14px; }

@media (min-width: 1280px) {
  .dashboard-content :deep(.dashboard-core-stats) { grid-template-columns: repeat(5, minmax(0, 1fr)); }
  .dashboard-content :deep(.dashboard-core-stats-simple) { grid-template-columns: repeat(4, minmax(0, 1fr)); }
  .dashboard-content :deep(.dashboard-chart-grid) { grid-template-columns: minmax(0, 3fr) minmax(0, 2fr); }
}
</style>
