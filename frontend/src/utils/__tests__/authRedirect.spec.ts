import { describe, expect, it } from 'vitest'
import { resolvePostLoginPath } from '@/utils/authRedirect'

describe('resolvePostLoginPath', () => {
  it('sends admins to the admin dashboard by default', () => {
    expect(resolvePostLoginPath(undefined, true)).toBe('/admin/dashboard')
  })

  it('sends regular users to the user dashboard by default', () => {
    expect(resolvePostLoginPath(undefined, false)).toBe('/dashboard')
  })

  it('keeps a valid explicit in-app redirect', () => {
    expect(resolvePostLoginPath('/admin/audit-logs?page=2', true)).toBe('/admin/audit-logs?page=2')
  })

  it('preserves canvas authorization parameters through login', () => {
    // 画布回调地址嵌在站内路径的查询参数中，登录后必须原样返回授权页。
    const redirect = '/canvas-connect?redirect_uri=https%3A%2F%2Fcanvas.example.com%2Fauth%2Fcallback&code_challenge=challenge&state=state'
    expect(resolvePostLoginPath(redirect, false)).toBe(redirect)
  })

  it.each(['https://evil.example', '//evil.example', 'dashboard', '/bad\npath'])(
    'rejects unsafe redirect %s',
    (redirect) => {
      expect(resolvePostLoginPath(redirect, true)).toBe('/admin/dashboard')
    }
  )
})
