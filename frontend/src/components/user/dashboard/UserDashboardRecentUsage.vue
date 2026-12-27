<template>
  <section aria-labelledby="recent-usage-title">
    <header class="mb-3 flex flex-wrap items-center justify-between gap-2">
      <h2 id="recent-usage-title" class="text-base font-semibold">{{ t('dashboard.recentUsage') }}</h2>
      <router-link to="/usage" class="inline-flex items-center gap-2 text-sm text-primary-700 hover:underline dark:text-primary-300">
        <span>{{ t('dashboard.viewAllUsage') }}</span>
        <Icon name="arrowRight" size="sm" />
      </router-link>
    </header>

    <div class="card">
      <div v-if="loading" class="flex min-h-40 items-center justify-center">
        <LoadingSpinner size="md" />
      </div>

      <div v-else-if="!data.length" class="p-8 text-center text-sm text-gray-600 dark:text-dark-300">
        <p class="font-medium">{{ t('dashboard.noUsageRecords') }}</p>
        <p class="mt-1">{{ t('dashboard.startUsingApi') }}</p>
      </div>

      <ul v-else class="divide-y divide-gray-200 tabular-nums dark:divide-dark-700">
        <li
          v-for="log in data"
          :key="log.id"
          class="grid min-w-0 grid-cols-[minmax(0,1fr)_auto] items-center gap-x-3 gap-y-1 px-4 py-3 text-sm sm:px-5 md:grid-cols-[minmax(0,1fr)_auto_9rem_7rem] md:gap-5"
        >
          <div class="min-w-0">
            <p class="truncate font-medium" :title="log.model">{{ log.model }}</p>
            <time :datetime="log.created_at" class="text-xs text-gray-500 dark:text-dark-300">{{ formatDateTime(log.created_at) }}</time>
          </div>
          <div class="col-start-1 row-start-2 flex flex-wrap gap-x-3 text-xs text-gray-600 dark:text-dark-300 md:col-auto md:row-auto">
            <span>{{ log.stream ? t('dashboard.streaming') : t('dashboard.synchronous') }}</span>
            <span v-if="log.duration_ms != null">{{ formatDuration(log.duration_ms) }}</span>
          </div>
          <p class="col-start-2 row-start-2 text-right text-xs text-gray-600 dark:text-dark-300 md:col-auto md:row-auto md:text-sm">
            {{ formatTokens(totalTokens(log)) }} {{ t('dashboard.tokens') }}
          </p>
          <p class="col-start-2 row-start-1 text-right font-semibold md:col-auto md:row-auto">
            ${{ formatCost(log.actual_cost) }}
          </p>
        </li>
      </ul>
    </div>
  </section>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import Icon from '@/components/icons/Icon.vue'
import { formatDateTime } from '@/utils/format'
import type { UsageLog } from '@/types'

defineProps<{
  data: UsageLog[]
  loading: boolean
}>()

const { t } = useI18n()
const formatCost = (cost: number) => cost.toFixed(4)
const formatDuration = (ms: number) => ms >= 1000 ? `${(ms / 1000).toFixed(2)}s` : `${Math.round(ms)}ms`
const formatTokens = (tokens: number) => {
  if (tokens >= 1_000_000) return `${(tokens / 1_000_000).toFixed(1)}M`
  if (tokens >= 1000) return `${(tokens / 1000).toFixed(1)}K`
  return tokens.toLocaleString()
}

// 最近请求展示完整处理量，包含输入、输出、缓存写入与缓存读取 Token。
const totalTokens = (log: UsageLog) =>
  log.input_tokens + log.output_tokens + log.cache_creation_tokens + log.cache_read_tokens
</script>
