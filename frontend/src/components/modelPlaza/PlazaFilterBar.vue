<template>
  <aside class="plaza-sidebar">
    <div class="filter-header">
      <h2>{{ t('modelPlaza.filters.title') }}<span v-if="count"> ({{ count }})</span></h2>
      <button type="button" @click="$emit('reset')">{{ t('modelPlaza.filters.clear') }}</button>
      <button
        type="button"
        class="lg:hidden"
        :aria-expanded="mobileExpanded"
        aria-controls="plaza-filters"
        @click="mobileExpanded = !mobileExpanded"
      >
        {{ mobileExpanded ? t('modelPlaza.filters.collapse') : t('modelPlaza.filters.expand') }}
      </button>
    </div>
    <!-- 平台与计费方式统计的是全部去重模型，分组和倍率仅细化报价。 -->
    <div id="plaza-filters" :class="{ 'hidden lg:block': !mobileExpanded }">
      <div v-if="platforms.length > 2" class="filter-block" role="group" :aria-label="t('modelPlaza.filters.platformLabel')">
        <h3>{{ t('modelPlaza.filters.platformLabel') }}</h3>
        <button
          v-for="option in platforms"
          :key="option.value"
          type="button"
          :aria-pressed="platform === option.value"
          @click="$emit('update:platform', option.value)"
        >
          <PlatformIcon v-if="option.value !== 'all'" :platform="option.value as GroupPlatform" size="sm" />
          {{ option.value === 'all' ? t('modelPlaza.filters.allPlatforms') : platformLabel(option.value) }}
          <span class="plaza-filter-count">{{ option.count }}</span>
        </button>
      </div>
      <div v-if="modes.length > 2" class="filter-block" role="group" :aria-label="t('modelPlaza.filters.modeLabel')">
        <h3>{{ t('modelPlaza.filters.modeLabel') }}</h3>
        <button
          v-for="option in modes"
          :key="option.value"
          type="button"
          :aria-pressed="mode === option.value"
          @click="$emit('update:mode', option.value)"
        >
          {{ modeLabel(option.value) }}
          <span class="plaza-filter-count">{{ option.count }}</span>
        </button>
      </div>
      <div v-if="groups.length > 1" class="filter-block" role="group" :aria-label="t('modelPlaza.filters.groupLabel')">
        <h3>{{ t('modelPlaza.filters.groupLabel') }}</h3>
        <button type="button" :aria-pressed="groupId === 'all'" @click="$emit('update:groupId', 'all')">
          {{ t('modelPlaza.filters.all') }}
        </button>
        <button
          v-for="group in groups"
          :key="group.id"
          type="button"
          :aria-pressed="groupId === group.id"
          @click="$emit('update:groupId', group.id)"
        >{{ group.name }}</button>
      </div>
      <div v-if="rates.length > 1" class="filter-block" role="group" :aria-label="t('modelPlaza.filters.rateLabel')">
        <h3>{{ t('modelPlaza.filters.rateLabel') }}</h3>
        <button type="button" :aria-pressed="rate === 'all'" @click="$emit('update:rate', 'all')">
          {{ t('modelPlaza.filters.all') }}
        </button>
        <button
          v-for="value in rates"
          :key="value"
          type="button"
          :aria-pressed="rate === value"
          @click="$emit('update:rate', value)"
        >×{{ value }}</button>
      </div>
    </div>
  </aside>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import { platformLabel } from '@/utils/platformColors'
import type { GroupPlatform } from '@/types'

const props = defineProps<{
  platforms: Array<{ value: string; count: number }>
  modes: Array<{ value: string; count: number }>
  groups: Array<{ id: number; name: string }>
  rates: number[]
  platform: string
  mode: string
  groupId: number | 'all'
  rate: number | 'all'
}>()

defineEmits<{
  'update:platform': [value: string]
  'update:mode': [value: string]
  'update:groupId': [value: number | 'all']
  'update:rate': [value: number | 'all']
  reset: []
}>()

const { t } = useI18n()
const mobileExpanded = ref(false)
const count = computed(() => [props.platform, props.mode, props.groupId, props.rate].filter(value => value !== 'all').length)

/** 筛选标签只使用接口提供的真实计费方式，不推断模型能力。 */
function modeLabel(mode: string): string {
  const label: Record<string, string> = {
    all: 'allModes', token: 'tokenMode', image: 'imageMode', video: 'videoMode', per_request: 'requestMode'
  }
  return t(`modelPlaza.filters.${label[mode] ?? 'requestMode'}`)
}
</script>

<style scoped>
.plaza-sidebar { min-width: 0; font-size: 14px; }
.filter-header { display: flex; align-items: center; min-height: 40px; gap: 12px; }
.filter-header h2 { margin-right: auto; font-size: 16px; font-weight: 600; }
.filter-header button { color: var(--wn-accent); min-height: 36px; font-size: 13px; }
.filter-header button:hover { text-decoration: underline; }
.filter-block {
  margin-top: 12px;
  padding-top: 12px;
  border-top: 1px solid var(--wn-rule);
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}
.filter-block h3 {
  width: 100%;
  margin-bottom: 6px;
  color: var(--wn-muted);
  font-weight: 500;
  font-size: 13px;
}
.filter-block button {
  display: flex;
  align-items: center;
  text-align: left;
  overflow-wrap: anywhere;
  max-width: 100%;
  gap: 8px;
  min-height: 36px;
  border-radius: 5px;
  padding: 6px 10px;
}
.filter-block button:hover { background: var(--wn-surface); }
.filter-block button[aria-pressed="true"] {
  background: var(--plaza-tint);
  color: var(--wn-accent);
  font-weight: 600;
}
.plaza-filter-count {
  margin-left: auto;
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}
@media (min-width: 1024px) {
  .plaza-sidebar {
    position: sticky;
    top: 88px;
    max-height: calc(100dvh - 104px);
    overflow-y: auto;
    padding: 0 4px 4px;
  }
  .filter-block button { width: 100%; }
}
@media (max-width: 1023px) {
  .plaza-sidebar { border-bottom: 1px solid var(--wn-rule); padding-bottom: 8px; }
  .filter-block { margin-top: 8px; padding-top: 8px; }
}
</style>
