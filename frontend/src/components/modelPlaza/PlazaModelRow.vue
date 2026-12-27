<template>
  <tr class="model-row">
    <th scope="row">
      <div class="model-id">
        <PlatformIcon :platform="model.platform as GroupPlatform" size="lg" aria-hidden="true" />
        <div class="min-w-0">
          <button type="button" class="model-name" aria-haspopup="dialog" @click="$emit('details', model)">
            {{ model.name }}
          </button>
          <span class="model-meta">{{ platformLabel(model.platform) }} · {{ t('modelPlaza.card.groupSummary', { count: model.offerings.length }) }}</span>
        </div>
        <button
          type="button"
          class="row-button"
          :title="t('modelPlaza.card.copyName')"
          :aria-label="t('modelPlaza.card.copyName') + ' ' + model.name"
          @click="copyToClipboard(model.name)"
        >
          <Icon :name="copied ? 'check' : 'copy'" size="sm" />
        </button>
      </div>
    </th>
    <td class="model-group">
      <span :title="t('modelPlaza.card.lowestBase')">{{ model.best.group.name }} <b>×{{ effectiveRate }}</b></span>
      <span v-if="prices.tiered || prices.timed" class="model-meta">{{ t('modelPlaza.card.variable') }}</span>
    </td>
    <!-- 只显示同一分组的基础时段报价，不把按次或按张价格放进 Token 列。 -->
    <td v-if="prices.primary == null" colspan="3" class="model-flat model-meta">
      {{ t('modelPlaza.detail.noPricing') }}
    </td>
    <td v-else-if="prices.unit !== 'token'" colspan="3" class="model-flat">
      {{ displayPrice(prices.primary, prices.unit, tokenScale) }}
      <span class="model-meta">{{ prices.unit === 'image' ? t('modelPlaza.table.perUnitImage') : t('modelPlaza.table.perUnitRequest') }}</span>
    </td>
    <template v-else>
      <td v-for="cell in tokens" :key="cell.name" class="model-number">
        <span class="model-meta md:hidden">{{ cell.name }}</span>
        {{ displayPrice(cell.price, 'token', tokenScale) }}
      </td>
    </template>
    <td class="row-detail">
      <button
        type="button"
        class="row-button"
        :title="t('modelPlaza.card.details')"
        :aria-label="model.name + ' ' + t('modelPlaza.card.details')"
        aria-haspopup="dialog"
        @click="$emit('details', model)"
      >
        <Icon name="chevronRight" size="md" />
      </button>
    </td>
  </tr>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import { useClipboard } from '@/composables/useClipboard'
import { platformLabel } from '@/utils/platformColors'
import type { GroupPlatform } from '@/types'
import { displayPrice, offeringRate, priceValues, type CatalogModel } from './catalog'

const props = defineProps<{ model: CatalogModel; tokenScale: 1_000_000 | 1_000 }>()
defineEmits<{ details: [model: CatalogModel] }>()
const { t } = useI18n()
const { copied, copyToClipboard } = useClipboard({ notify: false })
const prices = computed(() => priceValues(props.model.best))
const effectiveRate = computed(() => offeringRate(props.model.best))
const tokens = computed(() => [
  { name: t('modelPlaza.table.input'), price: prices.value.primary },
  { name: t('modelPlaza.table.output'), price: prices.value.output },
  { name: t('keyUsage.cacheReadTokens'), price: prices.value.cache }
])
</script>

<style scoped>
.model-row:hover, .model-row:focus-within { background: var(--plaza-tint); }
.model-row > * {
  padding: 14px 12px;
  border-top: 1px solid var(--wn-rule);
  text-align: left;
  overflow-wrap: anywhere;
}
.model-row th { padding-left: 16px; font-weight: 400; }
.model-id { display: flex; align-items: center; gap: 12px; }
.model-name { font-weight: 600; text-align: left; overflow-wrap: anywhere; }
.model-name:hover { color: var(--wn-accent); text-decoration: underline; text-underline-offset: 3px; }
.model-meta { color: var(--wn-muted); font-size: 12px; font-weight: 400; }
.model-id .model-meta, .model-group .model-meta { display: block; margin-top: 3px; }
.model-group { font-size: 13px; }
.model-group b { color: var(--wn-accent); font-weight: 600; white-space: nowrap; }
.model-row .model-number, .model-row .model-flat { text-align: right; font-weight: 500; }
.row-button {
  display: inline-grid;
  place-items: center;
  flex-shrink: 0;
  width: 36px;
  height: 36px;
  color: var(--wn-muted);
  border-radius: 6px;
}
.row-button:hover { background: var(--wn-paper); color: var(--wn-accent); }
@media (max-width: 767px) {
  /* 手机保持原表格的阅读顺序，每个报价独立标注，省去横向滚动。 */
  .model-row {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 10px;
    padding: 16px;
    border-top: 1px solid var(--wn-rule);
    position: relative;
  }
  .model-row:first-child { border-top: 0; }
  .model-row > * { border: 0; padding: 0; }
  .model-row th, .model-group, .model-row .model-flat { grid-column: 1 / -1; text-align: left; }
  .model-row .model-number { text-align: left; font-size: 13px; }
  .model-row .model-number .model-meta { display: block; }
  .model-id { margin-right: 36px; gap: 8px; }
  .model-id .row-button { margin-left: auto; }
  .row-detail { position: absolute; right: 12px; top: 20px; }
}
</style>
