<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { TestDiagnostic } from '@/utils/testDiagnostics'

// entries 来自服务端管理员诊断事件；普通用户不会收到账号或服务器日志字段。
const props = defineProps<{ entries: TestDiagnostic[]; failed: boolean }>()
const { t } = useI18n()
const latest = computed(() => props.entries.at(-1))
const logsURL = computed(() => `/admin/ops?request_id=${encodeURIComponent(latest.value?.request_id || '')}#live-logs`)
</script>

<template>
  <section v-if="latest" class="space-y-3 rounded-lg border border-gray-200 p-3 dark:border-dark-600" data-testid="test-diagnostics">
    <dl class="grid grid-cols-1 gap-2 text-sm sm:grid-cols-2">
      <div v-if="latest.account_id">
        <dt class="text-gray-500">{{ t('common.connectionTest.upstreamAccount') }}</dt>
        <dd class="break-words text-gray-900 dark:text-gray-100">{{ latest.account_name }} · #{{ latest.account_id }} · {{ latest.platform }}</dd>
      </div>
      <div>
        <dt class="text-gray-500">{{ t('common.connectionTest.modelRoute') }}</dt>
        <dd class="break-all font-mono text-gray-900 dark:text-gray-100">{{ latest.requested_model || '—' }} → {{ latest.upstream_model || '—' }}</dd>
      </div>
      <div class="sm:col-span-2">
        <dt class="text-gray-500">{{ t('common.connectionTest.requestId') }}</dt>
        <dd class="break-all font-mono text-xs text-gray-700 dark:text-gray-200">{{ latest.request_id }}</dd>
      </div>
    </dl>
    <details :open="failed || !entries.some((entry) => entry.stage === 'complete')" class="text-sm">
      <summary class="cursor-pointer py-2 font-medium text-gray-800 dark:text-gray-200">{{ t('common.connectionTest.serverLogs') }} · {{ entries.length }}</summary>
      <div class="max-h-64 overflow-y-auto rounded bg-gray-950 p-3 font-mono text-xs leading-6 text-gray-200" role="log" :aria-label="t('common.connectionTest.serverLogs')">
        <div v-for="(entry, index) in entries" :key="index" class="whitespace-pre-wrap break-words" :class="entry.level === 'error' ? 'text-red-300' : ''">[+{{ entry.elapsed_ms }} ms] [{{ entry.stage }}] {{ entry.message }}</div>
      </div>
    </details>
    <p class="break-words text-xs text-gray-600 dark:text-gray-300" aria-live="polite">[+{{ latest.elapsed_ms }} ms] {{ latest.message }}</p>
    <a :href="logsURL" target="_blank" rel="noopener noreferrer" class="inline-block py-2 text-sm text-primary-600 dark:text-primary-400">{{ t('common.connectionTest.openLogs') }}</a>
  </section>
</template>
