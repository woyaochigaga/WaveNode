<template>
  <div ref="scene" class="desk-backdrop" aria-hidden="true">
    <img ref="desk" src="/art/dispatch.webp" loading="lazy" alt="" />
    <canvas ref="canvas" width="960" height="480"></canvas>
  </div>
</template>

<script setup lang="ts">
import { ref, watchEffect } from 'vue'
import { useDocumentVisibility, useElementVisibility, useMediaQuery } from '@vueuse/core'

const scene = ref<HTMLDivElement>()
const desk = ref<HTMLImageElement>()
const canvas = ref<HTMLCanvasElement>()
const visible = useElementVisibility(scene)
const page = useDocumentVisibility()
const reduced = useMediaQuery('(prefers-reduced-motion: reduce)')

// 整个背景用一个三角形，波形沿桌沿流动，中心留给可选取的示例代码。
const vertex = `#version 300 es
out vec2 uv;
void main() {
  uv = vec2(float((gl_VertexID << 1) & 2), float(gl_VertexID & 2));
  gl_Position = vec4(uv * 2.0 - 1.0, 0.0, 1.0);
}`
const fragment = `#version 300 es
precision mediump float;
in vec2 uv;
uniform float time;
out vec4 color;
void main() {
  vec2 grid = uv * vec2(122.0, 61.0);
  vec2 cell = floor(grid);
  float wave = 4.0 + sin(cell.x * .091 + time) * 3.1 + cos(cell.x * .16 - time) * 1.9;
  float envelope = 1.0 - smoothstep(0.0, 8.0, abs(cell.y - wave));
  float phase = .5 + .5 * sin(cell.x * .34 - time * 4. + cell.y);
  float dotMask = 1.0 - smoothstep(.12, .24, length(fract(grid) - .5));
  float a = dotMask * envelope * (.22 + .66 * phase);
  color = vec4(vec3(.73, .93, .82) * a, a);
}`

// 桌面缩放只跟随该区块的入场进度，不锁定页面，也不影响纸张的指针坐标。
watchEffect((cleanup) => {
  const photo = desk.value
  if (!photo || reduced.value || !visible.value) return
  let disposed = false
  let resetZoom: (() => void) | undefined
  cleanup(() => {
    disposed = true
    resetZoom?.()
  })
  Promise.all([import('gsap'), import('gsap/ScrollTrigger')]).then(([{ gsap }, { ScrollTrigger }]) => {
    if (disposed) return
    gsap.registerPlugin(ScrollTrigger)
    const zoom = gsap.fromTo(photo, { scale: 1 }, {
      scale: 1.42, ease: 'none',
      scrollTrigger: { trigger: scene.value, start: 'top bottom', end: 'top top', scrub: true }
    })
    resetZoom = () => {
      zoom.scrollTrigger?.kill()
      zoom.revert()
    }
  }).catch(() => { /* 动效分包加载失败时保留底图。 */ })
}, { flush: 'post' })

watchEffect((cleanup) => {
  if (!visible.value || reduced.value || page.value !== 'visible') return
  const gl = canvas.value?.getContext('webgl2', { antialias: false, depth: false, powerPreference: 'low-power' })
  if (!gl) return
  const program = gl.createProgram()
  if (!program) return
  let frame = 0
  cleanup(() => {
    cancelAnimationFrame(frame)
    gl.useProgram(null)
    gl.deleteProgram(program)
  })
  for (const [type, source] of [[gl.VERTEX_SHADER, vertex], [gl.FRAGMENT_SHADER, fragment]] as const) {
    const shader = gl.createShader(type)
    if (!shader) return
    gl.shaderSource(shader, source)
    gl.compileShader(shader)
    gl.attachShader(program, shader)
    gl.deleteShader(shader)
  }
  gl.linkProgram(program)
  if (!gl.getProgramParameter(program, gl.LINK_STATUS)) return
  gl.useProgram(program)
  const uniform = gl.getUniformLocation(program, 'time')
  let last = 0
  const tick = (now: number) => {
    if (gl.isContextLost()) return
    // 限制装饰层帧率，避免与港口放大争抢合成时间。
    if (now - last >= 50) {
      gl.uniform1f(uniform, (now / 1600) % (2 * Math.PI))
      gl.drawArrays(gl.TRIANGLES, 0, 3)
      last = now
    }
    frame = requestAnimationFrame(tick)
  }
  frame = requestAnimationFrame(tick)
}, { flush: 'post' })
</script>

<style scoped>
.desk-backdrop { position: absolute; inset: 0; overflow: hidden; pointer-events: none; z-index: -1; }
img, canvas { position: absolute; inset: 0; width: 100%; height: 100%; object-fit: cover; }
img { opacity: .16; object-position: 50% 76%; transform-origin: 50% 62%; }
canvas { object-position: 50% 100%; }
@media (prefers-reduced-motion: reduce) { canvas { display: none; } }
</style>
