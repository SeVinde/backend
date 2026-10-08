import type { AdminTable } from '../api/admin'
import type { SchemaColumn, SchemaResponse, TableSchema } from '../api/types'

/** Tipuri normalizate folosite în UI. */
export type FieldKind = 'id' | 'string' | 'text' | 'int' | 'float' | 'bool' | 'datetime' | 'json' | 'enum'

const LONG_TEXT = new Set(['description', 'bio', 'details', 'comment', 'body', 'text', 'last_message_preview', 'user_agent'])
const JSON_COLS = new Set(['data'])

export function fieldKind(col: SchemaColumn): FieldKind {
  if (col.enum && col.enum.length) return 'enum'
  const t = String(col.type || '').toLowerCase()
  if (col.name === 'id') return 'id'
  if (t.includes('json') || JSON_COLS.has(col.name)) return 'json'
  if (t.includes('bool')) return 'bool'
  if (t.includes('time') || t.includes('date')) return 'datetime'
  if (t.includes('float') || t.includes('double') || t.includes('decimal') || t.includes('numeric') || t === 'number' || t === 'real')
    return 'float'
  if (t.includes('int') || t === 'uint') return 'int'
  if (t === 'text' || LONG_TEXT.has(col.name)) return 'text'
  return 'string'
}

/** Coloane relaționale → tabela țintă. */
export const RELATIONS: Record<string, AdminTable> = {
  user_id: 'users',
  buyer_id: 'users',
  seller_id: 'users',
  reviewer_id: 'users',
  reporter_id: 'users',
  from_user_id: 'users',
  to_user_id: 'users',
  sender_id: 'users',
  resolved_by: 'users',
  listing_id: 'listings',
  category_id: 'categories',
  parent_id: 'categories',
  conversation_id: 'conversations',
  offer_id: 'offers',
  message_id: 'messages',
}

export const MONEY_COLS = new Set(['price', 'amount', 'min_price', 'max_price'])
export const IMAGE_COLS = new Set(['url', 'avatar_url', 'image_url', 'cover_url'])

export const TABLE_LABELS: Record<AdminTable, string> = {
  users: 'Utilizatori',
  listings: 'Anunțuri',
  categories: 'Categorii',
  listing_images: 'Imagini anunțuri',
  listing_specs: 'Specificații',
  favorites: 'Favorite',
  saved_searches: 'Căutări salvate',
  conversations: 'Conversații',
  messages: 'Mesaje',
  offers: 'Oferte',
  reviews: 'Recenzii',
  reports: 'Rapoarte',
  transactions: 'Tranzacții',
  notifications: 'Notificări',
  refresh_tokens: 'Refresh tokens',
}

/** Substantiv la singular pentru titluri de formular („Editează anunț”). */
export const TABLE_SINGULAR: Record<AdminTable, string> = {
  users: 'utilizator',
  listings: 'anunț',
  categories: 'categorie',
  listing_images: 'imagine',
  listing_specs: 'specificație',
  favorites: 'favorit',
  saved_searches: 'căutare salvată',
  conversations: 'conversație',
  messages: 'mesaj',
  offers: 'ofertă',
  reviews: 'recenzie',
  reports: 'raport',
  transactions: 'tranzacție',
  notifications: 'notificare',
  refresh_tokens: 'refresh token',
}

