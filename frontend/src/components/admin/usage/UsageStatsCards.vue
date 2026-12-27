<template>
  <!-- 同一时间范围的四个指标共用分隔线，缓存详情允许超出当前列。 -->
  <dl class="usage-summary grid min-w-0 grid-cols-1 sm:grid-cols-2 xl:grid-cols-4">
    <div>
      <dt>{{ t('usage.totalRequests') }}</dt>
      <dd class="usage-value">{{ stats?.total_requests?.toLocaleString() ?? '—' }}</dd>
      <dd class="usage-caption">{{ t('usage.inSelectedRange') }}</dd>
    </div>
    <div>
      <dt>{{ t('usage.totalTokens') }}</dt>
      <dd class="usage-value">{{ stats ? formatTokens(stats.total_tokens || 0) : '—' }}</dd>
      <dd v-if="stats" class="usage-caption flex flex-wrap items-center gap-x-2">
        <span>{{ t('usage.in') }} {{ formatTokens(stats.total_input_tokens || 0) }}</span>
        <span>{{ t('usage.out') }} {{ formatTokens(stats.total_output_tokens || 0) }}</span>
        <span class="group relative inline-flex cursor-help items-center gap-0.5" tabindex="0" :aria-label="cacheDetailLabel()">
          <span>{{ cacheLabel() }}: {{ formatTokens(stats?.total_cache_tokens || 0) }}</span>
          <svg
            class="h-3.5 w-3.5 text-gray-400"
            fill="none"
            stroke="currentColor"
            viewBox="0 0 24 24"
          >
            <path
              stroke-linecap="round"
              stroke-linejoin="round"
              stroke-width="2"
              d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"
            />
          </svg>
          <span
            class="pointer-events-none absolute right-0 top-full z-20 mt-2 hidden w-56 xl:left-1/2 xl:right-auto xl:-translate-x-1/2 rounded-lg border border-gray-200 bg-white p-3 text-left text-xs text-gray-700 shadow-lg group-hover:block group-focus:block dark:border-dark-600 dark:bg-dark-800 dark:text-dark-200"
          >
            <span class="mb-2 block font-medium text-gray-900 dark:text-white">
              {{ cacheDetailLabel() }}
            </span>
            <span class="flex items-center justify-between gap-3">
              <span>{{ t('usage.cacheCreationTokensLabel') }}</span>
              <span class="tabular-nums">
                {{ formatTokens(stats?.total_cache_creation_tokens || 0) }}
              </span>
            </span>
            <span class="mt-1 flex items-center justify-between gap-3">
              <span>{{ t('usage.cacheReadTokensLabel') }}</span>
              <span class="tabular-nums">
                {{ formatTokens(stats?.total_cache_read_tokens || 0) }}
              </span>
            </span>
          </span>
        </span>
      </dd>
    </div>
    <div>
      <dt>{{ t('usage.totalCost') }}</dt>
      <dd class="usage-value text-primary-600 dark:text-primary-400">
        <template v-if="stats">${{ (stats.total_actual_cost || 0).toFixed(4) }}</template>
        <template v-else>—</template>
      </dd>
      <dd v-if="stats" class="usage-caption flex flex-wrap gap-x-2">
        <span v-if="showAccountCost && totalAccountCost != null">{{ t('usage.accountCost') }} ${{ totalAccountCost.toFixed(4) }}</span>
        <span>
          {{ t('usage.standardCost') }}
          <span :class="{ 'line-through': strikeStandardCost }">${{ (stats.total_cost || 0).toFixed(4) }}</span>
        </span>
      </dd>
    </div>
    <div>
      <dt>{{ t('usage.avgDuration') }}</dt>
      <dd class="usage-value">{{ stats ? formatDuration(stats.average_duration_ms || 0) : '—' }}</dd>
    </div>
  </dl>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { AdminUsageStatsResponse } from '@/api/admin/usage'
import type { UsageStatsResponse } from '@/types'

const props = withDefaults(defineProps<{
  stats: (AdminUsageStatsResponse | UsageStatsResponse) | null
  showAccountCost?: boolean
  strikeStandardCost?: boolean
}>(), {
  showAccountCost: true,
  strikeStandardCost: false,
})

const { t } = useI18n()

const totalAccountCost = computed(() => {
  const stats = props.stats as (AdminUsageStatsResponse & { total_account_cost?: number }) | null
  return stats?.total_account_cost ?? null
})
const showAccountCost = computed(() => props.showAccountCost)
const strikeStandardCost = computed(() => props.strikeStandardCost)

const formatDuration = (ms: number) =>
  ms < 1000 ? `${ms.toFixed(0)}ms` : `${(ms / 1000).toFixed(2)}s`

const formatTokens = (value: number) => {
  if (value >= 1e9) return (value / 1e9).toFixed(2) + 'B'
  if (value >= 1e6) return (value / 1e6).toFixed(2) + 'M'
  if (value >= 1e3) return (value / 1e3).toFixed(2) + 'K'
  return value.toLocaleString()
}

const cacheLabel = () => t('usage.cacheTotal')
const cacheDetailLabel = () => t('usage.cacheBreakdown')
</script>

<style scoped>
.usage-summary {
  @apply rounded-lg border bg-white dark:bg-dark-900;
  font-variant-numeric: tabular-nums;
}

.usage-summary > div {
  @apply min-w-0 p-4;
}

.usage-summary > div + div {
  @apply border-t sm:border-l sm:border-t-0;
}

@media (min-width: 640px) and (max-width: 1279px) {
  .usage-summary > div:nth-child(3) { border-left-width: 0; }
  .usage-summary > div:nth-child(n+3) { border-top-width: 1px; }
}

.usage-summary dt { @apply text-sm font-medium text-gray-600 dark:text-dark-300; }
.usage-value { @apply mt-2 break-words text-2xl font-semibold; }
.usage-caption { @apply mt-1 text-xs leading-5 text-gray-500 dark:text-dark-400; }
</style>
