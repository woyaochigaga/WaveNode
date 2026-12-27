<template>
  <header class="workspace-header sticky top-0 z-30 border-b">
    <div class="flex h-full items-center justify-between gap-2 px-2 sm:px-4 md:gap-1 md:px-6">
      <!-- Left: Mobile Menu Toggle + Page Title -->
      <div class="flex min-w-0 items-center gap-1 sm:gap-3">
        <button
          id="sidebar-toggle"
          @click="toggleMobileSidebar"
          class="btn-ghost btn-icon shrink-0 lg:hidden"
          :aria-label="t('common.toggleMenu')"
          :title="t('common.toggleMenu')"
          :aria-expanded="appStore.mobileOpen"
          aria-controls="app-sidebar"
        >
          <Icon name="menu" size="md" />
        </button>

        <div class="min-w-0">
          <h1 class="truncate text-lg font-semibold" :title="pageTitle">
            {{ pageTitle }}
          </h1>
          <p v-if="pageDescription" class="hidden truncate text-xs text-gray-500 dark:text-dark-400 2xl:block" :title="pageDescription">
            {{ pageDescription }}
          </p>
        </div>
      </div>

      <div class="workspace-harbor hidden flex-1 self-stretch md:block" aria-hidden="true"></div>

      <!-- Right: Announcements + Docs + Language + Subscriptions + Balance + User Dropdown -->
      <div class="flex shrink-0 items-center sm:gap-1 xl:gap-2">
        <!-- Announcement Bell -->
        <AnnouncementBell v-if="user" />

        <!-- Docs Link -->
        <a
          v-if="desktopTools && docUrl"
          :href="docUrl"
          target="_blank"
          rel="noopener noreferrer"
          :title="t('nav.docs')"
          :aria-label="t('nav.docs')"
          class="btn btn-ghost px-2.5 py-1.5"
        >
          <Icon name="book" size="sm" />
          <span class="hidden xl:inline">{{ t('nav.docs') }}</span>
        </a>

        <!-- 窄屏把站点链接移入账户菜单，给标题和订阅预留空间。 -->
        <router-link
          v-if="desktopTools && user && modelPlazaEnabled"
          to="/model-plaza"
          :title="t('nav.modelPlaza')"
          :aria-label="t('nav.modelPlaza')"
          class="flex items-center gap-1.5 rounded-lg px-2.5 py-1.5 text-sm font-medium text-gray-600 transition-colors hover:bg-gray-100 hover:text-gray-900 dark:text-dark-400 dark:hover:bg-dark-800 dark:hover:text-white"
        >
          <Icon name="grid" size="sm" />
          <span class="hidden xl:inline">{{ t('nav.modelPlaza') }}</span>
        </router-link>

        <!-- Language Switcher -->
        <LocaleSwitcher />

        <!-- Subscription Progress (for users with active subscriptions; not mounted at all when the feature is off) -->
        <SubscriptionProgressMini v-if="user && subscriptionFeatureEnabled" />

        <!-- 顶栏使用单枚币面，展开后再展示完整币堆和积分明细。 -->
        <div
          v-if="user"
          class="balance-trigger group relative hidden items-center gap-1.5 rounded-lg px-2 py-1.5 tabular-nums outline-none focus-visible:ring-2 focus-visible:ring-primary-500/50 sm:flex"
          tabindex="0"
          role="group"
          :aria-label="`${balanceAvailableText}: ${formatHeaderMoney(availableBalance)}`"
          @mouseenter="balanceDismissed = false"
          @focus="balanceDismissed = false"
        >
          <Icon name="points" size="md" aria-hidden="true" />
          <span class="max-w-28 truncate text-sm font-semibold">
            {{ formatHeaderMoney(availableBalance) }}
          </span>
          <span
            v-if="frozenBalance > 0"
            class="hidden max-w-32 truncate rounded bg-amber-100 px-1.5 py-0.5 text-xs font-medium text-amber-800 dark:bg-amber-900/40 dark:text-amber-200 xl:inline-block"
          >
            {{ balanceFrozenLabel }}
          </span>
          <!-- 用内边距衔接触发区与明细，鼠标可移入面板选取数字。 -->
          <div v-if="!balanceDismissed" class="absolute right-0 top-full z-50 hidden w-72 pt-3 group-hover:block group-focus-within:block">
            <dl class="overflow-hidden rounded-lg border bg-white text-xs shadow-lg dark:bg-dark-800">
              <div class="balance-overview border-b">
                <dt>{{ balanceAvailableText }}</dt>
                <dd class="text-xl font-semibold">{{ formatHeaderMoney(availableBalance) }}</dd>
                <dd class="balance-art" aria-hidden="true"></dd>
              </div>
              <div class="balance-row pt-3">
                <dt>{{ balanceFrozenText }}</dt>
                <dd :class="{ 'text-amber-700 dark:text-amber-300': frozenBalance > 0 }">{{ formatHeaderMoney(frozenBalance) }}</dd>
              </div>
              <div class="balance-row pb-3 pt-2">
                <dt>{{ balanceTotalText }}</dt>
                <dd class="font-semibold">{{ formatHeaderMoney(totalBalance) }}</dd>
              </div>
            </dl>
          </div>
        </div>

        <!-- User Dropdown -->
        <div v-if="user" class="relative" ref="dropdownRef">
          <button
            ref="userMenuButtonRef"
            @click="toggleDropdown"
            class="flex items-center gap-2 rounded-md p-1.5 transition-colors hover:bg-gray-100 dark:hover:bg-dark-800"
            :aria-label="t('common.userMenu')"
            :aria-expanded="dropdownOpen"
            aria-haspopup="menu"
            aria-controls="user-menu"
          >
            <div class="flex h-8 w-8 shrink-0 items-center justify-center overflow-hidden rounded-full bg-gray-900 text-xs font-medium text-white dark:bg-dark-700">
              <img
                v-if="avatarUrl"
                :src="avatarUrl"
                :alt="displayName"
                class="h-full w-full object-cover"
              >
              <span v-else>{{ userInitials }}</span>
            </div>
            <div class="hidden max-w-28 text-left xl:block">
              <div class="truncate text-sm font-medium text-gray-900 dark:text-white">
                {{ displayName }}
              </div>
            </div>
            <Icon name="chevronDown" size="sm" class="hidden text-gray-400 md:block" />
          </button>

          <!-- Dropdown Menu -->
          <transition name="dropdown">
            <div v-if="dropdownOpen" id="user-menu" class="dropdown right-0 mt-2 w-60 overflow-y-auto" role="menu" @keydown="moveMenuFocus">
              <!-- User Info -->
              <div class="break-words border-b border-gray-100 px-4 py-3 dark:border-dark-700">
                <div class="text-sm font-medium text-gray-900 dark:text-white">
                  {{ displayName }}
                  <span class="ml-1 text-xs text-gray-500 dark:text-dark-400">{{ t('admin.users.roles.' + user.role) }}</span>
                </div>
                <div class="text-xs text-gray-500 dark:text-dark-400">{{ user.email }}</div>
              </div>

              <!-- Balance (mobile only) -->
              <dl class="border-b text-xs tabular-nums sm:hidden">
                <div class="balance-overview">
                  <dt>{{ balanceAvailableText }}</dt>
                  <dd class="text-lg font-semibold">{{ formatHeaderMoney(availableBalance) }}</dd>
                  <dd class="balance-art" aria-hidden="true"></dd>
                </div>
                <div v-if="frozenBalance > 0" class="balance-row py-2">
                  <dt>{{ balanceFrozenText }}</dt>
                  <dd class="text-amber-700 dark:text-amber-300">{{ formatHeaderMoney(frozenBalance) }}</dd>
                </div>
              </dl>

              <div class="py-1">
                <router-link to="/profile" @click="closeDropdown" class="dropdown-item" role="menuitem">
                  <Icon name="user" size="sm" />
                  {{ t('nav.profile') }}
                </router-link>
                <!-- 管理入口随账户菜单展示，普通用户不显示。 -->
                <router-link v-if="authStore.isAdmin" to="/admin/settings" @click="closeDropdown" class="dropdown-item" role="menuitem">
                  <Icon name="cog" size="sm" />
                  {{ t('nav.settings') }}
                </router-link>
              </div>

              <!-- Contact Support (only show if configured) -->
              <div
                v-if="contactInfo"
                class="border-t border-gray-100 px-4 py-2.5 dark:border-dark-700"
              >
                <div class="flex items-center gap-2 text-xs text-gray-500 dark:text-gray-400">
                  <svg
                    class="h-3.5 w-3.5 flex-shrink-0"
                    fill="none"
                    viewBox="0 0 24 24"
                    stroke="currentColor"
                    stroke-width="1.5"
                  >
                    <path
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      d="M20.25 8.511c.884.284 1.5 1.128 1.5 2.097v4.286c0 1.136-.847 2.1-1.98 2.193-.34.027-.68.052-1.02.072v3.091l-3-3c-1.354 0-2.694-.055-4.02-.163a2.115 2.115 0 01-.825-.242m9.345-8.334a2.126 2.126 0 00-.476-.095 48.64 48.64 0 00-8.048 0c-1.131.094-1.976 1.057-1.976 2.192v4.286c0 .837.46 1.58 1.155 1.951m9.345-8.334V6.637c0-1.621-1.152-3.026-2.76-3.235A48.455 48.455 0 0011.25 3c-2.115 0-4.198.137-6.24.402-1.608.209-2.76 1.614-2.76 3.235v6.226c0 1.621 1.152 3.026 2.76 3.235.577.075 1.157.14 1.74.194V21l4.155-4.155"
                    />
                  </svg>
                  <span>{{ t('common.contactSupport') }}:</span>
                  <span class="font-medium text-gray-700 dark:text-gray-300">{{
                    contactInfo
                  }}</span>
                </div>
              </div>

              <div class="border-t border-gray-100 py-1 dark:border-dark-700">
                <template v-if="!desktopTools">
                  <router-link v-if="modelPlazaEnabled" to="/model-plaza" class="dropdown-item" role="menuitem" @click="closeDropdown">
                    <Icon name="grid" size="sm" />
                    {{ t('nav.modelPlaza') }}
                  </router-link>
                  <a v-if="docUrl" :href="docUrl" target="_blank" rel="noopener noreferrer" class="dropdown-item" role="menuitem">
                    <Icon name="book" size="sm" />
                    {{ t('nav.docs') }}
                  </a>
                </template>
                <a href="/guides/" target="_blank" rel="noopener noreferrer" class="dropdown-item w-full" role="menuitem">
                  <Icon name="book" size="sm" />
                  {{ t('home.tutorial') }}
                </a>
                <button v-if="showOnboardingButton" @click="handleReplayGuide" class="dropdown-item w-full" role="menuitem">
                  <svg class="h-4 w-4" fill="currentColor" viewBox="0 0 24 24">
                    <path
                      d="M12 2a10 10 0 100 20 10 10 0 000-20zm0 14a1 1 0 110 2 1 1 0 010-2zm1.07-7.75c0-.6-.49-1.25-1.32-1.25-.7 0-1.22.4-1.43 1.02a1 1 0 11-1.9-.62A3.41 3.41 0 0111.8 5c2.02 0 3.25 1.4 3.25 2.9 0 2-1.83 2.55-2.43 3.12-.43.4-.47.75-.47 1.23a1 1 0 01-2 0c0-1 .16-1.82 1.1-2.7.69-.64 1.82-1.05 1.82-2.06z"
                    />
                  </svg>
                  {{ $t('onboarding.restartTour') }}
                </button>
              </div>

              <div class="border-t border-gray-100 py-1 dark:border-dark-700">
                <button
                  @click="handleLogout"
                  class="dropdown-item w-full text-red-600 hover:bg-red-50 dark:text-red-400 dark:hover:bg-red-900/20"
                  role="menuitem"
                >
                  <svg
                    class="h-4 w-4"
                    fill="none"
                    viewBox="0 0 24 24"
                    stroke="currentColor"
                    stroke-width="1.5"
                  >
                    <path
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      d="M15.75 9V5.25A2.25 2.25 0 0013.5 3h-6a2.25 2.25 0 00-2.25 2.25v13.5A2.25 2.25 0 007.5 21h6a2.25 2.25 0 002.25-2.25V15M12 9l-3 3m0 0l3 3m-3-3h12.75"
                    />
                  </svg>
                  {{ t('nav.logout') }}
                </button>
              </div>
            </div>
          </transition>
        </div>
      </div>
    </div>
  </header>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount, nextTick, watch } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useMediaQuery } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { useAppStore, useAuthStore, useOnboardingStore } from '@/stores'
