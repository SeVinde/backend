import { ActionIcon, Badge, Group, Menu, Select, Stack, Text, Tooltip } from '@mantine/core'
import { IconCheck, IconEye, IconRocket, IconX } from '@tabler/icons-react'
import { useMemo } from 'react'
import { useSearchParams } from 'react-router-dom'
import { approveListing, promoteListing, removeListing } from '../api/admin'
import type { Row } from '../api/types'
import { EnumBadge } from '../components/CellValue'
import { ListingCover } from '../components/ListingCover'
import { ListingPreviewDrawer } from '../components/ListingPreviewDrawer'
import { TableManager, type RowActionContext } from '../components/TableManager'
import { formatPrice } from '../lib/format'
import { approveLabel } from '../lib/listing'
import { categoryTreeOptions } from '../lib/categories'
import { useAllCategories } from '../lib/hooks'

function s(v: unknown) {
  return v === null || v === undefined ? '' : String(v)
}

/** Filtrul de categorie: arborele părinte › copil; o categorie părinte include subcategoriile (filtrat pe server). */
function CategoryFilter() {
  const [params, setParams] = useSearchParams()
  const cats = useAllCategories()
  const options = useMemo(() => categoryTreeOptions(cats.data), [cats.data])
  const byValue = useMemo(() => new Map(options.map((o) => [o.value, o])), [options])
  return (
    <Select
      aria-label="Filtru categorie"
      placeholder="Toate categoriile"
      data={options.map((o) => ({ value: o.value, label: o.label }))}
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
      renderOption={({ option, checked }) => {
        const o = byValue.get(option.value)
        const depth = o?.depth ?? 0
        return (
          <Group gap={6} wrap="nowrap" pl={depth * 14} w="100%">
            {depth > 0 && (
              <Text span c="dimmed" size="sm">
                ↳
              </Text>
            )}
            <Text size="sm" fw={depth === 0 ? 600 : 400} style={{ flex: 1 }}>
              {o?.name ?? option.label}
            </Text>
            {o && o.childCount > 0 && (
              <Text span size="xs" c="dimmed">
                + subcategorii
              </Text>
            )}
            {checked && <IconCheck size={14} />}
          </Group>
        )
      }}
      searchable
      clearable
      w={280}
      maxDropdownHeight={360}
      nothingFoundMessage="Nicio categorie"
      comboboxProps={{ withinPortal: true }}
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
      toolbarFilters={<CategoryFilter />}
      toolbarFilterKeys={['category_id']}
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
