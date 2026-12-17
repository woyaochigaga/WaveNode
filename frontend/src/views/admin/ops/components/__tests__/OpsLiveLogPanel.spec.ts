import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import OpsLiveLogPanel from '../OpsLiveLogPanel.vue'

vi.mock('vue-i18n', async (importOriginal) => ({ ...await importOriginal<typeof import('vue-i18n')>(), useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('@/composables/useClipboard', () => ({ useClipboard: () => ({ copyToClipboard: vi.fn() }) }))

function streamResponse(cursor: string, message: string, gap = false) {
  return new Response(new ReadableStream({
    start(controller) {
      // 分块故意截在 JSON 中间，验证网络分包不会丢日志。
      const data = `data: ${JSON.stringify({ cursor, gap, logs: [{ id: Number(cursor.split(':')[1]), created_at: '2026-12-17T12:00:00Z', level: 'error', host: 'node-1', component: 'audit.connection_test', message, request_id: 'test-42' }] })}\n\n`
      const encoder = new TextEncoder()
      controller.enqueue(encoder.encode(data.slice(0, 30)))
      controller.enqueue(encoder.encode(data.slice(30)))
      controller.close()
    }
  }), { status: 200 })
}

describe('OpsLiveLogPanel', () => {
  beforeEach(() => { vi.useFakeTimers(); localStorage.setItem('auth_token', 'test-admin-token') })
  afterEach(() => { vi.useRealTimers(); vi.unstubAllGlobals(); localStorage.clear() })

  it('resumes with the cursor and reports replay gaps', async () => {
    const fetchMock = vi.fn()
      .mockResolvedValueOnce(streamResponse('instance:1', 'upstream 429'))
      .mockResolvedValueOnce(streamResponse('instance:2', 'reconnected entry', true))
    vi.stubGlobal('fetch', fetchMock)
    const wrapper = mount(OpsLiveLogPanel)
    await flushPromises()
    expect(wrapper.text()).toContain('upstream 429')
    expect(fetchMock.mock.calls[0][1].headers.Authorization).toBe('Bearer test-admin-token')
    expect(fetchMock.mock.calls[0][0]).not.toContain('test-admin-token')
    await vi.advanceTimersByTimeAsync(250)
    await flushPromises()
    expect(fetchMock.mock.calls[1][0]).toContain('cursor=instance%3A1')
    expect(wrapper.text()).toContain('reconnected entry')
    expect(wrapper.text()).toContain('admin.ops.liveLogs.gap')
    wrapper.unmount()
    await vi.advanceTimersByTimeAsync(60_000)
    expect(fetchMock).toHaveBeenCalledTimes(2)
  })

  it('does not repeatedly reconnect after an authorization failure', async () => {
    const fetchMock = vi.fn().mockResolvedValue(new Response('{}', { status: 403 }))
    vi.stubGlobal('fetch', fetchMock)
    const wrapper = mount(OpsLiveLogPanel)
    await flushPromises()
    expect(wrapper.text()).toContain('admin.ops.liveLogs.states.error')
    await vi.advanceTimersByTimeAsync(60_000)
    expect(fetchMock).toHaveBeenCalledTimes(1)
    wrapper.unmount()
  })

  it('applies request filters and cancels the connection on unmount', async () => {
    const fetchMock = vi.fn().mockImplementation(() => new Promise(() => {}))
    vi.stubGlobal('fetch', fetchMock)
    const wrapper = mount(OpsLiveLogPanel)
    await wrapper.find('input[maxlength="128"]').setValue('request-specific')
    await wrapper.find('form').trigger('submit')
    expect(fetchMock.mock.calls[0][1].signal.aborted).toBe(true)
    expect(fetchMock.mock.calls[1][0]).toContain('request_id=request-specific')
    wrapper.unmount()
    expect(fetchMock.mock.calls[1][1].signal.aborted).toBe(true)
  })
})
