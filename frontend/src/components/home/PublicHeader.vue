<template>
  <header ref="header" class="public-mast" :class="{ 'over-art': transparent && !scrolled && !open }"
    @keydown.esc="dismiss" @focusout="handleFocusOut">
    <div class="mast-row">
      <RouterLink to="/home" class="mast-brand" @click="open = false">
        <img :src="siteLogo || '/wave-logo.svg'" alt="" />
        <span>{{ siteName }}</span>
      </RouterLink>
      <nav id="public-nav" :class="{ 'is-open': open }" :aria-label="t('home.navigation')" @click="open = false">
        <RouterLink to="/products">{{ t('home.products') }}</RouterLink>
        <RouterLink v-if="showModelPlazaEntry" to="/model-plaza">{{ t('nav.modelPlaza') }}</RouterLink>
        <RouterLink to="/key-usage">{{ t('home.usage') }}</RouterLink>
        <a :href="docUrl || '/guides/'" target="_blank" rel="noopener noreferrer">
          {{ t('home.tutorial') }}<Icon name="externalLink" size="xs" />
        </a>
      </nav>
      <div class="mast-tools">
        <LocaleSwitcher class="mast-locale" />
        <button type="button" :title="themeLabel" :aria-label="themeLabel" @click="toggleTheme">
          <Icon :name="isDark ? 'sun' : 'moon'" size="md" />
        </button>
        <RouterLink class="mast-account" :to="isAuthenticated ? dashboardPath : signIn" @click="open = false">
          {{ isAuthenticated ? t('home.dashboard') : t('home.login') }}
          <Icon name="arrowRight" size="sm" />
        </RouterLink>
        <button ref="trigger" class="menu-trigger" type="button" :aria-label="t('home.navigation')"
          :aria-expanded="open" aria-controls="public-nav" @click="toggleNavigation">
          <Icon :name="open ? 'x' : 'menu'" size="lg" />
        </button>
      </div>
    </div>
  </header>
</template>

<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { onClickOutside, useEventListener } from '@vueuse/core'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import Icon from '@/components/icons/Icon.vue'
import { usePublicSite } from '@/composables/usePublicSite'

defineProps<{ transparent?: boolean }>()
const { t } = useI18n()
const { siteName, siteLogo, docUrl, showModelPlazaEntry, isAuthenticated, dashboardPath, isDark, toggleTheme } = usePublicSite()
const header = ref<HTMLElement>()
const trigger = ref<HTMLButtonElement>()
const open = ref(false)
const scrolled = ref(window.scrollY > 16)
const themeLabel = computed(() => t(isDark.value ? 'home.switchToLight' : 'home.switchToDark'))
// 模型目录中登录后回到原页面，不影响首页默认的工作台入口。
const signIn = window.location.pathname === '/model-plaza'
  ? { path: '/login', query: { redirect: '/model-plaza' } }
  : '/login'

async function toggleNavigation() {
  open.value = !open.value
  // 菜单在 DOM 中位于按钮前面，打开后把焦点送到第一项。
  if (open.value) {
    await nextTick()
    header.value?.querySelector<HTMLElement>('nav a')?.focus({ preventScroll: true })
  }
}

function dismiss() {
  if (!open.value) return
  open.value = false
  trigger.value?.focus()
}

function handleFocusOut(event: FocusEvent) {
  if (event.relatedTarget instanceof Node && !header.value?.contains(event.relatedTarget)) open.value = false
}

onClickOutside(header, () => { open.value = false })
useEventListener(window, 'scroll', () => { scrolled.value = window.scrollY > 16 }, { passive: true })
</script>

<style scoped>
.public-mast {
  position: sticky;
  inset-block-start: 0;
  z-index: 40;
  color: var(--wn-ink);
  background: var(--wn-paper);
  transition: color .24s ease, background-color .24s ease;
}
.public-mast.over-art { color: #fffdf4; background-color: transparent; }
.mast-row, .mast-tools, .mast-brand, .mast-account, nav, nav a {
  display: flex;
  align-items: center;
}
.mast-row { height: 72px; padding-inline: 4%; gap: 28px; }
.mast-brand { min-width: 0; gap: 8px; font: bold 25px/1 var(--wn-display); margin-right: auto; }
.mast-brand img { width: 38px; height: 38px; object-fit: contain; }
.mast-brand span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
nav { gap: 30px; }
nav a { gap: 5px; min-height: 42px; font-size: 15px; font-weight: 500; white-space: nowrap; }
nav a:hover, nav a[aria-current] { text-decoration: underline; text-underline-offset: 7px; }
.mast-tools { gap: 6px; }
.mast-tools > button { display: grid; place-items: center; width: 40px; height: 42px; }
.mast-tools .menu-trigger { display: none; }
.mast-locale :deep(> button) { color: inherit; }
.mast-locale :deep(> button:hover) { background: transparent; }
.mast-locale :deep(> button > span:first-child) { display: none; }
.mast-locale :deep(> button > span:nth-child(2)) { display: inline; }
.mast-locale :deep(> button svg) { color: inherit; }
.mast-account {
  margin-left: 6px;
  background: var(--wn-ink);
  color: var(--wn-paper);
  border-radius: 99px;
  font-weight: 600;
  font-size: 14px;
  gap: 10px;
  padding: 0 19px;
  height: 40px;
  white-space: nowrap;
}
.over-art .mast-account { background: #faf8ee; color: #132d28; }
.mast-account svg { transition: transform .2s; }
.mast-account:hover svg { transform: translateX(3px); }
@media (max-width: 1023px) {
  .mast-row { gap: 14px; padding-inline: 20px; }
  .mast-tools .menu-trigger { display: grid; }
  nav { display: none; position: absolute; top: 100%; inset-inline: 0; background: var(--wn-paper); padding: 6px 24px 20px; }
  nav.is-open { display: block; }
  nav a { min-height: 48px; }
}
@media (max-width: 639px) {
  .mast-row { height: 60px; gap: 4px; padding: 0 10px 0 16px; }
  .mast-brand { font-size: 20px; gap: 4px; }
  .mast-brand img { width: 28px; height: 28px; }
  .mast-tools { gap: 0; }
  .mast-account { margin-inline: 5px 2px; padding-inline: 13px; height: 35px; }
  .mast-account svg { display: none; }
}
@media (max-width: 380px) {
  .mast-brand { font-size: 17px; }
  .mast-brand img { width: 22px; height: 22px; }
  .mast-row { padding-inline: 10px 4px; }
  .mast-tools > button { width: 34px; }
  .mast-tools .mast-locale :deep(> button) { padding-inline: 3px; font-size: 12px; }
  .mast-account { padding-inline: 10px; }
}
@media (prefers-reduced-motion: reduce) {
  .public-mast, .mast-account svg { transition: none; }
}
</style>
