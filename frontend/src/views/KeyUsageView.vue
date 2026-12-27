<template>
  <div class="usage-page">
    <PublicHeader />
    <main class="wn-wrap usage-main">
      <form ref="queryForm" class="usage-query" autocomplete="off" @submit.prevent="queryKey">
        <header class="usage-heading">
          <h1>{{ t('keyUsage.title') }}</h1>
          <p>{{ t('keyUsage.subtitle') }}</p>
        </header>
        <div class="usage-entry">
          <div class="key-field">
            <Icon name="key" size="md" aria-hidden="true" />
            <input
              v-model="apiKey"
              :type="keyVisible ? 'text' : 'password'"
              :placeholder="t('keyUsage.placeholder')"
              :aria-label="t('keyUsage.enterApiKey')"
              aria-describedby="usage-privacy"
              spellcheck="false"
              autocapitalize="off"
              autocomplete="off"
              :disabled="isQuerying"
              @input="clearUsage"
              @keydown.enter.prevent="queryForm?.requestSubmit()"
            />
            <button
              type="button"
              :aria-label="t(keyVisible ? 'keyUsage.hideKey' : 'keyUsage.showKey')"
              :title="t(keyVisible ? 'keyUsage.hideKey' : 'keyUsage.showKey')"
              @click="keyVisible = !keyVisible"
            >
              <Icon :name="keyVisible ? 'eyeOff' : 'eye'" size="md" />
            </button>
          </div>
          <button type="submit" class="btn btn-primary usage-submit" :disabled="isQuerying">
            <Icon name="search" size="md" aria-hidden="true" />
            {{ t(isQuerying ? 'keyUsage.querying' : 'keyUsage.query') }}
          </button>
        </div>
        <p id="usage-privacy">{{ t('keyUsage.privacyNote') }}</p>

        <!-- 日期范围仅作用于模型统计，按日明细使用独立的 7、30、90 天窗口。 -->
        <div v-if="showDatePicker" class="date-range">
          <span>{{ t('keyUsage.dateRange') }}</span>
          <div role="group" :aria-label="t('keyUsage.dateRange')" class="range-switch">
            <button
              v-for="range in dateRanges"
              :key="range.key"
              type="button"
              :aria-pressed="currentRange === range.key"
              :disabled="isQuerying"
              @click="setDateRange(range.key)"
            >{{ range.label }}</button>
          </div>
          <div v-if="currentRange === 'custom'" class="custom-date">
            <input
              v-model="customStartDate"
              type="date"
              :max="customEndDate || undefined"
              :aria-label="t('dates.startDate')"
              :disabled="isQuerying"
              required
            />
            <input
              v-model="customEndDate"
              type="date"
              :min="customStartDate || undefined"
              :aria-label="t('dates.endDate')"
              :disabled="isQuerying"
              required
            />
            <button type="submit" class="btn btn-primary apply-date" :disabled="isQuerying">{{ t('keyUsage.apply') }}</button>
          </div>
        </div>
      </form>

      <p v-if="isQuerying" class="usage-state" role="status">{{ t('keyUsage.querying') }}</p>
      <div v-else-if="resultData" class="usage-results">
        <section class="usage-panel usage-balance">
          <div class="panel-heading">
            <h2>{{ t('keyUsage.detailInfo') }}</h2>
            <span v-if="statusInfo" class="usage-status">
              {{ statusInfo.label }}
              <strong :class="statusInfo.isActive ? 'is-active' : 'is-error'">{{ statusInfo.statusText }}</strong>
            </span>
          </div>
          <div v-if="limits.length" class="usage-limits">
            <div v-for="limit in limits" :key="limit.title" class="usage-limit">
              <div>{{ limit.title }}</div>
              <strong>{{ limit.amount }}</strong>
              <template v-if="!limit.isBalance">
                <div class="usage-progress">
                  <progress max="100" :value="limit.pct" :aria-label="limit.title" :class="limitColor(limit.pct)" />
                  <span>{{ t('keyUsage.used') }} {{ limit.pct }}%</span>
                </div>
                <span v-if="limit.resetAt" class="reset-time">
                  <Icon name="clock" size="sm" aria-hidden="true" />
                  {{ formatResetTime(limit.resetAt) }}
                </span>
              </template>
            </div>
          </div>
          <dl v-if="detailRows.length" class="usage-details">
            <div v-for="row in detailRows" :key="row.label">
              <dt>{{ row.label }}</dt>
              <dd :class="row.valueClass">{{ row.value }}</dd>
            </div>
          </dl>
        </section>

        <section v-if="usageStatCells.length" class="usage-panel usage-overview">
          <h2>{{ t('keyUsage.tokenStats') }}</h2>
          <dl class="usage-stats">
            <div v-for="cell in usageStatCells" :key="cell.label">
              <dt>{{ cell.label }}</dt>
              <dd>{{ cell.value }}</dd>
            </div>
          </dl>
        </section>

        <section v-if="showDailyUsage" class="usage-panel">
          <div class="panel-heading">
            <h2>{{ t('keyUsage.dailyDetail') }}</h2>
            <div class="range-switch" role="group" :aria-label="t('keyUsage.dailyDetail')">
              <button
                v-for="option in dailyUsageOptions"
                :key="option.value"
                type="button"
                :aria-pressed="dailyUsageDays === option.value"
                @click="setDailyUsageDays(option.value)"
              >{{ option.label }}</button>
            </div>
          </div>
          <div v-if="dailyUsageRows.length" class="usage-table" role="region" :aria-label="t('keyUsage.dailyDetail')" tabindex="0">
            <table>
              <thead>
                <tr>
                  <th scope="col">{{ t('keyUsage.date') }}</th>
                  <th scope="col">{{ t('keyUsage.requests') }}</th>
                  <th scope="col">{{ t('keyUsage.inputTokens') }}</th>
                  <th scope="col">{{ t('keyUsage.outputTokens') }}</th>
                  <th scope="col">{{ t('keyUsage.cacheReadTokens') }}</th>
                  <th scope="col">{{ t('keyUsage.cacheWriteTokens') }}</th>
                  <th scope="col">{{ t('keyUsage.cost') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="row in dailyUsageRows" :key="row.date">
                  <td>{{ row.date }}</td>
                  <td>{{ fmtNum(row.requests) }}</td>
                  <td>{{ fmtNum(row.input_tokens) }}</td>
                  <td>{{ fmtNum(row.output_tokens) }}</td>
                  <td>{{ fmtNum(row.cache_read_tokens) }}</td>
                  <td>{{ fmtNum(row.cache_write_tokens) }}</td>
                  <td>{{ usd(row.actual_cost ?? row.cost) }}</td>
                </tr>
              </tbody>
            </table>
          </div>
          <p v-else class="usage-state">{{ t('keyUsage.noDailyUsage') }}</p>
        </section>

        <section v-if="modelStats.length" class="usage-panel">
          <h2>{{ t('keyUsage.modelStats') }}</h2>
          <div class="usage-table" role="region" :aria-label="t('keyUsage.modelStats')" tabindex="0">
            <table>
              <thead>
                <tr>
                  <th scope="col">{{ t('keyUsage.model') }}</th>
                  <th scope="col">{{ t('keyUsage.requests') }}</th>
                  <th scope="col">{{ t('keyUsage.inputTokens') }}</th>
                  <th scope="col">{{ t('keyUsage.outputTokens') }}</th>
                  <th scope="col">{{ t('keyUsage.cacheCreationTokens') }}</th>
                  <th scope="col">{{ t('keyUsage.cacheReadTokens') }}</th>
                  <th scope="col">{{ t('keyUsage.totalTokens') }}</th>
                  <th scope="col">{{ t('keyUsage.cost') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="(row, i) in modelStats" :key="i">
                  <td>{{ row.model || '-' }}</td>
                  <td>{{ fmtNum(row.requests) }}</td>
                  <td>{{ fmtNum(row.input_tokens) }}</td>
                  <td>{{ fmtNum(row.output_tokens) }}</td>
                  <td>{{ fmtNum(row.cache_creation_tokens) }}</td>
                  <td>{{ fmtNum(row.cache_read_tokens) }}</td>
                  <td>{{ fmtNum(row.total_tokens) }}</td>
                  <td>{{ usd(row.actual_cost ?? row.cost) }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores'
import { FeatureFlags, resolveFeatureFlag } from '@/utils/featureFlags'
import PublicHeader from '@/components/home/PublicHeader.vue'
import Icon from '@/components/icons/Icon.vue'
import { buildGatewayUrl } from '@/api/client'
import { formatDateLocalInput } from '@/utils/format'

const { t, locale } = useI18n()
const appStore = useAppStore()
const subscriptionFeatureEnabled = computed(() => resolveFeatureFlag(appStore.cachedPublicSettings, FeatureFlags.subscription))

const queryForm = ref<HTMLFormElement | null>(null)
const apiKey = ref('')
const keyVisible = ref(false)
const isQuerying = ref(false)
const showDatePicker = ref(false)
// eslint-disable-next-line @typescript-eslint/no-explicit-any
const resultData = ref<any>(null)
const now = ref(new Date())
let resetTimer: ReturnType<typeof setInterval> | null = null

// 模型统计和按日明细的日期范围各自维护。

type DateRangeKey = 'today' | '7d' | '30d' | 'custom'
const currentRange = ref<DateRangeKey>('today')
const customStartDate = ref('')
const customEndDate = ref('')
const dailyUsageDays = ref<7 | 30 | 90>(30)

const dateRanges = computed(() => [
  { key: 'today' as const, label: t('keyUsage.dateRangeToday') },
  { key: '7d' as const, label: t('keyUsage.dateRange7d') },
  { key: '30d' as const, label: t('keyUsage.dateRange30d') },
  { key: 'custom' as const, label: t('keyUsage.dateRangeCustom') },
])

const dailyUsageOptions = computed(() => [
  { value: 7 as const, label: t('keyUsage.dateRange7d') },
  { value: 30 as const, label: t('keyUsage.dateRange30d') },
  { value: 90 as const, label: t('keyUsage.dateRange90d') },
])

// 更换密钥时清空上次查询结果，避免在下一次查询前误读旧账户数据。
function clearUsage() {
  resultData.value = null
  showDatePicker.value = false
  currentRange.value = 'today'
  dailyUsageDays.value = 30
}

function setDateRange(key: DateRangeKey) {
  currentRange.value = key
  if (key !== 'custom') {
    queryKey()
  }
}

function getDateParams(): string {
  const now = new Date()
  const params = new URLSearchParams()

  if (currentRange.value === 'custom') {
    if (customStartDate.value && customEndDate.value) {
      params.set('start_date', customStartDate.value)
      params.set('end_date', customEndDate.value)
    }
  } else {
    const end = formatDateLocalInput(now)
    let start: string
    switch (currentRange.value) {
      case 'today': start = end; break
      case '7d': start = formatDateLocalInput(new Date(now.getTime() - 7 * 86400000)); break
      case '30d': start = formatDateLocalInput(new Date(now.getTime() - 30 * 86400000)); break
      default: start = formatDateLocalInput(new Date(now.getTime() - 30 * 86400000))
    }
    params.set('start_date', start)
    params.set('end_date', end)
  }
  params.set('days', String(dailyUsageDays.value))
  params.set('timezone', getBrowserTimezone())
  return params.toString()
}

function setDailyUsageDays(days: 7 | 30 | 90) {
  if (dailyUsageDays.value === days) return
  dailyUsageDays.value = days
  if (resultData.value && apiKey.value.trim()) {
    queryKey()
  }
}

interface UsageLimit {
  title: string
  pct: number
  amount: string
  isBalance?: boolean
  resetAt?: string | null
}

const statusInfo = computed(() => {
  const data = resultData.value
  if (!data) return null

  if (data.mode === 'quota_limited') {
    const isValid = data.isValid !== false
    const statusMap: Record<string, string> = {
      active: t('keys.status.active'),
      quota_exhausted: t('keys.status.quota_exhausted'),
      expired: t('keys.status.expired'),
    }
    return {
      label: t('keyUsage.quotaMode'),
      statusText: statusMap[data.status] || data.status || t('common.unknown'),
      isActive: isValid && data.status === 'active',
    }
  }

  return {
    label: data.planName || t('keyUsage.walletBalance'),
    statusText: t('keys.status.active'),
    isActive: true,
  }
})

const limits = computed<UsageLimit[]>(() => {
  const data = resultData.value
  if (!data) return []

  const items: UsageLimit[] = []

  if (data.mode === 'quota_limited') {
    if (data.quota) {
      const pct = data.quota.limit > 0 ? Math.min(Math.round((data.quota.used / data.quota.limit) * 100), 100) : 0
      items.push({ title: t('keyUsage.totalQuota'), pct, amount: `${usd(data.quota.used)} / ${usd(data.quota.limit)}` })
    }
    if (data.rate_limits) {
      const windowLabels: Record<string, string> = { '5h': t('keyUsage.limit5h'), '1d': t('keyUsage.limitDaily'), '7d': t('keyUsage.limit7d') }
      for (const rl of data.rate_limits) {
        const pct = rl.limit > 0 ? Math.min(Math.round((rl.used / rl.limit) * 100), 100) : 0
        items.push({
          title: windowLabels[rl.window] || rl.window,
          pct,
          amount: `${usd(rl.used)} / ${usd(rl.limit)}`,
          resetAt: rl.reset_at,
        })
      }
    }
  } else {
    if (data.subscription) {
      const sub = data.subscription
      const periods = [
        { label: t('keyUsage.limitDaily'), usage: sub.daily_usage_usd, limit: sub.daily_limit_usd },
        { label: t('keyUsage.limitWeekly'), usage: sub.weekly_usage_usd, limit: sub.weekly_limit_usd },
        { label: t('keyUsage.limitMonthly'), usage: sub.monthly_usage_usd, limit: sub.monthly_limit_usd },
      ]
      for (const l of periods) {
        if (l.limit != null && l.limit > 0) {
          const pct = Math.min(Math.round((l.usage / l.limit) * 100), 100)
          items.push({ title: l.label, pct, amount: `${usd(l.usage)} / ${usd(l.limit)}` })
        }
      }
    }
    if (!data.subscription && data.balance != null) {
      items.push({ title: t('keyUsage.walletBalance'), pct: 0, amount: usd(data.balance), isBalance: true })
    }
  }

  return items
})

// 进度使用真实百分比，超过阈值才切换提示颜色。
function limitColor(pct: number): string {
  if (pct > 90) return 'is-error'
  if (pct > 70) return 'is-warning'
  return ''
}

interface DetailRow {
  label: string
  value: string
  valueClass?: string
}

// 限额与已用金额已在进度条内显示，详情只列剩余额度、计费方式与到期信息。
const detailRows = computed<DetailRow[]>(() => {
  const data = resultData.value
  if (!data) return []

  const rows: DetailRow[] = []
  if (data.mode === 'quota_limited') {
    if (data.quota) {
      const remaining = data.quota.remaining
      rows.push({
        label: t('keyUsage.remainingQuota'),
        value: usd(remaining),
        valueClass: remaining <= 0 ? 'is-error' : remaining < data.quota.limit * .1 ? 'is-warning' : ''
      })
    }
    if (data.expires_at) {
      const days = data.days_until_expiry
      const hint = days > 0 ? t('keyUsage.daysLeft', { days }) : days === 0 ? t('keyUsage.todayExpires') : ''
      rows.push({ label: t('keyUsage.expiresAt'), value: [formatDate(data.expires_at), hint].filter(Boolean).join(' ') })
    }
  } else {
    rows.push({
      label: subscriptionFeatureEnabled.value ? t('keyUsage.subscriptionType') : t('keyUsage.billingType'),
      value: data.planName || t('keyUsage.walletBalance')
    })
    if (data.subscription?.expires_at) {
      rows.push({ label: t('keyUsage.subscriptionExpires'), value: formatDate(data.subscription.expires_at) })
    }
    const remaining = data.remaining
    rows.push({
      label: t('keyUsage.remainingQuota'),
      value: usd(remaining),
      valueClass: remaining == null ? '' : remaining <= 0 ? 'is-error' : remaining < 10 ? 'is-warning' : ''
    })
  }
  return rows
})

interface StatCell {
  label: string
  value: string
}

const usageStatCells = computed<StatCell[]>(() => {
  const usage = resultData.value?.usage
  if (!usage) return []

  const today = usage.today || {}
  const total = usage.total || {}

  return [
    { label: t('keyUsage.todayRequests'), value: fmtNum(today.requests) },
    { label: t('keyUsage.todayInputTokens'), value: fmtNum(today.input_tokens) },
    { label: t('keyUsage.todayOutputTokens'), value: fmtNum(today.output_tokens) },
    { label: t('keyUsage.todayTokens'), value: fmtNum(today.total_tokens) },
    { label: t('keyUsage.todayCacheCreation'), value: fmtNum(today.cache_creation_tokens) },
    { label: t('keyUsage.todayCacheRead'), value: fmtNum(today.cache_read_tokens) },
    { label: t('keyUsage.todayCost'), value: usd(today.actual_cost) },
    { label: t('keyUsage.rpmTpm'), value: `${usage.rpm || 0} / ${usage.tpm || 0}` },
    { label: t('keyUsage.totalRequests'), value: fmtNum(total.requests) },
    { label: t('keyUsage.totalInputTokens'), value: fmtNum(total.input_tokens) },
    { label: t('keyUsage.totalOutputTokens'), value: fmtNum(total.output_tokens) },
    { label: t('keyUsage.totalTokensLabel'), value: fmtNum(total.total_tokens) },
    { label: t('keyUsage.totalCacheCreation'), value: fmtNum(total.cache_creation_tokens) },
    { label: t('keyUsage.totalCacheRead'), value: fmtNum(total.cache_read_tokens) },
    { label: t('keyUsage.totalCost'), value: usd(total.actual_cost) },
    { label: t('keyUsage.avgDuration'), value: usage.average_duration_ms ? `${Math.round(usage.average_duration_ms)} ms` : '-' },
  ]
})

// eslint-disable-next-line @typescript-eslint/no-explicit-any
const modelStats = computed<any[]>(() => resultData.value?.model_stats || [])

interface DailyUsageRow {
  date: string
  requests: number
  input_tokens: number
  output_tokens: number
  cache_read_tokens: number
  cache_write_tokens: number
  cost: number
  actual_cost?: number
}

const dailyUsageRows = computed<DailyUsageRow[]>(() => {
  const rows = resultData.value?.daily_usage
  return Array.isArray(rows) ? rows : []
})

const showDailyUsage = computed(() => Boolean(resultData.value && Array.isArray(resultData.value.daily_usage)))

function usd(value: number | null | undefined): string {
  if (value == null || value < 0) return '-'
  return '$' + Number(value).toFixed(2)
}

function fmtNum(val: number | null | undefined): string {
  if (val == null) return '-'
  return val.toLocaleString()
}

function formatDate(iso: string | null | undefined): string {
  if (!iso) return '-'
  const d = new Date(iso)
  const loc = locale.value === 'zh' ? 'zh-CN' : locale.value === 'zh-TW' ? 'zh-TW' : 'en-US'
  return d.toLocaleDateString(loc, { year: 'numeric', month: 'long', day: 'numeric' })
}

function getBrowserTimezone(): string {
  try {
    return Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC'
  } catch {
    return 'UTC'
  }
}

// 仅将密钥写入请求授权头，不把它放进 URL 或本地存储。

async function fetchUsage(key: string) {
  const dateParams = getDateParams()
  const url = buildGatewayUrl('/v1/usage') + (dateParams ? '?' + dateParams : '')
  const res = await fetch(url, {
    headers: { 'Authorization': 'Bearer ' + key },
  })
  if (!res.ok) {
    const body = await res.json().catch(() => null)
    const msg = body?.error?.message || body?.message || `${t('keyUsage.queryFailed')} (${res.status})`
    throw new Error(msg)
  }
  return await res.json()
}

async function queryKey() {
  if (isQuerying.value) return
  const key = apiKey.value.trim()
  if (!key) {
    appStore.showInfo(t('keyUsage.enterApiKey'))
    return
  }

  isQuerying.value = true
  resultData.value = null

  try {
    const data = await fetchUsage(key)
    resultData.value = data
    showDatePicker.value = true

    appStore.showSuccess(t('keyUsage.querySuccess'))
  } catch (err) {
    appStore.showError((err as Error).message || t('keyUsage.queryFailedRetry'))
  } finally {
    isQuerying.value = false
  }
}

function formatResetTime(resetAt: string | null | undefined): string {
  if (!resetAt) return ''
  const diff = new Date(resetAt).getTime() - now.value.getTime()
  if (diff <= 0) return t('keyUsage.resetNow')
  const days = Math.floor(diff / 86400000)
  const hours = Math.floor((diff % 86400000) / 3600000)
  const mins = Math.floor((diff % 3600000) / 60000)
  if (days > 0) return `${days}d ${hours}h`
  if (hours > 0) return `${hours}h ${mins}m`
  return `${mins}m`
}

onMounted(() => {
  if (!appStore.publicSettingsLoaded) {
    appStore.fetchPublicSettings()
  }
  resetTimer = setInterval(() => { now.value = new Date() }, 60000)
})

onUnmounted(() => {
  if (resetTimer) clearInterval(resetTimer)
})
</script>

<style scoped>
.usage-page {
  min-height: 100vh;
  background: var(--wn-paper);
  color: var(--wn-ink);
}
.usage-main {
  padding-block: 48px 72px;
  font-size: 14px;
}
.usage-query {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1.7fr);
  gap: 10px 24px;
  border-bottom: 1px solid var(--wn-rule);
  padding-bottom: 28px;
}
.usage-heading { grid-row: span 2; }
.usage-heading h1 {
  font: 600 34px/1.25 var(--wn-display);
  overflow-wrap: anywhere;
}
.usage-heading p {
  margin-top: 8px;
  line-height: 1.6;
  color: var(--wn-muted);
}
.usage-entry, .key-field, .usage-submit, .date-range, .range-switch, .custom-date,
.usage-status, .panel-heading, .usage-progress, .reset-time, .usage-details div {
  display: flex;
  align-items: center;
  gap: 12px;
}
.key-field {
  flex: 1;
  min-width: 0;
  min-height: 48px;
  padding-inline: 14px 4px;
  background: var(--wn-surface);
  border: 1px solid var(--wn-rule);
  border-radius: 8px;
  color: var(--wn-muted);
}
.key-field:focus-within {
  outline: 2px solid var(--wn-accent);
  outline-offset: 2px;
}
.key-field input { min-width: 0; flex: 1; outline: none; color: var(--wn-ink); background: transparent; }
.key-field input::placeholder { color: var(--wn-muted); }
.key-field button { display: grid; place-items: center; width: 40px; height: 40px; }
.key-field button:hover { color: var(--wn-accent); }
.usage-submit { padding-inline: 24px; min-height: 48px; border-radius: 8px; }
.usage-main button:disabled { opacity: .6; cursor: wait; }
#usage-privacy { color: var(--wn-muted); font-size: 13px; }
.date-range { grid-column: 1 / -1; margin-top: 14px; flex-wrap: wrap; color: var(--wn-muted); }
.range-switch {
  padding: 3px;
  border-radius: 6px;
  color: var(--wn-muted);
  border: 1px solid var(--wn-rule);
  background: var(--wn-surface);
  gap: 3px;
  flex-wrap: wrap;
}
.range-switch button { min-height: 32px; padding: 0 12px; font-size: 13px; border-radius: 4px; }
.range-switch button[aria-pressed="true"] {
  background: color-mix(in srgb, var(--wn-accent) 7%, var(--wn-surface));
  color: var(--wn-accent);
  font-weight: 600;
}
.range-switch button[aria-pressed="false"]:hover { color: var(--wn-accent); }
.custom-date { flex-wrap: wrap; gap: 8px; }
.custom-date input {
  border: 1px solid var(--wn-rule);
  background: var(--wn-surface);
  color: var(--wn-ink);
  border-radius: 6px;
  padding-inline: 12px;
  min-height: 40px;
  min-width: 0;
}
.apply-date { min-height: 40px; padding-inline: 16px; }
.usage-state { padding-block: 48px; text-align: center; color: var(--wn-muted); }
.usage-results { display: grid; gap: 32px; margin-top: 32px; font-variant-numeric: tabular-nums; }
.usage-panel { grid-column: 1 / -1; min-width: 0; }
.usage-panel h2 { font-size: 18px; font-weight: 600; }
.panel-heading { justify-content: space-between; flex-wrap: wrap; }
.usage-status { color: var(--wn-muted); }
.usage-status strong { font-weight: 500; }
.is-active { color: var(--wn-accent); }
.is-error { color: #b32a36; }
.is-warning { color: #99601a; }
.dark .is-error { color: #fd9aa3; }
.dark .is-warning { color: #f3c36e; }
.usage-limits {
  display: grid;
  gap: 20px;
  padding-block: 16px;
  margin-top: 16px;
  border-block: 1px solid var(--wn-rule);
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 216px), 1fr));
}
.usage-limit { min-width: 0; color: var(--wn-muted); font-size: 13px; }
.usage-limit strong {
  display: block;
  margin-top: 6px;
  color: var(--wn-ink);
  font-size: 20px;
  font-weight: 600;
  overflow-wrap: anywhere;
}
.usage-progress { margin-top: 8px; white-space: nowrap; }
.usage-progress progress {
  appearance: none;
  flex: 1;
  min-width: 0;
  height: 6px;
  border: 0;
  border-radius: 3px;
  overflow: hidden;
  background: var(--wn-rule);
}
progress:not(.is-error, .is-warning) { color: var(--wn-accent); }
progress::-webkit-progress-bar { background: var(--wn-rule); }
progress::-webkit-progress-value { background: currentColor; }
progress::-moz-progress-bar { background: currentColor; }
.reset-time { margin-top: 8px; gap: 6px; }
.usage-details { margin-top: 16px; display: flex; flex-wrap: wrap; gap: 8px 32px; }
.usage-results dt { color: var(--wn-muted); font-size: 13px; }
.usage-results dd { font-weight: 550; overflow-wrap: anywhere; }
/* 今日与累计各占一列，同一指标在同一行。 */
.usage-stats {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  grid-template-rows: repeat(8, auto);
  grid-auto-flow: column;
  column-gap: 24px;
  margin-top: 16px;
}
.usage-stats div {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  justify-content: space-between;
  gap: 4px;
  border-top: 1px solid var(--wn-rule);
  padding-block: 8px;
}
.usage-table {
  margin-top: 16px;
  overflow-x: auto;
  border: 1px solid var(--wn-rule);
  background: var(--wn-surface);
  border-radius: 8px;
}
.usage-table table { width: 100%; white-space: nowrap; }
.usage-table th, .usage-table td { text-align: right; padding: 12px 16px; }
.usage-table th {
  font-weight: 500;
  color: var(--wn-muted);
  font-size: 13px;
  background: color-mix(in srgb, var(--wn-ink) 3%, var(--wn-surface));
}
.usage-table td { border-top: 1px solid var(--wn-rule); }
.usage-table :is(th, td):first-child { text-align: left; }
.usage-table td:last-child { font-weight: 600; }
@media (min-width: 1024px) {
  .usage-results:has(.usage-overview) { grid-template-columns: minmax(0, 1fr) minmax(0, 1.4fr); }
  .usage-results:has(.usage-overview) .usage-balance, .usage-overview { grid-column: auto; }
}
@media (max-width: 1023px) {
  .usage-main { padding-block: 32px 56px; }
  .usage-query { grid-template-columns: minmax(0, 1fr); }
  .usage-heading { margin-bottom: 10px; grid-row: auto; }
}
@media (max-width: 767px) {
  .usage-heading h1 { font-size: 26px; }
  .usage-entry { flex-wrap: wrap; }
  .key-field { flex-basis: 100%; }
  .key-field input { font-size: 16px; }
  .usage-submit { width: 100%; min-height: 44px; }
  .range-switch button { padding-inline: 9px; }
  .date-range { align-items: start; flex-direction: column; }
  .custom-date { width: 100%; }
  .custom-date input { flex: 1 1 124px; padding-inline: 4px; }
  .apply-date { width: 100%; }
  .usage-stats { column-gap: 12px; }
  .usage-stats div { flex-direction: column; }
  .usage-table th, .usage-table td { padding: 10px 12px; }
}
</style>
