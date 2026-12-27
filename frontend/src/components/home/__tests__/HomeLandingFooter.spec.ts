import { statSync } from 'node:fs'
import { resolve } from 'node:path'
import { describe, expect, it, vi } from 'vitest'
import { mount, RouterLinkStub } from '@vue/test-utils'
import HomeLandingFooter from '../HomeLandingFooter.vue'

const site = vi.hoisted(() => ({
  siteName: 'WaveNode',
  docUrl: '',
  showModelPlazaEntry: false,
  isAuthenticated: false,
  dashboardPath: '/dashboard',
}))

vi.mock('@/composables/usePublicSite', () => ({ usePublicSite: () => site }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

describe('公开页脚', () => {
  it('群像文件已放入构建会复制的公共目录', () => {
    // jsdom 不会发起图片请求，仅断言 src 无法发现漏放的文件。
    const footer = mount(HomeLandingFooter, { global: { stubs: { RouterLink: RouterLinkStub } } })
    const src = footer.get('img.atelier').attributes('src')
    expect(statSync(resolve('public', `.${src}`)).size).toBeGreaterThan(0)
    footer.unmount()
  })

  it.each([
    { role: '访客', target: '/login', docUrl: '', showModelPlazaEntry: false },
    { role: '用户', target: '/dashboard', docUrl: 'https://example.test/docs', showModelPlazaEntry: true },
    { role: '管理员', target: '/admin/dashboard', docUrl: '', showModelPlazaEntry: true },
  ])('$role 的导航、文档与账户入口沿用站点配置', ({ target, docUrl, showModelPlazaEntry }) => {
    Object.assign(site, {
      docUrl, showModelPlazaEntry, isAuthenticated: target !== '/login',
      dashboardPath: target === '/admin/dashboard' ? target : '/dashboard',
    })
    const footer = mount(HomeLandingFooter, { global: { stubs: { RouterLink: RouterLinkStub } } })
    const nav = footer.get('nav').findAllComponents(RouterLinkStub).map(link => link.props('to'))
    expect(nav.includes('/model-plaza')).toBe(showModelPlazaEntry)
    expect(footer.get('.actions a').attributes('href')).toBe(docUrl || '/guides/')
    expect(footer.get('.actions').getComponent(RouterLinkStub).props('to')).toBe(target)
    expect(footer.get('.author').text()).toBe('home.author - woyaochigaga@gmail.com')
    expect(footer.get('.author a').attributes('href')).toBe('mailto:woyaochigaga@gmail.com')
    expect(footer.get('small').text()).toContain('WaveNode')
    expect(footer.find('details').exists()).toBe(false)
    expect(footer.get('img:last-child').attributes('src')).toBe('/art/atelier.webp')
    footer.unmount()
  })
})
