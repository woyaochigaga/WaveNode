import { flushPromises, mount, RouterLinkStub } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import { getModelPlaza, type ModelPlazaGroup, type PlazaModel } from '@/api/modelPlaza'
import ModelComparison from '../ModelComparison.vue'

vi.mock('@/api/modelPlaza', () => ({ getModelPlaza: vi.fn() }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

const model: PlazaModel = {
  name: 'alpha', platform: 'openai', official_pricing: null,
  pricing: {
    billing_mode: 'token', input_price: 2e-6, output_price: 4e-6, cache_read_price: 1e-6,
    cache_write_price: null, image_input_price: null, image_output_price: null,
    per_request_price: null, intervals: []
  }
}
const group: ModelPlazaGroup = {
  id: 1, name: 'A', description: '', platform: 'openai', subscription_type: 'standard',
  rate_multiplier: 1, peak_rate_enabled: false, peak_start: '', peak_end: '', peak_rate_multiplier: 1,
  is_exclusive: false, image_rate_independent: true, image_rate_multiplier: 3,
  long_context_pricing_enabled: true, models: [model]
}
const personal = { ...group, id: 2, name: 'B', user_rate_multiplier: 0.5 }

async function render(groups: ModelPlazaGroup[]) {
  vi.mocked(getModelPlaza).mockResolvedValueOnce({ description: '', groups })
  const wrapper = mount(ModelComparison, {
    global: { stubs: { RouterLink: RouterLinkStub, Icon: true, PlatformIcon: true } }
  })
  await flushPromises()
  return wrapper
}

describe('首页 API 报价对比', () => {
  it('跨平台展示，切换模型后回到对应最低价分组', async () => {
    const beta = { ...model, name: 'beta', platform: 'anthropic' }
    const wrapper = await render([{ ...group, models: [model, beta] }, personal])
    expect(wrapper.findAll('.amount').map(cell => cell.text())).toEqual(['$1.00', '$2.00', '$2.00', '$4.00', '$0.50', '$1.00'])
    const selector = wrapper.findAll('select')[1]!
    expect(selector.findAll('optgroup')).toHaveLength(2)
    await selector.findAll('option')[0]!.setSelected()
    expect(wrapper.findAll('.amount')[1]!.text()).toBe('$1.00')
    expect(wrapper.getComponent(RouterLinkStub).props('to')).toBe('/model-plaza')
    wrapper.unmount()
  })

  it('相同模型比较不同分组，按图模式使用独立倍率', async () => {
    const image: PlazaModel = {
      ...model, name: 'photo', pricing: { ...model.pricing!, billing_mode: 'image', per_request_price: 0.03 }
    }
    const wrapper = await render([{ ...group, models: [model, image] }, personal])
    expect(wrapper.findAll('.amount').slice(0, 2).map(cell => cell.text())).toEqual(['$1.00', '$2.00'])
    await wrapper.findAll('select')[2]!.setValue('1')
    expect(wrapper.get('.amount').text()).toBe('$2.00')
    await wrapper.findAll('.mode')[1]!.trigger('click')
    expect(wrapper.findAll('.amount')).toHaveLength(1)
    expect(wrapper.get('.amount').text()).toBe('$0.09')
    expect(wrapper.text()).toContain('modelPlaza.table.perUnitImage')
    wrapper.unmount()
  })

  it('请求失败允许重试，不用示例数据填充空列表', async () => {
    vi.mocked(getModelPlaza).mockRejectedValueOnce(new Error('offline'))
    const wrapper = await render([])
    await wrapper.get('[role="alert"] button').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('modelPlaza.empty')
    expect(wrapper.find('table').exists()).toBe(false)
    wrapper.unmount()
  })
})
