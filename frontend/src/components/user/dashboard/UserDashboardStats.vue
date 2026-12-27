<template>
  <div class="min-w-0 space-y-4">
    <section aria-labelledby="user-primary-metrics">
      <h2 id="user-primary-metrics" class="sr-only">{{ t('dashboard.accountOverview') }}</h2>
      <div
        class="dashboard-metrics-grid grid grid-cols-2"
        :class="isSimple ? 'sm:grid-cols-3 [&>*:last-child]:col-span-2 sm:[&>*:last-child]:col-span-1' : 'md:grid-cols-4'"
      >
        <DashboardMetricCard
          v-if="!isSimple"
          :label="t('dashboard.balance')"
          :help="t('dashboard.balanceHelp')"
          featured
        >
          <template #value>{{ t('payment.pointsAmount', { amount: formatPoints(balance) }) }}</template>
          {{ t('dashboard.availableToSpend') }}
        </DashboardMetricCard>

        <DashboardMetricCard
          :label="t('dashboard.todayRequests')"
          :value="formatNumber(stats.today_requests || 0)"
          :help="t('dashboard.todayRequestsHelp')"
        >
          {{ t('dashboard.allTime') }} {{ formatNumber(stats.total_requests || 0) }}
        </DashboardMetricCard>

        <DashboardMetricCard
          :label="t('dashboard.todayActualCost')"
        >
          <template #value>${{ formatCost(stats.today_actual_cost || 0) }}</template>
          <template #help>
            <p class="font-semibold text-white">{{ t('dashboard.costHelpTitle') }}</p>
            <p class="mt-1 text-gray-200">{{ t('dashboard.actualCostHelp') }}</p>
            <p class="mt-1 text-gray-200">{{ t('dashboard.standardCostHelp') }}</p>
          </template>
          <span class="font-medium">{{ t('dashboard.allTime') }} ${{ formatCost(stats.total_actual_cost || 0) }}</span>
          <span class="metric-divider">/</span>
          <span>{{ t('dashboard.standard') }} ${{ formatCost(stats.today_cost || 0) }}</span>
        </DashboardMetricCard>

        <DashboardMetricCard
          :label="t('dashboard.performance')"
        >
          <template #value>
            <span>{{ formatTokens(stats.rpm || 0) }}</span>
            <span class="ml-1 text-sm font-semibold text-gray-500 dark:text-dark-300">RPM</span>
          </template>
          <template #help>
            <p class="font-semibold text-white">{{ t('dashboard.rpmHelpTitle') }}</p>
            <p class="mt-1 text-gray-200">{{ t('dashboard.rpmHelp') }}</p>
            <p class="mt-2 font-semibold text-white">{{ t('dashboard.tpmHelpTitle') }}</p>
            <p class="mt-1 text-gray-200">{{ t('dashboard.tpmHelp') }}</p>
            <p class="mt-2 text-primary-200">{{ t('dashboard.performanceWindowHelp') }}</p>
          </template>
          <span class="font-medium">{{ formatTokens(stats.tpm || 0) }} TPM</span>
        </DashboardMetricCard>
      </div>
    </section>

    <section aria-labelledby="user-usage-details">
      <h2 id="user-usage-details" class="sr-only">{{ t('dashboard.resourceUsage') }}</h2>
      <div class="dashboard-metrics-grid dashboard-metrics-grid--compact grid grid-cols-2 md:grid-cols-4">
        <DashboardMetricCard
          :label="t('dashboard.apiKeys')"
          :value="formatNumber(stats.total_api_keys || 0)"
          :help="t('dashboard.apiKeysHelp')"
        >
          <span class="font-medium">{{ stats.active_api_keys || 0 }} {{ t('common.active') }}</span>
        </DashboardMetricCard>

        <DashboardMetricCard
          :label="t('dashboard.todayTokens')"
          :value="formatTokens(stats.today_tokens || 0)"
          :help="t('dashboard.tokensHelp')"
        >
          {{ t('dashboard.input') }} {{ formatTokens(stats.today_input_tokens || 0) }}
          <span class="metric-divider">/</span>
          {{ t('dashboard.output') }} {{ formatTokens(stats.today_output_tokens || 0) }}
        </DashboardMetricCard>

        <DashboardMetricCard
          :label="t('dashboard.totalTokens')"
          :value="formatTokens(stats.total_tokens || 0)"
          :help="t('dashboard.totalTokensHelp')"
        >
          {{ t('dashboard.cache') }}
          {{ formatTokens((stats.total_cache_creation_tokens || 0) + (stats.total_cache_read_tokens || 0)) }}
        </DashboardMetricCard>

        <DashboardMetricCard
          :label="t('dashboard.avgResponse')"
          :value="formatDuration(stats.average_duration_ms || 0)"
          :help="t('dashboard.avgResponseHelp')"
        >
          {{ t('dashboard.averageTime') }}
        </DashboardMetricCard>
      </div>
    </section>

    <section v-if="!isSimple && platformCards.length" aria-labelledby="platform-breakdown">
      <header class="mb-3 flex flex-wrap items-center justify-between gap-2">
        <h2 id="platform-breakdown" class="text-base font-semibold">{{ t('dashboard.platformBreakdown') }}</h2>
        <span class="text-xs text-gray-500 dark:text-dark-300">{{ t('dashboard.platformCount', { count: platformCount }) }}</span>
      </header>

      <!-- 平台按行对齐，只有配置了额度的平台才占用进度条区域。 -->
      <div class="card divide-y divide-gray-200 tabular-nums dark:divide-dark-700">
        <article
          v-for="item in platformCards"
          :key="item.platform"
          data-testid="platform-card"
          :data-platform="item.platform"
          class="min-w-0 px-4 py-3"
        >
          <div class="platform-row">
            <div class="col-span-2 flex flex-wrap items-center gap-2 md:col-span-1">
              <h3 class="text-sm font-semibold">
                {{ item.isOther ? t('dashboard.platformOther') : platformLabel(item.platform) }}
              </h3>
              <span
                v-if="hasAnyLimit(item.quota) && !item.isOther"
                class="quota-state"
                :class="`quota-state--${quotaRisk(item.quota)}`"
              >
                {{ t(`dashboard.quotaState.${quotaRisk(item.quota)}`) }}
              </span>
            </div>
            <dl>
              <dt>{{ t('dashboard.totalActualCost') }}</dt>
              <dd>${{ formatCost(item.total_actual_cost) }}</dd>
            </dl>
            <dl>
              <dt>{{ t('dashboard.todayCost') }}</dt>
              <dd>${{ formatCost(item.today_actual_cost) }}</dd>
            </dl>
            <dl>
              <dt>{{ t('dashboard.requests') }}</dt>
              <dd>{{ item.isOther ? '—' : formatNumber(item.total_requests) }}</dd>
            </dl>
            <dl>
              <dt>{{ t('dashboard.tokens') }}</dt>
              <dd>{{ item.isOther ? '—' : formatTokens(item.total_tokens) }}</dd>
            </dl>
          </div>

          <div
            v-if="hasAnyLimit(item.quota) && !item.isOther"
            class="mt-4 grid gap-4 md:grid-cols-[minmax(7rem,1fr)_repeat(3,minmax(0,1.4fr))]"
          >
            <div class="flex items-center gap-1">
              <p class="text-xs font-medium text-gray-500 dark:text-dark-300">
                {{ t('dashboard.platformQuota.title') }}
              </p>
              <HelpTooltip :content="t('dashboard.platformQuota.help')" width-class="w-72" />
            </div>

            <template v-for="window in quotaWindows" :key="window">
              <div v-if="getQuotaLimit(item.quota, window) != null" class="space-y-1.5">
                <!-- 限额为 0 表示该时间窗口完全禁用。 -->
                <template v-if="getQuotaLimit(item.quota, window) === 0">
                  <div class="flex flex-wrap items-center justify-between gap-x-2 text-xs">
                    <span class="text-gray-600 dark:text-gray-300">{{ t(`dashboard.platformQuota.${window}`) }}</span>
                    <span class="tabular-nums text-red-500">{{ t('dashboard.platformQuota.disabled') }}</span>
                  </div>
                  <div
                    class="h-1.5 w-full overflow-hidden rounded-full bg-gray-200 dark:bg-dark-700"
                    role="progressbar"
                    :aria-label="t(`dashboard.platformQuota.${window}`)"
                    aria-valuenow="100"
                    aria-valuemin="0"
                    aria-valuemax="100"
                  >
                    <div class="h-full w-full rounded-full bg-red-500"></div>
                  </div>
                </template>

                <!-- 正常配额同时展示金额与百分比，避免用户自行计算。 -->
                <template v-else>
                  <div class="flex flex-wrap items-center justify-between gap-x-2 text-xs">
                    <span class="text-gray-600 dark:text-gray-300">{{ t(`dashboard.platformQuota.${window}`) }}</span>
                    <span class="tabular-nums text-gray-700 dark:text-gray-200">
                      ${{ formatUsd(getQuotaUsage(item.quota, window)) }} /
                      ${{ formatUsd(getQuotaLimit(item.quota, window) || 0) }}
                    </span>
                  </div>
                  <div
                    class="h-1.5 w-full overflow-hidden rounded-full bg-gray-200 dark:bg-dark-700"
                    role="progressbar"
                    :aria-label="t(`dashboard.platformQuota.${window}`)"
                    :aria-valuenow="getQuotaPercent(item.quota, window)"
                    aria-valuemin="0"
                    aria-valuemax="100"
                  >
                    <div
                      class="h-full rounded-full transition-all"
                      :class="quotaBarClass(getQuotaPercent(item.quota, window))"
                      :style="{ width: `${getQuotaPercent(item.quota, window)}%` }"
                    ></div>
                  </div>
                  <p class="flex flex-wrap items-center justify-between gap-x-2 text-xs text-gray-500 dark:text-dark-300">
                    <span>{{ getQuotaPercent(item.quota, window) }}%</span>
                    <span v-if="getQuotaResetAt(item.quota, window)">
                      {{ t('dashboard.platformQuota.resetsAt', { time: formatResetTime(getQuotaResetAt(item.quota, window)) }) }}
                    </span>
                  </p>
                </template>
              </div>
            </template>
          </div>
        </article>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import DashboardMetricCard from '@/components/common/DashboardMetricCard.vue'