export const COLUMN_LABELS: Record<string, string> = {
  id: 'ID',
  email: 'Email',
  password: 'Parolă',
  password_hash: 'Hash parolă',
  name: 'Nume',
  phone: 'Telefon',
  avatar_url: 'Avatar',
  role: 'Rol',
  status: 'Status',
  email_verified: 'Email verificat',
  phone_verified: 'Telefon verificat',
  city: 'Oraș',
  area: 'Zonă',
  lat: 'Latitudine',
  lng: 'Longitudine',
  bio: 'Descriere profil',
  last_login_at: 'Ultima autentificare',
  user_id: 'Utilizator',
  token_hash: 'Hash token',
  expires_at: 'Expiră la',
  revoked: 'Revocat',
  user_agent: 'User agent',
  parent_id: 'Categorie părinte',
  slug: 'Slug',
  icon: 'Iconiță',
  sort_order: 'Ordine',
  is_active: 'Activă',
  category_id: 'Categorie',
  title: 'Titlu',
  description: 'Descriere',
  price: 'Preț',
  currency: 'Monedă',
  condition: 'Stare produs',
  accepts_offers: 'Acceptă oferte',
  views_count: 'Vizualizări',
  favorites_count: 'Favorite',
  is_promoted: 'Promovat',
  published_at: 'Publicat la',
  buyer_id: 'Cumpărător',
  seller_id: 'Vânzător',
  ref: 'Referință',
  listing_id: 'Anunț',
  url: 'Imagine',
  width: 'Lățime',
  height: 'Înălțime',
  key: 'Cheie',
  value: 'Valoare',
  query: 'Interogare',
  min_price: 'Preț minim',
  max_price: 'Preț maxim',
  radius_km: 'Rază (km)',
  alerts_enabled: 'Alerte',
  last_seen_at: 'Văzut ultima dată',
  last_message_at: 'Ultimul mesaj',
  last_message_preview: 'Previzualizare mesaj',
  buyer_unread: 'Necitite cumpărător',
  seller_unread: 'Necitite vânzător',
  conversation_id: 'Conversație',
  sender_id: 'Expeditor',
  type: 'Tip',
  text: 'Text',
  offer_id: 'Ofertă',
  read_at: 'Citit la',
  from_user_id: 'De la',
  to_user_id: 'Către',
  amount: 'Sumă',
  message_id: 'Mesaj',
  reviewer_id: 'Autor recenzie',
  rating: 'Notă',
  comment: 'Comentariu',
  reporter_id: 'Raportat de',
  reason: 'Motiv',
  details: 'Detalii',
  resolved_by: 'Rezolvat de',
  body: 'Conținut',
  data: 'Date (JSON)',
  created_at: 'Creat la',
  updated_at: 'Actualizat la',
  deleted_at: 'Șters la',
}

export function columnLabel(name: string): string {
  return COLUMN_LABELS[name] ?? name.replace(/_/g, ' ').replace(/^./, (c) => c.toUpperCase())
}

export const ENUM_LABELS: Record<string, Record<string, string>> = {
  role: { user: 'Utilizator', admin: 'Administrator' },
  condition: { new: 'Nou', like_new: 'Ca nou', used: 'Utilizat' },
  reason: {
    scam: 'Înșelătorie',
    prohibited: 'Interzis',
    duplicate: 'Duplicat',
    wrong_category: 'Categorie greșită',
    other: 'Altul',
  },
  type: {
    text: 'Text',
    offer: 'Ofertă',
    system: 'Sistem',
    message: 'Mesaj',
    saved_search: 'Căutare salvată',
    listing: 'Anunț',
  },
  status: {
    active: 'Activ',
    banned: 'Blocat',
    draft: 'Ciornă',
    pending: 'În așteptare',
    reserved: 'Rezervat',
    sold: 'Vândut',
    expired: 'Expirat',
    removed: 'Eliminat',
    open: 'Deschis',
    closed: 'Închis',
    accepted: 'Acceptată',
    declined: 'Refuzată',
    countered: 'Contraofertă',
    resolved: 'Rezolvat',
    dismissed: 'Respins',
  },
}

export function enumLabel(column: string, value: string): string {
  return ENUM_LABELS[column]?.[value] ?? value
}

const STATUS_COLORS: Record<string, string> = {
  // listings
  draft: 'gray',
  pending: 'yellow',
  active: 'green',
  reserved: 'blue',
  sold: 'violet',
  expired: 'orange',
  removed: 'red',
  // users
  banned: 'red',
  // conversations / reports / offers
  open: 'teal',
  closed: 'gray',
  resolved: 'green',
  dismissed: 'gray',
  accepted: 'green',
  declined: 'red',
  countered: 'blue',
}

