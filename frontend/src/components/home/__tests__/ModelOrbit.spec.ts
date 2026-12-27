import { enableAutoUnmount, mount, RouterLinkStub } from '@vue/test-utils'
import { nextTick, ref } from 'vue'
import { afterEach, describe, expect, it, vi } from 'vitest'
import ModelOrbit from '../ModelOrbit.vue'

const plaza = ref(false)
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('@/composables/usePublicSite', () => ({
  usePublicSite: () => ({ showModelPlazaEntry: plaza }),
}))

enableAutoUnmount(afterEach)
function renderOrbit() {
  plaza.value = false
  return mount(ModelOrbit, {
    attachTo: document.body,
    global: { stubs: { RouterLink: RouterLinkStub, Icon: true } },
  })
}

describe('模型品牌环绕区', () => {
  it('品牌都有真实图标，点击后仍保留分组限制说明和权限对应的入口', async () => {
    const page = renderOrbit()
    const brands = page.findAll('.orbit-brand')
    expect(brands).toHaveLength(8)
    for (const brand of brands) {
      expect(brand.find('svg').exists()).toBe(true)
      await brand.trigger('click')
      expect(page.get('h2').text()).toBe(brand.attributes('aria-label'))
      expect(page.get('p').text()).toBe('home.orbitNote')
      expect(page.getComponent(RouterLinkStub).props('to')).toBe('/products')
    }
    await brands[7].trigger('click')
    expect(page.get('h2').text()).toBe('home.unified')
    plaza.value = true
    await nextTick()
    expect(page.getComponent(RouterLinkStub).props('to')).toBe('/model-plaza')
  })

  it('方向键循环切换并跟随焦点，Esc 取消选中', async () => {
    const page = renderOrbit()
    const brands = page.findAll('.orbit-brand')
    await brands[0].trigger('keydown', { key: 'ArrowLeft' })
    expect(brands[7].attributes('aria-pressed')).toBe('true')
    expect(document.activeElement).toBe(brands[7].element)
    await brands[7].trigger('keydown', { key: 'ArrowRight' })
    expect(brands[0].attributes('aria-pressed')).toBe('true')
    expect(document.activeElement).toBe(brands[0].element)
    await brands[0].trigger('keydown', { key: 'Escape' })
    expect(page.get('h2').text()).toBe('home.unified')
    expect(page.find('[aria-pressed="true"]').exists()).toBe(false)
  })
})
