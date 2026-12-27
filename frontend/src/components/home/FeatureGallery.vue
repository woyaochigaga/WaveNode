<template>
  <section class="gallery" aria-labelledby="features-title">
    <div class="wn-wrap">
      <div class="feature-heading">
        <h2 id="features-title">{{ t(showTable ? 'home.compareModels' : 'home.productTitle') }}</h2>
        <div class="actions">
          <button v-if="showModelPlazaEntry" type="button" :aria-pressed="showTable" @click="toggleView">
            <Icon name="grid" size="sm" />
            {{ t(showTable ? 'home.catalog' : 'home.compareModels') }}
          </button>
          <RouterLink to="/products">{{ t('home.explore') }} <Icon name="arrowRight" size="sm" /></RouterLink>
        </div>
      </div>
      <div ref="stage">
        <ModelComparison v-if="showTable" />
        <div v-else class="wall">
          <div class="paintings" @touchstart.passive="touchStart" @touchend.passive="touchEnd">
            <button v-for="(item, i) in paintings" :key="item.id" type="button" class="painting"
              :inert="narrow && i > 0"
              :class="{ selected: active === item.id }" :aria-expanded="active === item.id"
              :style="{ '--tilt': (1.5 - i) * 6 + 'deg', '--lift': i === 0 || i === 3 ? '14px' : '0px' }"
              @mouseenter="scan" @click="toggleFeature(item.id)" @keydown.esc="active = ''">
              <img :src="'/art/' + item.art + '.webp'" loading="lazy" alt="" width="900" height="1040" />
              <canvas width="94" height="112" aria-hidden="true"></canvas>
              <span class="painting-copy">
                <span class="feature-name">{{ t('home.productSteps.' + item.id) }}</span>
                <span v-show="active === item.id" class="feature-detail">{{ t('home.productSteps.' + item.id + 'Desc') }}</span>
              </span>
              <Icon class="expand" :name="active === item.id ? 'x' : 'plus'" size="md" />
            </button>
          </div>
          <div class="controls">
            <button type="button" :aria-label="t('home.prevPainting')" :title="t('home.prevPainting')" @click="rotate(-1)"><Icon name="arrowLeft" /></button>
            <span aria-live="polite">{{ offset + 1 }} / {{ features.length }}</span>
            <button type="button" :aria-label="t('home.nextPainting')" :title="t('home.nextPainting')" @click="rotate(1)"><Icon name="arrowRight" /></button>
          </div>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent, nextTick, onBeforeUnmount, ref } from 'vue'
import { useMediaQuery } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { usePublicSite } from '@/composables/usePublicSite'

const ModelComparison = defineAsyncComponent(() => import('./ModelComparison.vue'))
const { t } = useI18n()
const { showModelPlazaEntry } = usePublicSite()
const comparing = ref(false)
const showTable = computed(() => comparing.value && showModelPlazaEntry.value)
const reduced = useMediaQuery('(prefers-reduced-motion: reduce)')
const narrow = useMediaQuery('(max-width: 639px)')
const stage = ref<HTMLElement>()
const offset = ref(0)
const active = ref('')
const features = [
  { id: 'gateway', art: 'terminal' },
  { id: 'keys', art: 'key-chip' },
  { id: 'route', art: 'dispatch' },
  { id: 'usage', art: 'meter' }
]
const paintings = computed(() => features.slice(offset.value).concat(features.slice(0, offset.value)))
let start: Touch | undefined
let resetEntrance: (() => void) | undefined

function toggleFeature(id: string) {
  active.value = active.value === id ? '' : id
}

// 交互后才载入动画，网络失败时卡片顺序和对比内容仍会立即更新。
async function enter(direction: number) {
  await nextTick()
  resetEntrance?.()
  if (reduced.value || !stage.value) return
  const lib = await import('gsap').catch(() => null)
  if (!lib || !stage.value || reduced.value) return
  const targets = showTable.value ? stage.value : stage.value.querySelectorAll('img')
  const entrance = lib.gsap.from(targets, {
    xPercent: direction * 34, y: direction ? 0 : 22, opacity: .28,
    duration: .48, ease: 'power3.out', stagger: direction < 0 ? -.035 : .035, clearProps: 'transform,opacity'
  })
  resetEntrance = () => entrance.revert()
}

function rotate(direction: number) {
  offset.value = (offset.value + direction + features.length) % features.length
  active.value = ''
  void enter(direction)
}
function toggleView() {
  comparing.value = !comparing.value
  void enter(0)
}
function touchStart(event: TouchEvent) {
  start = event.touches.length === 1 ? event.touches[0] : undefined
}
function touchEnd(event: TouchEvent) {
  if (!start) return
  const end = event.changedTouches[0]
  const dx = end.clientX - start.clientX
  const dy = end.clientY - start.clientY
  start = undefined
  if (Math.abs(dx) > 48 && Math.abs(dx) > 1.5 * Math.abs(dy)) rotate(dx < 0 ? 1 : -1)
}