const ENUM_COLORS: Record<string, Record<string, string>> = {
  role: { admin: 'grape', user: 'gray' },
  condition: { new: 'green', like_new: 'teal', used: 'gray' },
  reason: { scam: 'red', prohibited: 'orange', duplicate: 'blue', wrong_category: 'yellow', other: 'gray' },
  type: { text: 'gray', offer: 'blue', system: 'teal', message: 'cyan', saved_search: 'violet', listing: 'green' },
}

export function enumColor(column: string, value: string): string {
  if (column === 'status') {
    // ofertele „pending” sunt galbene, conversațiile „open” – teal etc.
    return STATUS_COLORS[value] ?? 'gray'
  }
  return ENUM_COLORS[column]?.[value] ?? STATUS_COLORS[value] ?? 'gray'
}

// ---------- Schemă de rezervă (SPEC §2) ----------

const c = (name: string, type: string, editable = true, extra: Partial<SchemaColumn> = {}): SchemaColumn => ({
  name,
  type,
  editable,
  ...extra,
})
const base = (): SchemaColumn[] => [c('id', 'int', false)]
const ts = (soft = false): SchemaColumn[] => [
  c('created_at', 'datetime', false),
  c('updated_at', 'datetime', false),
  ...(soft ? [c('deleted_at', 'datetime', false)] : []),
]

/**
 * Schema derivată din SPEC §2, folosită când `/admin/schema` nu răspunde sau nu conține o tabelă.
 * Serverul are întâietate.
 */
