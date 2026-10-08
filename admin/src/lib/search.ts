import type { AdminTable } from '../api/admin'
import { routeFor, tablePath } from './routes'

export interface SearchOption {
  value: string
  label: string
  to: string
}

/** Opțiunile de salt pentru textul introdus (ID numeric, referință SV-…, email sau text liber). */
export function searchOptions(raw: string): SearchOption[] {
  const text = raw.trim()
  if (!text) return []
  const id = text.replace(/^#/, '')
  if (/^\d+$/.test(id)) {
    const targets: [AdminTable, string][] = [
      ['listings', 'Anunț'],
      ['users', 'Utilizator'],
      ['conversations', 'Conversație'],
      ['reports', 'Raport'],
      ['offers', 'Ofertă'],
    ]
    return targets.map(([table, label]) => ({ value: `${table}:${id}`, label: `${label} #${id}`, to: routeFor(table, id) }))
  }
  const enc = encodeURIComponent(text)
  if (/^sv-/i.test(text)) return [{ value: 'ref', label: `Anunț cu referința ${text.toUpperCase()}`, to: `${tablePath('listings')}?q=${encodeURIComponent(text.toUpperCase())}` }]
  if (text.includes('@')) return [{ value: 'email', label: `Utilizator cu emailul „${text}”`, to: `${tablePath('users')}?q=${enc}` }]
  return [
    { value: 'listings', label: `Caută „${text}” în anunțuri`, to: `${tablePath('listings')}?q=${enc}` },
    { value: 'users', label: `Caută „${text}” în utilizatori`, to: `${tablePath('users')}?q=${enc}` },
  ]
}
