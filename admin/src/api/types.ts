// Tipuri conform docs/SPEC.md §2–§3.

export type ID = number

export interface ApiErrorBody {
  error: { code: string; message: string; fields?: Record<string, string> }
}

export interface Paginated<T> {
  items: T[]
  total: number
  page: number
  per_page: number
}

export interface UserStats {
  active_listings: number
  sold: number
  rating: number
  reviews_count: number
  response_time_label?: string
}

export type Role = 'user' | 'admin'
export type UserStatus = 'active' | 'banned'

export interface UserPrivate {
  id: ID
  name: string
  email: string
  phone?: string | null
  avatar_url?: string | null
  role: Role
  status: UserStatus
  city?: string | null
  bio?: string | null
  lat?: number | null
  lng?: number | null
  email_verified?: boolean
  phone_verified?: boolean
  last_login_at?: string | null
  created_at?: string
  stats?: UserStats
}

export interface AuthResponse {
  user: UserPrivate
  access_token: string
  refresh_token: string
}

export type ListingStatus = 'draft' | 'pending' | 'active' | 'reserved' | 'sold' | 'expired' | 'removed'

/** Rând generic dintr-o tabelă admin (câmpuri snake_case). */
export type Row = Record<string, unknown> & { id: ID }

export interface ListParams {
  page?: number
  per_page?: number
  q?: string
  sort?: string
  order?: 'asc' | 'desc'
  include_deleted?: boolean
  [filter: string]: string | number | boolean | undefined
}

export type ColumnType =
  | 'string'
  | 'text'
  | 'int'
  | 'float'
  | 'bool'
  | 'datetime'
  | 'json'
  | (string & {})

export interface SchemaColumn {
  name: string
  type: ColumnType
  editable: boolean
  enum?: string[]
  nullable?: boolean
  required?: boolean
}

export interface TableSchema {
  columns: SchemaColumn[]
}

export interface SchemaResponse {
  tables: Record<string, TableSchema>
}

export interface TopCategory {
  category: string | { id: ID; name: string; slug?: string }
  count: number
}

export interface OverviewStats {
  users_total: number
  users_new_7d: number
  listings_total: number
  listings_active: number
  listings_new_7d: number
  listings_sold: number
  conversations_total: number
  messages_total: number
  offers_total: number
  offers_accepted: number
  reports_open: number
  reviews_total: number
  transactions_total: number
  transactions_volume: number
  views_total: number
  top_categories: TopCategory[]
  latest_listings: Row[]
  latest_users: Row[]
}

export type TimeseriesMetric = 'users' | 'listings' | 'messages' | 'offers' | 'transactions'

export interface TimeseriesResponse {
  points: { date: string; value: number }[]
}
