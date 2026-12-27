import { mount, RouterLinkStub } from '@vue/test-utils'
import { nextTick, ref } from 'vue'
import { afterEach, describe, expect, it, vi } from 'vitest'
import ModelScene from '../ModelScene.vue'

const motion = ref(true)
const plaza = ref(false)
let intersect: (entries: { isIntersecting: boolean }[]) => void

vi.mock('@vueuse/core', () => ({
  useMediaQuery: () => motion,
  useIntersectionObserver: (_target: unknown, callback: typeof intersect) => { intersect = callback },
}))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('@/composables/usePublicSite', () => ({
  usePublicSite: () => ({ showModelPlazaEntry: plaza }),
}))

function mountScene(native: boolean) {
  vi.stubGlobal('CSS', { supports: () => native })
  return mount(ModelScene, {
    global: { stubs: { RouterLink: RouterLinkStub, ModelIcon: true, Icon: true } },
  })
}

afterEach(() => {
  vi.useRealTimers()
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
  motion.value = true
  plaza.value = false
})

describe('港口模型场景', () => {
  it('原生时间线不注册滚动监听，模型广场关闭时入口指向产品页', async () => {
    const listen = vi.spyOn(window, 'addEventListener')
    const wrapper = mountScene(true)
    intersect([{ isIntersecting: true }])
    await nextTick()
    expect(listen.mock.calls.some(([event]) => event === 'scroll')).toBe(false)
    expect(wrapper.getComponent(RouterLinkStub).props('to')).toBe('/products')
    plaza.value = true
    await nextTick()
    expect(wrapper.getComponent(RouterLinkStub).props('to')).toBe('/model-plaza')
    wrapper.unmount()
  })

  it('兼容模式按滚动位置往返，不逐帧读取布局，离屏或减少动态时停止更新', async () => {
    vi.useFakeTimers()
    vi.stubGlobal('innerHeight', 1000)
    const wrapper = mountScene(false)
    const el = wrapper.element as HTMLElement
    const bounds = vi.spyOn(el, 'getBoundingClientRect').mockReturnValue({ top: 550 } as DOMRect)
    const scroll = (offset: number) => {
      vi.stubGlobal('scrollY', offset)
      window.dispatchEvent(new Event('scroll'))
      vi.advanceTimersByTime(20)
      return el.style.getPropertyValue('--seek')
    }
    expect(scroll(0)).toBe('')
    intersect([{ isIntersecting: true }])
    await nextTick()
    expect(scroll(1200)).toBe('-1s')
    expect(scroll(550)).toBe('-0.55s')
    expect(bounds).toHaveBeenCalledTimes(1)
    intersect([{ isIntersecting: false }])
    await nextTick()
    expect(scroll(0)).toBe('')
    motion.value = false
    intersect([{ isIntersecting: true }])
    await nextTick()
    expect(scroll(400)).toBe('')
    expect(wrapper.classes()).not.toContain('animated')
    wrapper.unmount()
  })
})
