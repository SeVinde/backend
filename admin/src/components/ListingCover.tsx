import { useQuery } from '@tanstack/react-query'
import { listRows } from '../api/admin'
import type { Row } from '../api/types'
import { embeddedCover } from '../lib/listing'
import { Thumb } from './CellValue'

/**
 * Thumbnail-ul copertei. Rândurile admin au `cover_url` (URL absolut sau null); doar dacă câmpul
 * lipsește cu totul (ex. alt endpoint) prima imagine se încarcă din `listing_images`.
 */
export function ListingCover({ row, size = 44 }: { row: Row; size?: number }) {
  const embedded = embeddedCover(row)
  const q = useQuery({
    queryKey: ['admin', 'listing_images', 'cover', row.id],
    queryFn: () => listRows('listing_images', { listing_id: row.id, sort: 'sort_order', order: 'asc', per_page: 1 }),
    enabled: !embedded && !('cover_url' in row),
    staleTime: 5 * 60_000,
  })
  const url = embedded ?? (q.data?.items[0]?.url as string | undefined)
  return <Thumb url={url} size={size} />
}
