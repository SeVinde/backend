import type { AxiosAdapter, InternalAxiosRequestConfig } from 'axios'
import { afterEach, describe, expect, it } from 'vitest'
import { api, ApiError, tokenStore } from './client'

const originalAdapter = api.defaults.adapter

function respond(config: InternalAxiosRequestConfig, status: number, data: unknown) {
  const response = { data, status, statusText: String(status), headers: {}, config }
  if (status >= 400) {
    const err = Object.assign(new Error(`HTTP ${status}`), { isAxiosError: true, response, config })
    return Promise.reject(err)
  }
  return Promise.resolve(response)
}

afterEach(() => {
  api.defaults.adapter = originalAdapter
})

describe('api client', () => {
  it('reîmprospătează tokenul la 401 și reia cererea', async () => {
    tokenStore.set('expired', 'refresh-1')
    const calls: string[] = []
    const adapter: AxiosAdapter = (config) => {
      const auth = String(config.headers?.Authorization ?? '')
      calls.push(`${config.method} ${config.url} ${auth}`)
      if (config.url === '/auth/refresh') return respond(config, 200, { access_token: 'fresh', refresh_token: 'refresh-2' })
      if (auth === 'Bearer fresh') return respond(config, 200, { ok: true })
      return respond(config, 401, { error: { code: 'unauthorized', message: 'Token expirat' } })
    }
    api.defaults.adapter = adapter

    const res = await api.get('/admin/stats/overview')
    expect(res.data).toEqual({ ok: true })
    expect(tokenStore.getAccess()).toBe('fresh')
    expect(tokenStore.getRefresh()).toBe('refresh-2')
    expect(calls).toEqual([
      'get /admin/stats/overview Bearer expired',
      'post /auth/refresh Bearer expired',
      'get /admin/stats/overview Bearer fresh',
    ])
  })

  it('mapează erorile {error:{code,message,fields}}', async () => {
    api.defaults.adapter = (config) =>
      respond(config, 422, { error: { code: 'validation_error', message: 'Titlul e prea scurt', fields: { title: 'minim 16' } } })
    const err = await api.post('/admin/listings', {}).catch((e: unknown) => e)
    expect(err).toBeInstanceOf(ApiError)
    expect(err).toMatchObject({ status: 422, code: 'validation_error', message: 'Titlul e prea scurt', fields: { title: 'minim 16' } })
  })
})
