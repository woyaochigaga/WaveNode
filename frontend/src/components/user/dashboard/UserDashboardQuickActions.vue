<template>
  <nav class="contents" :aria-label="t('dashboard.quickActions')">
    <!-- 使用站点配置生成完整地址，保留代理路径，避免重复拼接 /v1。 -->
    <button
      type="button"
      class="btn btn-secondary min-h-11 w-full min-w-0 justify-between px-3 sm:min-h-9 sm:w-auto"
      :title="openAIEndpoint"
      :aria-label="`${copied ? t('common.copied') : t('common.copy')} ${t('home.endpoint')} ${openAIEndpoint}`"
      @click="copyToClipboard(openAIEndpoint)"
    >
      <span class="shrink-0 text-xs text-gray-500 dark:text-dark-300">Base URL</span>
      <code class="min-w-0 truncate text-[13px] sm:max-w-60 xl:max-w-80">{{ openAIEndpoint }}</code>
      <Icon class="shrink-0" :name="copied ? 'check' : 'copy'" size="sm" />
    </button>
    <RouterLink to="/keys" class="btn btn-primary min-h-11 px-2 sm:min-h-9 sm:px-3">
      <Icon name="key" size="sm" />
      {{ t('nav.apiKeys') }}
    </RouterLink>
    <RouterLink v-if="!authStore.isSimpleMode" to="/usage" class="btn btn-ghost min-h-11 px-2 sm:min-h-9 sm:px-3">
      <Icon name="chart" size="sm" />
      {{ t('dashboard.viewUsage') }}
    </RouterLink>
  </nav>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { useClipboard } from '@/composables/useClipboard'
import { usePublicSite } from '@/composables/usePublicSite'
import { useAuthStore } from '@/stores/auth'

const { t } = useI18n()
const authStore = useAuthStore()
const { openAIEndpoint } = usePublicSite()
const { copied, copyToClipboard } = useClipboard()
</script>
