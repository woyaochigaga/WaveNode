<template>
  <main class="not-found flex min-h-screen flex-col items-center justify-center px-5 py-12 text-center">
    <p class="text-8xl leading-none sm:text-9xl">404</p>
    <h1 class="mb-8 mt-4 text-2xl font-semibold">{{ t('errors.pageNotFound') }}</h1>
    <div class="flex w-full max-w-sm flex-wrap justify-center gap-3">
      <router-link to="/home" class="btn btn-primary">
        <Icon name="home" size="md" />
        {{ t('officialPrices.backHome') }}
      </router-link>
      <router-link to="/dashboard" class="btn btn-secondary">
        {{ t('home.goToDashboard') }}
      </router-link>
    </div>
    <button v-if="canGoBack" type="button" class="btn btn-ghost mt-5" @click="router.back()">
      <Icon name="arrowLeft" size="sm" />
      {{ t('common.back') }}
    </button>
  </main>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import Icon from '@/components/icons/Icon.vue'

const { t } = useI18n()
const router = useRouter()
// 直接打开错误地址时没有站内前一页，保留固定的首页和控制台入口。
const canGoBack = Boolean(window.history.state?.back)
</script>

<style scoped>
.not-found {
  color: var(--wn-ink);
  background: var(--wn-paper);
}

.not-found p {
  font-family: var(--wn-display);
  color: var(--wn-accent);
}
</style>
