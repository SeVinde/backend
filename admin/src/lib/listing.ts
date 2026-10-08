import type { Row } from '../api/types'

/** URL-ul copertei dacă rândul îl conține deja (cover_url / image_url / images[0]). */
export function embeddedCover(row: Row): string | undefined {
  const imgs = row.images as { url?: string }[] | undefined
  return (row.cover_url as string) || (row.image_url as string) || imgs?.[0]?.url || undefined
}

/** Statusurile din care `POST /admin/listings/:id/approve` (re)activează anunțul. */
const APPROVABLE = new Set(['pending', 'removed', 'expired', 'draft'])

/** Eticheta acțiunii „approve” sau `null` dacă nu se aplică (anunț activ/vândut/rezervat sau șters). */
export function approveLabel(row: Row): string | null {
  if (row.deleted_at) return null
  const status = String(row.status ?? '')
  if (!APPROVABLE.has(status)) return null
  return status === 'pending' ? 'Aprobă' : 'Reactivează'
}
