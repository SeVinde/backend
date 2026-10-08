import { api, tokenStore } from './client'
import type {
  AuthResponse,
  ID,
  ListParams,
  OverviewStats,
  Paginated,
  Row,
  SchemaResponse,
  TimeseriesMetric,
  TimeseriesResponse,
  UserPrivate,
} from './types'

/** Tabelele administrabile (SPEC §3.2). */
export const ADMIN_TABLES = [
  'users',
  'listings',
  'categories',
  'listing_images',
  'listing_specs',
  'favorites',
  'saved_searches',
  'conversations',
  'messages',
  'offers',
  'reviews',
  'reports',
  'transactions',
  'notifications',
  'pages',
  'refresh_tokens',
  'password_resets',
] as const

export type AdminTable = (typeof ADMIN_TABLES)[number]

export function isAdminTable(name: string): name is AdminTable {
  return (ADMIN_TABLES as readonly string[]).includes(name)
}

/** Transformă parametrii (bool → 1/0, elimină valorile goale). */
export function cleanParams(params: ListParams = {}): Record<string, string | number> {
  const out: Record<string, string | number> = {}
  for (const [k, v] of Object.entries(params)) {
    if (v === undefined || v === null || v === '') continue
    if (typeof v === 'boolean') {
      if (k === 'include_deleted' || k === 'only_deleted') {
        if (v) out[k] = 1
      } else out[k] = v ? 'true' : 'false'
    } else out[k] = v
  }
  return out
}

// ---------- Auth ----------

export async function login(email: string, password: string): Promise<AuthResponse> {
  const { data } = await api.post<AuthResponse>('/auth/login', { email, password })
  return data
}

export async function me(): Promise<UserPrivate> {
  const { data } = await api.get<UserPrivate>('/auth/me')
  return data
}

export async function logout(): Promise<void> {
  const refresh = tokenStore.getRefresh()
  try {
    if (refresh) await api.post('/auth/logout', { refresh_token: refresh })
  } finally {
    tokenStore.clear()
  }
}

/** Revocă o sesiune care nu a fost salvată (ex. login reușit al unui cont non-admin). */
export async function revokeSession(accessToken: string, refreshToken: string): Promise<void> {
  await api.post(
    '/auth/logout',
    { refresh_token: refreshToken },
    { headers: { Authorization: `Bearer ${accessToken}` } },
  )
}

// ---------- Statistici ----------

export async function getOverview(): Promise<OverviewStats> {
  const { data } = await api.get<OverviewStats>('/admin/stats/overview')
  return data
}

export async function getTimeseries(metric: TimeseriesMetric, days = 30): Promise<TimeseriesResponse> {
  const { data } = await api.get<TimeseriesResponse>('/admin/stats/timeseries', { params: { metric, days } })
  return data
}

// ---------- Schema + CRUD generic ----------

export async function getSchema(): Promise<SchemaResponse> {
  const { data } = await api.get<SchemaResponse>('/admin/schema')
  return data
}

export async function listRows<T extends Row = Row>(table: AdminTable, params: ListParams = {}): Promise<Paginated<T>> {
  const { data } = await api.get<Paginated<T>>(`/admin/${table}`, { params: cleanParams(params) })
  return {
    items: data?.items ?? [],
    total: data?.total ?? 0,
    page: data?.page ?? params.page ?? 1,
    per_page: data?.per_page ?? params.per_page ?? 20,
  }
}

/** Încarcă toate paginile (folosit pentru arborele de categorii și listele mici). */
export async function listAllRows<T extends Row = Row>(table: AdminTable, params: ListParams = {}, maxPages = 20): Promise<T[]> {
  const all: T[] = []
  for (let page = 1; page <= maxPages; page++) {
    const res = await listRows<T>(table, { ...params, page, per_page: 100 })
    all.push(...res.items)
    if (all.length >= res.total || res.items.length === 0) break
  }
  return all
}

export async function getRow<T extends Row = Row>(table: AdminTable, id: ID): Promise<T> {
  const { data } = await api.get<T>(`/admin/${table}/${id}`)
  return data
}

export async function createRow<T extends Row = Row>(table: AdminTable, body: Record<string, unknown>): Promise<T> {
  const { data } = await api.post<T>(`/admin/${table}`, body)
  return data
}

export async function updateRow<T extends Row = Row>(table: AdminTable, id: ID, body: Record<string, unknown>): Promise<T> {
  const { data } = await api.patch<T>(`/admin/${table}/${id}`, body)
  return data
}

/** Răspunsul `DELETE /admin/<t>/:id`. */
export interface DeleteResult {
  deleted: boolean
  hard: boolean
  id: ID
}

export async function deleteRow(table: AdminTable, id: ID, hard = false): Promise<DeleteResult> {
  const { data } = await api.delete<DeleteResult>(`/admin/${table}/${id}`, { params: hard ? { hard: 1 } : undefined })
  return data
}

// ---------- Acțiuni ----------

async function action<T = unknown>(path: string): Promise<T> {
  const { data } = await api.post<T>(`/admin/${path}`)
  return data
}

/** Acțiune generică din schemă: `POST /admin/<table>/:id/<name>` → rândul actualizat. */
export const runRowAction = (table: AdminTable, id: ID, name: string) => action<Row>(`${table}/${id}/${name}`)
export const restoreRow = (table: AdminTable, id: ID) => runRowAction(table, id, 'restore')

export const banUser = (id: ID) => action<Row>(`users/${id}/ban`)
export const unbanUser = (id: ID) => action<Row>(`users/${id}/unban`)
export const makeAdmin = (id: ID) => action<Row>(`users/${id}/make-admin`)
export const approveListing = (id: ID) => action<Row>(`listings/${id}/approve`)
export const removeListing = (id: ID) => action<Row>(`listings/${id}/remove`)
export const promoteListing = (id: ID) => action<Row>(`listings/${id}/promote`)
export const resolveReport = (id: ID) => action<Row>(`reports/${id}/resolve`)
export const dismissReport = (id: ID) => action<Row>(`reports/${id}/dismiss`)

// ---------- Fotografiile anunțurilor ----------

/** Imaginea unui anunț (`serialize.Image`, URL absolut). */
export interface ListingImage {
  id: number
  url: string
  sort_order: number
  width: number
  height: number
}

interface ImagesResponse {
  images: ListingImage[]
}

/** `POST /admin/listings/:id/images` (multipart `files[]`) → toate imaginile anunțului. */
export async function uploadListingImages(listingId: ID, files: File[]): Promise<ListingImage[]> {
  const form = new FormData()
  for (const f of files) form.append('files[]', f, f.name)
  // Content-Type multipart: axios lasă browserul să adauge boundary-ul.
  const { data } = await api.post<ImagesResponse>(`/admin/listings/${listingId}/images`, form, {
    headers: { 'Content-Type': 'multipart/form-data' },
  })
  return data.images
}

/** `DELETE /admin/listings/:id/images/:imageId` (șterge și fișierul). */
export async function deleteListingImage(listingId: ID, imageId: ID): Promise<ListingImage[]> {
  const { data } = await api.delete<ImagesResponse>(`/admin/listings/${listingId}/images/${imageId}`)
  return data.images
}

/** `PUT /admin/listings/:id/images/order` – toate id-urile, în ordinea dorită (prima = copertă). */
export async function reorderListingImages(listingId: ID, imageIds: ID[]): Promise<ListingImage[]> {
  const { data } = await api.put<ImagesResponse>(`/admin/listings/${listingId}/images/order`, { image_ids: imageIds })
  return data.images
}
