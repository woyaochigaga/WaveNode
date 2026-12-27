<template>
  <article class="card min-w-0 p-4 sm:p-5">
    <div class="mb-5 flex items-start justify-between gap-3">
      <div>
        <h3 class="text-base font-semibold">{{ t('dashboard.tokenUsageTrend') }}</h3>
        <p class="mt-1 text-xs text-gray-500 dark:text-dark-300">{{ t('dashboard.tokenUsageTrendDesc') }}</p>
      </div>
    </div>
    <div v-if="loading" class="flex h-64 items-center justify-center">
      <LoadingSpinner />
    </div>
    <div v-else-if="trendData.length > 0 && chartData" class="h-64">
      <Line :data="chartData" :options="lineOptions" />
    </div>
    <div
      v-else
      class="flex h-64 flex-col items-center justify-center text-center"
    >
      <p class="mt-3 text-sm font-semibold text-gray-800 dark:text-gray-200">{{ t('dashboard.noDataAvailable') }}</p>
      <p class="mt-1 text-xs text-gray-500 dark:text-dark-300">{{ t('dashboard.noChartDataHint') }}</p>
    </div>
  </article>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  Chart as ChartJS,
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  Title,
  Tooltip,
  Legend
} from 'chart.js'
import { Line } from 'vue-chartjs'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import type { TrendDataPoint } from '@/types'

ChartJS.register(
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  Title,
  Tooltip,
  Legend
)

const { t } = useI18n()

const props = defineProps<{
  trendData: TrendDataPoint[]
  loading?: boolean
}>()

const isDarkMode = ref(document.documentElement.classList.contains('dark'))
let themeObserver: MutationObserver | null = null

// Chart.js 不会自动响应根节点 class 变化，这里同步主题状态以实时更新坐标与网格颜色。
onMounted(() => {
  themeObserver = new MutationObserver(() => {
    isDarkMode.value = document.documentElement.classList.contains('dark')
  })
  themeObserver.observe(document.documentElement, { attributes: true, attributeFilter: ['class'] })
})

onBeforeUnmount(() => {
  themeObserver?.disconnect()
})

const chartColors = computed(() => ({
  text: isDarkMode.value ? '#e5e7eb' : '#374151',
  grid: isDarkMode.value ? 'rgba(148, 163, 184, 0.14)' : 'rgba(148, 163, 184, 0.22)',
  input: isDarkMode.value ? '#58d4ee' : '#017692',
  output: isDarkMode.value ? '#e2ecf0' : '#33414a',
  cacheCreation: isDarkMode.value ? '#86a4c5' : '#6686a7',
  cacheRead: isDarkMode.value ? '#60aaa3' : '#518c87',
  cacheHitRate: isDarkMode.value ? '#94a3b8' : '#546070'
}))