import { useAdminSettingsStore } from '@/stores/adminSettings'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import SubscriptionProgressMini from '@/components/common/SubscriptionProgressMini.vue'
import AnnouncementBell from '@/components/common/AnnouncementBell.vue'
import Icon from '@/components/icons/Icon.vue'
import { formatPoints } from '@/utils/points'
import { sanitizeUrl } from '@/utils/url'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'
import { resolveRouteMetaKeys } from '@/router/title'
import { resolveSiteBillingMode } from '@/utils/siteBillingMode'

const router = useRouter()
const route = useRoute()
const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()
const adminSettingsStore = useAdminSettingsStore()
const onboardingStore = useOnboardingStore()

const user = computed(() => authStore.user)
const desktopTools = useMediaQuery('(min-width: 640px)')
const dropdownOpen = ref(false)
// Esc 收起积分明细，重新悬停或聚焦时再显示。
const balanceDismissed = ref(false)
const dropdownRef = ref<HTMLElement | null>(null)
const userMenuButtonRef = ref<HTMLButtonElement | null>(null)
const contactInfo = computed(() => appStore.contactInfo)
const docUrl = computed(() => sanitizeUrl(appStore.docUrl))
const modelPlazaEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.modelPlaza))
const avatarUrl = computed(() => user.value?.avatar_url?.trim() || '')
const availableBalance = computed(() => Number(user.value?.balance || 0))
const frozenBalance = computed(() => Number(user.value?.frozen_balance || 0))
const totalBalance = computed(() => availableBalance.value + frozenBalance.value)
const balanceAvailableText = computed(() => t('common.availableBalance') === 'common.availableBalance' ? '可用余额' : t('common.availableBalance'))
const balanceFrozenText = computed(() => t('common.frozenBalance') === 'common.frozenBalance' ? '冻结金额' : t('common.frozenBalance'))
const balanceTotalText = computed(() => t('common.totalBalance') === 'common.totalBalance' ? '总余额' : t('common.totalBalance'))
const balanceFrozenLabel = computed(() => `${balanceFrozenText.value} ${formatHeaderMoney(frozenBalance.value)}`)

