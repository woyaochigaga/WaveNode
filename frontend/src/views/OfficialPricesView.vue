<template>
  <div class="op-page">
    <PublicHeader />
    <main class="wn-wrap op-detail">
      <div class="op-heading">
        <div>
          <h1>{{ t('officialPrices.title') }}</h1>
          <p v-if="lowest" class="op-meta">{{ t('officialPrices.notice') }}</p>
        </div>
        <nav v-if="availableApps.length" class="op-product-tabs" :aria-label="t('officialPrices.admin.apps')">
          <router-link
            v-for="app in availableApps"
            :key="app.slug"
            :to="{ name: 'OfficialPrices', params: { app: app.slug } }"
            class="op-tab"
            :aria-current="app.slug === activeApp?.slug ? 'page' : undefined"
          >{{ app.name }}</router-link>
        </nav>
      </div>

      <div v-if="loading" class="op-empty" role="status">{{ t('common.loading') }}</div>
      <div v-else-if="error" class="op-empty" role="alert">
        <p>{{ t('officialPrices.loadError') }}</p>
        <button type="button" class="btn btn-primary" @click="load">{{ t('officialPrices.retry') }}</button>
      </div>
      <div v-else-if="!data?.enabled" class="op-empty">{{ t('officialPrices.disabled') }}</div>
      <div v-else-if="!activeApp || !lowest" class="op-empty">
        <p>{{ t('officialPrices.empty') }}</p>
        <p class="op-meta">{{ t('officialPrices.emptyHint') }}</p>
      </div>
      <template v-else>
        <!-- 地区链接进入时，摘要中保留该地区的价格，列表仍呈现完整的地区对比。 -->
        <div class="op-detail-summary">
          <div class="op-lowest">
            <span class="op-lowest-label">{{ t('officialPrices.lowest') }}</span>
            <span class="op-price"><span class="op-currency">¥</span>{{ cnyPrice(lowest.price_cny, locale) }}</span>
            <span class="op-lowest-bottom">{{ countryName(lowest.country_code, locale) }} · {{ plan }}</span>
          </div>
          <div v-if="selected && selected.country_code !== lowest.country_code" class="op-lowest">
            <span class="op-lowest-label">{{ t('officialPrices.selectedRegion') }}</span>
            <span class="op-price"><span class="op-currency">¥</span>{{ cnyPrice(selected.price_cny, locale) }}</span>
            <span class="op-lowest-bottom">{{ countryName(selected.country_code, locale) }} · {{ selected.original_price }}</span>
            <span class="op-meta">
              {{ selected.price_cny === lowest.price_cny
                ? t('officialPrices.sameLowest')
                : t('officialPrices.comparedToLowest') + ' +¥' + cnyPrice(selected.price_cny - lowest.price_cny, locale) }}
            </span>
          </div>
          <div class="op-detail-info">
            <strong>{{ t('officialPrices.regions', { count: prices.length }) }}</strong>
            <span class="op-meta">{{ t('officialPrices.synced') }} {{ priceDate(data.fetched_at, locale) }}</span>
            <span v-if="!prices.some(price => price.country_code === 'cn')" class="op-meta">{{ t('officialPrices.domesticHint') }}</span>
          </div>
        </div>

        <div class="op-toolbar">
          <select :value="plan" :aria-label="t('officialPrices.plan')" class="op-select" @change="changePlan">
            <option v-for="name in plans" :key="name" :value="name">{{ name }}</option>
          </select>
          <label class="op-search">
            <Icon name="search" size="md" aria-hidden="true" />
            <input v-model="search" type="search" :aria-label="t('officialPrices.search')" :placeholder="t('officialPrices.search')">
          </label>
          <select v-model="descending" :aria-label="t('officialPrices.sort')" class="op-select">
            <option :value="false">{{ t('officialPrices.ascending') }}</option>
            <option :value="true">{{ t('officialPrices.descending') }}</option>
          </select>
        </div>
        <div class="op-table-wrap" role="region" :aria-label="t('officialPrices.title')" tabindex="0">
          <table class="op-table" :aria-label="plan">
            <thead>
              <tr>
                <th scope="col">{{ t('officialPrices.country') }}</th>
                <th scope="col">{{ t('officialPrices.original') }}</th>
                <th scope="col">{{ t('officialPrices.converted') }}</th>
                <th scope="col">{{ t('officialPrices.sourceUpdated') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="price in filteredPrices"
                :key="price.country_code"
                :class="{ 'is-lowest': price.price_cny === lowest.price_cny, 'is-selected': price === selected }"
                :data-country="price.country_code"
              >
                <td>
                  <span class="op-rank">{{ prices.indexOf(price) + 1 }}</span>
                  <span class="mr-2" aria-hidden="true">{{ countryFlag(price.country_code) }}</span>
                  {{ countryName(price.country_code, locale) }}
                  <span v-if="price.price_cny === lowest.price_cny" class="op-badge">{{ t('officialPrices.lowestShort') }}</span>
                </td>
                <td class="op-original">{{ price.original_price }}</td>
                <td class="op-converted">¥{{ cnyPrice(price.price_cny, locale) }}</td>
                <td class="op-meta">{{ priceDate(price.source_updated_at, locale) }}</td>
              </tr>
              <tr v-if="!filteredPrices.length">
                <td colspan="4">
                  <div class="op-no-match">
                    {{ t('officialPrices.noMatch') }}
                    <button type="button" class="underline" @click="search = ''">{{ t('common.clear') }}</button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </template>
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { officialPricesAPI, type OfficialPricesPublic } from '@/api/officialPrices'
import { cnyPrice, countryFlag, countryName, officialApps, preferredPricePlan, priceDate, sortedPlanPrices } from '@/utils/officialPrices'
import Icon from '@/components/icons/Icon.vue'
import PublicHeader from '@/components/home/PublicHeader.vue'
import '@/styles/officialPrices.css'

const { t, locale } = useI18n()
const route = useRoute()
const router = useRouter()
const data = ref<OfficialPricesPublic | null>(null)
const loading = ref(true)
const error = ref(false)
const search = ref('')
const descending = ref(false)
const availableApps = computed(() => officialApps.filter(app => data.value?.enabled && data.value.records.some(price => price.slug === app.slug)))
const activeApp = computed(() => availableApps.value.find(app => app.slug === route.params.app))
const plans = computed(() => [...new Set(data.value?.records.filter(price => price.slug === activeApp.value?.slug).map(price => price.plan) || [])])
// URL 保存套餐选择，分享链接或刷新页面都能回到同一组地区报价。
const plan = computed(() => typeof route.query.plan === 'string' && plans.value.includes(route.query.plan)
  ? route.query.plan : preferredPricePlan(data.value?.records || [], activeApp.value?.slug || ''))
const prices = computed(() => sortedPlanPrices(data.value?.records || [], activeApp.value?.slug || '', plan.value))
// 最低价和目标地区以完整套餐报价为准，不受搜索与排序影响。
const lowest = computed(() => prices.value[0])
const selected = computed(() => prices.value.find(price => price.country_code === route.query.country))
const filteredPrices = computed(() => {
  const query = search.value.trim().toLocaleLowerCase()
  const rows = prices.value.filter(price => !query || `${price.country_code} ${countryName(price.country_code, locale.value)}`.toLocaleLowerCase().includes(query))
  return descending.value ? [...rows].reverse() : rows
})

async function load() {
  loading.value = true
  error.value = false
  try { data.value = await officialPricesAPI.getPublic() } catch { error.value = true } finally { loading.value = false }
}

function changePlan(event: Event) {
  void router.replace({ query: { ...route.query, plan: (event.target as HTMLSelectElement).value } })
}

watch(() => route.params.app, () => { search.value = '' })
onMounted(load)
</script>
