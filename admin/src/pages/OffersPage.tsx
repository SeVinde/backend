import { Text } from '@mantine/core'
import type { Row } from '../api/types'
import { EnumBadge } from '../components/CellValue'
import { TableManager } from '../components/TableManager'
import { formatDateTime, formatPrice } from '../lib/format'

export function OffersPage() {
  return (
    <TableManager
      table="offers"
      description="Ofertele de preț trimise în conversații."
      columns={['id', 'listing_id', 'conversation_id', 'from_user_id', 'to_user_id', 'amount', 'status', 'expires_at', 'created_at']}
      filterColumns={['status']}
      renderers={{
        amount: (row: Row) => (
          <Text size="sm" fw={700} className="tabular" style={{ whiteSpace: 'nowrap' }}>
            {formatPrice(row.amount as number, row.currency as string)}
          </Text>
        ),
        status: (row: Row) => <EnumBadge column="status" value={String(row.status ?? '')} />,
        expires_at: (row: Row) => {
          const expired = row.expires_at && new Date(String(row.expires_at)).getTime() < Date.now()
          return (
            <Text size="sm" c={expired && row.status === 'pending' ? 'red' : undefined} className="tabular" style={{ whiteSpace: 'nowrap' }}>
              {formatDateTime(row.expires_at as string)}
            </Text>
          )
        },
      }}
    />
  )
}
