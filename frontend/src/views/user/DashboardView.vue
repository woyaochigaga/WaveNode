<template>
  <AppLayout>
    <div class="user-dashboard min-w-0 space-y-4">
      <!-- 接入地址和密钥入口不依赖统计接口，即使数据加载失败也能继续配置客户端。 -->
      <header class="flex flex-wrap items-center gap-2">
        <UserDashboardQuickActions />
        <div class="ml-auto flex items-center gap-2">
          <span v-if="isRefreshing || lastUpdatedAt" class="sr-only text-xs tabular-nums text-gray-500 dark:text-dark-300 xl:not-sr-only" aria-live="polite">
            {{ isRefreshing ? t('dashboard.updating') : t('dashboard.updatedAt', { time: lastUpdatedText }) }}
          </span>
          <button
            type="button"
            class="btn btn-secondary btn-icon min-h-11 min-w-11 sm:min-h-9 sm:min-w-9"
            :disabled="isRefreshing"
            :title="lastUpdatedAt ? t('dashboard.updatedAt', { time: lastUpdatedText }) : t('dashboard.refreshAll')"
            :aria-label="t('dashboard.refreshAll')"
            @click="refreshAll"
          >
            <Icon name="refresh" size="sm" :class="{ 'motion-safe:animate-spin': isRefreshing }" />
          </button>
        </div>
      </header>

      <div v-if="loading && !stats" role="status" class="space-y-4">
        <span class="sr-only">{{ t('common.loading') }}</span>
        <div v-for="index in 2" :key="index" class="h-32 rounded-lg bg-gray-200 motion-safe:animate-pulse dark:bg-dark-800"></div>
      </div>

      <template v-else-if="stats">
        <UserDashboardStats
          :stats="stats"
          :balance="user?.balance || 0"
          :is-simple="authStore.isSimpleMode"
          :platform-quotas="platformQuotas"
        />

        <UserDashboardCharts
          v-model:start-date="startDate"
          v-model:end-date="endDate"
          v-model:granularity="granularity"
          :loading="loadingCharts"
          :trend="trendData"
          :models="modelStats"
          @date-range-change="loadCharts"
          @granularity-change="loadCharts"
          @refresh="loadCharts"
        />

        <UserDashboardRecentUsage :data="recentUsage" :loading="loadingUsage" />
      </template>

      <section v-else-if="loadError" class="flex min-h-72 flex-col items-center justify-center gap-3 text-center" role="alert">
        <Icon name="exclamationCircle" size="lg" class="text-red-600 dark:text-red-400" />
        <h2 class="text-base font-semibold">{{ t('dashboard.loadErrorTitle') }}</h2>
        <p class="text-sm text-gray-600 dark:text-dark-300">{{ t('dashboard.loadErrorDescription') }}</p>
        <button type="button" class="btn btn-primary" @click="refreshAll">{{ t('dashboard.retry') }}</button>
      </section>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { useAppStore } from '@/stores/app'
import { usageAPI, type UserDashboardStats as UserStatsType } from '@/api/usage'
import { getMyPlatformQuotas } from '@/api/user'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import UserDashboardStats from '@/components/user/dashboard/UserDashboardStats.vue'
import UserDashboardCharts from '@/components/user/dashboard/UserDashboardCharts.vue'
import UserDashboardRecentUsage from '@/components/user/dashboard/UserDashboardRecentUsage.vue'
import UserDashboardQuickActions from '@/components/user/dashboard/UserDashboardQuickActions.vue'
import type { UsageLog, TrendDataPoint, ModelStat, PlatformQuotaItem } from '@/types'
import { formatDateLocalInput } from '@/utils/format'

const authStore = useAuthStore()
const appStore = useAppStore()
const { t, locale } = useI18n()
const user = computed(() => authStore.user)

const stats = ref<UserStatsType | null>(null)
const loading = ref(false)
const loadError = ref(false)
const loadingUsage = ref(false)
const loadingCharts = ref(false)
const trendData = ref<TrendDataPoint[]>([])
const modelStats = ref<ModelStat[]>([])
const recentUsage = ref<UsageLog[]>([])
const platformQuotas = ref<PlatformQuotaItem[] | null>(null)
const lastUpdatedAt = ref<Date | null>(null)

const startDate = ref(formatDateLocalInput(new Date(Date.now() - 6 * 86400000)))
const endDate = ref(formatDateLocalInput(new Date()))
const granularity = ref<'day' | 'hour'>('day')

const isRefreshing = computed(() => loading.value || loadingCharts.value || loadingUsage.value)
const lastUpdatedText = computed(() => {
  if (!lastUpdatedAt.value) return ''
  return new Intl.DateTimeFormat(locale.value, {
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  }).format(lastUpdatedAt.value)
})

const loadStats = async () => {
  loading.value = true
  loadError.value = false
  try {
    const [, dashboardStats] = await Promise.all([
      authStore.refreshUser(),
      usageAPI.getDashboardStats(),
    ])
    stats.value = dashboardStats
    lastUpdatedAt.value = new Date()
  } catch (error) {
    if (!stats.value) loadError.value = true
    appStore.showError(t('dashboard.loadErrorDescription'))
    console.error('Failed to load dashboard stats:', error)
  } finally {
    loading.value = false
  }
}

const loadCharts = async () => {
  loadingCharts.value = true
  try {
    const [trendResponse, modelResponse] = await Promise.all([
      usageAPI.getDashboardTrend({
        start_date: startDate.value,
        end_date: endDate.value,
        granularity: granularity.value,
      }),
      usageAPI.getDashboardModels({ start_date: startDate.value, end_date: endDate.value }),
    ])
    trendData.value = trendResponse.trend || []
    modelStats.value = modelResponse.models || []
  } catch (error) {
    appStore.showError(t('dashboard.chartLoadError'))
    console.error('Failed to load dashboard charts:', error)
  } finally {
    loadingCharts.value = false
  }
}

const loadRecent = async () => {
  loadingUsage.value = true
  try {
    const response = await usageAPI.getByDateRange(startDate.value, endDate.value)
    recentUsage.value = response.items.slice(0, 5)
  } catch (error) {
    appStore.showError(t('dashboard.recentLoadError'))
    console.error('Failed to load recent usage:', error)
  } finally {
    loadingUsage.value = false
  }
}

const loadPlatformQuotas = async () => {
  try {
    const data = await getMyPlatformQuotas()
    platformQuotas.value = data.platform_quotas ?? []
  } catch (error) {
    console.warn('Failed to load platform quotas:', error)
    platformQuotas.value = []
  }
}

// 四类数据互不依赖，并行刷新可缩短用户等待时间；单项失败不会清空其他已加载内容。
const refreshAll = async () => {
  await Promise.allSettled([loadStats(), loadCharts(), loadRecent(), loadPlatformQuotas()])
}

onMounted(() => {
  void refreshAll()
})
</script>
