import { computed, ref } from 'vue'
import { useAppStore, useAuthStore } from '@/stores'
import { sanitizeUrl } from '@/utils/url'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'

/** 公开页面共用同一组品牌配置、入口权限和接入地址。 */
export function usePublicSite() {
  const appStore = useAppStore()
  const authStore = useAuthStore()
  const siteName = computed(() => appStore.cachedPublicSettings?.site_name || appStore.siteName || 'WaveNode')
  const siteLogo = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.site_logo || appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
  const docUrl = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.doc_url || appStore.docUrl || ''))
  const isAuthenticated = computed(() => authStore.isAuthenticated)
  const dashboardPath = computed(() => authStore.isAdmin ? '/admin/dashboard' : '/dashboard')
  const showModelPlazaEntry = computed(() =>
    isFeatureFlagEnabled(FeatureFlags.modelPlaza) &&
    (isAuthenticated.value || appStore.cachedPublicSettings?.model_plaza_require_auth !== true)
  )
  // 后台允许配置到域名、代理路径或完整的 v1 地址。
  const openAIEndpoint = computed(() => {
    const base = (appStore.apiBaseUrl?.trim() || window.location.origin).replace(/\/+$/, '')
    return base.endsWith('/v1') ? base : `${base}/v1`
  })
  const isDark = ref(document.documentElement.classList.contains('dark'))
  function toggleTheme() {
    isDark.value = document.documentElement.classList.toggle('dark')
    localStorage.setItem('theme', isDark.value ? 'dark' : 'light')
  }

  return { siteName, siteLogo, docUrl, isAuthenticated, dashboardPath, showModelPlazaEntry, openAIEndpoint, isDark, toggleTheme }
}
