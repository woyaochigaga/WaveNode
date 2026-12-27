<template>
  <div class="api-comparison">
    <p v-if="loading" role="status">{{ t('modelPlaza.loading') }}</p>
    <div v-else-if="failed" role="alert">
      {{ t('modelPlaza.loadFailed') }}
      <button class="btn btn-secondary ml-2" type="button" @click="load">
        <Icon name="refresh" size="sm" />{{ t('common.tryAgain') }}
      </button>
    </div>
    <p v-else-if="!columns.length">{{ t('modelPlaza.empty') }}</p>
    <template v-else>
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div v-if="modes.length > 1" role="group" :aria-label="t('modelPlaza.filters.modeLabel')" class="flex flex-wrap gap-1">
          <button v-for="key in modes" :key="key" type="button" :aria-pressed="mode === key"
            class="mode" @click="chooseMode(key)">
            {{ t('modelPlaza.filters.' + modeLabels[key]) }}
          </button>
        </div>
        <span>API · {{ t('modelPlaza.card.basePeriod') }} · {{ unit }}</span>
      </div>

      <table :aria-label="t('modelPlaza.resultsTitle')">
        <thead>
          <tr>
            <th scope="col">{{ t('modelPlaza.filters.platformLabel') }}</th>
            <th v-for="(model, i) in columns" :key="i" scope="col">
              <div class="flex flex-wrap items-center gap-2">
                <PlatformIcon :platform="model.platform as GroupPlatform" size="md" aria-hidden="true" />
                {{ platformLabel(model.platform) }}
              </div>
            </th>
          </tr>
        </thead>
        <tbody>
          <tr>
            <th scope="row">{{ t('modelPlaza.table.model') }}</th>
            <td v-for="(model, i) in columns" :key="i">
              <select v-model="columns[i]" :aria-label="t('modelPlaza.table.model') + ' ' + (i + 1)"
                :title="model.name" @change="groupIds[i] = columns[i]!.best.group.id">
                <optgroup v-for="[platform, choices] in platforms" :key="platform" :label="platformLabel(platform)">
                  <option v-for="choice in choices" :key="choice.key" :value="choice">{{ choice.name }}</option>
                </optgroup>
              </select>
            </td>
          </tr>
          <tr>
            <th scope="row">{{ t('modelPlaza.filters.groupLabel') }}</th>
            <td v-for="(model, i) in columns" :key="i">
              <select v-model="groupIds[i]" :aria-label="t('modelPlaza.filters.groupLabel') + ' ' + (i + 1)">
                <option v-for="offer in model.offerings" :key="offer.group.id" :value="offer.group.id">
                  {{ offer.group.name }} ×{{ offeringRate(offer) }}
                </option>
              </select>
            </td>
          </tr>
          <tr v-for="row in rows" :key="row.field">
            <th scope="row">{{ t(row.label) }}</th>
            <td v-for="(price, i) in prices" :key="i" class="amount">
              {{ displayPrice(price[row.field], price.unit, 1_000_000) }}
            </td>
          </tr>
        </tbody>
      </table>
      <div class="flex flex-wrap items-center justify-between gap-2">
        <span v-if="prices.some(p => p.timed || p.tiered)">{{ t('modelPlaza.card.variable') }}</span>
        <RouterLink to="/model-plaza" class="ml-auto inline-flex items-center gap-1 text-[var(--wn-accent)]">
          {{ t('modelPlaza.detail.fullPricing') }}<Icon name="arrowRight" size="sm" />
        </RouterLink>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, shallowRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { getModelPlaza } from '@/api/modelPlaza'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import Icon from '@/components/icons/Icon.vue'
import { buildCatalog, displayPrice, offeringRate, priceValues, type CatalogModel } from '@/components/modelPlaza/catalog'
import type { GroupPlatform } from '@/types'
import { platformLabel } from '@/utils/platformColors'