import { formatPoints } from '@/utils/points'
import HelpTooltip from '@/components/common/HelpTooltip.vue'
import type { PlatformDashboardStats, UserDashboardStats as UserStatsType } from '@/api/usage'
import type { PlatformQuotaItem } from '@/types'

interface FusedPlatformCard {
  platform: string
  total_actual_cost: number
  today_actual_cost: number
  total_requests: number
  total_tokens: number
  isOther?: boolean
  quota?: PlatformQuotaItem
}

const props = defineProps<{
  stats: UserStatsType
  balance: number
  isSimple: boolean
  platformQuotas?: PlatformQuotaItem[] | null
}>()

const { t } = useI18n()
const quotaWindows = ['daily', 'weekly', 'monthly'] as const
type QuotaWindow = (typeof quotaWindows)[number]
type QuotaField = `${QuotaWindow}_limit_usd` | `${QuotaWindow}_usage_usd` | `${QuotaWindow}_window_resets_at`

const PLATFORM_LABELS: Record<string, string> = {
  anthropic: 'Claude',
  openai: 'OpenAI',
  gemini: 'Gemini',
  antigravity: 'Antigravity',
  grok: 'Grok',
  kimi: 'Kimi',
  zhipu: 'Zhipu GLM',
  deepseek: 'DeepSeek',
  minimax: 'MiniMax',
}

