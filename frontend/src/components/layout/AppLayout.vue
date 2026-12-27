<template>
  <div class="workspace min-h-screen">
    <AppSidebar :desktop="desktop" />
    <div
      class="relative min-h-screen min-w-0 motion-safe:transition-[margin] motion-safe:duration-200"
      :class="sidebarCollapsed ? 'lg:ml-[72px]' : 'lg:ml-[232px]'"
      :inert="!desktop && appStore.mobileOpen"
    >
      <AppHeader />
      <main class="min-w-0">
        <slot />
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import '@/styles/onboarding.css'
import { computed, onMounted, watch } from 'vue'
import { useMediaQuery } from '@vueuse/core'
import { useAppStore } from '@/stores'
import { useAuthStore } from '@/stores/auth'
import { useOnboardingTour } from '@/composables/useOnboardingTour'
import { useOnboardingStore } from '@/stores/onboarding'
import AppSidebar from './AppSidebar.vue'
import AppHeader from './AppHeader.vue'

const appStore = useAppStore()
const authStore = useAuthStore()
const desktop = useMediaQuery('(min-width: 1024px)')
const sidebarCollapsed = computed(() => appStore.sidebarCollapsed)
const isAdmin = computed(() => authStore.user?.role === 'admin')

const { replayTour } = useOnboardingTour({
  storageKey: isAdmin.value ? 'admin_guide' : 'user_guide',
  autoStart: true
})

const onboardingStore = useOnboardingStore()

// 旋转屏幕或拉宽窗口后关闭抽屉，避免回到手机宽度时遮住当前页面。
watch(desktop, (wide) => {
  if (wide && appStore.mobileOpen) appStore.setMobileOpen(false)
})

onMounted(() => {
  onboardingStore.setReplayCallback(replayTour)
})

defineExpose({ replayTour })
</script>

<style scoped>
.workspace {
  --wn-topbar: 3.5rem;
  --wn-inset: 1.5rem;
  background-color: var(--wn-paper);
}

main {
  padding: var(--wn-inset);
}

@media (max-width: 767px) {
  .workspace {
    --wn-inset: 1rem;
  }
}
</style>