// 低分辨率采样原画，动画只移动透明像素层，不持续重绘整幅画。
function scan(event: MouseEvent) {
  const button = event.currentTarget as HTMLButtonElement
  const image = button.querySelector('img')
  const canvas = button.querySelector('canvas')
  if (!image?.naturalWidth || !canvas || reduced.value || !window.matchMedia('(hover: hover)').matches) return
  const ctx = canvas.getContext('2d')
  if (!ctx) return
  ctx.drawImage(image, 0, 0, canvas.width, canvas.height)
  for (let y = 0; y < canvas.height; y++) {
    for (let x = 0; x < canvas.width; x++) {
      if ((x * 3 + y * 5) % 7 > 1) ctx.clearRect(x, y, 1, 1)
    }
  }
  canvas.animate?.([
    { opacity: 0, transform: 'translateY(7%)' },
    { opacity: .8, offset: .35 },
    { opacity: 0, transform: 'translateY(0)' }
  ], { duration: 540, easing: 'ease-out' })
}
onBeforeUnmount(() => resetEntrance?.())
</script>

<style scoped>
.gallery { padding: 56px 0 64px; overflow: hidden; }
.feature-heading, .actions, .actions > *, .controls { display: flex; align-items: center; gap: 14px; }
.feature-heading { justify-content: space-between; flex-wrap: wrap; margin-bottom: 32px; }
h2 { font: 500 48px/1.2 var(--wn-display); }
.actions { flex-wrap: wrap; color: var(--wn-accent); font-weight: 600; }
.actions > * { min-height: 44px; gap: 7px; white-space: nowrap; }
.actions > *:hover { text-decoration: underline; text-underline-offset: 4px; }
.paintings { display: grid; grid-template-columns: repeat(4,minmax(0,1fr)); gap: 10px; perspective: 1350px; touch-action: pan-y pinch-zoom; }
.painting {
  display: flex;
  position: relative;
  isolation: isolate;
  overflow: hidden;
  align-items: end;
  aspect-ratio: .79;
  min-height: 314px;
  width: 100%;
  transform: translateY(var(--lift)) rotateY(var(--tilt));
  transition: transform .45s ease;
  background: #162d2b;
  color: #fffdf5;
  text-align: left;
}
img, canvas { position: absolute; inset: 0; width: 100%; height: 100%; object-fit: cover; transition: scale .55s, opacity .35s; z-index: -1; }
canvas { opacity: 0; image-rendering: pixelated; }
.painting-copy { width: 100%; padding: 19px; background: #0b231fec; }
.feature-name { display: block; font: 500 25px/1.2 var(--wn-display); }
.feature-detail { display: block; margin-top: 14px; font-size: 16px; line-height: 1.6; }
.expand { position: absolute; top: 14px; right: 14px; padding: 6px; width: 34px; height: 34px; background: #0b231fd6; border-radius: 50%; }
.painting.selected, .painting:focus-visible { transform: none; }
.painting.selected img { opacity: .65; }
.controls { justify-content: center; margin-top: 36px; font-variant-numeric: tabular-nums; }
.controls button { width: 44px; height: 44px; display: grid; place-items: center; border-radius: 50%; background: var(--wn-surface); }
.controls button:hover { background: var(--wn-ink); color: var(--wn-paper); }
@media (hover: hover) {
  .painting:hover { transform: translateY(-6px); }
  .painting:hover img { scale: 1.05; }
}
@media (max-width: 1099px) {
  .paintings { grid-template-columns: repeat(2,minmax(0,1fr)); }
  .painting { aspect-ratio: 1; transform: none; }
  h2 { font-size: 38px; }
}
@media (max-width: 639px) {
  .gallery { padding: 28px 0 32px; }
  .feature-heading { gap: 4px; margin-bottom: 16px; }
  h2 { font-size: 29px; }
  .actions { font-size: 15px; }
  .paintings { display: flex; margin-right: -20px; }
  .painting { width: min(84%, 345px); flex: none; min-height: 338px; aspect-ratio: .81; }
  .painting:not(:first-child) { visibility: hidden; }
  .painting:nth-child(2) { visibility: visible; }
  .controls { margin-top: 18px; }
}
@media (prefers-reduced-motion: reduce) {
  .painting, img { transition: none; transform: none !important; scale: 1 !important; }
}
</style>
