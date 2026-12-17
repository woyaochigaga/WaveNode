<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { buildApiUrl } from '@/api/client'
import { ADMIN_UI_REQUEST_HEADER } from '@/api/adminUIRequest'
import type { OpsSystemLog } from '@/api/admin/ops'
import { useClipboard } from '@/composables/useClipboard'

const props = withDefaults(defineProps<{ platformFilter?: string }>(), { platformFilter: '' })
const { t } = useI18n()
const { copyToClipboard } = useClipboard()
// 筛选条件在提交后应用；输入期间不反复建立长连接。
const requestID = ref(new URLSearchParams(window.location.search).get('request_id') || '')
const accountID = ref('')
const model = ref('')
const level = ref('')
const keyword = ref('')
const rows = ref<Array<OpsSystemLog & { key: string }>>([])
const state = ref<'stopped' | 'connecting' | 'live' | 'reconnecting' | 'error'>('stopped')
const error = ref('')
const gap = ref(false)
const trimmed = ref(false)
const follow = ref(true)
const terminal = ref<HTMLElement | null>(null)
const lastUpdated = ref('')
let cursor = ''
let active = false
let generation = 0
let failures = 0
let controller: AbortController | null = null
let reconnectTimer: ReturnType<typeof setTimeout> | null = null
let idleTimer: ReturnType<typeof setTimeout> | null = null
let query = new URLSearchParams()
const isRunning = computed(() => ['connecting', 'live', 'reconnecting'].includes(state.value))

// formatRow 只序列化服务端已经脱敏的字段，显示和导出使用同一格式。
function formatRow(row: OpsSystemLog): string {
  return `${row.created_at} [${row.level}] [${row.host}] ${row.component} ${row.message}\n${JSON.stringify({ request_id: row.request_id, account_id: row.account_id, platform: row.platform, model: row.model, ...row.extra })}`
}
const exportText = computed(() => rows.value.map(formatRow).join('\n'))

function stop() {
  active = false
  generation++
  controller?.abort()
  controller = null
  if (reconnectTimer) clearTimeout(reconnectTimer)
  if (idleTimer) clearTimeout(idleTimer)
  reconnectTimer = null
  idleTimer = null
  state.value = 'stopped'
}

function start(reset = false) {
  stop()
  if (reset) {
    cursor = ''
    rows.value = []
    gap.value = false
    trimmed.value = false
  }
  query = new URLSearchParams()
  for (const [key, value] of Object.entries({ request_id: requestID.value, account_id: accountID.value, model: model.value, level: level.value, q: keyword.value, platform: props.platformFilter })) {
    if (value.trim()) query.set(key, value.trim())
  }
  active = true
  failures = 0
  error.value = ''
  void connect(generation)
}

// 每次重连携带服务端游标；用 generation 隔离旧连接退出与新连接的状态更新。
async function connect(current: number) {
  if (!active || current !== generation) return
  state.value = failures ? 'reconnecting' : 'connecting'
  const connection = new AbortController()
  controller = connection
  const resetIdle = () => {
    if (idleTimer) clearTimeout(idleTimer)
    idleTimer = setTimeout(() => connection.abort(), 30_000)
  }
  resetIdle()
  try {
    const params = new URLSearchParams(query)
    if (cursor) params.set('cursor', cursor)
    const response = await fetch(buildApiUrl(`/admin/ops/system-logs/stream?${params}`), {
      headers: { Authorization: `Bearer ${localStorage.getItem('auth_token') || ''}`, [ADMIN_UI_REQUEST_HEADER]: '1' },
      signal: connection.signal
    })
    if (!response.ok) {
      if ([400, 401, 403, 404, 503].includes(response.status)) active = false
      throw new Error(t('common.connectionTest.requestFailed', { status: response.status }))
    }
    const reader = response.body?.getReader()
    if (!reader) throw new Error(t('common.connectionTest.noResponse'))
    const decoder = new TextDecoder()
    let buffer = ''
    while (active && current === generation) {
      const { done, value } = await reader.read()
      if (done) break
      resetIdle()
      buffer += decoder.decode(value, { stream: true })
      const lines = buffer.split('\n')
      buffer = lines.pop() || ''
      for (const line of lines) {
        if (!line.startsWith('data:')) continue
        const batch = JSON.parse(line.slice(5)) as { cursor: string; gap: boolean; logs: OpsSystemLog[] }
        if (current !== generation) return
        cursor = batch.cursor
        gap.value ||= batch.gap
        const incoming = batch.logs.map((row) => ({ ...row, key: `${cursor.split(':')[0]}:${row.id}` }))
        if (rows.value.length + incoming.length > 1000) trimmed.value = true
        rows.value = [...rows.value, ...incoming].slice(-1000)
        lastUpdated.value = new Date().toLocaleTimeString()
        state.value = 'live'
        error.value = ''
        failures = 0
        if (follow.value && incoming.length) {
          await nextTick()
          if (terminal.value) terminal.value.scrollTop = terminal.value.scrollHeight
        }
      }
    }
  } catch (cause) {
    if (current !== generation) return
    failures++
    error.value = cause instanceof Error ? cause.message : t('common.unknownError')
    state.value = active ? 'reconnecting' : 'error'
  } finally {
    if (current === generation) {
      connection.abort()
      if (idleTimer) clearTimeout(idleTimer)
      if (active) {
        state.value = 'reconnecting'
        reconnectTimer = setTimeout(() => void connect(current), failures ? Math.min(30_000, 1000 * 2 ** Math.min(failures, 5)) : 250)
      }
    }
  }
}