// 标准模式按账号角色重放各自的引导。
const showOnboardingButton = computed(() => !authStore.isSimpleMode && !!user.value)

const userInitials = computed(() => {
  if (!user.value) return ''
  // Prefer username, fallback to email
  if (user.value.username) {
    return user.value.username.substring(0, 2).toUpperCase()
  }
  if (user.value.email) {
    // Get the part before @ and take first 2 chars
    const localPart = user.value.email.split('@')[0]
    return localPart.substring(0, 2).toUpperCase()
  }
  return ''
})

const displayName = computed(() => {
  if (!user.value) return ''
  return user.value.username || user.value.email?.split('@')[0] || ''
})

// 订阅功能关闭时不挂载顶栏订阅徽章（组件 onMounted 会拉取订阅接口）。
const subscriptionFeatureEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.subscription))

// 页面标题与 document.title 共用同一解析，合并入口的文案保持一致。
const routeMetaKeys = computed(() => resolveRouteMetaKeys(route, {
  billingMode: resolveSiteBillingMode(appStore.cachedPublicSettings),
}))

const pageTitle = computed(() => {
  // For custom pages, use the menu item's label instead of generic "自定义页面"
  if (route.name === 'CustomPage') {
    const id = route.params.id as string
    const publicItems = appStore.cachedPublicSettings?.custom_menu_items ?? []
    const menuItem = publicItems.find((item) => item.id === id)
      ?? (authStore.isAdmin ? adminSettingsStore.customMenuItems.find((item) => item.id === id) : undefined)
    if (menuItem?.label) return menuItem.label
  }
  const titleKey = routeMetaKeys.value.titleKey
  if (titleKey) {
    return t(titleKey)
  }
  return (route.meta.title as string) || ''
})

