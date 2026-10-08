import type { Row } from '../api/types'

/** URL-ul copertei dacă rândul îl conține deja (cover_url / image_url / images[0]). */
export function embeddedCover(row: Row): string | undefined {
  const imgs = row.images as { url?: string }[] | undefined
  return (row.cover_url as string) || (row.image_url as string) || imgs?.[0]?.url || undefined
}
