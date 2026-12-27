<template>
  <div class="endpoint" data-ui>
    <span>{{ t('home.endpoint') }}</span>
    <div class="endpoint-field">
      <code class="select-all">{{ openAIEndpoint }}</code>
      <button type="button" aria-live="polite" @click="copyToClipboard(openAIEndpoint)">
        <Icon :name="copied ? 'check' : 'copy'" size="sm" />
        <span class="button-label">{{ copied ? t('common.copied') : t('common.copy') }}</span>
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { useClipboard } from '@/composables/useClipboard'
import { usePublicSite } from '@/composables/usePublicSite'

const { t } = useI18n()
const { openAIEndpoint } = usePublicSite()
const { copied, copyToClipboard } = useClipboard({ notify: false })
</script>

<style scoped>
.endpoint { font-size: 13px; max-width: 410px; }
.endpoint > span { display: block; opacity: .84; margin-bottom: 8px; }
.endpoint-field, button { display: flex; align-items: center; gap: 10px; }
.endpoint-field {
  padding: 6px 7px 6px 16px;
  border-radius: 7px;
  background: var(--wn-surface);
  color: var(--wn-ink);
  border: 1px solid var(--wn-rule);
}
code { flex: 1; min-width: 0; font-size: 14px; line-height: 1.45; overflow-wrap: anywhere; }
button { justify-content: center; min-width: 76px; height: 36px; padding: 0 10px; border-radius: 4px; background: var(--wn-paper); font-weight: 600; }
button:hover { background: var(--wn-rule); }
@media (max-width: 479px) {
  .endpoint-field { padding-left: 11px; }
  code { font-size: 13px; }
  button { gap: 5px; min-width: 62px; }
}
@media (max-width: 359px) {
  .endpoint-field { gap: 5px; padding-left: 9px; }
  button { min-width: 36px; padding-inline: 8px; }
  .button-label { position: absolute; clip-path: inset(50%); width: 1px; height: 1px; overflow: hidden; }
}
</style>
