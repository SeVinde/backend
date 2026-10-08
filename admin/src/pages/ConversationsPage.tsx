import { Menu } from '@mantine/core'
import { IconMessage } from '@tabler/icons-react'
import { Link } from 'react-router-dom'
import { ConversationMessages } from '../components/ConversationMessages'
import { TableManager } from '../components/TableManager'

export function ConversationsPage() {
  return (
    <TableManager
      table="conversations"
      description="Conversațiile dintre cumpărători și vânzători. Deschide un rând pentru a vedea mesajele."
      columns={['id', 'listing_id', 'buyer_id', 'seller_id', 'status', 'last_message_preview', 'buyer_unread', 'seller_unread', 'last_message_at']}
      filterColumns={['status']}
      defaultSort={{ sort: 'last_message_at', order: 'desc' }}
      canCreate={false}
      rowActions={(row) => (
        <Menu.Item leftSection={<IconMessage size={16} />} component={Link} to={`/messages?conversation_id=${row.id}`}>
          Mesajele în tabel
        </Menu.Item>
      )}
      viewExtra={(row) => <ConversationMessages conversation={row} />}
    />
  )
}
