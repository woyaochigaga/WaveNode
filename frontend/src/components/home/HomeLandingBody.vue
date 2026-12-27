<template>
  <main>
    <section class="gateway-hero" aria-labelledby="gateway-title">
      <div class="hero-art" aria-hidden="true">
        <img :src="poster" alt="" fetchpriority="high" />
        <video v-if="!failed && (!reduce || requested)" ref="film" :src="filmUrl" :poster="poster"
          muted playsinline loop preload="none" @error="failed = true"
          @playing="playing = true" @pause="playing = false"></video>
      </div>
      <div class="hero-copy">
        <h1 id="gateway-title">{{ siteName }}</h1>
        <p>{{ siteSubtitle }}</p>
        <div class="hero-links">
          <RouterLink :to="isAuthenticated ? dashboardPath : '/login'">
            <span>{{ isAuthenticated ? t('home.goToDashboard') : t('home.getStarted') }}</span>
            <Icon name="arrowRight" />
          </RouterLink>
          <a href="/guides/" target="_blank" rel="noopener noreferrer">
            <Icon name="book" />
            {{ t('home.tutorial') }}
          </a>
        </div>
        <EndpointCopy class="hero-endpoint" />
        <a v-if="showPrices" class="price-link" href="#official-prices">
          {{ t('home.regionalPrices') }} <Icon name="chevronDown" size="sm" />
        </a>
      </div>
      <a class="next-gallery" href="#gateway-features">
        {{ t('home.catalog') }} <Icon name="chevronDown" size="sm" />
      </a>
      <button v-if="!failed" class="film-toggle" type="button" :title="filmLabel" :aria-label="filmLabel" @click="toggleFilm">
        <Icon :name="playing ? 'pause' : 'play'" size="md" :stroke-width="2" />
      </button>
    </section>
    <FeatureGallery id="gateway-features" />
    <section class="writing-desk" aria-labelledby="desk-heading">
      <DeskBackdrop />
      <div class="wn-wrap">
        <h2 id="desk-heading">{{ t('home.codeHeading') }}</h2>
        <RequestDeck />
      </div>
    </section>
    <ModelOrbit :motion-enabled="requested && !reduce" />
    <ModelScene />
    <HomeOfficialPrices @visible="showPrices = $event" />
  </main>
</template>

<script setup lang="ts">
import { computed, ref, watch, watchEffect } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDocumentVisibility, useElementVisibility, useMediaQuery } from '@vueuse/core'
import { usePublicSite } from '@/composables/usePublicSite'
import Icon from '@/components/icons/Icon.vue'
import EndpointCopy from './EndpointCopy.vue'
import FeatureGallery from './FeatureGallery.vue'
import RequestDeck from './RequestDeck.vue'
import DeskBackdrop from './DeskBackdrop.vue'
import ModelScene from './ModelScene.vue'
import ModelOrbit from './ModelOrbit.vue'
import HomeOfficialPrices from './HomeOfficialPrices.vue'

defineProps<{ siteSubtitle: string }>()
const { siteName, isAuthenticated, dashboardPath } = usePublicSite()
const { t } = useI18n()
const film = ref<HTMLVideoElement>()
const playing = ref(false)
const failed = ref(false)
const reduce = useMediaQuery('(prefers-reduced-motion: reduce)')
// 图片、视频及下方文字布局使用相同的分界，近方形平板改用横版保住电脑和人物。
const portraitQuery = '(max-aspect-ratio: 9/10), (max-width: 759px) and (max-aspect-ratio: 6/5)'
const portrait = useMediaQuery(portraitQuery)
const visible = useElementVisibility(film)
const page = useDocumentVisibility()
// 地区订阅价与按量计费分开，只有返回可展示的套餐时才提供跳转。
const showPrices = ref(false)
const base = computed(() => portrait.value ? '/art/relay-portrait' : '/art/relay')
const poster = computed(() => base.value + '.webp')
const filmUrl = computed(() => base.value + '.mp4')
const filmLabel = computed(() => t(playing.value ? 'home.pause' : 'home.play'))
const requested = ref(!reduce.value)
watch(reduce, value => { requested.value = !value })
// 换构图后允许新视频重试。用户之前主动暂停的选择仍然有效。
watch(filmUrl, () => { failed.value = false })
watch(requested, value => { if (!value) playing.value = false })

function toggleFilm() {
  requested.value = !playing.value
  // 系统禁止自动播放时，必须在用户手势期间重试。
  if (requested.value && film.value) play(film.value)
}

function play(video: HTMLVideoElement) {
  video.muted = true
  video.play()?.catch(error => {
    if (error.name === 'NotAllowedError') requested.value = false
  })
}

