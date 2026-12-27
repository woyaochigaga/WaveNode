<template>
  <BaseDialog
    :show="!!model"
    :title="model?.name ?? ''"
    width="extra-wide"
    close-on-click-outside
    @close="$emit('close')"
  >
    <div v-if="model" class="price-detail">
      <div class="detail-head">
        <PlatformIcon :platform="model.platform as GroupPlatform" size="md" aria-hidden="true" />
        {{ platformLabel(model.platform) }} · {{ t('modelPlaza.card.groupSummary', { count: model.offerings.length }) }}
        <button type="button" class="detail-copy" @click="copyToClipboard(model.name)">
          <Icon :name="copied ? 'check' : 'copy'" size="sm" />
          {{ t('modelPlaza.card.copyName') }}
        </button>
      </div>
      <p class="price-notice">{{ t('modelPlaza.detail.basePriceHint') }}</p>
      <section v-for="{ offering, prices } in sortedOfferings" :key="offering.group.id" class="price-offering">
        <div class="group-head">
          <h4>{{ offering.group.name }}</h4>
          <b>×{{ offeringRate(offering) }}</b>
          <span v-if="offering.group.is_exclusive">{{ t('modelPlaza.badges.exclusive') }}</span>
          <span v-if="offering.group.subscription_type === 'subscription'">{{ t('modelPlaza.badges.subscription') }}</span>
          <span class="ml-auto">{{ t('modelPlaza.card.basePeriod') }}</span>
        </div>
        <p v-if="offering.group.description" class="price-notice">{{ offering.group.description }}</p>
        <dl class="base-prices">
          <div>
            <dt>{{ prices.unit === 'token' ? t('modelPlaza.table.input') : t('modelPlaza.card.requestPrice') }}</dt>
            <dd>
              {{ displayPrice(prices.primary, prices.unit, tokenScale) }}
              <small v-if="prices.unit !== 'token'">{{ prices.unit === 'image' ? t('modelPlaza.table.perUnitImage') : t('modelPlaza.table.perUnitRequest') }}</small>
              <small v-else>{{ unit }}</small>
            </dd>
          </div>
          <template v-if="prices.unit === 'token'">
            <div>
              <dt>{{ t('modelPlaza.table.output') }}</dt>
              <dd>{{ displayPrice(prices.output, 'token', tokenScale) }} <small>{{ unit }}</small></dd>
            </div>
            <div>
              <dt>{{ t('keyUsage.cacheReadTokens') }}</dt>
              <dd>{{ displayPrice(prices.cache, 'token', tokenScale) }} <small>{{ unit }}</small></dd>
            </div>
          </template>
        </dl>
        <!-- 原有表格按百万 Token 展示完整价格，不受摘要单位切换影响。 -->
        <details>
          <summary tabindex="0">{{ t('modelPlaza.detail.fullPricing') }}</summary>
          <p v-if="offering.group.long_context_pricing_enabled === false && (offering.model.official_pricing?.intervals?.length ?? 0) > 1" class="price-notice">
            {{ t('modelPlaza.detail.longContextDisabledNote') }}
          </p>
          <p class="mb-2 text-xs text-[var(--wn-muted)] sm:hidden">{{ t('modelPlaza.table.scrollHint') }}</p>
          <PlazaModelPricingTable
            :models="[offering.model]"
            :platform="offering.group.platform"
            :rate-multiplier="offering.group.rate_multiplier"
            :user-rate-multiplier="offering.group.user_rate_multiplier ?? null"
            :image-rate-independent="offering.group.image_rate_independent"
            :image-rate-multiplier="offering.group.image_rate_multiplier"
            :peak-window="peakWindow(offering.group)"
            :peak-rate-multiplier="offering.group.peak_rate_multiplier"
          />
        </details>
      </section>
    </div>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { useClipboard } from '@/composables/useClipboard'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import type { GroupPlatform } from '@/types'
import type { ModelPlazaGroup } from '@/api/modelPlaza'
import { platformLabel } from '@/utils/platformColors'
import { hasPeakRate, formatPeakRateWindow, serverTimezoneLabel } from '@/utils/peak-rate'
import { useAppStore } from '@/stores/app'
import PlazaModelPricingTable from './PlazaModelPricingTable.vue'
import { compareOfferings, displayPrice, offeringRate, priceValues, type CatalogModel } from './catalog'

const props = defineProps<{ model: CatalogModel | null; tokenScale: 1_000_000 | 1_000 }>()
defineEmits<{ close: [] }>()
const { t } = useI18n()
const appStore = useAppStore()
const { copied, copyToClipboard } = useClipboard({ notify: false })
const unit = computed(() => props.tokenScale === 1_000_000 ? '/ 1M' : '/ 1K')
// 摘要按同一组基础报价排序，详情不重复计算每个单价对应的梯度和倍率。
const sortedOfferings = computed(() => [...(props.model?.offerings ?? [])]
  .sort(compareOfferings)
  .map(offering => ({ offering, prices: priceValues(offering) })))

function peakWindow(group: ModelPlazaGroup): string {
  return hasPeakRate(group) ? formatPeakRateWindow(group, serverTimezoneLabel(appStore.cachedPublicSettings?.server_utc_offset)) : ''
}
</script>

<style scoped>
.price-detail { color: var(--wn-ink); font-size: 14px; overflow-wrap: anywhere; }
.detail-head, .detail-copy, .group-head { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
.detail-copy { padding-block: 8px; margin-left: auto; color: var(--wn-accent); }
.price-notice { margin-top: 6px; font-size: 13px; color: var(--wn-muted); line-height: 1.65; }
.price-offering { margin-top: 20px; padding-top: 20px; border-top: 1px solid var(--wn-rule); }
.group-head { color: var(--wn-muted); font-size: 13px; }
.group-head h4 { color: var(--wn-ink); font-size: 16px; font-weight: 600; }
.group-head b { color: var(--wn-accent); }
.base-prices { display: grid; grid-template-columns: repeat(3, 1fr); gap: 12px; margin: 14px 0 6px; }
.base-prices dt, .base-prices small { font-size: 13px; font-weight: 400; color: var(--wn-muted); }
.base-prices dd { font-size: 18px; font-weight: 600; font-variant-numeric: tabular-nums; }
summary { padding-block: 10px; cursor: pointer; font-size: 13px; color: var(--wn-accent); }
@media (max-width: 639px) {
  .base-prices { grid-template-columns: 1fr; gap: 6px; }
  .base-prices div { display: flex; align-items: center; justify-content: space-between; gap: 8px; }
  .base-prices dd { font-size: 15px; }
}
</style>
