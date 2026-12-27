import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import LoginView from '@/views/auth/LoginView.vue'

const { getPublicSettingsMock, pushMock, setLocaleMock } = vi.hoisted(() => ({
  getPublicSettingsMock: vi.fn(),
  pushMock: vi.fn(),
  setLocaleMock: vi.fn()
}))

const publicSettings = {
  registration_enabled: true,
  turnstile_enabled: false,
  turnstile_site_key: '',
  tencent_captcha_enabled: false,
  tencent_captcha_app_id: '',
  aliyun_captcha_enabled: false,
  aliyun_captcha_scene_id: '',
  aliyun_captcha_prefix: '',
  linuxdo_oauth_enabled: false,
  dingtalk_oauth_enabled: false,
  wechat_oauth_enabled: false,
  backend_mode_enabled: false,
  oidc_oauth_enabled: false,
  oidc_oauth_provider_name: 'OIDC',
  github_oauth_enabled: false,
  google_oauth_enabled: false,
  password_reset_enabled: false,
  passkey_enabled: false,
  login_agreement_enabled: false,
  login_agreement_documents: []
}

vi.mock('vue-router', () => ({
  useRouter: () => ({
    push: pushMock,
    currentRoute: { value: { query: {} } }
  })
}))

vi.mock('vue-i18n', () => ({
  createI18n: () => ({
    global: {
      t: (key: string) => key
    }
  }),
  useI18n: () => ({
    t: (key: string) => key,
    locale: { value: 'zh' }
  })
}))

vi.mock('@/i18n', () => ({
  availableLocales: [{ code: 'zh', name: '中文' }, { code: 'en', name: 'English' }],
  setLocale: setLocaleMock
}))

vi.mock('@/stores', () => ({
  useAuthStore: () => ({
    login: vi.fn(),
    loginWithPasskey: vi.fn(),
    login2FA: vi.fn()
  }),
  useAppStore: () => ({
    siteName: 'WaveNode',
    siteLogo: '/custom-brand.svg',
    fetchPublicSettings: vi.fn(),
    showError: vi.fn(),
    showSuccess: vi.fn(),
    showWarning: vi.fn()
  })
}))

vi.mock('@/api/auth', () => ({
  buildOAuthLoginStartURL: vi.fn(),
  getPublicSettings: (...args: unknown[]) => getPublicSettingsMock(...args),
  isTotp2FARequired: vi.fn(() => false),
  isWeChatWebOAuthEnabled: vi.fn(() => false),
  startOAuthLogin: vi.fn()
}))

function mountLogin() {
  return mount(LoginView, {
    global: {
      stubs: {
        DingTalkOAuthSection: true,
        EmailOAuthButtons: true,
        Icon: true,
        LinuxDoOAuthSection: true,
        LoginAgreementPrompt: true,
        OidcOAuthSection: true,
        RouterLink: { props: ['to'], template: '<a :href="to"><slot /></a>' },
        TotpLoginModal: true,
        TurnstileWidget: true,
        WechatOAuthSection: true,
        transition: false
      }
    }
  })
}

describe('LoginView', () => {
  beforeEach(() => {
    getPublicSettingsMock.mockReset()
    pushMock.mockReset()
    setLocaleMock.mockReset()
    getPublicSettingsMock.mockResolvedValue(publicSettings)
  })

  it('保留站点品牌和回首页入口，支持不离开登录页切换语言', async () => {
    const wrapper = mountLogin()
    await flushPromises()

    const brand = wrapper.get('a[href="/home"]')
    expect(brand.text()).toBe('WaveNode')
    expect(brand.get('img').attributes('src')).toBe('/custom-brand.svg')
    expect(wrapper.get('main h1').text()).toBe('auth.welcomeBack')
    await wrapper.get('button[aria-label="home.selectLanguage"]').trigger('click')
    const english = wrapper.findAll('header button').find(button => button.text() === 'English')
    expect(english).toBeDefined()
    await english!.trigger('click')
    expect(setLocaleMock).toHaveBeenCalledWith('en')
    wrapper.unmount()
  })

  it.each([true, false])('后台模式 %s 时按设置显示密码重置入口', async (backendMode) => {
    getPublicSettingsMock.mockResolvedValueOnce({
      ...publicSettings,
      password_reset_enabled: true,
      backend_mode_enabled: backendMode
    })
    const wrapper = mountLogin()
    await flushPromises()

    expect(wrapper.find('a[href="/forgot-password"]').exists()).toBe(!backendMode)
    expect(wrapper.find('a[href="/register"]').exists()).toBe(!backendMode)
    wrapper.unmount()
  })

  it('shows the registration entry when registration is enabled', async () => {
    const wrapper = mountLogin()
    await flushPromises()

    expect(wrapper.text()).toContain('auth.signUp')
  })

  it('hides the registration entry when registration is disabled', async () => {
    getPublicSettingsMock.mockResolvedValueOnce({
      ...publicSettings,
      registration_enabled: false
    })

    const wrapper = mountLogin()
    await flushPromises()

    expect(wrapper.text()).not.toContain('auth.signUp')
  })
})
