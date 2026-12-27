<template>
  <div class="model-plaza-shell">
    <header class="catalog-heading">
      <h1>{{ t('modelPlaza.title') }}</h1>
      <label class="catalog-search">
        <Icon name="search" size="md" aria-hidden="true" />
        <input
          ref="searchInput"
          v-model="searchQuery"
          type="search"
          aria-keyshortcuts="Control+k Meta+k"
          :aria-label="t('modelPlaza.filters.modelLabel')"
          :placeholder="t('modelPlaza.filters.searchPlaceholder')"
        />
      </label>
    </header>

    <!-- 全局价格说明沿用后台 Markdown 配置，避免和实际计费规则不一致。 -->
    <div v-if="descriptionHtml" class="plaza-description" v-html="descriptionHtml"></div>
    <p v-if="loading" class="catalog-status" role="status">{{ t('modelPlaza.loading') }}</p>
    <div v-else-if="error" class="catalog-status" role="alert">
      <p>{{ t('modelPlaza.loadFailed') }}</p>
      <button type="button" class="catalog-action" @click="emit('retry')">{{ t('common.tryAgain') }}</button>
    </div>
    <p v-else-if="!catalog.length" class="catalog-status">{{ t('modelPlaza.empty') }}</p>
    <div v-else :class="{ 'catalog-layout': hasFacets }">
      <PlazaFilterBar
        v-if="hasFacets"
        :platforms="platformOptions"
        :modes="modeOptions"
        :groups="groupOptions"
        :rates="rates"
        :platform="selectedPlatform"
        :mode="selectedMode"
        :group-id="selectedGroupId"
        :rate="selectedRate"
        @update:platform="selectedPlatform = $event"
        @update:mode="selectedMode = $event"
        @update:group-id="selectedGroupId = $event"
        @update:rate="selectedRate = $event"
        @reset="resetFilters"
      />
      <section ref="results" class="catalog-results" tabindex="-1" :aria-label="t('modelPlaza.resultsTitle')">
        <div class="catalog-toolbar">
          <h2 role="status" aria-live="polite">
            {{ t('modelPlaza.groupModelCount', { count: filteredCatalog.length }) }}
          </h2>
          <div v-if="hasTokenPricing" class="catalog-unit" role="group" :aria-label="t('modelPlaza.card.priceUnit')">
            <button
              v-for="scale in [1_000_000, 1_000] as const"
              :key="scale"
              type="button"
              :aria-pressed="tokenScale === scale"
              @click="tokenScale = scale"
            >{{ scale === 1_000_000 ? '1M' : '1K' }} tokens</button>
          </div>
          <select id="plaza-sort" v-model="sortBy" :aria-label="t('modelPlaza.card.sortLabel')">
            <option value="name">{{ t('modelPlaza.card.sortName') }}</option>
            <option value="priceAsc">{{ t('modelPlaza.card.sortPriceAsc') }}</option>
            <option value="priceDesc">{{ t('modelPlaza.card.sortPriceDesc') }}</option>
          </select>
        </div>

        <!-- 将同一分组的输入、输出与缓存读取价对齐展示，便于逐行比较。 -->
        <table v-if="filteredCatalog.length" class="catalog-table" :aria-label="t('modelPlaza.card.lowestBase')">
          <thead>
            <tr>
              <th scope="col">{{ t('modelPlaza.table.model') }}</th>
              <th scope="col">{{ t('modelPlaza.filters.groupLabel') }} · {{ t('modelPlaza.card.lowestBase') }}</th>
              <template v-if="hasTokenPricing">
                <th scope="col">{{ t('modelPlaza.table.input') }}</th>
                <th scope="col">{{ t('modelPlaza.table.output') }}</th>
                <th scope="col">{{ t('keyUsage.cacheReadTokens') }}</th>
              </template>
              <th v-else scope="col" colspan="3">{{ t('modelPlaza.card.requestPrice') }}</th>
              <th scope="col"><span class="sr-only">{{ t('modelPlaza.card.details') }}</span></th>
            </tr>
          </thead>
          <tbody>
            <PlazaModelRow
              v-for="model in pageModels"
              :key="model.key"
              :model="model"
              :token-scale="tokenScale"
              @details="activeKey = $event.key"
            />
          </tbody>
        </table>
        <div v-else class="catalog-status">
          <p>{{ t('modelPlaza.noSearchResult') }}</p>
          <button v-if="hasActiveFilter" type="button" class="catalog-action" @click="resetFilters">
            {{ t('modelPlaza.filters.clear') }}
          </button>
        </div>

        <nav v-if="totalPages > 1" class="catalog-pager" :aria-label="t('modelPlaza.card.pagination')">
          <button type="button" :disabled="page === 1" :aria-label="t('modelPlaza.card.previous')" :title="t('modelPlaza.card.previous')" @click="changePage(page - 1)">
            <Icon name="arrowLeft" size="md" />
          </button>
          <span>{{ t('modelPlaza.card.page', { current: page, total: totalPages }) }}</span>
          <button type="button" :disabled="page === totalPages" :aria-label="t('modelPlaza.card.next')" :title="t('modelPlaza.card.next')" @click="changePage(page + 1)">
            <Icon name="arrowRight" size="md" />
          </button>
        </nav>
        <p v-if="!isAuthenticated" class="catalog-hint">{{ t('modelPlaza.anonymousHint') }}</p>
      </section>
    </div>

    <PlazaModelDetail :model="activeModel" :token-scale="tokenScale" @close="activeKey = null" />
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { marked } from 'marked'
import DOMPurify from 'dompurify'
import Icon from '@/components/icons/Icon.vue'
import { useAuthStore } from '@/stores/auth'
import type { ModelPlazaResponse } from '@/api/modelPlaza'
import PlazaFilterBar from './PlazaFilterBar.vue'
import PlazaModelRow from './PlazaModelRow.vue'
import PlazaModelDetail from './PlazaModelDetail.vue'
import { buildCatalog, priceValues } from './catalog'

