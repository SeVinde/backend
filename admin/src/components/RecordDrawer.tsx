import { Button, Drawer, Group, ScrollArea, Skeleton, Stack, Table, Text } from '@mantine/core'
import { IconEdit, IconTrash } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { getRow, type AdminTable } from '../api/admin'
import type { Row, TableSchema } from '../api/types'
import { columnLabel, TABLE_SINGULAR } from '../lib/schema'
import { CellValue } from './CellValue'
import { ErrorState } from './States'

interface RecordDrawerProps {
  table: AdminTable
  schema: TableSchema
  id: number | null
  onClose: () => void
  onEdit?: (row: Row) => void
  onDelete?: (row: Row) => void
  /** Conținut suplimentar sub detalii (ex. mesajele conversației). */
  extra?: (row: Row) => ReactNode
  actions?: (row: Row) => ReactNode
}

export function RecordDrawer({ table, schema, id, onClose, onEdit, onDelete, extra, actions }: RecordDrawerProps) {
  const q = useQuery({
    queryKey: ['admin', table, 'row', id],
    queryFn: () => getRow(table, id!),
    enabled: id !== null,
  })
  const row = q.data
  // Coloane din schemă + eventuale câmpuri primite în plus de la server (scalare).
  const known = new Set(schema.columns.map((c) => c.name))
  const extraCols = row
    ? Object.keys(row)
        .filter((k) => !known.has(k) && (row[k] === null || typeof row[k] !== 'object'))
        .map((name) => ({ name, type: 'string', editable: false }))
    : []

  return (
    <Drawer
      opened={id !== null}
      onClose={onClose}
      position="right"
      size="lg"
      title={
        <Text fw={700} fz="lg">
          Detalii {TABLE_SINGULAR[table]} <Text span className="mono" c="dimmed">#{id}</Text>
        </Text>
      }
      scrollAreaComponent={ScrollArea.Autosize}
    >
      {q.isLoading && (
        <Stack>
          {Array.from({ length: 8 }).map((_, i) => (
            <Skeleton key={i} height={18} />
          ))}
        </Stack>
      )}
      {q.isError && <ErrorState error={q.error} onRetry={() => q.refetch()} />}
      {row && (
        <Stack gap="lg">
          <Group gap="xs">
            {onEdit && (
              <Button size="xs" leftSection={<IconEdit size={14} />} onClick={() => onEdit(row)}>
                Editează
              </Button>
            )}
            {actions?.(row)}
            {onDelete && (
              <Button size="xs" color="red" variant="light" leftSection={<IconTrash size={14} />} onClick={() => onDelete(row)}>
                Șterge
              </Button>
            )}
          </Group>
          <Table withRowBorders verticalSpacing={8} layout="fixed">
            <Table.Tbody>
              {[...schema.columns, ...extraCols].map((col) => (
                <Table.Tr key={col.name}>
                  <Table.Td w={170}>
                    <Text size="sm" c="dimmed">
                      {columnLabel(col.name)}
                    </Text>
                  </Table.Td>
                  <Table.Td>
                    <CellValue column={col} row={row} full />
                  </Table.Td>
                </Table.Tr>
              ))}
            </Table.Tbody>
          </Table>
          {extra?.(row)}
        </Stack>
      )}
    </Drawer>
  )
}