// 只下载当前构图，离屏时暂停。保持用户的主动暂停选择。
watchEffect(() => {
  const video = film.value
  if (!video) return
  if (requested.value && visible.value && page.value === 'visible' && filmUrl.value) play(video)
  else if (!video.paused) video.pause()
}, { flush: 'post' })
</script>

<style scoped>
.gateway-hero {
  margin-top: -72px;
  position: relative;
  display: flex;
  align-items: center;
  isolation: isolate;
  overflow: hidden;
  min-height: 100svh;
  min-height: 100dvh;
  padding: 112px 7% 70px;
  background: #10292b;
  color: #fffdf4;
}
.hero-art {
  position: absolute;
  inset: 0;
  z-index: -1;
  pointer-events: none;
}
.hero-art img, .hero-art video {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  object-fit: cover;
  object-position: 57% 51%;
}
.hero-copy { width: 45%; max-width: 650px; }
.price-link { margin-top: 8px; display: inline-flex; align-items: center; min-height: 44px; gap: 8px; font-weight: 500; }
.price-link:hover { text-decoration: underline; text-underline-offset: 4px; }
.writing-desk { position: relative; isolation: isolate; overflow: hidden; padding-block: 72px 94px; background: #10292b; color: #fffdf4; }
.writing-desk h2 { font: 500 46px/1.24 var(--wn-display); margin-bottom: 38px; }
@media (max-width: 839px) {
  .writing-desk { padding-block: 44px 56px; }
  .writing-desk h2 { font-size: 30px; margin-bottom: 26px; }
}
h1 {
  font: 400 100px/1.06 var(--wn-display);
  overflow-wrap: anywhere;
}
.hero-copy > p {
  margin: 18px 0 36px;
  max-width: 460px;
  font-size: 20px;
  line-height: 1.65;
  white-space: pre-line;
  overflow-wrap: anywhere;
}
.hero-links, .hero-links > * { display: flex; align-items: center; gap: 10px; }
.hero-links { flex-wrap: wrap; gap: 14px; }
.hero-links > * {
  min-height: 50px;
  padding: 0 24px;
  border-radius: 99px;
  font-size: 16px;
  font-weight: 600;
  color: #10292b;
  background: #c4ebe0;
  transition: background-color .2s, color .2s;
}
.hero-links > :last-child { color: inherit; background: #2c4e4e; }
.hero-links > *:hover { background: #fffdf4; color: #142c2a; }
.hero-links svg { transition: transform .26s ease; }
.hero-links > :first-child:hover svg { transform: translateX(4px); }
.hero-endpoint { margin-top: 28px; --wn-surface: #163234; --wn-ink: #fffdf4; --wn-rule: #3e605e; --wn-paper: #2c4e4e; }
.film-toggle {
  position: absolute;
  right: 4%;
  bottom: 24px;
  display: grid;
  place-items: center;
  width: 42px;
  height: 42px;
  border-radius: 50%;
  background: #10292bbb;
  color: white;
}
.film-toggle:hover { background: #10292b; }
.next-gallery {
  position: absolute;
  left: 7%;
  bottom: 22px;
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 0 14px;
  min-height: 44px;
  font-size: 14px;
  background: #10292bcc;
  border-radius: 99px;
}
.next-gallery:hover { background: #10292b; }
/* 封面和视频共用画框，切换首帧不会重播开场，链接始终可操作。 */
@media (prefers-reduced-motion: no-preference) {
  .hero-art { animation: unveil 1.1s cubic-bezier(.65, 0, .18, 1); }
  .hero-copy > * { animation: settle .6s ease-out backwards; }
  .hero-copy > p { animation-delay: .08s; }
  .hero-links { animation-delay: .16s; }
  .hero-endpoint { animation-delay: .24s; }
  .next-gallery { animation: settle .6s .36s backwards; }
  @keyframes unveil {
    0%, 12% { clip-path: var(--start-frame, inset(32% 27% 35% 48%)); }
    to { clip-path: inset(0); }
  }
  @keyframes settle { from { opacity: .12; transform: translateY(15px); } }
}
@media (max-width: 1399px) { h1 { font-size: 84px; } }
@media (max-width: 1199px) {
  .gateway-hero { padding-inline: 5%; }
  .next-gallery { left: 5%; }
  h1 { font-size: 72px; }
  .hero-copy > p { font-size: 18px; }
}
@media (max-width: 999px) {
  h1 { font-size: 64px; }
  .hero-copy { width: 45%; }
  .hero-links > * { padding: 0 17px; min-height: 44px; font-size: 15px; }
}
@media (min-width: 760px) and (min-aspect-ratio: 9/10) and (max-aspect-ratio: 6/5) {
  .gateway-hero { padding: 94px 4% 64px; }
  .hero-art img, .hero-art video { object-position: 52% center; }
  .hero-copy { width: 40%; }
  h1 { font-size: 56px; }
  .hero-copy > p { font-size: 16px; margin-block: 12px 18px; }
  .hero-links { gap: 8px; }
  .hero-links > * { font-size: 14px; padding-inline: 13px; }
  .hero-endpoint { margin-top: 16px; }
}
@media (max-aspect-ratio: 9/10), (max-width: 759px) and (max-aspect-ratio: 6/5) {
  .gateway-hero { align-items: flex-start; justify-content: center; padding: 98px 6% 36svh; }
  .next-gallery { bottom: 16px; left: 5%; }
  .hero-copy:has(.price-link) + .next-gallery { display: none; }
  .hero-art { --start-frame: inset(54% 50% 29% 6%); }
  .hero-art img, .hero-art video { object-position: center 38%; }
  .hero-copy { width: 100%; max-width: 530px; text-align: center; }
  .hero-copy > p { margin: 10px auto 22px; }
  .hero-endpoint { margin: 20px auto 0; text-align: left; }
  .hero-links { justify-content: center; }
  .price-link {
    position: absolute;
    left: 5%;
    bottom: 16px;
    max-width: calc(95% - 76px);
    padding: 0 14px;
    background: #10292bef;
    border-radius: 99px;
    font-size: 14px;
    text-align: left;
  }
}
@media (max-width: 639px) {
  .gateway-hero { margin-top: -60px; padding-top: 89px; }
  .hero-copy > p { font-size: 16px; }
  h1 { font-size: 50px; }
  .hero-links { gap: 10px; }
  .hero-links > * { padding-inline: 15px; font-size: 14px; gap: 7px; }
  .film-toggle { right: 16px; bottom: 16px; }
}
@media (max-width: 759px) and (aspect-ratio > 6/5) {
  .hero-copy { width: 47%; }
  h1 { font-size: 41px; }
  .hero-copy > p { font-size: 15px; margin: 10px 0 18px; }
}
@media (max-width: 359px) {
  h1 { font-size: 40px; }
  .gateway-hero { padding-top: 72px; }
  .hero-copy > p { margin: 8px auto 14px; font-size: 14px; }
  .hero-endpoint { margin-top: 14px; }
  .hero-links > * { padding-inline: 12px; }
}
/* 短竖屏给完整文案留出暗部，保留画面下方的显示器和手势。 */
@media (max-width: 759px) and (max-aspect-ratio: 6/5) and (max-height: 755px) {
  .gateway-hero { background: #0a2224; padding-bottom: 30svh; }
  .hero-art { top: 82px; }
  .hero-art img, .hero-art video { object-position: center top; }
}
@media (min-width: 640px) and (max-aspect-ratio: 9/10) {
  .hero-art img, .hero-art video { object-position: center 52%; }
}
/* 横屏手机给底部链接预留一行，避免覆盖地址复制或地区价格。 */
@media (aspect-ratio > 6/5) and (max-height: 620px) {
  .gateway-hero { padding-block: 76px 58px; }
  .hero-copy > p { margin: 8px 0 12px; font-size: 15px; }
  .hero-endpoint { margin-top: 10px; }
  .price-link, .next-gallery { position: absolute; left: 5%; bottom: 6px; margin: 0; font-size: 14px; }
  .hero-copy:has(.price-link) + .next-gallery { left: 48%; }
  .film-toggle { bottom: 8px; }
}
@media (aspect-ratio > 6/5) and (max-height: 450px) {
  h1 { font-size: 40px; }
  .hero-links { gap: 8px; }
  .hero-links > * { font-size: 14px; padding-inline: 12px; gap: 6px; }
  .hero-copy > p { line-height: 1.35; }
  .hero-endpoint :deep(.endpoint-field) { padding: 4px 6px 4px 10px; gap: 5px; }
  .hero-endpoint :deep(code) { font-size: 13px; }
  .hero-endpoint :deep(button) { min-width: 36px; padding-inline: 8px; }
  .hero-endpoint :deep(.button-label) { position: absolute; clip-path: inset(50%); }
}
@media (aspect-ratio > 6/5) and (max-height: 350px) {
  .gateway-hero { padding-block: 64px 52px; }
  .hero-copy { width: 50%; }
  h1 { font-size: 34px; }
  .hero-copy > p { margin-block: 6px; font-size: 14px; }
  .hero-endpoint > :deep(span) { position: absolute; clip-path: inset(50%); }
}
@media (prefers-reduced-motion: reduce) {
  .hero-links > *, .hero-links svg { transition: none; }
}
</style>