const props = defineProps<{ response: ModelPlazaResponse | null; loading: boolean; error?: boolean; embedded?: boolean }>()
const emit = defineEmits<{ retry: [] }>()
const { t } = useI18n()
const authStore = useAuthStore()
const isAuthenticated = computed(() => authStore.isAuthenticated)
const searchInput = ref<HTMLInputElement | null>(null)
const searchQuery = ref('')
const selectedPlatform = ref('all')
const selectedMode = ref('all')
const selectedGroupId = ref<number | 'all'>('all')
const selectedRate = ref<number | 'all'>('all')
const sortBy = ref<'name' | 'priceAsc' | 'priceDesc'>('name')
const tokenScale = ref<1_000_000 | 1_000>(1_000_000)
const page = ref(1)
const results = ref<HTMLElement | null>(null)
const activeKey = ref<string | null>(null)
const PAGE_SIZE = 18

const catalog = computed(() => buildCatalog(props.response?.groups ?? []))
const descriptionHtml = computed(() => {
  const markdown = props.response?.description?.trim()
  return markdown ? DOMPurify.sanitize(marked.parse(markdown) as string) : ''
})
const groupOptions = computed(() => (props.response?.groups ?? []).map(group => ({ id: group.id, name: group.name })))
const rates = computed(() => [...new Set((props.response?.groups ?? []).map(group => group.user_rate_multiplier ?? group.rate_multiplier))].sort((a, b) => a - b))
const platformOptions = computed(() => [
  { value: 'all', count: catalog.value.length },
  ...[...new Set(catalog.value.map(model => model.platform))].sort().map(value => ({ value, count: catalog.value.filter(model => model.platform === value).length }))
])
const modeOptions = computed(() => [
  { value: 'all', count: catalog.value.length },
  ...[...new Set(catalog.value.map(model => model.mode))].map(value => ({ value, count: catalog.value.filter(model => model.mode === value).length }))
])

// 平台和计费选项都包含“全部”，没有可切换的条件时把整行留给报价表。
const hasFacets = computed(() => platformOptions.value.length > 2 || modeOptions.value.length > 2 || groupOptions.value.length > 1)

