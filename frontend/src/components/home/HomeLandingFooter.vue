<template>
  <footer>
    <div class="footer-columns">
      <div class="brand">
        <RouterLink to="/home" class="signature">{{ siteName }}</RouterLink>
        <p class="intro">{{ t('home.intro') }}</p>
        <p class="author">{{ t('home.author') }} - <a :href="`mailto:${authorEmail}`">{{ authorEmail }}</a></p>
        <small>© {{ new Date().getFullYear() }} {{ siteName }}</small>
      </div>
      <nav :aria-label="t('home.resources')">
        <RouterLink to="/products">{{ t('home.products') }}</RouterLink>
        <RouterLink v-if="showModelPlazaEntry" to="/model-plaza">{{ t('nav.modelPlaza') }}</RouterLink>
        <RouterLink to="/key-usage">{{ t('home.usage') }}</RouterLink>
        <a v-if="docUrl && docUrl !== '/guides/'" href="/guides/">{{ t('home.guides') }}</a>
      </nav>
      <div class="actions">
        <a :href="docUrl || '/guides/'" target="_blank" rel="noopener noreferrer">{{ t('home.tutorial') }}</a>
        <RouterLink class="account" :to="isAuthenticated ? dashboardPath : '/login'">
          {{ isAuthenticated ? t('home.goToDashboard') : t('home.getStarted') }}
        </RouterLink>
      </div>
    </div>
    <img class="atelier" :src="atelierUrl" width="2400" height="620" loading="lazy" alt="" />
  </footer>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { usePublicSite } from '@/composables/usePublicSite'

const { t } = useI18n()
const { siteName, docUrl, showModelPlazaEntry, isAuthenticated, dashboardPath } = usePublicSite()
const authorEmail = 'woyaochigaga@gmail.com'
const atelierUrl = '/art/atelier.webp'
</script>

<style scoped>
footer { background: var(--wn-paper); color: var(--wn-ink); }
.footer-columns {
  display: grid;
  grid-template-columns: minmax(0, 1.5fr) minmax(0, 1fr) 192px;
  align-items: start;
  gap: 40px;
  padding: 80px 6.25% 8%;
}
.brand { overflow-wrap: anywhere; color: var(--wn-muted); }
.signature { font: 600 56px/1 var(--wn-display); color: var(--wn-ink); }
.intro { margin-top: 28px; max-width: 370px; font-size: 20px; line-height: 1.5; text-wrap: balance; }
.author { margin-top: 28px; font-size: 16px; }
.author a { color: var(--wn-ink); text-decoration: underline; text-underline-offset: 4px; }
small { display: block; margin-top: 12px; font-size: 14px; }
nav, .actions { display: grid; gap: 16px; }
nav { justify-items: start; }
nav a { display: flex; align-items: center; min-height: 44px; }
nav a:hover { text-decoration: underline; text-underline-offset: 5px; }
.author a:hover { color: var(--wn-accent); }
.actions a {
  display: grid;
  place-items: center;
  min-height: 48px;
  padding: 10px 16px;
  border: 1px solid var(--wn-rule);
  border-radius: 99px;
  text-align: center;
  font-weight: 500;
}
.actions .account, .actions a:hover {
  color: var(--wn-paper);
  background: var(--wn-ink);
  border-color: var(--wn-ink);
}
.actions .account:hover { background: var(--wn-accent); border-color: var(--wn-accent); }
/* 小屏以讲述者和听众之间为取景中心，两边的人脸同时留在画面内。 */
.atelier { display: block; width: 100%; height: auto; min-height: min(45vw, 185px); object-fit: cover; object-position: 77% bottom; }
@media (max-width: 959px) {
  .footer-columns { gap: 28px; padding: 56px 5% 64px; grid-template-columns: minmax(0, 1fr) minmax(120px, .6fr) 165px; }
  .signature { font-size: 44px; }
  .intro { font-size: 18px; margin-top: 20px; }
  .author { margin-top: 20px; font-size: 15px; }
  nav { gap: 10px; }
}
@media (max-width: 719px) {
  .footer-columns { padding: 48px 5% 36px; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 30px 12px; }
  .brand { grid-column: 1 / -1; }
  nav { gap: 2px; font-size: 15px; }
  .actions { gap: 12px; }
  .actions a { padding-inline: 8px; font-size: 14px; }
}
</style>
