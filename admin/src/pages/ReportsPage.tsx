import { ActionIcon, Button, Menu, Text, Tooltip } from '@mantine/core'
import { IconCheck, IconExternalLink, IconX } from '@tabler/icons-react'
import { Link } from 'react-router-dom'
import { dismissReport, resolveReport } from '../api/admin'
import type { Row } from '../api/types'
import { TableManager } from '../components/TableManager'
import { routeFor } from '../lib/routes'

export function ReportsPage() {
  return (
    <TableManager
      table="reports"
      description="Raportări trimise de utilizatori. Rezolvă (după ce ai acționat asupra anunțului) sau respinge."
      columns={['id', 'listing_id', 'reporter_id', 'reason', 'details', 'status', 'resolved_by', 'created_at']}
      filterColumns={['status', 'reason']}
      canCreate={false}
      inlineActions={(row: Row, ctx) =>
        row.status === 'open' ? (
          <>
            <Tooltip label="Rezolvă">
              <ActionIcon variant="light" color="green" aria-label="Rezolvă" onClick={() => void ctx.run(() => resolveReport(row.id), 'Raport rezolvat.')}>
                <IconCheck size={18} />
              </ActionIcon>
            </Tooltip>
            <Tooltip label="Respinge">
              <ActionIcon variant="light" color="gray" aria-label="Respinge" onClick={() => void ctx.run(() => dismissReport(row.id), 'Raport respins.')}>
                <IconX size={18} />
              </ActionIcon>
            </Tooltip>
          </>
        ) : null
      }
      rowActions={(row) =>
        row.listing_id ? (
          <Menu.Item leftSection={<IconExternalLink size={16} />} component={Link} to={routeFor('listings', String(row.listing_id))}>
            Deschide anunțul
          </Menu.Item>
        ) : null
      }
      viewActions={(row, ctx) => (
        <>
          {row.status === 'open' && (
            <>
              <Button size="xs" color="green" leftSection={<IconCheck size={14} />} onClick={() => void ctx.run(() => resolveReport(row.id), 'Raport rezolvat.')}>
                Rezolvă
              </Button>
              <Button size="xs" variant="default" leftSection={<IconX size={14} />} onClick={() => void ctx.run(() => dismissReport(row.id), 'Raport respins.')}>
                Respinge
              </Button>
            </>
          )}
          {Boolean(row.listing_id) && (
            <Button size="xs" variant="light" component={Link} to={routeFor('listings', String(row.listing_id))} leftSection={<IconExternalLink size={14} />}>
              Vezi anunțul
            </Button>
          )}
        </>
      )}
      viewExtra={(row) =>
        row.status !== 'open' ? (
          <Text size="xs" c="dimmed">
            Raportul a fost închis. Pentru a-l redeschide, editează câmpul Status.
          </Text>
        ) : null
      }
    />
  )
}