export const FALLBACK_SCHEMA: Record<AdminTable, TableSchema> = {
  users: {
    columns: [
      ...base(),
      c('email', 'string'),
      c('name', 'string'),
      c('phone', 'string'),
      c('avatar_url', 'string'),
      c('role', 'string', true, { enum: ['user', 'admin'] }),
      c('status', 'string', true, { enum: ['active', 'banned'] }),
      c('email_verified', 'bool'),
      c('phone_verified', 'bool'),
      c('city', 'string'),
      c('lat', 'float'),
      c('lng', 'float'),
      c('bio', 'text'),
      c('last_login_at', 'datetime', false),
      ...ts(true),
    ],
  },
  refresh_tokens: {
    columns: [
      ...base(),
      c('user_id', 'int'),
      c('token_hash', 'string', false),
      c('expires_at', 'datetime'),
      c('revoked', 'bool'),
      c('user_agent', 'string'),
      ...ts(),
    ],
  },
  categories: {
    columns: [
      ...base(),
      c('parent_id', 'int', true, { nullable: true }),
      c('name', 'string'),
      c('slug', 'string'),
      c('icon', 'string'),
      c('sort_order', 'int'),
      c('is_active', 'bool'),
      ...ts(),
    ],
  },
  listings: {
    columns: [
      ...base(),
      c('ref', 'string', false),
      c('user_id', 'int'),
      c('category_id', 'int'),
      c('title', 'string'),
      c('description', 'text'),
      c('price', 'float'),
      c('currency', 'string'),
      c('condition', 'string', true, { enum: ['new', 'like_new', 'used'] }),
      c('accepts_offers', 'bool'),
      c('status', 'string', true, { enum: ['draft', 'pending', 'active', 'reserved', 'sold', 'expired', 'removed'] }),
      c('city', 'string'),
      c('area', 'string'),
      c('lat', 'float'),
      c('lng', 'float'),
      c('views_count', 'int'),
      c('favorites_count', 'int'),
      c('is_promoted', 'bool'),
      c('published_at', 'datetime'),
      c('expires_at', 'datetime'),
      c('buyer_id', 'int', true, { nullable: true }),
      ...ts(true),
    ],
  },
  listing_images: {
    columns: [...base(), c('listing_id', 'int'), c('url', 'string'), c('sort_order', 'int'), c('width', 'int'), c('height', 'int'), ...ts()],
  },
  listing_specs: {
    columns: [...base(), c('listing_id', 'int'), c('key', 'string'), c('value', 'string'), c('sort_order', 'int'), ...ts()],
  },
  favorites: { columns: [...base(), c('user_id', 'int'), c('listing_id', 'int'), ...ts()] },
  saved_searches: {
    columns: [
      ...base(),
      c('user_id', 'int'),
      c('query', 'string'),
      c('category_id', 'int', true, { nullable: true }),
      c('min_price', 'float', true, { nullable: true }),
      c('max_price', 'float', true, { nullable: true }),
      c('condition', 'string', true, { enum: ['new', 'like_new', 'used'], nullable: true }),
      c('accepts_offers', 'bool', true, { nullable: true }),
      c('city', 'string'),
      c('lat', 'float'),
      c('lng', 'float'),
      c('radius_km', 'float', true, { nullable: true }),
      c('alerts_enabled', 'bool'),
      c('last_seen_at', 'datetime'),
      ...ts(),
    ],
  },
  conversations: {
    columns: [
      ...base(),
      c('listing_id', 'int'),
      c('buyer_id', 'int'),
      c('seller_id', 'int'),
      c('status', 'string', true, { enum: ['open', 'reserved', 'sold', 'closed'] }),
      c('last_message_at', 'datetime'),
      c('last_message_preview', 'string'),
      c('buyer_unread', 'int'),
      c('seller_unread', 'int'),
      ...ts(),
    ],
  },
  messages: {
    columns: [
      ...base(),
      c('conversation_id', 'int'),
      c('sender_id', 'int', true, { nullable: true }),
      c('type', 'string', true, { enum: ['text', 'offer', 'system'] }),
      c('text', 'text'),
      c('offer_id', 'int', true, { nullable: true }),
      c('read_at', 'datetime'),
      ...ts(),
    ],
  },
  offers: {
    columns: [
      ...base(),
      c('conversation_id', 'int'),
      c('listing_id', 'int'),
      c('from_user_id', 'int'),
      c('to_user_id', 'int'),
      c('amount', 'float'),
      c('currency', 'string'),
      c('status', 'string', true, { enum: ['pending', 'accepted', 'declined', 'countered', 'expired'] }),
      c('expires_at', 'datetime'),
      c('message_id', 'int', true, { nullable: true }),
      ...ts(),
    ],
  },
  reviews: {
    columns: [
      ...base(),
      c('listing_id', 'int', true, { nullable: true }),
      c('reviewer_id', 'int'),
      c('seller_id', 'int'),
      c('rating', 'int'),
      c('comment', 'text'),
      ...ts(),
    ],
  },
  reports: {
    columns: [
      ...base(),
      c('listing_id', 'int'),
      c('reporter_id', 'int'),
      c('reason', 'string', true, { enum: ['scam', 'prohibited', 'duplicate', 'wrong_category', 'other'] }),
      c('details', 'text'),
      c('status', 'string', true, { enum: ['open', 'resolved', 'dismissed'] }),
      c('resolved_by', 'int', true, { nullable: true }),
      ...ts(),
    ],
  },
  transactions: {
    columns: [...base(), c('listing_id', 'int'), c('seller_id', 'int'), c('buyer_id', 'int'), c('amount', 'float'), c('currency', 'string'), ...ts()],
  },
  notifications: {
    columns: [
      ...base(),
      c('user_id', 'int'),
      c('type', 'string', true, { enum: ['offer', 'message', 'saved_search', 'system', 'listing'] }),
      c('title', 'string'),
      c('body', 'text'),
      c('data', 'json'),
      c('read_at', 'datetime'),
      ...ts(),
    ],
  },
}

/** Returnează schema unei tabele: serverul are prioritate, altfel schema de rezervă. */
export function resolveTableSchema(table: AdminTable, server?: SchemaResponse | null): TableSchema {
  const fromServer = server?.tables?.[table]
  if (fromServer?.columns?.length) {
    // Nu expunem niciodată hash-urile în formulare.
    return {
      columns: fromServer.columns.map((col) =>
        col.name === 'password_hash' || col.name === 'token_hash' ? { ...col, editable: false } : col,
      ),
    }
  }
  return FALLBACK_SCHEMA[table]
}

export function hasSoftDelete(schema: TableSchema): boolean {
  return schema.columns.some((col) => col.name === 'deleted_at')
}