const platformLabel = (platform: string) => PLATFORM_LABELS[platform] ?? platform

// 后端按平台聚合时可能无法归属少量记录，这里用“其他”补足差值，避免总额对不上。
const OTHER_THRESHOLD = 0.0001
const platformCards = computed<FusedPlatformCard[]>(() => {
  const byPlatform = new Map<string, PlatformDashboardStats>()
  for (const item of props.stats.by_platform ?? []) byPlatform.set(item.platform, item)

  const byQuota = new Map<string, PlatformQuotaItem>()
  for (const quota of props.platformQuotas ?? []) byQuota.set(quota.platform, quota)

  const platforms = new Set<string>(byPlatform.keys())
  for (const [platform, quota] of byQuota) {
    if (hasAnyLimit(quota)) platforms.add(platform)
  }

  const platformOrder = ['anthropic', 'openai', 'gemini', 'antigravity', 'grok']
  const cards: FusedPlatformCard[] = []

  for (const platform of platforms) {
    const platformStats = byPlatform.get(platform)
    cards.push({
      platform,
      total_actual_cost: platformStats?.total_actual_cost ?? 0,
      today_actual_cost: platformStats?.today_actual_cost ?? 0,
      total_requests: platformStats?.total_requests ?? 0,
      total_tokens: platformStats?.total_tokens ?? 0,
      quota: byQuota.get(platform),
    })
  }

  cards.sort((left, right) => {
    const leftIndex = platformOrder.indexOf(left.platform)
    const rightIndex = platformOrder.indexOf(right.platform)
    if (leftIndex === -1 && rightIndex === -1) return left.platform.localeCompare(right.platform)
    if (leftIndex === -1) return 1
    if (rightIndex === -1) return -1
    return leftIndex - rightIndex
  })

  const summedTotal = cards.reduce((sum, card) => sum + card.total_actual_cost, 0)
  const summedToday = cards.reduce((sum, card) => sum + card.today_actual_cost, 0)
  const remainingTotal = Math.max(0, props.stats.total_actual_cost - summedTotal)
  const remainingToday = Math.max(0, props.stats.today_actual_cost - summedToday)

  if (remainingTotal > OTHER_THRESHOLD || remainingToday > OTHER_THRESHOLD) {
    cards.push({
      platform: '__other__',
      total_actual_cost: remainingTotal,
      today_actual_cost: remainingToday,
      total_requests: 0,
      total_tokens: 0,
      isOther: true,
    })
  }

  return cards
})

