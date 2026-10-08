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

export const MONEY_COLS = new Set(['price', 'amount', 'min_price', 'max_price', 'price_at_save'])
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
  pages: 'Pagini',
  refresh_tokens: 'Refresh tokens',
  password_resets: 'Resetări parolă',
}

const TABLE_NAMES = Object.keys(TABLE_LABELS) as AdminTable[]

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
  pages: 'pagină',
  refresh_tokens: 'refresh token',
  password_resets: 'resetare parolă',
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
  used_at: 'Folosit la',
  price_at_save: 'Preț la salvare',
  listings_count: 'Anunțuri',
  cover_url: 'Copertă',
  cover: 'Copertă',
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
  is_published: 'Publicată',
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

// ---------- Schema serverului (`GET /admin/schema`) ----------

/** Schema goală, folosită cât timp `/admin/schema` se încarcă (sau a eșuat). */
export const EMPTY_SCHEMA: TableSchema = { columns: [] }

/**
 * Schema unei tabele așa cum o descrie serverul. Nu există o schemă de rezervă locală:
 * backend-ul este sursa de adevăr (coloane, tipuri, enumuri, relații, acțiuni).
 */
export function resolveTableSchema(table: AdminTable, server?: SchemaResponse | null): TableSchema {
  const fromServer = server?.tables?.[table]
  if (!fromServer?.columns?.length) return EMPTY_SCHEMA
  // Nu expunem niciodată hash-urile în formulare.
  return {
    ...fromServer,
    columns: fromServer.columns.map((col) => (col.name.endsWith('_hash') ? { ...col, editable: false } : col)),
  }
}

export function hasSoftDelete(schema: TableSchema): boolean {
  return schema.soft_delete ?? schema.columns.some((col) => col.name === 'deleted_at')
}

/** Coloanele afișabile (fără câmpurile virtuale write-only precum `password`). */
export function readableColumns(schema: TableSchema): SchemaColumn[] {
  return schema.columns.filter((c) => !c.write_only)
}

/** Tabela țintă a unei coloane relaționale (din schemă, cu fallback pe convenția de nume). */
export function relationTable(col: Pick<SchemaColumn, 'name' | 'relation'>): AdminTable | undefined {
  const t = col.relation?.table
  if (t && (TABLE_NAMES as readonly string[]).includes(t)) return t as AdminTable
  return RELATIONS[col.name]
}

/** Eticheta coloanei: cea din schema serverului, altfel dicționarul local. */
export function schemaColumnLabel(col: Pick<SchemaColumn, 'name' | 'label'>): string {
  return col.label && col.label !== col.name ? col.label : columnLabel(col.name)
}

/** Acțiunile declarate de server pentru tabelă (ex. `ban`, `restore`). */
export function hasAction(schema: TableSchema, name: string): boolean {
  return Boolean(schema.actions?.some((a) => a.name === name))
}
