import { afterEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import type { ModelPlazaGroup, PlazaModel } from '@/api/modelPlaza'
import ModelPlazaContent from '../ModelPlazaContent.vue'

const { copy } = vi.hoisted(() => ({ copy: vi.fn() }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({ isAuthenticated: false }) }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ cachedPublicSettings: null }) }))
vi.mock('@/composables/useClipboard', () => ({ useClipboard: () => ({ copied: false, copyToClipboard: copy }) }))

const token: PlazaModel = {
  name: 'gpt-alpha', platform: 'openai', official_pricing: null,
  pricing: {
    billing_mode: 'token', input_price: 3e-6, output_price: 6e-6, cache_read_price: 1e-6,
    cache_write_price: null, image_input_price: null, image_output_price: null,
    per_request_price: null, intervals: []
  }
}

function group(id: number, rate: number, models: PlazaModel[]): ModelPlazaGroup {
  return {
    id, name: 'Group ' + id, description: '', platform: 'openai', subscription_type: 'standard',
    rate_multiplier: rate, peak_rate_enabled: false, peak_start: '', peak_end: '', peak_rate_multiplier: 1,
    is_exclusive: false, image_rate_independent: false, image_rate_multiplier: 1,
    long_context_pricing_enabled: true, models
  }
}

function catalog() {
  const photo: PlazaModel = {
    ...token, name: 'test-photo',
    pricing: { ...token.pricing!, billing_mode: 'image', per_request_price: .03 }
  }
  return mount(ModelPlazaContent, {
    props: {
      loading: false,
      response: { description: '', groups: [group(1, 1, [token, photo]), group(2, 0.5, [token])] }
    },
    global: { stubs: { PlatformIcon: true, Icon: true, PlazaModelPricingTable: true } },
    attachTo: document.body
  })
}

afterEach(() => { vi.clearAllMocks() })

describe('模型价格目录', () => {
  it('同名模型按最低价分组合并，单位切换不改变按图计费', async () => {
    const wrapper = catalog()
    expect(wrapper.findAll('tbody tr')).toHaveLength(2)
    expect(wrapper.get('.model-group').text()).toContain('Group 2')
    expect(wrapper.get('.model-number').text()).toContain('$1.50')
    await wrapper.findAll('.catalog-unit button')[1]!.trigger('click')
    expect(wrapper.get('.model-number').text()).toContain('$0.0015')
    expect(wrapper.get('.model-flat').text()).toContain('$0.03')
    await wrapper.get('.model-id button.row-button').trigger('click')
    expect(copy).toHaveBeenCalledWith(token.name)
    wrapper.unmount()
  })

  it('筛选后详情展示当前可见分组，按 Escape 返回列表', async () => {
    const wrapper = catalog()
    await wrapper.get('input[type="search"]').setValue('gpt-alpha')
    expect(wrapper.findAll('tbody tr')).toHaveLength(1)
    await wrapper.get('[aria-label="modelPlaza.filters.groupLabel"]').findAll('button')[1]!.trigger('click')
    expect(wrapper.get('.model-group').text()).toContain('Group 1')
    expect(wrapper.get('.model-number').text()).toContain('$3.00')
    const trigger = wrapper.get<HTMLButtonElement>('.model-name')
    trigger.element.focus()
    await trigger.trigger('click')
    await flushPromises()
    expect(document.querySelectorAll('.price-offering')).toHaveLength(1)
    expect(document.querySelector('.price-offering')?.textContent).toContain('Group 1')
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    // 弹窗使用离场过渡，等待节点卸载后再检查焦点归位。
    await vi.waitFor(() => expect(document.querySelector('[role="dialog"]')).toBeNull())
    expect(document.activeElement).toBe(trigger.element)
    wrapper.unmount()
  })

  it('单平台隐藏冗余筛选，按图计价不显示 Token 单位和列头', async () => {
    const wrapper = catalog()
    expect(wrapper.find('[aria-label="modelPlaza.filters.platformLabel"]').exists()).toBe(false)
    await wrapper.get('input[type="search"]').setValue('test-photo')
    expect(wrapper.find('.catalog-unit').exists()).toBe(false)
    expect(wrapper.get('thead').text()).toContain('modelPlaza.card.requestPrice')
    await wrapper.setProps({ response: { description: '', groups: [group(1, 1, [token])] } })
    expect(wrapper.find('.plaza-sidebar').exists()).toBe(false)
    wrapper.unmount()
  })

  it('清除无结果搜索并允许在接口失败后重试', async () => {
    const wrapper = catalog()
    await wrapper.get('input[type="search"]').setValue('no-match')
    expect(wrapper.find('tbody').exists()).toBe(false)
    await wrapper.get('.catalog-action').trigger('click')
    expect(wrapper.findAll('tbody tr')).toHaveLength(2)
    await wrapper.setProps({ error: true })
    await wrapper.get('[role="alert"] button').trigger('click')
    expect(wrapper.emitted('retry')).toHaveLength(1)
    wrapper.unmount()
  })
})
