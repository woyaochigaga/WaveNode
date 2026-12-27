<template>
  <section class="model-orbit" :aria-label="t('home.unified')" @keydown.esc="selected = ''">
    <div class="orbit-frame">
      <div class="works" aria-hidden="true">
        <div v-for="art in paintings" :key="art.name" ref="frames" :class="art.name" :data-clip="art.clip && art.name">
          <img :src="'/art/' + art.name + '.webp'" alt="" loading="lazy" decoding="async" />
          <video v-if="motionEnabled && visible[art.name] && page === 'visible'"
            :src="'/art/' + art.name + '.mp4'" :poster="'/art/' + art.name + '.webp'"
            autoplay muted playsinline></video>
        </div>
      </div>
      <div class="brands" role="group" :aria-label="t('home.unified')" @keydown="navigate">
        <button v-for="model in models" :key="model" type="button" class="orbit-brand"
          :aria-pressed="selected === model" :aria-label="model" :title="model"
          @click="selected = selected === model ? '' : model">
          <ModelIcon :model="model" size="100%" aria-hidden="true" />
          <span aria-hidden="true">{{ model }}</span>
        </button>
      </div>
      <div class="orbit-copy">
        <h2 aria-live="polite">{{ selected || t('home.unified') }}</h2>
        <p>{{ t('home.orbitNote') }}</p>
        <RouterLink :to="showModelPlazaEntry ? '/model-plaza' : '/products'">
          {{ showModelPlazaEntry ? t('home.compare') : t('home.explore') }}
          <Icon name="arrowRight" size="sm" />
        </RouterLink>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useDocumentVisibility, useIntersectionObserver } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import ModelIcon from '@/components/common/ModelIcon.vue'
import Icon from '@/components/icons/Icon.vue'
import { usePublicSite } from '@/composables/usePublicSite'

defineProps<{ motionEnabled?: boolean }>()
const { t } = useI18n()
const { showModelPlazaEntry } = usePublicSite()
// 仅用于展示模型家族，真实可用范围由用户密钥所属分组决定。
const models = ['GPT', 'Claude', 'Gemini', 'DeepSeek', 'Qwen', 'Grok', 'Kimi', 'Mistral']
// 短片只在画廊可见时播放一次，离屏、手动暂停或减少动态时使用同构图静帧。
const frames = ref<HTMLElement[]>([])
const visible = ref<Record<string, boolean>>({})
const page = useDocumentVisibility()
// 顶部固定导航最多遮住 72px，不能让被遮住的画框继续解码。
useIntersectionObserver(frames, entries => {
  for (const entry of entries) {
    const clip = entry.target.getAttribute('data-clip')
    if (clip) visible.value[clip] = entry.intersectionRatio >= 0.15
  }
}, { threshold: 0.15, rootMargin: '-72px 0px 0px' })
const paintings = [
  { name: 'operator-study' },
  { name: 'route-study' },
  { name: 'keystrokes', clip: true },
  { name: 'portrait-study' },
  { name: 'telemetry', clip: true },
  { name: 'chip-study' }
]
const selected = ref('')

// 按顺时针顺序切换。保留 Tab 键的默认行为，键盘用户可以随时离开展示区。
function navigate(event: KeyboardEvent) {
  if (event.altKey || event.metaKey || event.ctrlKey || event.shiftKey) return
  if (!['ArrowRight', 'ArrowLeft', 'ArrowUp', 'ArrowDown'].includes(event.key)) return
  event.preventDefault()
  const buttons = Array.from((event.currentTarget as HTMLElement).querySelectorAll('button'))
  const direction = event.key === 'ArrowRight' || event.key === 'ArrowDown' ? 1 : -1
  const index = (buttons.indexOf(event.target as HTMLButtonElement) + direction + models.length) % models.length
  selected.value = models[index]
  buttons[index].focus({ preventScroll: true })
}
</script>

