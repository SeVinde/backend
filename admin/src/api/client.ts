import axios, { AxiosError, type AxiosRequestConfig, type InternalAxiosRequestConfig } from 'axios'
import type { ApiErrorBody, AuthResponse } from './types'

export const ACCESS_KEY = 'sevinde_admin_access_token'
export const REFRESH_KEY = 'sevinde_admin_refresh_token'
/** Eveniment emis când sesiunea nu mai poate fi reîmprospătată. */
export const LOGOUT_EVENT = 'sevinde:logout'

export const tokenStore = {
  getAccess: (): string | null => safeGet(ACCESS_KEY),
  getRefresh: (): string | null => safeGet(REFRESH_KEY),
  set(access: string, refresh: string) {
    safeSet(ACCESS_KEY, access)
    safeSet(REFRESH_KEY, refresh)
  },
  clear() {
    try {
      localStorage.removeItem(ACCESS_KEY)
      localStorage.removeItem(REFRESH_KEY)
    } catch {
      /* ignore */
    }
  },
}

function safeGet(key: string): string | null {
  try {
    return localStorage.getItem(key)
  } catch {
    return null
  }
}
function safeSet(key: string, value: string) {
  try {
    localStorage.setItem(key, value)
  } catch {
    /* ignore */
  }
}

/** Eroare normalizată din răspunsul `{error:{code,message,fields}}`. */
export class ApiError extends Error {
  status: number
  code: string
  fields: Record<string, string>

  constructor(status: number, code: string, message: string, fields: Record<string, string> = {}) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
    this.fields = fields
  }
}

const STATUS_CODES: Record<number, string> = {
  400: 'bad_request',
  401: 'unauthorized',
  403: 'forbidden',
  404: 'not_found',
  409: 'conflict',
  422: 'validation_error',
  429: 'rate_limited',
  500: 'internal',
}

const DEFAULT_MESSAGES: Record<string, string> = {
  unauthorized: 'Sesiunea a expirat. Autentifică-te din nou.',
  forbidden: 'Nu ai permisiunea pentru această acțiune.',
  not_found: 'Resursa nu a fost găsită.',
  conflict: 'Există deja o înregistrare cu aceste date.',
  validation_error: 'Datele trimise nu sunt valide.',
  rate_limited: 'Prea multe cereri. Încearcă din nou peste un minut.',
  internal: 'Eroare internă de server.',
  network: 'Serverul nu poate fi contactat. Verifică conexiunea.',
}

export function toApiError(err: unknown): ApiError {
  if (err instanceof ApiError) return err
  if (axios.isAxiosError(err)) {
    const ax = err as AxiosError<Partial<ApiErrorBody>>
    if (!ax.response) return new ApiError(0, 'network', DEFAULT_MESSAGES.network)
    const status = ax.response.status
    const body = ax.response.data?.error
    const code = body?.code ?? STATUS_CODES[status] ?? (status >= 500 ? 'internal' : 'error')
    const message = body?.message ?? DEFAULT_MESSAGES[code] ?? `Eroare ${status}`
    return new ApiError(status, code, message, body?.fields ?? {})
  }
  if (err instanceof Error) return new ApiError(0, 'error', err.message)
  return new ApiError(0, 'error', 'Eroare necunoscută')
}

export const api = axios.create({
  baseURL: '/api/v1',
  headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
  timeout: 30_000,
})

api.interceptors.request.use((config) => {
  const token = tokenStore.getAccess()
  if (token) config.headers.set('Authorization', `Bearer ${token}`)
  return config
})

type RetriableConfig = InternalAxiosRequestConfig & { _retry?: boolean }

let refreshPromise: Promise<string> | null = null

/** Un singur refresh în zbor; cererile concurente așteaptă același rezultat. */
export function refreshAccessToken(): Promise<string> {
  if (!refreshPromise) {
    const refresh = tokenStore.getRefresh()
    refreshPromise = (async () => {
      if (!refresh) throw new ApiError(401, 'unauthorized', DEFAULT_MESSAGES.unauthorized)
      // Folosim aceeași instanță (pentru adapter/proxy), marcată ca să nu reintre în bucla de refresh.
      const { data } = await api.post<AuthResponse>('/auth/refresh', { refresh_token: refresh }, {
        _skipAuthRefresh: true,
      } as AxiosRequestConfig)
      tokenStore.set(data.access_token, data.refresh_token)
      return data.access_token
    })().finally(() => {
      refreshPromise = null
    })
  }
  return refreshPromise
}

const NO_REFRESH = ['/auth/login', '/auth/refresh', '/auth/logout']

api.interceptors.response.use(
  (res) => res,
  async (error: AxiosError) => {
    const config = error.config as (RetriableConfig & { _skipAuthRefresh?: boolean }) | undefined
    const status = error.response?.status
    const url = config?.url ?? ''
    if (
      status === 401 &&
      config &&
      !config._retry &&
      !config._skipAuthRefresh &&
      !NO_REFRESH.some((p) => url.includes(p)) &&
      tokenStore.getRefresh()
    ) {
      config._retry = true
      try {
        const token = await refreshAccessToken()
        config.headers.set('Authorization', `Bearer ${token}`)
        return api.request(config)
      } catch (refreshErr) {
        tokenStore.clear()
        window.dispatchEvent(new Event(LOGOUT_EVENT))
        return Promise.reject(toApiError(refreshErr))
      }
    }
    if (status === 401 && config && !NO_REFRESH.some((p) => url.includes(p))) {
      tokenStore.clear()
      window.dispatchEvent(new Event(LOGOUT_EVENT))
    }
    return Promise.reject(toApiError(error))
  },
)
