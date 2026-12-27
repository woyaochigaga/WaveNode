<template>
  <div class="table-page-layout">
    <!-- 固定区域：操作按钮 -->
    <div v-if="$slots.actions" class="layout-section-fixed">
      <slot name="actions" />
    </div>

    <!-- 固定区域：搜索和过滤器 -->
    <div v-if="$slots.filters" class="layout-section-fixed">
      <slot name="filters" />
    </div>

    <!-- 滚动区域：表格 -->
    <div class="layout-section-scrollable">
      <div class="card table-scroll-container">
        <slot name="table" />
      </div>
    </div>

    <!-- 固定区域：分页器 -->
    <div v-if="$slots.pagination" class="layout-section-fixed">
      <slot name="pagination" />
    </div>
  </div>
</template>

<style scoped>
.table-page-layout {
  @apply flex min-w-0 flex-col gap-4;
  /* 扣除与布局共享的栏高和边距，让分页与筛选保留自然高度。 */
  height: calc(100vh - var(--wn-topbar) - 2 * var(--wn-inset));
  height: calc(100dvh - var(--wn-topbar) - 2 * var(--wn-inset));
}

.layout-section-fixed {
  @apply min-w-0 shrink-0;
}

.layout-section-scrollable {
  @apply flex min-h-48 min-w-0 flex-1 flex-col;
}

.table-scroll-container {
  @apply flex min-h-0 flex-1 flex-col overflow-hidden;
}

.table-scroll-container :deep(.table-wrapper) {
  @apply flex-1 overflow-x-auto overflow-y-auto;
  /* 确保横向滚动条显示在最底部 */
  scrollbar-gutter: stable;
}

.table-scroll-container :deep(table) {
  @apply w-full;
  min-width: max-content; /* 关键：确保表格宽度根据内容撑开，从而触发横向滚动 */
  display: table; /* 使用标准 table 布局以支持 sticky 列 */
}

/* 手机沿页面滚动，仍保留内层 .table-wrapper 处理宽表横向滚动。 */
@media (max-width: 1023px) {
  .table-page-layout {
    @apply h-auto;
  }

  .table-scroll-container {
    @apply h-auto flex-none overflow-visible border-none bg-transparent;
  }

  .layout-section-scrollable {
    @apply min-h-fit flex-none;
  }

  .table-scroll-container :deep(table) {
    min-width: 100%;
  }
}
</style>
