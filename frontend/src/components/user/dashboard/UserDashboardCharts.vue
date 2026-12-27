<template>
  <section class="min-w-0 space-y-3" aria-labelledby="user-analytics">
    <header class="flex flex-wrap items-center gap-3">
      <h2 id="user-analytics" class="mr-auto text-base font-semibold">{{ t('dashboard.analyticsTitle') }}</h2>
      <div class="flex min-w-0 flex-wrap items-center gap-2">
        <DateRangePicker
          :start-date="startDate"
          :end-date="endDate"
          @update:start-date="$emit('update:startDate', $event)"
          @update:end-date="$emit('update:endDate', $event)"
          @change="$emit('dateRangeChange', $event)"
        />
      </div>

      <div class="flex items-center gap-2">
        <div class="w-28">
          <Select
            :model-value="granularity"
            :aria-label="t('dashboard.granularity')"
            :options="granularityOptions"
            @update:model-value="onGranularityUpdate"
            @change="$emit('granularityChange')"
          />
        </div>
        <button
          type="button"
          class="btn btn-secondary h-9 w-9 p-0"
          :disabled="loading"
          :title="t('common.refresh')"
          @click="$emit('refresh')"
        >
          <Icon name="refresh" size="sm" :class="{ 'animate-spin': loading }" />
          <span class="sr-only">{{ t('common.refresh') }}</span>
        </button>
      </div>
    </header>

    <div class="grid min-w-0 grid-cols-1 gap-4 xl:grid-cols-2">
      <article class="card relative min-w-0 p-4 sm:p-5">
        <div class="mb-5 flex items-start justify-between gap-3">
          <div>
            <h3 class="text-base font-semibold">{{ t('dashboard.modelDistribution') }}</h3>
            <p class="mt-1 text-xs text-gray-500 dark:text-dark-300">{{ t('dashboard.modelDistributionDesc') }}</p>
          </div>
        </div>

        <div v-if="loading" class="flex h-64 items-center justify-center">
          <LoadingSpinner size="md" />
        </div>

        <div v-else-if="modelData" class="model-usage flex min-h-64 items-center gap-4">
          <div class="relative h-36 w-36 shrink-0">
            <Doughnut :data="modelData" :options="doughnutOptions" />
            <div class="pointer-events-none absolute inset-0 flex flex-col items-center justify-center">
              <span class="text-2xl font-semibold text-gray-950 dark:text-white">{{ models.length }}</span>
              <span class="text-xs font-medium text-gray-500 dark:text-dark-300">{{ t('dashboard.modelsUsed') }}</span>
            </div>
          </div>

          <div class="max-h-64 w-full min-w-0 flex-1 overflow-auto">
            <table class="w-full text-xs" :aria-label="t('dashboard.modelDistribution')">
              <thead class="sticky top-0 bg-white text-gray-500 dark:bg-dark-900 dark:text-gray-400">
                <tr>
                  <th class="pb-2 text-left font-semibold">{{ t('dashboard.model') }}</th>
                  <th class="pb-2 pl-3 text-right font-medium">{{ t('dashboard.requests') }}</th>
                  <th class="pb-2 pl-3 text-right font-medium">{{ t('dashboard.tokens') }}</th>
                  <th class="pb-2 pl-3 text-right font-medium">{{ t('dashboard.actual') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr
                  v-for="(model, index) in models"
                  :key="model.model"
                  class="border-t border-gray-100 transition-colors hover:bg-gray-50/80 dark:border-dark-700 dark:hover:bg-dark-800/60"
                >
                  <td class="max-w-[130px] truncate py-2.5 pr-2 font-medium text-gray-900 dark:text-white" :title="model.model">
                    <span class="mr-1.5 inline-block h-2 w-2 rounded-full" :style="{ backgroundColor: chartPalette[index % chartPalette.length] }"></span>
                    {{ model.model }}
                  </td>
                  <td class="py-2.5 pl-3 text-right tabular-nums text-gray-600 dark:text-gray-400">{{ formatNumber(model.requests) }}</td>
                  <td class="py-2.5 pl-3 text-right tabular-nums text-gray-600 dark:text-gray-400">{{ formatTokens(model.total_tokens) }}</td>
                  <td class="py-2.5 pl-3 text-right tabular-nums font-medium text-primary-700 dark:text-primary-300">${{ formatCost(model.actual_cost) }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <div v-else class="flex min-h-64 flex-col items-center justify-center text-center">
          <p class="mt-3 text-sm font-semibold text-gray-800 dark:text-gray-200">{{ t('dashboard.noDataAvailable') }}</p>
          <p class="mt-1 text-xs text-gray-500 dark:text-dark-300">{{ t('dashboard.noChartDataHint') }}</p>
        </div>
      </article>

      <TokenUsageTrend :trend-data="trend" :loading="loading" />
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Doughnut } from 'vue-chartjs'
import {
  Chart as ChartJS,
  ArcElement,
  Tooltip,
  Legend,
} from 'chart.js'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import DateRangePicker from '@/components/common/DateRangePicker.vue'
import Select from '@/components/common/Select.vue'
import Icon from '@/components/icons/Icon.vue'
import TokenUsageTrend from '@/components/charts/TokenUsageTrend.vue'
import type { TrendDataPoint, ModelStat } from '@/types'
import {
  formatCostFixed as formatCost,
  formatNumberLocaleString as formatNumber,
  formatTokensK as formatTokens,
} from '@/utils/format'

ChartJS.register(ArcElement, Tooltip, Legend)

const props = defineProps<{
  loading: boolean
  startDate: string
  endDate: string
  granularity: 'day' | 'hour'
  trend: TrendDataPoint[]
  models: ModelStat[]
}>()

const emit = defineEmits<{
  'update:startDate': [value: string]
  'update:endDate': [value: string]
  'update:granularity': [value: 'day' | 'hour']
  dateRangeChange: [value: unknown]
  granularityChange: []
  refresh: []
}>()

const { t } = useI18n()
const granularityOptions = computed(() => [
  { value: 'day', label: t('dashboard.day') },
  { value: 'hour', label: t('dashboard.hour') },
])

function onGranularityUpdate(value: string | number | boolean | null) {
  if (value === 'day' || value === 'hour') {
    emit('update:granularity', value)
  }
}

const chartPalette = ['#057b96', '#83bfcf', '#364d5e', '#8ca1b4', '#518c87', '#aacfc9']
const modelData = computed(() => {
  if (!props.models.length) return null
  return {
    labels: props.models.map((model) => model.model),
    datasets: [{
      data: props.models.map((model) => model.total_tokens),
      backgroundColor: props.models.map((_, index) => chartPalette[index % chartPalette.length]),
      borderWidth: 0,
      hoverOffset: 5,
    }],
  }
})

const doughnutOptions = computed(() => ({
  responsive: true,
  maintainAspectRatio: false,
  cutout: '88%',
  plugins: {
    legend: { display: false },
    tooltip: {
      callbacks: {
        label: (context: { label?: string; parsed: number }) =>
          `${context.label || ''}: ${formatTokens(context.parsed)} ${t('dashboard.tokens')}`,
      },
    },
  },
}))
</script>

<style scoped>
/* 图表宽度取决于侧栏和父列，窄容器下把数据表移到圆环下方。 */
article {
  container-type: inline-size;
}

@container (max-width: 30rem) {
  .model-usage {
    flex-direction: column;
  }
}
</style>
