<template>
  <section class="request" aria-labelledby="request-title">
    <div class="settings">
      <EndpointCopy />
      <div class="options" role="group" aria-labelledby="request-title">
        <div id="request-title">{{ t('home.exampleName') }}</div>
        <button v-for="(mode, i) in modes" :key="mode.path" type="button"
          :aria-pressed="activeMode === i" @click="activeMode = i">
          <span>{{ t(mode.label) }}</span>
          <code>{{ mode.method }} {{ mode.path }}</code>
          <Icon v-if="activeMode === i" name="check" size="sm" />
        </button>
      </div>
      <div class="languages" role="group" :aria-label="t('home.language')" @keydown="onKey">
        <button v-for="(lang, i) in languages" :key="lang" type="button"
          :aria-pressed="selected === i" @click="select(i)">{{ lang }}</button>
      </div>
    </div>
    <div class="deck" data-ui @keydown="onKey">
      <div ref="stack" class="stack" @pointerdown="start" @pointermove="move"
        @pointerup="finish" @pointercancel="cancel" @lostpointercapture="cancel">
        <article v-for="(i, rank) in order" :key="languages[i]" class="paper"
          :class="{ dragging: !rank && shift }" :aria-hidden="rank !== 0" :inert="rank !== 0"
          :style="!rank && shift ? { transform: dragTransform } : undefined">
          <header>
            <span>{{ languages[i] }}</span>
            <button class="copy" type="button" aria-live="polite" @click="copyToClipboard(samples[i])">
              <Icon :name="!rank && copied ? 'check' : 'copy'" size="sm" />
              {{ !rank && copied ? t('common.copied') : t('home.codeCopy') }}
            </button>
          </header>
          <pre :key="activeMode" tabindex="0" :aria-label="languages[i]"><code>{{ samples[i] }}</code></pre>
          <p>{{ t(modes[activeMode].method === 'POST' ? 'home.codeIntro' : 'home.listIntro') }}</p>
        </article>
      </div>
      <div class="pager">
        <button type="button" :aria-label="t('home.previous')" :title="t('home.previous')" @click="select(selected - 1)">
          <Icon name="arrowLeft" />
        </button>
        <span aria-live="polite" aria-atomic="true">
          <span class="sr-only">{{ languages[selected] }}</span>{{ selected + 1 }} / {{ languages.length }}
        </span>
        <button type="button" :aria-label="t('home.next')" :title="t('home.next')" @click="select(selected + 1)">
          <Icon name="arrowRight" />
        </button>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { useClipboard } from '@/composables/useClipboard'
import { usePublicSite } from '@/composables/usePublicSite'
import EndpointCopy from './EndpointCopy.vue'
import { languages, modes, requestExamples } from './examples'

const { t } = useI18n()
const { copied, copyToClipboard } = useClipboard({ notify: false })
const { openAIEndpoint } = usePublicSite()
const activeMode = ref(0)
const selected = ref(0)
const samples = computed(() => requestExamples(openAIEndpoint.value, modes[activeMode.value]))
const stack = ref<HTMLElement>()
const count = languages.length
// 始终将当前语言排在最前面，后两张只有预览作用，不参与聚焦及读屏。
const order = computed(() => languages.map((_, i) => (selected.value + i) % count))
const shift = ref(0)
const dragTransform = computed(() => `translateX(${shift.value}px) rotate(${shift.value * .035}deg)`)
let origin: PointerEvent | null = null

function cancel() {
  origin = null
  shift.value = 0
}

// 选择、复制和页面纵向滚动优先。只接管主指针在纸面上的横向拖动。
function start(event: PointerEvent) {
  if (event.isPrimary === false || event.button !== 0 || origin) return
  const target = event.target as Element
  if (target.closest('button') || !target.closest('.paper')) return
  if (target.closest('pre') && (event.pointerType !== 'touch' || window.getSelection()?.isCollapsed === false)) return
  origin = event
  stack.value?.setPointerCapture?.(event.pointerId)
}

function move(event: PointerEvent) {
  if (!origin || event.pointerId !== origin.pointerId) return
  const dx = event.clientX - origin.clientX
  const dy = event.clientY - origin.clientY
  if (!shift.value && Math.abs(dy) > Math.max(6, Math.abs(dx))) return cancel()
  if (Math.abs(dx) > 6 || shift.value) shift.value = dx
}

function finish(event: PointerEvent) {
  if (!origin || event.pointerId !== origin.pointerId) return
  const distance = Math.abs(shift.value)
  const speed = distance / Math.max(1, event.timeStamp - origin.timeStamp)
  if (distance > 64 || (distance > 24 && speed > .5)) select(selected.value + (shift.value > 0 ? -1 : 1))
  else cancel()
}

function select(index: number) {
  const next = (index + count) % count
  const page = stack.value?.firstElementChild
  // 先甩出顶页，再让它落到底层。状态立即切换，不依赖动画完成事件。
  if (next !== selected.value && page?.animate && !window.matchMedia?.('(prefers-reduced-motion: reduce)').matches) {
    const direction = index > selected.value ? -1 : 1
    page.animate([
      { transform: dragTransform.value, opacity: 1, zIndex: 4 },
      { transform: `translateX(${direction * 88}%) rotate(${direction * 15}deg)`, opacity: 0, zIndex: 4, offset: .65 },
      { opacity: 0, zIndex: 0, offset: .66 },
      { opacity: 1, zIndex: 0 }
    ], { duration: 430, easing: 'ease-out' })
  }
  selected.value = next
  cancel()
}

