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
  only_deleted?: boolean
  [filter: string]: string | number | boolean | undefined
}

/** Tipurile din `GET /admin/schema` (backend `internal/handlers/admin/registry.go`). */
export type ColumnType = 'string' | 'text' | 'int' | 'float' | 'bool' | 'datetime' | 'enum' | 'json' | (string & {})

export interface ColumnRelation {
  /** Tabela țintă (ex. `users`). */
  table: string
  /** Câmpul afișat din tabela țintă (ex. `name`). */
  label_field?: string
  /** Cheia derivată din rând care conține eticheta (ex. `user_name`). */
  display_key?: string
}

export interface SchemaColumn {
  name: string
  type: ColumnType
  editable: boolean
  label?: string
  enum?: string[]
  nullable?: boolean
  /** Obligatoriu la creare. */
  required?: boolean
  sortable?: boolean
  filterable?: boolean
  min?: number
  max?: number
  /** Câmp virtual care se poate doar scrie (ex. `users.password`). */
  write_only?: boolean
  relation?: ColumnRelation
}

export interface SchemaAction {
  name: string
  label: string
  confirm?: boolean
}

export interface TableSchema {
  columns: SchemaColumn[]
  name?: string
  label?: string
  primary_key?: string
  label_field?: string
  soft_delete?: boolean
  searchable?: string[]
  filterable?: string[]
  extra_fields?: string[]
  actions?: SchemaAction[]
}

export interface SchemaResponse {
  order?: string[]
  tables: Record<string, TableSchema>
}

export interface TopCategory {
  category_id?: ID
  /** Numele categoriei rădăcină. */
  category: string
  slug?: string
  count: number
}

export interface OverviewStats {
  users_total: number
  users_new_7d: number
  listings_total: number
  listings_active: number
  listings_new_7d: number
  listings_sold: number
  listings_pending?: number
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

export type TimeseriesMetric = 'users' | 'listings' | 'messages' | 'offers' | 'transactions' | 'views'

export interface TimeseriesResponse {
  metric?: TimeseriesMetric
  days?: number
  total?: number
  points: { date: string; value: number }[]
}