<style scoped>
.model-orbit { position: relative; background: var(--wn-paper); color: var(--wn-ink); }
.orbit-frame {
  position: relative;
  display: grid;
  place-items: center;
  min-height: 660px;
  height: 100svh;
  overflow: clip;
  isolation: isolate;
}
.works, .brands { position: absolute; inset: 0; }
.works { pointer-events: none; }
.works > div { position: absolute; }
.works img, .works video { position: absolute; inset: 0; width: 100%; height: 100%; object-fit: cover; }
.operator-study { top: 9%; left: -1%; width: 14%; height: 22%; }
.route-study { top: 14%; left: 39%; width: 10%; height: 14%; }
.keystrokes { top: 9%; right: 14%; width: 17%; height: 21%; }
.portrait-study { top: 32%; right: -3%; width: 14%; height: 33%; }
.telemetry { bottom: 0; left: 18%; width: 17%; height: 24%; }
.chip-study { bottom: -4%; right: 19%; width: 17%; height: 22%; }
.orbit-brand {
  position: absolute;
  transform: translate(-50%, -50%);
  width: 64px;
  height: 64px;
  padding: 8px;
}
.orbit-brand:nth-child(1) { left: 24%; top: 23%; }
.orbit-brand:nth-child(2) { left: 59%; top: 19%; }
.orbit-brand:nth-child(3) { left: 81%; top: 36%; }
.orbit-brand:nth-child(4) { left: 76%; top: 65%; }
.orbit-brand:nth-child(5) { left: 50%; top: 78%; }
.orbit-brand:nth-child(6) { left: 11%; top: 79%; }
.orbit-brand:nth-child(7) { left: 23%; top: 57%; }
.orbit-brand:nth-child(8) { left: 9%; top: 40%; }
.orbit-brand :deep(path) { fill: var(--wn-ink); }
.orbit-brand:hover :deep(path), .orbit-brand[aria-pressed="true"] :deep(path) { fill: var(--wn-accent); }
.orbit-brand span {
  position: absolute;
  top: 100%;
  left: 50%;
  transform: translateX(-50%);
  opacity: 0;
  font-size: 14px;
  font-weight: 600;
  pointer-events: none;
}
.orbit-brand:is(:hover, :focus-visible) span { opacity: 1; }
.orbit-copy { position: relative; text-align: center; width: 43%; pointer-events: none; }
h2 { font: 500 48px/1.2 var(--wn-display); text-wrap: balance; }
p { margin: 18px auto 12px; max-width: 380px; line-height: 1.6; font-size: 16px; }
a { display: inline-flex; align-items: center; min-height: 44px; gap: 8px; font-weight: 600; color: var(--wn-accent); pointer-events: auto; }
a:hover { text-decoration: underline; text-underline-offset: 5px; }
/* 画作远近错开，品牌所在层只做小幅推进，按钮留在可点击范围内。 */
@supports (animation-timeline: view()) and (animation-range: entry 30% exit 70%) {
  @media (prefers-reduced-motion: no-preference) and (min-height: 660px) {
    .model-orbit { height: 145svh; view-timeline-name: --orbit; }
    .orbit-frame { position: sticky; top: 0; }
    .works, .brands {
      animation: approach linear both;
      animation-duration: auto;
      animation-timeline: --orbit;
      animation-range: entry 30% exit 70%;
    }
    .works { --far: .73; --near: 1.38; }
    .brands { --far: .94; --near: 1.08; }
  }
}
@keyframes approach { from { transform: scale(var(--far)); } to { transform: scale(var(--near)); } }
@media (max-width: 1120px) {
  h2 { font-size: 36px; }
  .orbit-brand { width: 52px; height: 52px; }
}
@media (max-width: 839px) {
  .orbit-copy { width: min(84%, 450px); }
  h2 { font-size: 32px; }
  .works { --far: .88; --near: 1.18; }
  .operator-study { top: 6%; width: 27%; height: 14%; }
  .route-study { left: 36%; top: 6%; width: 20%; height: 10%; }
  .keystrokes { right: -2%; top: 6%; width: 31%; height: 12%; }
  .portrait-study { top: auto; right: -4%; bottom: 0; width: 26%; height: 17%; }
  .telemetry { left: -3%; width: 33%; height: 16%; }
  .chip-study { right: 36%; width: 26%; height: 16%; }
  .orbit-brand { width: 46px; height: 46px; padding: 7px; }
  .orbit-brand:nth-child(1) { left: 15%; top: 26%; }
  .orbit-brand:nth-child(2) { left: 38%; top: 22%; }
  .orbit-brand:nth-child(3) { left: 61%; top: 27%; }
  .orbit-brand:nth-child(4) { left: 83%; top: 24%; }
  .orbit-brand:nth-child(5) { left: 85%; top: 73%; }
  .orbit-brand:nth-child(6) { left: 62%; top: 77%; }
  .orbit-brand:nth-child(7) { left: 39%; top: 72%; }
  .orbit-brand:nth-child(8) { left: 16%; top: 70%; }
}
</style>
