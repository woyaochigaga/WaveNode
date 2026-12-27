import { afterEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, mount, RouterLinkStub } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { useAppStore, useAuthStore } from '@/stores'
import ProductsView from '../ProductsView.vue'

vi.mock('vue-i18n', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key })
}))

const { copy } = vi.hoisted(() => ({ copy: vi.fn() }))
vi.mock('@/composables/useClipboard', async () => {
  const { ref } = await import('vue')
  return { useClipboard: () => ({ copyToClipboard: copy, copied: ref(false) }) }
})

enableAutoUnmount(afterEach)

function productPage(requireAuth = false, signedIn = false) {
  const pinia = createPinia()
  setActivePinia(pinia)
  if (signedIn) useAuthStore().$patch({ token: 'local-test', user: { id: 1 } })
  useAppStore().$patch({
    apiBaseUrl: 'https://gateway.example.test/api/v1/',
    cachedPublicSettings: {
      site_name: 'Test gateway',
      model_plaza_enabled: true,
      model_plaza_require_auth: requireAuth,
    }
  })
  return mount(ProductsView, {
    global: {
      plugins: [pinia],
      stubs: { RouterLink: RouterLinkStub, LocaleSwitcher: true, Icon: true }
    }
  })
}

describe('产品页', () => {
  it('展示、复制和请求示例共用规范化后的接口地址', async () => {
    const page = productPage()
    const base = 'https://gateway.example.test/api/v1'
    expect(page.get('.endpoint code').text()).toBe(base)
    await page.get('.endpoint button').trigger('click')
    expect(copy).toHaveBeenLastCalledWith(base)
    const modes = page.findAll('.options button')
    const languages = page.findAll('.languages button')
    expect(modes).toHaveLength(2)
    expect(languages).toHaveLength(3)
    for (const [i, mode] of modes.entries()) {
      await mode.trigger('click')
      expect(mode.attributes('aria-pressed')).toBe('true')
      const path = i ? '/chat/completions' : '/models'
      expect(mode.get('code').text()).toBe(i ? 'POST ' + path : 'GET ' + path)
      for (const button of languages) {
        await button.trigger('click')
        expect(button.attributes('aria-pressed')).toBe('true')
        const paper = page.get('.paper[aria-hidden="false"]')
        const sample = paper.get('pre code').text()
        expect(sample).toContain(base + path)
        expect(sample).toContain('OPENAI_API_KEY')
        expect(sample.includes('MODEL_ID')).toBe(i === 1)
        await paper.get('.copy').trigger('click')
        expect(copy).toHaveBeenLastCalledWith(sample)
      }
    }
  })

  it('方向键和翻页按钮循环切换语言，保留当前请求类型', async () => {
    const page = productPage()
    const active = () => page.get('.paper[aria-hidden="false"]')
    await page.get('.options button:last-child').trigger('click')
    await page.get('.languages button').trigger('keydown', { key: 'ArrowLeft' })
    expect(active().get('pre').attributes('aria-label')).toBe('JavaScript')
    expect(active().text()).toContain('/chat/completions')
    await active().get('pre').trigger('keydown', { key: 'ArrowRight' })
    expect(active().get('pre').attributes('aria-label')).toBe('cURL')
    await page.get('.pager button:last-child').trigger('click')
    expect(active().get('pre').attributes('aria-label')).toBe('Python')
    await page.get('.pager button').trigger('click')
    expect(active().get('pre').attributes('aria-label')).toBe('cURL')
  })

  it('只响应纸笺横甩，保留鼠标选择代码、触摸纵向滚动和取消拖动', async () => {
    const page = productPage()
    const active = () => page.get('.paper[aria-hidden="false"]')
    const stack = page.get('.stack')
    async function swipe(target: string, dx: number, dy: number, pointerType: string, cancel = false) {
      const pointer = { pointerId: 1, pointerType, button: 0, clientX: 150, clientY: 150 }
      await active().get(target).trigger('pointerdown', pointer)
      await stack.trigger('pointermove', { ...pointer, clientX: 150 + dx, clientY: 150 + dy })
      await stack.trigger(cancel ? 'pointercancel' : 'pointerup', pointer)
    }
    await swipe('code', -100, 0, 'mouse')
    await swipe('code', -80, 150, 'touch')
    await swipe('header', -100, 0, 'mouse', true)
    await swipe('.copy', -100, 0, 'mouse')
    expect(active().get('pre').attributes('aria-label')).toBe('cURL')
    await swipe('header', -100, 2, 'mouse')
    expect(active().get('pre').attributes('aria-label')).toBe('Python')
    await swipe('code', 100, 2, 'touch')
    expect(active().get('pre').attributes('aria-label')).toBe('cURL')
  })

  it.each([true, false])('目录权限同步作用于导航、产品介绍与页脚（要求登录 %s）', async requireAuth => {
    const page = productPage(requireAuth)
    const routes = page.findAllComponents(RouterLinkStub).map(link => link.props('to'))
    expect(routes.includes('/model-plaza')).toBe(!requireAuth)
    expect(routes).toContainEqual({ path: '/login', query: { redirect: '/keys' } })
    expect(page.get('.details').findAllComponents(RouterLinkStub).map(link => link.props('to'))).toContain('/key-usage')
  })

  it('登录后直达个人密钥、受限目录与用量明细', () => {
    const page = productPage(true, true)
    const routes = page.get('.details').findAllComponents(RouterLinkStub).map(link => link.props('to'))
    expect(routes).toEqual(['/keys', '/model-plaza', '/usage'])
  })
})