const pageDescription = computed(() => {
  const descKey = routeMetaKeys.value.descriptionKey
  if (descKey) {
    return t(descKey)
  }
  return (route.meta.description as string) || ''
})

function toggleMobileSidebar() {
  appStore.toggleMobileSidebar()
}

function toggleDropdown() {
  dropdownOpen.value = !dropdownOpen.value
}

function closeDropdown() {
  dropdownOpen.value = false
}

// 打开菜单后把焦点交给第一项，Esc 关闭后还原到触发按钮。
watch(dropdownOpen, async (open) => {
  if (!open) return
  await nextTick()
  dropdownRef.value?.querySelector<HTMLElement>('[role="menuitem"]')?.focus()
})

function handleDropdownKeydown(event: KeyboardEvent) {
  if (event.key !== 'Escape') return
  balanceDismissed.value = true
  if (dropdownOpen.value) {
    closeDropdown()
    userMenuButtonRef.value?.focus()
  }
}

// 菜单项随角色与站点设置变化，移动焦点时从当前可见列表读取。
function moveMenuFocus(event: KeyboardEvent) {
  if (!['ArrowDown', 'ArrowUp', 'Home', 'End'].includes(event.key)) return
  const menu = event.currentTarget as HTMLElement
  const items = Array.from(menu.querySelectorAll<HTMLElement>('[role="menuitem"]'))
  if (!items.length) return
  event.preventDefault()
  const index = items.indexOf(document.activeElement as HTMLElement)
  const step = event.key === 'ArrowUp' ? -1 : 1
  if (event.key === 'Home') items[0].focus()
  else if (event.key === 'End') items[items.length - 1].focus()
  else items[(index + step + items.length) % items.length].focus()
}

