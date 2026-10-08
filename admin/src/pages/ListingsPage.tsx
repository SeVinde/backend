import { ActionIcon, Badge, Group, Menu, Select, Stack, Text, Tooltip } from '@mantine/core'
import { IconCheck, IconEye, IconRocket, IconX } from '@tabler/icons-react'
import { useSearchParams } from 'react-router-dom'
import { approveListing, promoteListing, removeListing } from '../api/admin'
import type { Row } from '../api/types'
import { EnumBadge } from '../components/CellValue'
import { ListingCover } from '../components/ListingCover'
import { ListingPreviewDrawer } from '../components/ListingPreviewDrawer'
import { TableManager, type RowActionContext } from '../components/TableManager'
import { formatPrice } from '../lib/format'
import { approveLabel } from '../lib/listing'
import { categoryOptions, useAllCategories } from '../lib/hooks'

function s(v: unknown) {
  return v === null || v === undefined ? '' : String(v)
}

function CategoryFilter() {
  const [params, setParams] = useSearchParams()
  const cats = useAllCategories()
  return (
    <Select
      aria-label="Filtru categorie"
      placeholder="Toate categoriile"
      data={categoryOptions(cats.data)}
      value={params.get('category_id')}
      onChange={(v) =>
        setParams(
          (prev) => {
            const next = new URLSearchParams(prev)
            if (v) next.set('category_id', v)
            else next.delete('category_id')
            next.delete('page')
            return next
          },
          { replace: true },
        )
      }
      searchable
      clearable
      w={240}
      nothingFoundMessage="Nicio categorie"
    />
  )
}

function ListingMenuActions({ row, ctx }: { row: Row; ctx: RowActionContext }) {
  return (
    <>
      <Menu.Item leftSection={<IconEye size={16} />} onClick={() => ctx.openView(row)}>
        Previzualizare
      </Menu.Item>
      {approveLabel(row) && (
        <Menu.Item leftSection={<IconCheck size={16} />} color="green" onClick={() => void ctx.run(() => approveListing(row.id), 'Anunț activat.')}>
          {approveLabel(row)}
        </Menu.Item>
      )}
      {!row.deleted_at && row.status !== 'removed' && (
        <Menu.Item leftSection={<IconX size={16} />} color="orange" onClick={() => void ctx.run(() => removeListing(row.id), 'Anunț eliminat.')}>
          Elimină
        </Menu.Item>
      )}
      <Menu.Item
        disabled={Boolean(row.deleted_at)}
        leftSection={<IconRocket size={16} />}
        onClick={() => void ctx.run(() => promoteListing(row.id), row.is_promoted ? 'Promovare oprită.' : 'Anunț promovat.')}
      >
        {row.is_promoted ? 'Oprește promovarea' : 'Promovează'}
      </Menu.Item>
    </>
  )
}

export function ListingsPage() {
  return (
    <TableManager
      table="listings"
      description="Moderează anunțurile: aprobă, elimină sau promovează. Click pe un rând pentru previzualizare."
      columns={['cover', 'id', 'title', 'price', 'status', 'category_id', 'user_id', 'city', 'views_count', 'created_at']}
      filterColumns={['status', 'condition', 'is_promoted']}
      defaultSort={{ sort: 'created_at', order: 'desc' }}
      headerActions={<CategoryFilter />}
      renderers={{
        cover: (row) => <ListingCover row={row} />,
        title: (row) => (
          <Stack gap={0} miw={220} maw={340}>
            <Group gap={6} wrap="nowrap">
              <Text size="sm" fw={600} lineClamp={1}>
                {s(row.title)}
              </Text>
              {Boolean(row.is_promoted) && (
                <Tooltip label="Promovat">
                  <Badge size="xs" color="grape" variant="filled" circle>
                    <IconRocket size={10} />
                  </Badge>
                </Tooltip>
              )}
            </Group>
            <Text size="xs" c="dimmed" className="mono">
              {s(row.ref)}
            </Text>
          </Stack>
        ),
        price: (row) => (
          <Text size="sm" fw={700} className="tabular" style={{ whiteSpace: 'nowrap' }}>
            {formatPrice(row.price as number, s(row.currency))}
          </Text>
        ),
        status: (row) => <EnumBadge column="status" value={s(row.status)} />,
      }}
      inlineActions={(row, ctx) =>
        row.status === 'pending' && !row.deleted_at ? (
          <Tooltip label="Aprobă">
            <ActionIcon variant="light" color="green" aria-label="Aprobă" onClick={() => void ctx.run(() => approveListing(row.id), 'Anunț aprobat.')}>
              <IconCheck size={18} />
            </ActionIcon>
          </Tooltip>
        ) : (
          null
        )
      }
      rowActions={(row, ctx) => <ListingMenuActions row={row} ctx={ctx} />}
      renderView={({ id, close, ctx }) => <ListingPreviewDrawer id={id} onClose={close} ctx={ctx} />}
    />
  )
}
