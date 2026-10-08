import type { AdminTable } from '../api/admin'

/** Calea paginii unei tabele (ex. `listing_images` → `/listing-images`). */
export function tablePath(table: AdminTable): string {
  return `/${table.replace(/_/g, '-')}`
}

/** Link către detaliile unui rând (deschide drawer-ul „Vezi”). */
export function routeFor(table: AdminTable, id: number | string): string {
  return `${tablePath(table)}?view=${id}`
}