function onKey(event: KeyboardEvent) {
  if (event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return
  if (event.key !== 'ArrowLeft' && event.key !== 'ArrowRight') return
  event.preventDefault()
  const target = event.target as HTMLElement
  select(selected.value + (event.key === 'ArrowRight' ? 1 : -1))
  // 翻页后保持键盘焦点，连续按方向键仍能切换。
  if (target.closest('.languages')) {
    target.parentElement?.querySelectorAll('button')[selected.value]?.focus()
  } else if (target.closest('.paper')) {
    nextTick(() => stack.value?.querySelector<HTMLElement>(target.closest('pre') ? 'pre' : '.copy')?.focus({ preventScroll: true }))
  }
}

watch([samples, selected], () => { copied.value = false })
</script>

<style scoped>
.request {
  display: grid;
  grid-template-columns: minmax(300px, 2fr) minmax(0, 3fr);
  gap: 6%;
  align-items: center;
}
.settings, .deck { min-width: 0; }
.settings :deep(.endpoint) { max-width: none; }
.options { display: grid; gap: 8px; margin-top: 26px; }
#request-title { font: 600 20px/1.5 var(--wn-display); margin-bottom: 4px; }
.options button {
  display: grid;
  grid-template-columns: 1fr auto;
  align-items: center;
  text-align: left;
  gap: 4px 8px;
  background: color-mix(in srgb, currentColor 7%, transparent);
  border-radius: 4px;
  padding: 12px 16px;
  font-size: 16px;
  font-weight: 600;
}
.options button:hover, .languages button:hover, .pager button:hover { background: color-mix(in srgb, currentColor 12%, transparent); }
.options button[aria-pressed="true"] { color: #132e2b; background: #c4e4da; }
.options svg { grid-row: 1 / 3; grid-column: 2; }
.options code { grid-column: 1; font-size: 14px; font-weight: 400; overflow-wrap: anywhere; }
.languages, .copy, header, .pager, .pager button { display: flex; align-items: center; }
.languages { margin-top: 18px; gap: 6px; flex-wrap: wrap; }
.languages button { font-size: 15px; min-height: 42px; padding-inline: 12px; border-radius: 4px; }
.languages button[aria-pressed="true"] { text-decoration: underline; text-underline-offset: 6px; font-weight: 600; }
.deck { overflow: clip; padding: 30px 18px 0; }
.stack { display: grid; position: relative; isolation: isolate; }
.paper {
  grid-area: 1/1;
  display: flex;
  flex-direction: column;
  min-width: 0;
  padding: 16px 30px 22px;
  color: #162b27;
  background: #f7f1df;
  cursor: grab;
  touch-action: pan-y pinch-zoom;
  user-select: none;
  transform-origin: 50% 58%;
  transition: transform .35s ease, background-color .35s;
}
.paper:nth-child(1) { z-index: 3; }
.paper:nth-child(2) { background: #cfdecd; transform: translateY(-10px) rotate(1.9deg); z-index: 2; }
.paper:nth-child(3) { background: #d8c9a3; transform: translateY(-17px) rotate(-2deg); }
.paper.dragging { cursor: grabbing; transition: none; }
header { justify-content: space-between; min-height: 52px; gap: 8px; }
header span { font: 500 30px/1.2 var(--wn-display); }
.copy { gap: 8px; font-size: 14px; min-height: 44px; font-weight: 600; }
.copy:hover { text-decoration: underline; text-underline-offset: 4px; }
pre {
  flex: 1;
  min-height: 170px;
  max-height: 262px;
  overflow: auto;
  margin: 18px 0;
  font-size: 14px;
  line-height: 1.7;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  cursor: text;
  user-select: text;
  /* 代码区自身可滚动，需单独保留横向手势。 */
  touch-action: pan-y pinch-zoom;
}
pre ::selection { background: #b4dbcf; color: #132e2b; }
p { font-size: 15px; color: #46635c; line-height: 1.65; overflow-wrap: anywhere; }
.pager { justify-content: flex-end; gap: 12px; margin-top: 22px; font-size: 14px; font-variant-numeric: tabular-nums; }
.pager button { width: 44px; height: 44px; justify-content: center; border-radius: 50%; }
@media (max-width: 999px) {
  .request { gap: 24px; }
  .paper { padding-inline: 20px; }
}
@media (max-width: 839px) {
  .request { grid-template-columns: minmax(0, 1fr); gap: 12px; }
  .options { grid-template-columns: repeat(2, minmax(0, 1fr)); margin-top: 20px; }
  #request-title { grid-column: 1 / -1; }
}
@media (max-width: 639px) {
  .options button { display: flex; justify-content: center; font-size: 14px; padding: 10px 6px; min-height: 44px; }
  .options code, .options svg { display: none; }
  .deck { padding: 26px 10px 0; }
  .languages { margin-top: 8px; gap: 4px; }
  .languages button { padding-inline: 9px; font-size: 14px; }
  .paper { padding: 8px 16px 18px; }
  header span { font-size: 24px; }
  .copy { gap: 5px; font-size: 13px; }
  pre { font-size: 13px; margin: 10px 0 14px; min-height: 136px; max-height: 220px; }
  p { font-size: 14px; }
}
@media (prefers-reduced-motion: reduce) { .paper { transition: none; } }
</style>
