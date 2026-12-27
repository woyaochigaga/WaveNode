<template>
  <section v-if="visible" id="official-prices" class="wn-wrap op-section" aria-labelledby="home-prices-title">
    <div class="op-heading">
      <h2 id="home-prices-title">{{ t('officialPrices.title') }}</h2>
      <span class="op-meta">{{ t('officialPrices.synced') }} {{ priceDate(data?.fetched_at ?? null, locale) }}</span>
    </div>
    <div class="op-cards">
      <article v-for="card in cards" :key="card.slug" class="op-card">
        <div class="op-card-top">
          <span class="op-brand" aria-hidden="true">
            <PlatformIcon :platform="card.slug === 'chatgpt' ? 'openai' : card.slug === 'claude' ? 'anthropic' : 'grok'" size="lg" />
          </span>
          <h3>{{ card.name }}</h3>
          <span class="op-meta">{{ t('officialPrices.regions', { count: card.summary.regionCount }) }}</span>
        </div>
        <label class="sr-only" :for="`home-plan-${card.slug}`">{{ card.name }} {{ t('officialPrices.plan') }}</label>
        <select :id="`home-plan-${card.slug}`" v-model="selectedPlans[card.slug]" class="op-select op-plan-select">
          <option v-for="plan in card.plans" :key="plan" :value="plan">{{ plan }}</option>
        </select>

        <!-- 最低价拥有独立强调区；整个区域是实际路由链接，键盘和触屏均可使用。 -->
        <router-link v-if="card.summary.lowest" :to="detailLink(card.slug, card.plan)" class="op-lowest" :aria-label="`${card.name} ${t('officialPrices.allRegions')}`">
          <span class="op-lowest-label">{{ t('officialPrices.lowest') }}</span>
          <span class="op-price"><span class="op-currency">¥</span>{{ cnyPrice(card.summary.lowest.price_cny, locale) }}</span>
          <span class="op-lowest-bottom">
            <span><span aria-hidden="true">{{ countryFlag(card.summary.lowest.country_code) }}</span> {{ countryName(card.summary.lowest.country_code, locale) }}</span>
          </span>
        </router-link>

        <div class="op-region-list">
          <router-link v-for="region in card.summary.regions" :key="region.code" :to="detailLink(card.slug, card.plan, region.code)" class="op-region-row" :data-country="region.code">
            <span class="op-region-name"><span aria-hidden="true">{{ countryFlag(region.code) }}</span>{{ region.code === 'cn' ? t('officialPrices.domestic') : countryName(region.code, locale) }}</span>
            <span v-if="region.price" class="op-region-amount">¥{{ cnyPrice(region.price.price_cny, locale) }}</span>
            <span v-else class="op-meta">{{ t('officialPrices.unavailable') }}</span>
          </router-link>
        </div>
        <p class="op-meta op-source-date">{{ t('officialPrices.sourceUpdated') }} {{ priceDate(card.summary.lowest?.source_updated_at || null, locale) }}</p>
        <router-link :to="detailLink(card.slug, card.plan)" class="op-card-link">{{ t('officialPrices.allRegions') }}<Icon name="arrowRight" size="sm" /></router-link>
      </article>
    </div>
    <p class="op-footnote">{{ t('officialPrices.notice') }}</p>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { officialPricesAPI, type OfficialPricesPublic } from '@/api/officialPrices'
import { cnyPrice, countryFlag, countryName, homePriceSummary, officialApps, preferredPricePlan, priceDate } from '@/utils/officialPrices'
import Icon from '@/components/icons/Icon.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import '@/styles/officialPrices.css'

const { t, locale } = useI18n()
const emit = defineEmits<{ visible: [shown: boolean] }>()
const data = ref<OfficialPricesPublic | null>(null)
// 各产品独立记住所选套餐，切换一个产品时不会改变其他卡片。
const selectedPlans = reactive<Record<string, string>>({})
const cards = computed(() => officialApps.flatMap(app => {
  // 首页只对比订阅，同产品的充值记录不能成为默认套餐或最低价。
  const records = (data.value?.records || []).filter(price => price.slug === app.slug && price.kind === 'subscription')
  const plans = [...new Set(records.map(price => price.plan))]
  if (!plans.length) return []
  const plan = selectedPlans[app.slug] || preferredPricePlan(records, app.slug)
  return [{ ...app, plans, plan, summary: homePriceSummary(records, app.slug, plan, data.value?.home_countries || []) }]
}))
const visible = computed(() => Boolean(data.value?.enabled && data.value.home_enabled && cards.value.length))

function detailLink(slug: string, plan: string, country?: string) {
  return { name: 'OfficialPrices', params: { app: slug }, query: { plan, ...(country ? { country } : {}) } }
}

onMounted(async () => {
  try {
    data.value = await officialPricesAPI.getPublic(true)
    for (const card of cards.value) selectedPlans[card.slug] = card.plan
  } catch {
    // 价格是可选首页板块；服务不可用时隐藏板块，主站首页仍可正常访问。
    data.value = null
  }
  // 首屏锚点复用这次请求的结果，关闭展示或无有效数据时不留空入口。
  emit('visible', visible.value)
})
</script>