/** 先筛选分组报价再合并同名模型，列表最低价与详情始终基于当前可见分组。 */
const filteredCatalog = computed(() => {
  const groups = (props.response?.groups ?? [])
    .filter(group => selectedGroupId.value === 'all' || group.id === selectedGroupId.value)
    .filter(group => selectedRate.value === 'all' || (group.user_rate_multiplier ?? group.rate_multiplier) === selectedRate.value)
  const query = searchQuery.value.trim().toLowerCase()
  return buildCatalog(groups)
    .filter(model => selectedPlatform.value === 'all' || model.platform === selectedPlatform.value)
    .filter(model => selectedMode.value === 'all' || model.mode === selectedMode.value)
    .filter(model => !query || `${model.name} ${model.platform} ${model.offerings.map(offering => offering.group.name).join(' ')}`.toLowerCase().includes(query))
    .sort((left, right) => {
      if (sortBy.value === 'name') return left.name.localeCompare(right.name)
      // 按次/按图与 Token 单位不可直接比价，先按计费方式分组再按金额排序。
      if (left.mode !== right.mode) return left.mode.localeCompare(right.mode)
      const leftPrice = priceValues(left.best).primary
      const rightPrice = priceValues(right.best).primary
      if (leftPrice == null) return rightPrice == null ? left.name.localeCompare(right.name) : 1
      if (rightPrice == null) return -1
      return (sortBy.value === 'priceAsc' ? leftPrice - rightPrice : rightPrice - leftPrice) || left.name.localeCompare(right.name)
    })
})
const totalPages = computed(() => Math.ceil(filteredCatalog.value.length / PAGE_SIZE))
const hasTokenPricing = computed(() => filteredCatalog.value.some(model => model.mode === 'token'))
const pageModels = computed(() => filteredCatalog.value.slice((page.value - 1) * PAGE_SIZE, page.value * PAGE_SIZE))
const activeModel = computed(() => filteredCatalog.value.find(model => model.key === activeKey.value) ?? null)
const hasActiveFilter = computed(() => searchQuery.value.trim() !== '' || selectedPlatform.value !== 'all' || selectedMode.value !== 'all' || selectedGroupId.value !== 'all' || selectedRate.value !== 'all')

watch([searchQuery, selectedPlatform, selectedMode, selectedGroupId, selectedRate, sortBy], () => { page.value = 1 })
watch(rates, values => { if (selectedRate.value !== 'all' && !values.includes(selectedRate.value)) selectedRate.value = 'all' })
watch(groupOptions, groups => { if (selectedGroupId.value !== 'all' && !groups.some(group => group.id === selectedGroupId.value)) selectedGroupId.value = 'all' })
watch(totalPages, total => { if (page.value > total) page.value = Math.max(1, total) })

function resetFilters() {
  searchQuery.value = ''
  selectedPlatform.value = 'all'
  selectedMode.value = 'all'
  selectedGroupId.value = 'all'
  selectedRate.value = 'all'
}

/** 换页后从新一页第一项开始；键盘焦点不留在视口外的页尾。 */
async function changePage(target: number) {
  page.value = target
  await nextTick()
  results.value?.focus({ preventScroll: true })
  results.value?.scrollIntoView({ block: 'start' })
}

/** 详情弹窗可见时不抢焦点，保留其他编辑控件的快捷键。 */
function onShortcut(event: KeyboardEvent) {
  if (activeModel.value || event.defaultPrevented) return
  if (event.target instanceof HTMLElement && event.target !== searchInput.value &&
    (event.target.isContentEditable || event.target.matches('input, textarea, select'))) return
  if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === 'k') {
    event.preventDefault()
    searchInput.value?.focus()
  }
}
onMounted(() => window.addEventListener('keydown', onShortcut))
onBeforeUnmount(() => window.removeEventListener('keydown', onShortcut))
</script>

<style scoped>
.model-plaza-shell {
  --plaza-tint: color-mix(in srgb, var(--wn-accent) 7%, var(--wn-surface));
  color: var(--wn-ink);
}
.catalog-heading, .catalog-toolbar, .catalog-search, .catalog-pager {
  display: flex;
  align-items: center;
  gap: 12px;
}
.catalog-heading {
  justify-content: space-between;
  flex-wrap: wrap;
  margin-bottom: 28px;
}
.catalog-heading h1 {
  font: 600 34px/1.25 var(--wn-display);
}
.catalog-search {
  width: min(100%, 400px);
  padding: 0 14px;
  border: 1px solid var(--wn-rule);
  border-radius: 8px;
  color: var(--wn-muted);
  background: var(--wn-surface);
}
.catalog-search:focus-within {
  border-color: var(--wn-accent);
  outline: 2px solid var(--plaza-tint);
}
.catalog-search input {
  width: 100%;
  min-width: 0;
  min-height: 44px;
  color: var(--wn-ink);
  background: transparent;
  font-size: 14px;
  outline: none;
}
.catalog-search input::placeholder { color: var(--wn-muted); }
.catalog-layout {
  display: grid;
  grid-template-columns: 192px minmax(0, 1fr);
  align-items: start;
  gap: 28px;
}
.catalog-results {
  scroll-margin-top: 16px;
  min-width: 0;
  outline: none;
}
.catalog-toolbar {
  min-height: 40px;
  flex-wrap: wrap;
  margin-bottom: 16px;
  font-size: 13px;
}
.catalog-toolbar h2 {
  margin-right: auto;
  font-size: 16px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}
