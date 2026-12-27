<template>
  <section ref="scene" class="model-scene" :class="{ animated, nearby, nativeTimeline }" aria-labelledby="models-title">
    <div class="scene-frame">
      <div class="harbor">
        <img src="/art/harbor.webp" alt="" loading="lazy" width="2120" height="1145" />
        <div class="shade"></div>
      </div>
      <div class="scene-content">
        <div class="model-names">
          <span v-for="model in models" :key="model">
            <ModelIcon :model="model" size="24px" />{{ model }}
          </span>
        </div>
        <h2 id="models-title">{{ t('home.unified') }}</h2>
        <RouterLink :to="showModelPlazaEntry ? '/model-plaza' : '/products'">
          {{ showModelPlazaEntry ? t('home.compare') : t('home.explore') }}
          <Icon name="arrowRight" />
        </RouterLink>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { ref, watchEffect } from 'vue'
import { useIntersectionObserver, useMediaQuery } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import ModelIcon from '@/components/common/ModelIcon.vue'
import { usePublicSite } from '@/composables/usePublicSite'

const { t } = useI18n()
const { showModelPlazaEntry } = usePublicSite()
const models = ['GPT', 'Claude', 'Gemini']
const scene = ref<HTMLElement>()
const animated = useMediaQuery('(min-width: 840px) and (min-height: 580px) and (prefers-reduced-motion: no-preference)')
const nativeTimeline = window.CSS?.supports?.('animation-timeline: view()') &&
  CSS.supports('animation-range: entry 45% contain 45vh')

// 预留一小段滚动距离给合成层初始化，离开后撤掉动画和兼容监听。
const nearby = ref(false)
useIntersectionObserver(scene, ([entry]) => {
  nearby.value = entry.isIntersecting
}, { rootMargin: '160px 0px' })

// 兼容没有滚动时间线的浏览器。只在入场或尺寸改变时测量位置，负延迟定位同一组关键帧。
watchEffect((cleanup) => {
  if (nativeTimeline || !animated.value || !nearby.value) return
  const el = scene.value
  if (!el) return
  let start = 0
  let distance = 0
  let frame = 0
  function seek() {
    frame = 0
    const progress = Math.min(1, Math.max(0, (window.scrollY - start) / distance))
    el?.style.setProperty('--seek', `-${progress}s`)
  }
  function schedule() {
    if (!frame) frame = requestAnimationFrame(seek)
  }
  const measure = () => {
    distance = window.innerHeight
    start = el.getBoundingClientRect().top + window.scrollY - .55 * distance
    schedule()
  }

  measure()
  window.addEventListener('resize', measure)
  window.addEventListener('scroll', schedule, { passive: true })
  cleanup(() => {
    window.removeEventListener('resize', measure)
    window.removeEventListener('scroll', schedule)
    cancelAnimationFrame(frame)
    el.style.removeProperty('--seek')
  })
}, { flush: 'post' })
</script>

<style scoped>
.model-scene { position: relative; background: var(--wn-paper); }
.scene-frame {
  display: grid;
  isolation: isolate;
  overflow: hidden;
  min-height: 560px;
  place-items: center;
  padding: 90px 5%;
  position: relative;
  color: #fffdf5;
}
.harbor, .harbor img, .shade {
  position: absolute;
  height: 100%;
  width: 100%;
  inset: 0;
}
.harbor { z-index: -1; overflow: hidden; background: #173230; }
.harbor img { object-fit: cover; object-position: 50% 62%; }
.shade { background: black; opacity: .45; }
.scene-content { text-align: center; }
h2 { font: 500 68px/1.2 var(--wn-display); text-wrap: balance; margin: 28px 0 36px; }
.model-names, .model-names span, a { display: flex; gap: 10px; align-items: center; justify-content: center; }
.model-names { flex-wrap: wrap; gap: 22px; font-size: 18px; font-weight: 500; }
.model-names :deep(svg) { filter: brightness(0) invert(1); }
a { background: #f7f8ee; color: #142c2a; min-height: 50px; padding: 0 24px; border-radius: 99px; width: fit-content; margin-inline: auto; font-weight: 600; }
a:hover { background: #c4ebe0; }
.animated {
  height: 168vh;
  view-timeline: --harbor block;
  view-timeline-inset: 0;
}
.animated .scene-frame { position: sticky; top: 0; height: 100vh; }
.animated .shade { opacity: .53; }

/* 区块进入 45% 后开始放大，贴顶时浮出模型，再滚动 45vh 到全屏。键盘聚焦直接展示入口。 */
.animated.nearby:not(:focus-within) :is(.harbor, img, .shade, .scene-content, .model-names span) {
  animation-duration: 1s;
  animation-delay: var(--seek, 0s);
  animation-timing-function: linear;
  animation-fill-mode: both;
  animation-play-state: paused;
}
.animated.nearby.nativeTimeline:not(:focus-within) :is(.harbor, img, .shade, .scene-content, .model-names span) {
  animation-duration: auto;
  animation-play-state: running;
  animation-timeline: --harbor;
  animation-range: entry 45% contain 45vh;
}
.animated.nearby:not(:focus-within) .harbor { animation-name: open-frame; }
.animated.nearby:not(:focus-within) .harbor img { animation-name: reveal-harbor; }
.animated.nearby:not(:focus-within) .shade { animation-name: dim; }
.animated.nearby:not(:focus-within) .scene-content { animation-name: rise; }
.animated.nearby:not(:focus-within) .model-names span { animation-name: gather; }
.model-names span:first-child { --from: translateX(-160px); }
.model-names span:nth-child(2) { --from: translateY(-96px); }
.model-names span:last-child { --from: translateX(160px); }

/* 原画框宽 44%、图片宽 54%。内层比例取图片宽除以画框宽，逐步展示边缘。 */
@keyframes open-frame { from { transform: scale(.44); } to { transform: scale(1); } }
@keyframes reveal-harbor {
  from { transform: scale(1.2273); }
  25% { transform: scale(1.1293); }
  50% { transform: scale(1.0694); }
  75% { transform: scale(1.0291); }
  to { transform: scale(1); }
}
@keyframes dim { 0%, 55% { opacity: 0; } to { opacity: .53; } }
@keyframes rise { 0%, 55% { opacity: 0; transform: translateY(36px); } to { opacity: 1; transform: none; } }
@keyframes gather { 0%, 55% { transform: var(--from); } to { transform: none; } }
@media (max-width: 839px) {
  .scene-frame { min-height: 440px; }
  h2 { font-size: 40px; }
  .model-names { font-size: 15px; gap: 14px; }
  .model-names span { gap: 5px; }
}
</style>
