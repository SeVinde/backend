import { Button, Drawer, Group, ScrollArea, Skeleton, Stack, Table, Text } from '@mantine/core'
import { IconArrowBackUp, IconEdit, IconTrash } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { getRow, type AdminTable } from '../api/admin'
import type { Row, TableSchema } from '../api/types'
import { readableColumns, schemaColumnLabel, TABLE_SINGULAR } from '../lib/schema'
import { CellValue } from './CellValue'
import { ErrorState } from './States'

interface RecordDrawerProps {
  table: AdminTable
  schema: TableSchema
  id: number | null
  onClose: () => void
  onEdit?: (row: Row) => void
  onDelete?: (row: Row) => void
  /** Restaurează un rând soft-șters (afișat în locul butonului „Șterge”). */
  onRestore?: (row: Row) => void
  /** Conținut suplimentar sub detalii (ex. mesajele conversației). */
  extra?: (row: Row) => ReactNode
  actions?: (row: Row) => ReactNode
  /** Coloane omise din tabelul de detalii (ex. conținutul afișat separat ca previzualizare). */
  hiddenFields?: string[]
  size?: string
}

export function RecordDrawer({ table, schema, id, onClose, onEdit, onDelete, onRestore, extra, actions, hiddenFields, size = 'lg' }: RecordDrawerProps) {
  const q = useQuery({
    queryKey: ['admin', table, 'row', id],
    queryFn: () => getRow(table, id!),
    enabled: id !== null,
  })
  const row = q.data
  // Coloane din schemă + eventuale câmpuri primite în plus de la server (scalare).
  const columns = readableColumns(schema).filter((c) => !hiddenFields?.includes(c.name))
  const known = new Set(schema.columns.map((c) => c.name))
  // Câmpurile derivate (`user_name`, `listing_title`…) sunt deja afișate lângă relație.
  const displayKeys = new Set(schema.columns.map((c) => c.relation?.display_key).filter(Boolean))
  const extraCols = row
    ? Object.keys(row)
        .filter((k) => !known.has(k) && !displayKeys.has(k) && (row[k] === null || typeof row[k] !== 'object'))
        .map((name) => ({ name, type: 'string', editable: false }))
    : []

  return (
    <Drawer
      opened={id !== null}
      onClose={onClose}
      position="right"
      size={size}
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
            {Boolean(row.deleted_at) && onRestore && (
              <Button size="xs" color="teal" variant="light" leftSection={<IconArrowBackUp size={14} />} onClick={() => onRestore(row)}>
                Restaurează
              </Button>
            )}
            {onDelete && !row.deleted_at && (
              <Button size="xs" color="red" variant="light" leftSection={<IconTrash size={14} />} onClick={() => onDelete(row)}>
                Șterge
              </Button>
            )}
          </Group>
          <Table withRowBorders verticalSpacing={8} layout="fixed">
            <Table.Tbody>
              {[...columns, ...extraCols].map((col) => (
                <Table.Tr key={col.name}>
                  <Table.Td w={170}>
                    <Text size="sm" c="dimmed">
                      {schemaColumnLabel(col)}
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