const platformCount = computed(() => platformCards.value.filter((card) => !card.isOther).length)

function quotaVal(quota: PlatformQuotaItem | undefined, key: QuotaField): PlatformQuotaItem[QuotaField] {
  return quota?.[key]
}

function hasAnyLimit(quota: PlatformQuotaItem | undefined): boolean {
  if (!quota) return false
  return quota.daily_limit_usd != null || quota.weekly_limit_usd != null || quota.monthly_limit_usd != null
}

function getQuotaLimit(quota: PlatformQuotaItem | undefined, window: QuotaWindow): number | null {
  const value = quotaVal(quota, `${window}_limit_usd`)
  return typeof value === 'number' ? value : null
}

function getQuotaUsage(quota: PlatformQuotaItem | undefined, window: QuotaWindow): number {
  const value = quotaVal(quota, `${window}_usage_usd`)
  return typeof value === 'number' && Number.isFinite(value) ? value : 0
}

function getQuotaResetAt(quota: PlatformQuotaItem | undefined, window: QuotaWindow): string {
  const value = quotaVal(quota, `${window}_window_resets_at`)
  return typeof value === 'string' ? value : ''
}

function calcPercent(usage: number, limit: number): number {
  if (!limit || limit <= 0) return 0
  return Math.min(100, Math.max(0, Math.round((usage / limit) * 100)))
}

function getQuotaPercent(quota: PlatformQuotaItem | undefined, window: QuotaWindow): number {
  return calcPercent(getQuotaUsage(quota, window), getQuotaLimit(quota, window) ?? 0)
}

function quotaBarClass(percent: number): string {
  if (percent >= 95) return 'bg-red-500'
  if (percent >= 75) return 'bg-amber-500'
  return 'bg-emerald-500'
}

type QuotaRisk = 'disabled' | 'critical' | 'warning' | 'healthy'

// 卡片状态取三个时间窗口里最需要关注的一档，用户一眼就能找到配额风险。
function quotaRisk(quota: PlatformQuotaItem | undefined): QuotaRisk {
  if (!quota) return 'healthy'
  const limits = quotaWindows
    .map((window) => getQuotaLimit(quota, window))
    .filter((limit): limit is number => limit != null)
  if (limits.some((limit) => limit === 0)) return 'disabled'

  const maxPercent = quotaWindows.reduce(
    (maximum, window) => Math.max(maximum, getQuotaPercent(quota, window)),
    0,
  )
  if (maxPercent >= 95) return 'critical'
  if (maxPercent >= 75) return 'warning'
  return 'healthy'
}

const usdFormatter = new Intl.NumberFormat('en-US', {
  minimumFractionDigits: 2,
  maximumFractionDigits: 2,
})

function formatUsd(value: number): string {
  if (!Number.isFinite(value)) return '0.00'
  return usdFormatter.format(value)
}

function formatResetTime(iso: string): string {
  if (!iso) return ''
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return iso
  return date.toLocaleString(undefined, {
    month: 'numeric',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  })
}

const formatNumber = (value: number) => value.toLocaleString()
const formatCost = (value: number) => value.toFixed(4)
const formatTokens = (value: number) => {
  if (value >= 1_000_000) return `${(value / 1_000_000).toFixed(1)}M`
  if (value >= 1000) return `${(value / 1000).toFixed(1)}K`
  return value.toString()
}
const formatDuration = (ms: number) => ms >= 1000 ? `${(ms / 1000).toFixed(2)}s` : `${ms.toFixed(0)}ms`
</script>

<style scoped>
.metric-divider {
  margin-inline: .3rem;
  color: var(--wn-muted);
}

.platform-row {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: .75rem;
  align-items: center;
  color: var(--wn-ink);
  overflow-wrap: anywhere;
}

.platform-row dt {
  color: var(--wn-muted);
  font-size: .75rem;
}

.platform-row dd {
  margin-top: .125rem;
  font-size: .875rem;
  font-weight: 600;
}

.quota-state {
  font-size: .75rem;
  font-weight: 500;
}

.quota-state--healthy { color: var(--wn-accent); }
.quota-state--warning { @apply text-amber-700 dark:text-amber-300; }
.quota-state--critical,
.quota-state--disabled { @apply text-red-700 dark:text-red-300; }

@media (min-width: 768px) {
  .platform-row {
    grid-template-columns: minmax(0, 1.35fr) repeat(4, minmax(0, 1fr));
  }

  .platform-row dl {
    text-align: right;
  }
}
</style>
