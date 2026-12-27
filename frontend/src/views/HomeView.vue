<template>
  <!-- 管理员自定义 HTML 或 iframe 始终优先于内置首页。 -->
  <div v-if="hasHomeContent" class="min-h-screen">
    <iframe
      v-if="isHomeContentUrl"
      :src="homeContent.trim()"
      class="h-screen w-full border-0"
      allowfullscreen
    ></iframe>
    <div v-else v-html="homeContent"></div>
    <HomeOfficialPrices />
  </div>

  <!-- 简洁首页仍由后台开关控制，继续保留既有展示与跳转。 -->
  <div
    v-else-if="compactHomeEnabled"
    data-testid="compact-home"
    class="flex min-h-screen flex-col bg-gray-50 text-gray-900 dark:bg-dark-950 dark:text-white"
  >
    <header class="border-b border-gray-200 px-4 py-4 sm:px-6 dark:border-dark-800">
      <nav class="mx-auto flex max-w-5xl flex-wrap items-center justify-between gap-3 sm:gap-4">
        <div class="flex min-w-0 flex-1 items-center gap-3">
          <img :src="siteLogo || '/wave-logo.svg'" :alt="siteName" class="h-9 w-9 shrink-0 object-contain" />
          <span class="min-w-0 truncate text-base font-semibold">{{ siteName }}</span>
        </div>
        <div class="flex max-w-full shrink-0 flex-wrap items-center justify-end gap-2">
          <a
            v-if="docUrl"
            :href="docUrl"
            target="_blank"
            rel="noopener noreferrer"
            class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg text-gray-500 hover:bg-gray-100 dark:text-dark-400 dark:hover:bg-dark-800"
            :title="t('home.viewDocs')"
          >
            <Icon name="book" size="md" />
          </a>
          <router-link
            v-if="showModelPlazaEntry"
            to="/model-plaza"
            class="flex h-10 shrink-0 items-center gap-1.5 rounded-lg px-2.5 text-sm font-medium text-gray-500 hover:bg-gray-100 hover:text-gray-700 dark:text-dark-400 dark:hover:bg-dark-800 dark:hover:text-white"
            :title="t('nav.modelPlaza')"
          >
            <Icon name="grid" size="md" />
            <span class="hidden sm:inline">{{ t('nav.modelPlaza') }}</span>
          </router-link>
          <button
            type="button"
            class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg text-gray-500 hover:bg-gray-100 dark:text-dark-400 dark:hover:bg-dark-800"
            :title="isDark ? t('home.switchToLight') : t('home.switchToDark')"
            @click="toggleTheme"
          >
            <Icon v-if="isDark" name="sun" size="md" />
            <Icon v-else name="moon" size="md" />
          </button>
          <router-link
            :to="isAuthenticated ? dashboardPath : '/login'"
            class="inline-flex min-h-10 shrink-0 items-center justify-center rounded-lg bg-gray-900 px-4 py-2 text-sm font-medium text-white hover:bg-gray-800 dark:bg-white dark:text-gray-900 dark:hover:bg-gray-200"
          >
            {{ isAuthenticated ? t('home.dashboard') : t('home.login') }}
          </router-link>
        </div>
      </nav>
    </header>

    <main class="flex min-w-0 flex-1 items-center justify-center px-4 py-16 sm:px-6">
      <div class="min-w-0 max-w-2xl text-center">
        <img :src="siteLogo || '/wave-logo.svg'" :alt="siteName" class="mx-auto mb-6 h-20 w-20 object-contain" />
        <h1 class="break-words text-3xl font-bold md:text-4xl">{{ siteName }}</h1>
        <p class="mt-4 whitespace-pre-wrap break-words text-base text-gray-600 dark:text-dark-300">
          {{ siteSubtitle }}
        </p>
        <router-link
          :to="isAuthenticated ? dashboardPath : '/login'"
          class="mt-8 inline-flex min-h-10 items-center justify-center rounded-lg bg-primary-600 px-5 py-2.5 text-sm font-medium text-white hover:bg-primary-700"
        >
          {{ isAuthenticated ? t('home.goToDashboard') : t('home.login') }}
        </router-link>
      </div>
    </main>

    <HomeOfficialPrices />
    <footer class="min-w-0 border-t border-gray-200 px-4 py-4 text-sm text-gray-500 dark:border-dark-800 dark:text-dark-400 sm:px-6">
      <div class="mx-auto flex max-w-5xl flex-col items-center justify-between gap-3 sm:flex-row">
        <span>&copy; {{ currentYear }} {{ siteName }}</span>
        <a href="/guides/" class="text-primary-600 hover:underline">{{ t('home.guides') }}</a>
        <LocaleSwitcher placement="top" />
      </div>
    </footer>
  </div>

  <!-- 默认落地页拆分为 Header、主体、Footer，站点配置仍从公共设置注入。 -->
  <div v-else class="home-landing relative isolate flex min-h-screen flex-col overflow-x-clip">
    <PublicHeader transparent />
    <HomeLandingBody :site-subtitle="siteSubtitle" />
    <HomeLandingFooter />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore, useAppStore } from '@/stores'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import Icon from '@/components/icons/Icon.vue'
import PublicHeader from '@/components/home/PublicHeader.vue'
import HomeLandingBody from '@/components/home/HomeLandingBody.vue'
import HomeLandingFooter from '@/components/home/HomeLandingFooter.vue'
import HomeOfficialPrices from '@/components/home/HomeOfficialPrices.vue'
import { usePublicSite } from '@/composables/usePublicSite'

const { t } = useI18n()
const authStore = useAuthStore()
const appStore = useAppStore()

const { siteName, siteLogo, docUrl, showModelPlazaEntry, isDark, isAuthenticated, dashboardPath, toggleTheme } = usePublicSite()
const siteSubtitle = computed(() => appStore.cachedPublicSettings?.site_subtitle || t('home.intro'))
const homeContent = computed(() => appStore.cachedPublicSettings?.home_content || '')
const hasHomeContent = computed(() => homeContent.value.trim().length > 0)
const compactHomeEnabled = computed(() => appStore.cachedPublicSettings?.compact_home_enabled === true)

const isHomeContentUrl = computed(() => {
  const content = homeContent.value.trim()
  return content.startsWith('http://') || content.startsWith('https://')
})

const currentYear = new Date().getFullYear()

onMounted(() => {
  authStore.checkAuth()

  // 公共设置未预载入时再请求，优先使用服务端注入缓存。
  if (!appStore.publicSettingsLoaded) {
    appStore.fetchPublicSettings()
  }
})
</script>

<style scoped>
.home-landing {
  color: var(--wn-ink);
  background: var(--wn-paper);
}
</style>