async function handleLogout() {
  closeDropdown()
  try {
    await authStore.logout()
  } catch (error) {
    // Ignore logout errors - still redirect to login
    console.error('Logout error:', error)
  }
  await router.push('/login')
}

function handleReplayGuide() {
  closeDropdown()
  onboardingStore.replay()
}

function formatHeaderMoney(value: number) {
  return t('payment.pointsAmount', { amount: formatPoints(value) })
}

function handleClickOutside(event: MouseEvent) {
  if (dropdownRef.value && !dropdownRef.value.contains(event.target as Node)) {
    closeDropdown()
  }
}

onMounted(() => {
  document.addEventListener('click', handleClickOutside)
  document.addEventListener('keydown', handleDropdownKeydown)
})

onBeforeUnmount(() => {
  document.removeEventListener('click', handleClickOutside)
  document.removeEventListener('keydown', handleDropdownKeydown)
})
</script>

<style scoped>
.workspace-header {
  height: var(--wn-topbar);
  background-color: var(--wn-surface);
}

.balance-trigger,
.balance-overview {
  background: color-mix(in srgb, #ce9c49 9%, var(--wn-surface));
}

.balance-trigger:is(:hover, :focus-within) {
  background: color-mix(in srgb, #ce9c49 17%, var(--wn-surface));
}

/* 金额优先占宽，长数字会让右侧的币堆缩小或收起。 */
.balance-overview {
  display: grid;
  grid-template-columns: minmax(0, max-content) 1fr;
  row-gap: .25rem;
  padding: 1rem;
  overflow-wrap: anywhere;
}

.balance-art {
  container-type: inline-size;
  grid-column: 2;
  grid-row: 1 / 3;
}

@container (min-width: 2.75rem) {
  .balance-art::before {
    content: '';
    display: block;
    height: 100%;
    margin-left: .5rem;
    background: url('/art/workspace-coins.webp') right center / contain no-repeat;
  }
}

.balance-overview dt,
.balance-row dt {
  color: var(--wn-muted);
}

.balance-row {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  gap: .25rem .75rem;
  padding-inline: 1rem;
  overflow-wrap: anywhere;
}

.balance-row dd {
  margin-left: auto;
}

/* 按标题与工具栏之间的实际留白显示横景，长标题优先。 */
.workspace-harbor {
  container-type: inline-size;
}

@container (min-width: 15rem) {
  .workspace-harbor::before {
    content: '';
    display: block;
    height: 100%;
    background: url('/art/workspace-harbor.webp') center / contain no-repeat;
  }

  .dark .workspace-harbor::before {
    filter: brightness(1.4);
  }
}

#user-menu {
  max-height: calc(100dvh - var(--wn-topbar) - 1rem);
  max-width: calc(100vw - 1rem);
}

.dropdown-enter-active,
.dropdown-leave-active {
  transition: transform 0.16s ease, opacity 0.16s ease;
}

.dropdown-enter-from,
.dropdown-leave-to {
  opacity: 0;
  transform: translateY(-4px);
}

@media (prefers-reduced-motion: reduce) {
  .dropdown-enter-active,
  .dropdown-leave-active {
    transition: none;
  }
}
</style>