function download() {
  const url = URL.createObjectURL(new Blob([exportText.value], { type: 'text/plain;charset=utf-8' }))
  const link = document.createElement('a')
  link.href = url
  link.download = `sub2api-logs-${Date.now()}.txt`
  link.click()
  URL.revokeObjectURL(url)
}

watch(() => props.platformFilter, () => { if (active) start(true) })
onMounted(() => start(true))
onBeforeUnmount(stop)
</script>

<template>
  <section id="live-logs" class="mb-5 space-y-3 border-b border-gray-200 pb-5 dark:border-dark-700">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h3 class="text-sm font-semibold text-gray-900 dark:text-gray-100">{{ t('admin.ops.liveLogs.title') }}</h3>
        <p class="mt-1 text-xs text-gray-500">{{ t('admin.ops.liveLogs.scope') }}</p>
      </div>
      <div class="flex flex-wrap items-center gap-3 text-xs">
        <span role="status" :class="state === 'live' ? 'text-emerald-600 dark:text-emerald-400' : 'text-gray-500'">{{ t(`admin.ops.liveLogs.states.${state}`) }} {{ lastUpdated }}</span>
        <button type="button" class="btn btn-secondary" @click="isRunning ? stop() : start()">{{ t(isRunning ? 'admin.ops.liveLogs.stop' : 'admin.ops.liveLogs.start') }}</button>
      </div>
    </div>
    <form class="grid grid-cols-2 gap-2 lg:grid-cols-6" @submit.prevent="start(true)">
      <label class="text-xs text-gray-600 dark:text-gray-300">{{ t('admin.ops.systemLogs.level') }}
        <select v-model="level" class="input mt-1"><option value="">{{ t('admin.ops.systemLogs.all') }}</option><option v-for="item in ['debug', 'info', 'warn', 'error']" :key="item">{{ item }}</option></select>
      </label>
      <label class="text-xs text-gray-600 dark:text-gray-300">{{ t('common.connectionTest.requestId') }}<input v-model="requestID" class="input mt-1" maxlength="128" /></label>
      <label class="text-xs text-gray-600 dark:text-gray-300">{{ t('common.connectionTest.upstreamAccount') }} ID<input v-model="accountID" class="input mt-1" type="number" min="1" /></label>
      <label class="text-xs text-gray-600 dark:text-gray-300">{{ t('admin.ops.systemLogs.model') }}<input v-model="model" class="input mt-1" maxlength="256" /></label>
      <label class="text-xs text-gray-600 dark:text-gray-300">{{ t('admin.ops.systemLogs.keyword') }}<input v-model="keyword" class="input mt-1" maxlength="512" /></label>
      <button class="btn btn-secondary self-end" type="submit">{{ t('common.apply') }}</button>
    </form>
    <p v-if="error" role="alert" class="text-sm text-red-600 dark:text-red-400">{{ error }}</p>
    <p v-if="gap" role="status" class="text-xs text-amber-700 dark:text-amber-300">{{ t('admin.ops.liveLogs.gap') }}</p>
    <div ref="terminal" class="h-80 overflow-y-auto rounded-lg bg-gray-950 p-3 font-mono text-xs leading-6 text-gray-200" role="region" :aria-label="t('admin.ops.liveLogs.title')" tabindex="0">
      <p v-if="!rows.length" class="text-gray-400">{{ t('admin.ops.liveLogs.empty') }}</p>
      <div v-for="row in rows" :key="row.key" class="border-b border-gray-800 py-1 whitespace-pre-wrap break-words" :class="row.level === 'error' || row.level === 'fatal' ? 'text-red-300' : row.level === 'warn' ? 'text-amber-200' : ''">{{ formatRow(row) }}</div>
    </div>
    <div class="flex flex-wrap items-center justify-between gap-2 text-xs text-gray-500">
      <label class="flex min-h-10 items-center gap-2"><input v-model="follow" type="checkbox" />{{ t('admin.ops.liveLogs.follow') }}</label>
      <span>{{ t('admin.ops.liveLogs.count', { count: rows.length }) }}<span v-if="trimmed"> · {{ t('admin.ops.liveLogs.trimmed') }}</span></span>
      <div class="flex gap-3">
        <button type="button" class="min-h-10" :disabled="!rows.length" @click="copyToClipboard(exportText, t('common.connectionTest.outputCopied'))">{{ t('common.connectionTest.copyOutput') }}</button>
        <button type="button" class="min-h-10" :disabled="!rows.length" @click="download">{{ t('admin.ops.liveLogs.download') }}</button>
      </div>
    </div>
  </section>
</template>