.catalog-unit, .catalog-toolbar select, .catalog-pager button {
  border: 1px solid var(--wn-rule);
  border-radius: 8px;
  background: var(--wn-surface);
}
.catalog-unit { display: flex; gap: 2px; padding: 3px; }
.catalog-unit button {
  min-height: 30px;
  padding: 0 10px;
  border-radius: 4px;
  color: var(--wn-muted);
}
.catalog-unit button[aria-pressed="true"] { background: var(--plaza-tint); color: var(--wn-accent); font-weight: 600; }
.catalog-unit button:hover { color: var(--wn-accent); }
.catalog-toolbar select { min-height: 38px; padding: 0 8px; max-width: 100%; }
.catalog-table {
  width: 100%;
  font-size: 14px;
  font-variant-numeric: tabular-nums;
  background: var(--wn-surface);
  border-radius: 8px;
  border-spacing: 0;
  border-collapse: separate;
  border: 1px solid var(--wn-rule);
  overflow: hidden;
}
.catalog-table thead th {
  text-align: right;
  background: color-mix(in srgb, var(--wn-ink) 3%, var(--wn-surface));
  padding: 12px;
  font-size: 13px;
  font-weight: 500;
  color: var(--wn-muted);
}
.catalog-table thead th:nth-child(-n+2) { text-align: left; }
.catalog-table thead th:first-child { width: 34%; padding-left: 16px; }
.catalog-table thead th:nth-child(2) { width: 22%; }
.catalog-table thead th:last-child { width: 64px; }
.catalog-status { padding: 64px 16px; text-align: center; color: var(--wn-muted); font-size: 14px; border-top: 1px solid var(--wn-rule); }
.catalog-action { margin-top: 16px; color: var(--wn-accent); text-decoration: underline; }
.catalog-pager {
  justify-content: center;
  gap: 16px;
  margin-top: 24px;
  color: var(--wn-muted);
  font-size: 14px;
  font-variant-numeric: tabular-nums;
}
.catalog-pager button { padding: 11px; }
.catalog-pager button:not(:disabled):hover { color: var(--wn-accent); background: var(--plaza-tint); }
.catalog-pager button:disabled { opacity: .45; }
.catalog-hint { margin-top: 16px; font-size: 13px; text-align: center; color: var(--wn-muted); }
.plaza-description {
  overflow-wrap: anywhere;
  overflow-x: auto;
  margin-bottom: 24px;
  padding: 14px 18px;
  border-radius: 6px;
  line-height: 1.7;
  font-size: 14px;
  background-color: var(--plaza-tint);
}
.plaza-description :deep(h1), .plaza-description :deep(h2), .plaza-description :deep(h3) { @apply mb-2 mt-3 font-semibold first:mt-0; }
.plaza-description :deep(p) { @apply mb-2 last:mb-0; }
.plaza-description :deep(a) { color: var(--wn-accent); text-decoration: underline; text-underline-offset: 4px; }
.plaza-description :deep(ul) { @apply mb-2 list-disc pl-5; }
.plaza-description :deep(ol) { @apply mb-2 list-decimal pl-5; }
@media (max-width: 1023px) {
  .catalog-layout { grid-template-columns: 1fr; gap: 16px; }
  .catalog-heading { margin-bottom: 20px; }
}
@media (max-width: 767px) {
  .catalog-heading h1 { font-size: 26px; }
  .catalog-heading { display: grid; grid-template-columns: 1fr; gap: 16px; }
  .catalog-search { width: 100%; }
  .catalog-search input { font-size: 16px; }
  .catalog-table, .catalog-table tbody { display: block; }
  .catalog-table thead { @apply sr-only; }
  .catalog-toolbar { gap: 8px; }
  .catalog-toolbar h2 { width: 100%; font-size: 14px; }
  .catalog-toolbar select { flex: 1; min-width: 0; }
  .catalog-unit button { padding: 0 8px; }
}
</style>