const chartData = computed(() => {
  if (!props.trendData?.length) return null

  return {
    labels: props.trendData.map((d) => d.date),
    datasets: [
      {
        label: t('dashboard.input'),
        data: props.trendData.map((d) => d.input_tokens),
        borderColor: chartColors.value.input,
        backgroundColor: `${chartColors.value.input}20`,
        fill: false,
        tension: 0,
        pointRadius: props.trendData.length === 1 ? 3 : 0,
        pointHoverRadius: 4,
        borderWidth: 2,
      },
      {
        label: t('dashboard.output'),
        data: props.trendData.map((d) => d.output_tokens),
        borderColor: chartColors.value.output,
        backgroundColor: `${chartColors.value.output}20`,
        fill: false,
        tension: 0,
        pointRadius: props.trendData.length === 1 ? 3 : 0,
        pointHoverRadius: 4,
        borderWidth: 2,
      },
      {
        label: t('usage.cacheCreationTokensLabel'),
        data: props.trendData.map((d) => d.cache_creation_tokens),
        borderColor: chartColors.value.cacheCreation,
        backgroundColor: `${chartColors.value.cacheCreation}20`,
        fill: false,
        tension: 0,
        pointRadius: props.trendData.length === 1 ? 3 : 0,
        pointHoverRadius: 4,
        borderWidth: 1.5,
      },
      {
        label: t('usage.cacheReadTokensLabel'),
        data: props.trendData.map((d) => d.cache_read_tokens),
        borderColor: chartColors.value.cacheRead,
        backgroundColor: `${chartColors.value.cacheRead}20`,
        fill: false,
        tension: 0,
        pointRadius: props.trendData.length === 1 ? 3 : 0,
        pointHoverRadius: 4,
        borderWidth: 1.5,
      },
      {
        label: t('usage.cacheHitRate'),
        data: props.trendData.map((d) => {
          const totalPromptTokens = d.input_tokens + d.cache_read_tokens + d.cache_creation_tokens
          return totalPromptTokens > 0 ? (d.cache_read_tokens / totalPromptTokens) * 100 : 0
        }),
        borderColor: chartColors.value.cacheHitRate,
        backgroundColor: `${chartColors.value.cacheHitRate}20`,
        borderDash: [5, 5],
        fill: false,
        tension: 0,
        pointRadius: props.trendData.length === 1 ? 3 : 0,
        pointHoverRadius: 4,
        borderWidth: 1.5,
        yAxisID: 'yPercent'
      }
    ]
  }
})

const lineOptions = computed(() => ({
  responsive: true,
  maintainAspectRatio: false,
  interaction: {
    intersect: false,
    mode: 'index' as const
  },
  plugins: {
    legend: {
      position: 'top' as const,
      labels: {
        color: chartColors.value.text,
        usePointStyle: true,
        pointStyle: 'circle',
        pointStyleWidth: 7,
        boxHeight: 7,
        padding: 15,
        font: {
          size: 11
        }
      }
    },
    tooltip: {
      callbacks: {
        label: (context: any) => {
          if (context.dataset.yAxisID === 'yPercent') {
            return `${context.dataset.label}: ${context.raw.toFixed(1)}%`
          }
          return `${context.dataset.label}: ${formatTokens(context.raw)}`
        },
        footer: (tooltipItems: any) => {
          const dataIndex = tooltipItems[0]?.dataIndex
          if (dataIndex !== undefined && props.trendData[dataIndex]) {
            const data = props.trendData[dataIndex]
            return `${t('dashboard.actual')}: $${formatCost(data.actual_cost)} | ${t('dashboard.standard')}: $${formatCost(data.cost)}`
          }
          return ''
        }
      }
    }
  },
  scales: {
    x: {
      grid: { display: false },
      ticks: {
        maxTicksLimit: 6,
        maxRotation: 0,
        color: chartColors.value.text,
        font: {
          size: 11
        }
      }
    },
    y: {
      grid: {
        color: chartColors.value.grid
      },
      ticks: {
        maxTicksLimit: 5,
        color: chartColors.value.text,
        font: {
          size: 11
        },
        callback: (value: string | number) => formatTokens(Number(value))
      }
    },
    yPercent: {
      position: 'right' as const,
      min: 0,
      max: 100,
      grid: {
        drawOnChartArea: false
      },
      ticks: {
        stepSize: 25,
        color: chartColors.value.cacheHitRate,
        font: {
          size: 11
        },
        callback: (value: string | number) => `${value}%`
      }
    }
  }
}))

const formatTokens = (value: number): string => {
  if (value >= 1_000_000_000) {
    return `${(value / 1_000_000_000).toFixed(2)}B`
  } else if (value >= 1_000_000) {
    return `${(value / 1_000_000).toFixed(2)}M`
  } else if (value >= 1_000) {
    return `${(value / 1_000).toFixed(2)}K`
  }
  return value.toLocaleString()
}

const formatCost = (value: number): string => {
  if (value >= 1000) {
    return (value / 1000).toFixed(2) + 'K'
  } else if (value >= 1) {
    return value.toFixed(2)
  } else if (value >= 0.01) {
    return value.toFixed(3)
  }
  return value.toFixed(4)
}
</script>
