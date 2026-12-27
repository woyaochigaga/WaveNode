<template>
  <article class="dashboard-metric" :class="{ 'dashboard-metric--featured': featured }">
    <div class="flex flex-wrap items-center gap-1">
      <p class="text-[13px] font-medium text-gray-600 dark:text-dark-300">{{ label }}</p>
      <HelpTooltip v-if="help || $slots.help" width-class="w-80">
        <slot name="help">{{ help }}</slot>
      </HelpTooltip>
      <div v-if="$slots.status" class="ml-auto">
        <slot name="status" />
      </div>
    </div>

    <div class="dashboard-metric__value">
      <slot name="value">{{ value }}</slot>
    </div>
    <div v-if="$slots.default" class="mt-1 text-xs leading-5 text-gray-500 dark:text-dark-300">
      <slot />
    </div>
    <span v-if="featured" class="dashboard-metric__art" aria-hidden="true"></span>
  </article>
</template>

<script setup lang="ts">
import HelpTooltip from '@/components/common/HelpTooltip.vue'

withDefaults(defineProps<{
  label: string
  value?: string | number
  help?: string
  featured?: boolean
}>(), {
  value: '-',
  help: '',
  featured: false,
})
</script>

<style scoped>
.dashboard-metric {
  min-width: 0;
  padding: 1rem;
  font-variant-numeric: tabular-nums;
  overflow-wrap: anywhere;
  background: var(--wn-surface);
}

.dashboard-metric__value {
  margin-top: .375rem;
  color: var(--wn-ink);
  font-size: 1.5rem;
  font-weight: 600;
  line-height: 2rem;
}

.dashboard-metric--featured .dashboard-metric__value {
  font-size: 1.875rem;
}

/* 指标文字按原尺寸排版，长金额和多语言文案可把右侧插画压缩到零。 */
.dashboard-metric--featured {
  display: grid;
  grid-template-columns: minmax(0, max-content) 1fr;
  grid-template-rows: repeat(3, max-content);
}

.dashboard-metric__art {
  grid-column: 2;
  grid-row: 1 / 4;
  container-type: inline-size;
}

@container (min-width: 2.25rem) {
  .dashboard-metric__art::after {
    content: '';
    display: block;
    height: 100%;
    margin-left: .5rem;
    background: right center / contain no-repeat;
  }

  .user-dashboard .dashboard-metric__art::after {
    background-image: url('/art/workspace-coins.webp');
  }

  .admin-dashboard .dashboard-metric__art::after {
    background-image: url('/art/workspace-globe.webp');
  }
}

/* 两个仪表盘共用一条指标带，列宽扣除 3 条 1px 分隔线后均分，窄屏切换为两列。 */
:global(.dashboard-metrics-grid) {
  gap: 1px;
  overflow: hidden;
  border: 1px solid var(--wn-rule);
  border-radius: 8px;
  background: var(--wn-rule);
}

.dashboard-metrics-grid--compact .dashboard-metric {
  padding-block: .625rem;
}

.dashboard-metrics-grid--compact .dashboard-metric__value {
  font-size: 1.125rem;
  line-height: 1.5rem;
  margin-top: .125rem;
}

@media (max-width: 1199px) {
  .dashboard-metric {
    padding: .75rem;
  }

  .dashboard-metric__value {
    font-size: 1.125rem;
    line-height: 1.5rem;
  }

  .dashboard-metric--featured .dashboard-metric__value {
    font-size: 1.25rem;
  }
}
</style>
