<template>
  <div class="auth-page">
    <div class="auth-pane">
      <header class="flex items-center justify-between gap-3">
        <RouterLink to="/home" class="auth-brand" :title="siteName">
          <img :src="siteLogo || '/wave-logo.svg'" alt="" width="36" height="36" class="h-9 w-9 shrink-0 object-contain" />
          <span class="truncate">{{ siteName }}</span>
        </RouterLink>
        <LocaleSwitcher class="shrink-0" />
      </header>

      <main class="auth-content">
        <slot />
        <div v-if="$slots.footer" class="mt-6 text-center text-sm">
          <slot name="footer" />
        </div>
      </main>

      <footer class="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1 text-xs">
        <span>&copy; {{ currentYear }} {{ siteName }}</span>
        <span v-if="siteSubtitle">{{ siteSubtitle }}</span>
      </footer>
    </div>

    <!-- 画作只在宽屏加载。表单变长时允许整页滚动，右侧画作留在视口。 -->
    <figure class="auth-art">
      <figcaption lang="en">Johannes Vermeer, <cite>The Astronomer</cite>, 1668</figcaption>
    </figure>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useAppStore } from '@/stores'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import { sanitizeUrl } from '@/utils/url'

const appStore = useAppStore()

const siteName = computed(() => appStore.siteName || 'WaveNode')
const siteLogo = computed(() => sanitizeUrl(appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const siteSubtitle = computed(() => appStore.cachedPublicSettings?.site_subtitle?.trim())

const currentYear = new Date().getFullYear()

onMounted(() => {
  appStore.fetchPublicSettings()
})
</script>

<style scoped>
.auth-page {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  min-height: 100vh;
  min-height: 100svh;
  color: var(--wn-ink);
  background: var(--wn-paper);
}

.auth-pane {
  display: flex;
  flex-direction: column;
  width: 100%;
  max-width: 54rem;
  margin-inline: auto;
  padding: 1.25rem;
  overflow-wrap: anywhere;
}

.auth-pane footer {
  color: var(--wn-muted);
}

.auth-brand {
  display: flex;
  align-items: center;
  min-width: 0;
  gap: .5rem;
  font: 600 1.5rem/1.2 var(--wn-display);
}

.auth-content {
  width: min(100%, 25rem);
  margin: auto;
  padding-block: 3rem;
}

.auth-content :deep(h1) {
  font: 600 2rem/1.2 var(--wn-display);
  color: var(--wn-ink);
  text-wrap: balance;
}

/* 16px 避免手机浏览器聚焦时自动放大，验证码保留大字号。 */
.auth-content :deep(input.input:not([autocomplete="one-time-code"])) {
  min-height: 2.875rem;
  font-size: 1rem;
}

.auth-content :deep(.btn.w-full) {
  min-height: 2.875rem;
  white-space: normal;
}

.auth-content :deep(.input-label) {
  color: var(--wn-ink);
}

.auth-content :deep(a:hover) {
  text-decoration: underline;
  text-underline-offset: 3px;
}

.auth-art {
  display: none;
}

@media (min-width: 640px) {
  .auth-pane {
    padding: 2rem 3rem;
  }

  .auth-content :deep(h1) {
    font-size: 2.5rem;
  }
}

@media (min-width: 960px) {
  .auth-page {
    grid-template-columns: minmax(31rem, 1fr) minmax(0, 1fr);
  }

  .auth-art {
    position: sticky;
    top: 0;
    display: flex;
    align-items: flex-end;
    height: 100vh;
    height: 100svh;
    padding: 2rem;
    color: white;
    background: #102326 url('/art/relay-portrait.webp') center 61% / cover no-repeat;
  }

  .auth-art figcaption {
    font: 400 .875rem/1.5 var(--wn-display);
    text-shadow: 0 1px 4px #000;
  }
}
</style>
