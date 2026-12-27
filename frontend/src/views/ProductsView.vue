<template>
  <div class="products">
    <PublicHeader />
    <main>
      <div class="wn-wrap workspace">
        <div class="product-intro">
          <div>
            <h1>{{ t('home.productTitle') }}</h1>
            <p>{{ t('home.productSummary') }}</p>
          </div>
          <div class="actions">
            <RouterLink class="create" :to="keyTarget">
              <Icon name="key" size="sm" />{{ t('home.createKey') }}
            </RouterLink>
            <a class="guide" href="/guides/openai-compatible-api/">
              {{ t('home.guides') }}<Icon name="arrowRight" size="sm" />
            </a>
          </div>
        </div>
        <RequestDeck />
      </div>
      <section class="details" aria-labelledby="catalog-heading">
        <div class="wn-wrap">
          <h2 id="catalog-heading">{{ t('home.resources') }}</h2>
          <div v-for="item in items" :key="item.id" class="resource">
            <h3>{{ t('home.productSteps.' + item.id) }}</h3>
            <p>{{ t('home.productSteps.' + item.id + 'Desc') }}</p>
            <RouterLink v-if="item.path" :to="item.path">
              {{ item.label }}<Icon name="arrowRight" size="sm" />
            </RouterLink>
            <a v-else href="/guides/">{{ t('home.guides') }}<Icon name="arrowRight" size="sm" /></a>
          </div>
        </div>
      </section>
    </main>
    <HomeLandingFooter />
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import PublicHeader from '@/components/home/PublicHeader.vue'
import HomeLandingFooter from '@/components/home/HomeLandingFooter.vue'
import RequestDeck from '@/components/home/RequestDeck.vue'
import Icon from '@/components/icons/Icon.vue'
import { usePublicSite } from '@/composables/usePublicSite'

const { t } = useI18n()
const { isAuthenticated, showModelPlazaEntry } = usePublicSite()
const keyTarget = computed(() => isAuthenticated.value ? '/keys' : { path: '/login', query: { redirect: '/keys' } })

// 目录受限时保留公开教程，访客仍可凭已有密钥查询用量。
const items = computed(() => [
  { id: 'keys', path: keyTarget.value, label: t('home.createKey') },
  { id: 'route', path: showModelPlazaEntry.value ? '/model-plaza' : '', label: t('home.models') },
  { id: 'usage', path: isAuthenticated.value ? '/usage' : '/key-usage', label: t('home.usage') }
])
</script>

<style scoped>
.products { background: var(--wn-surface); color: var(--wn-ink); }
main { background: #10292b; }
.workspace { color: #fffdf4; padding-block: 60px; }
.product-intro, .actions, a { display: flex; align-items: center; }
.product-intro { justify-content: space-between; gap: 24px; margin-bottom: 44px; }
h1, h2, h3 { font-family: var(--wn-display); font-weight: 600; line-height: 1.25; }
h1 { font-size: 56px; font-weight: 500; }
h2 { font-size: 36px; margin-bottom: 14px; }
h3 { font-size: 18px; }
p { font-size: 16px; line-height: 1.7; color: var(--wn-muted); }
.product-intro p { color: inherit; margin-top: 14px; font-size: 18px; max-width: 680px; }
.actions { gap: 22px; flex-shrink: 0; flex-wrap: wrap; }
a { width: fit-content; gap: 8px; min-height: 44px; font-weight: 600; font-size: 15px; }
.create { background: #c4e4da; color: #132e2b; padding-inline: 18px; border-radius: 99px; }
.create:hover { background: #fffdf4; }
a:not(.create):hover { text-decoration: underline; text-underline-offset: 4px; }
.details { background: var(--wn-paper); padding-block: 52px; }
.resource {
  display: grid;
  grid-template-columns: 19% minmax(0, 1fr) 20%;
  align-items: center;
  gap: 32px;
  padding-block: 20px;
}
.resource a { color: var(--wn-accent); justify-self: end; }
@media (max-width: 999px) {
  .workspace { padding-block: 40px 52px; }
  .product-intro { flex-direction: column; align-items: start; gap: 20px; margin-bottom: 32px; }
  h1 { font-size: 40px; }
  .resource { gap: 16px; grid-template-columns: 1fr 2fr auto; }
}
@media (max-width: 639px) {
  .workspace, .details { padding-block: 32px; }
  .product-intro { margin-bottom: 28px; }
  h1 { font-size: 32px; }
  h2 { font-size: 24px; }
  .product-intro p { font-size: 16px; margin-top: 10px; }
  .actions { gap: 8px 16px; }
  .create { padding-inline: 14px; }
  a { font-size: 14px; }
  .resource { grid-template-columns: 1fr auto; padding-block: 12px; gap: 4px 12px; }
  .resource p { grid-column: 1 / -1; grid-row: 2; }
}
</style>
