/** Limitele rutei de upload (identice cu ruta publică): jpg/png/webp, 8 MB, max 10 pe anunț. */
export const MAX_LISTING_IMAGES = 10
export const MAX_IMAGE_BYTES = 8 * 1024 * 1024
export const IMAGE_TYPES = ['image/jpeg', 'image/png', 'image/webp']

export interface PhotoItem {
  id: number
  url: string
  sort_order?: number
  width?: number
  height?: number
}

/** Ordinea nouă a id-urilor după mutarea pozei `index` cu `direction` poziții (null dacă nu se poate). */
export function movePhoto(ids: number[], index: number, direction: -1 | 1): number[] | null {
  const target = index + direction
  if (index < 0 || index >= ids.length || target < 0 || target >= ids.length) return null
  const next = [...ids]
  ;[next[index], next[target]] = [next[target], next[index]]
  return next
}