const { t } = useI18n()
const controller = new AbortController()
const loading = ref(true)
const failed = ref(false)
const catalog = shallowRef<CatalogModel[]>([])
const columns = ref<CatalogModel[]>([])
const groupIds = ref<number[]>([])
const mode = ref('token')
const modeLabels: Record<string, string> = { token: 'tokenMode', image: 'imageMode', per_request: 'requestMode', video: 'videoMode' }
const modes = computed(() => Object.keys(modeLabels).filter(key => catalog.value.some(model => model.mode === key)))
// 两列共用计费单位。复合分组按模型自己的平台归类，不能用分组平台替代。
const platforms = computed(() => {
  const result = new Map<string, CatalogModel[]>()
  for (const model of catalog.value) {
    if (model.mode !== mode.value) continue
    if (!result.has(model.platform)) result.set(model.platform, [])
    result.get(model.platform)!.push(model)
  }
  return result
})
const prices = computed(() => columns.value.map((model, i) =>
  priceValues(model.offerings.find(offer => offer.group.id === groupIds.value[i]) ?? model.best)
))
const unit = computed(() => mode.value === 'token' ? t('modelPlaza.table.unitPerMillion')
  : '$ ' + t(mode.value === 'image' ? 'modelPlaza.table.perUnitImage' : 'modelPlaza.table.perUnitRequest'))
const rows = computed(() => mode.value === 'token' ? [
  { field: 'primary', label: 'modelPlaza.table.input' },
  { field: 'output', label: 'modelPlaza.table.output' },
  { field: 'cache', label: 'keyUsage.cacheReadTokens' }
] as const : [{ field: 'primary', label: 'modelPlaza.card.requestPrice' }] as const)

// 优先对比不同平台。只有一个模型时可比较不同分组，只有一份报价则只展示一列。
function chooseMode(key: string) {
  mode.value = key
  const models = catalog.value.filter(model => model.mode === key)
  const first = models[0]
  if (!first) return
  const second = models.find(model => model.platform !== first.platform) ?? models[1]
  const alternative = first.offerings.find(offer => offer.group.id !== first.best.group.id)
  columns.value = second ? [first, second] : alternative ? [first, first] : [first]
  groupIds.value = [first.best.group.id, (second?.best ?? alternative ?? first.best).group.id]
}

async function load() {
  loading.value = true
  failed.value = false
  try {
    const data = await getModelPlaza({ signal: controller.signal })
    catalog.value = buildCatalog(data.groups)
    if (modes.value.length) chooseMode(modes.value[0]!)
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
}

onMounted(load)
onBeforeUnmount(() => controller.abort())
</script>

<style scoped>
.api-comparison {
  display: grid;
  gap: 16px;
  width: 100%;
  min-width: 0;
  color: var(--wn-muted);
  font-size: 14px;
  text-align: left;
}
.mode { padding: 8px 12px; border-radius: 6px; }
.mode[aria-pressed="true"], .mode:hover {
  color: var(--wn-accent);
  background: color-mix(in srgb, var(--wn-accent) 9%, var(--wn-surface));
}
table { table-layout: fixed; width: 100%; font-variant-numeric: tabular-nums; }
th, td { border-block: 1px solid var(--wn-rule); padding: 12px; overflow-wrap: anywhere; }
th { font-weight: 500; }
th:first-child { width: 20%; padding-left: 0; }
thead th + th, .amount { font-weight: 600; font-size: 16px; color: var(--wn-ink); }
select {
  width: 100%;
  min-width: 0;
  height: 40px;
  border: 1px solid var(--wn-rule);
  border-radius: 6px;
  padding-inline: 8px;
  background: var(--wn-surface);
  color: var(--wn-ink);
  text-overflow: ellipsis;
}
@media (max-width: 639px) {
  .api-comparison { font-size: 13px; }
  th, td { padding: 10px 3px; }
  thead th + th, .amount { font-size: 14px; }
  select { padding-inline: 2px; font-size: 13px; }
}
</style>
