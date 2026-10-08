import {
  ActionIcon,
  Badge,
  Button,
  Card,
  Checkbox,
  CloseButton,
  Group,
  Menu,
  Modal,
  Pagination,
  SegmentedControl,
  Select,
  Stack,
  Table,
  Text,
  TextInput,
  Tooltip,
} from '@mantine/core'
import { useDebouncedCallback } from '@mantine/hooks'
import { modals } from '@mantine/modals'
import {
  IconArrowBackUp,
  IconArrowDown,
  IconArrowUp,
  IconColumns3,
  IconDots,
  IconEdit,
  IconEye,
  IconPlus,
  IconRefresh,
  IconSearch,
  IconSelector,
  IconTrash,
  IconTrashX,
} from '@tabler/icons-react'
import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { useMemo, useState, type ReactNode } from 'react'
import { useSearchParams } from 'react-router-dom'
import { createRow, deleteRow, listRows, restoreRow, updateRow, type AdminTable } from '../api/admin'
import type { ListParams, Row, SchemaColumn } from '../api/types'
import { defaultColumns } from '../lib/columns'
import { formatNumber } from '../lib/format'
import { useTableSchema } from '../lib/hooks'
import {
  columnLabel,
  enumLabel,
  fieldKind,
  hasAction,
  hasSoftDelete,
  readableColumns,
  relationTable,
  schemaColumnLabel,
  TABLE_LABELS,
  TABLE_SINGULAR,
} from '../lib/schema'
import { useAdminAction } from '../lib/useAdminAction'
import { CellValue } from './CellValue'
import { PageHeader } from './PageHeader'
import { RecordDrawer } from './RecordDrawer'
import { RecordForm } from './RecordForm'
import { EmptyState, ErrorState, TableSkeleton } from './States'

export interface RowActionContext {
  refresh: () => void
  openEdit: (row: Row) => void
  openView: (row: Row) => void
  confirmDelete: (row: Row, hard?: boolean) => void
  /** Anulează soft delete (`POST /admin/<t>/:id/restore`). */
  restore: (row: Row) => void
  run: ReturnType<typeof useAdminAction>
}

export interface TableManagerProps {
  table: AdminTable
  title?: string
  description?: ReactNode
  /** Coloanele afișate implicit (ordinea contează). */
  columns?: string[]
  /** Randări personalizate pe coloană. */
  renderers?: Record<string, (row: Row) => ReactNode>
  /** Elemente `Menu.Item` suplimentare în meniul rândului. */
  rowActions?: (row: Row, ctx: RowActionContext) => ReactNode
  /** Butoane rapide afișate înaintea meniului. */
  inlineActions?: (row: Row, ctx: RowActionContext) => ReactNode
  /** Înlocuiește drawer-ul implicit „Vezi”. */
  renderView?: (args: { id: number; close: () => void; ctx: RowActionContext }) => ReactNode
  /** Conținut/acțiuni suplimentare în drawer-ul implicit. */
  viewExtra?: (row: Row, ctx: RowActionContext) => ReactNode
  viewActions?: (row: Row, ctx: RowActionContext) => ReactNode
  /** Coloane omise din tabelul drawer-ului implicit. */
  viewHiddenFields?: string[]
  viewSize?: string
  /** Filtre suplimentare în bara de unelte (ex. arborele de categorii). */
  toolbarFilters?: ReactNode
  /** Parametrii URL gestionați de `toolbarFilters` (nu mai apar ca etichete de filtru). */
  toolbarFilterKeys?: string[]
  /** Coloane cu filtre select (implicit: enum + bool). */
  filterColumns?: string[]
  canCreate?: boolean
  canEdit?: boolean
  canDelete?: boolean
  createDefaults?: Record<string, unknown>
  headerActions?: ReactNode
  defaultSort?: { sort: string; order: 'asc' | 'desc' }
  hideHeader?: boolean
}

const RESERVED = new Set(['page', 'per_page', 'q', 'sort', 'order', 'include_deleted', 'only_deleted', 'view'])
function loadColumns(table: AdminTable): string[] | null {
  try {
    const raw = localStorage.getItem(`sv-admin-cols-${table}`)
    return raw ? (JSON.parse(raw) as string[]) : null
  } catch {
    return null
  }
}

function saveColumns(table: AdminTable, cols: string[] | null) {
  try {
    if (cols) localStorage.setItem(`sv-admin-cols-${table}`, JSON.stringify(cols))
    else localStorage.removeItem(`sv-admin-cols-${table}`)
  } catch {
    /* ignore */
  }
}

function isSortable(col: SchemaColumn) {
  if (col.write_only) return false
  if (col.sortable !== undefined) return col.sortable
  const k = fieldKind(col)
  return k !== 'json' && k !== 'text'
}

type DeletedMode = 'active' | 'include' | 'only'

export function TableManager(props: TableManagerProps) {
  const {
    table,
    title = TABLE_LABELS[table],
    description,
    renderers,
    rowActions,
    inlineActions,
    renderView,
    viewExtra,
    viewActions,
    viewHiddenFields,
    viewSize,
    toolbarFilters,
    toolbarFilterKeys,
    canCreate = true,
    canEdit = true,
    canDelete = true,
    createDefaults,
    headerActions,
    defaultSort = { sort: 'id', order: 'desc' as const },
    hideHeader,
  } = props
  const { schema, isLoading: schemaLoading, error: schemaError, refetch: refetchSchema } = useTableSchema(table)
  const [params, setParams] = useSearchParams()
  const run = useAdminAction()
  const softDelete = hasSoftDelete(schema)
  const canRestore = softDelete && hasAction(schema, 'restore')
  const readable = useMemo(() => readableColumns(schema), [schema])
  const columnNames = useMemo(() => new Set(readable.map((c) => c.name)), [readable])

  // ---- Stare din URL ----
  const page = Math.max(1, Number(params.get('page')) || 1)
  const perPage = Number(params.get('per_page')) || 20
  const q = params.get('q') ?? ''
  const sort = params.get('sort') ?? defaultSort.sort
  const order = (params.get('order') as 'asc' | 'desc' | null) ?? defaultSort.order
  const deletedMode: DeletedMode =
    params.get('only_deleted') === '1' ? 'only' : params.get('include_deleted') === '1' ? 'include' : 'active'
  const viewParam = params.get('view')
  const viewId = viewParam && /^\d+$/.test(viewParam) ? Number(viewParam) : null

  const filters = useMemo(() => {
    const out: Record<string, string> = {}
    params.forEach((value, key) => {
      if (!RESERVED.has(key) && columnNames.has(key) && value !== '') out[key] = value
    })
    return out
  }, [params, columnNames])

  const updateParams = (patch: Record<string, string | null>, resetPage = true) => {
    setParams(
      (prev) => {
        const next = new URLSearchParams(prev)
        for (const [k, v] of Object.entries(patch)) {
          if (v === null || v === '') next.delete(k)
          else next.set(k, v)
        }
        if (resetPage && !('page' in patch)) next.delete('page')
        return next
      },
      { replace: true },
    )
  }

  // ---- Căutare cu debounce ----
  const [search, setSearch] = useState(q)
  const [prevQ, setPrevQ] = useState(q)
  if (q !== prevQ) {
    // `q` schimbat din exterior (ex. căutarea globală) → sincronizăm câmpul.
    setPrevQ(q)
    setSearch(q)
  }
  const pushSearch = useDebouncedCallback((value: string) => updateParams({ q: value.trim() || null }), 350)

  // ---- Coloane vizibile ----
  const [customCols, setCustomCols] = useState<string[] | null>(() => loadColumns(table))
  const baseCols = props.columns ?? defaultColumns(schema)
  const visibleCols = (customCols ?? baseCols).filter((n) => columnNames.has(n) || renderers?.[n])
  const colDefs: SchemaColumn[] = visibleCols.map(
    (n) => readable.find((c) => c.name === n) ?? { name: n, type: 'string', editable: false },
  )
  const toggleColumn = (name: string) => {
    const current = customCols ?? baseCols
    const next = current.includes(name) ? current.filter((c) => c !== name) : [...current, name]
    const ordered = readable.map((c) => c.name).filter((c) => next.includes(c))
    const extras = next.filter((c) => !columnNames.has(c))
    setCustomCols([...extras, ...ordered])
    saveColumns(table, [...extras, ...ordered])
  }
  const resetColumns = () => {
    setCustomCols(null)
    saveColumns(table, null)
  }

  // ---- Date ----
  const listParams: ListParams = {
    page,
    per_page: perPage,
    q: q || undefined,
    sort,
    order,
    include_deleted: softDelete && deletedMode === 'include' ? true : undefined,
    only_deleted: softDelete && deletedMode === 'only' ? true : undefined,
    ...filters,
  }
  const query = useQuery({
    queryKey: ['admin', table, 'list', listParams],
    queryFn: () => listRows(table, listParams),
    placeholderData: keepPreviousData,
    enabled: !schemaLoading && !schemaError,
  })
  const rows = query.data?.items ?? []
  const total = query.data?.total ?? 0
  const totalPages = Math.max(1, Math.ceil(total / perPage))

  // ---- Modale ----
  const [editing, setEditingState] = useState<Row | 'new' | null>(null)
  const [editOpen, setEditOpen] = useState(false)
  const [editSeq, setEditSeq] = useState(0)
  // Păstrăm ținta după închidere ca titlul să nu „clipească” în animația de ieșire.
  const setEditing = (target: Row | 'new' | null) => {
    if (target !== null) {
      setEditingState(target)
      setEditSeq((n) => n + 1)
    }
    setEditOpen(target !== null)
  }
  const openView = (row: Row) => updateParams({ view: String(row.id) }, false)
  const closeView = () => updateParams({ view: null }, false)
  const confirmDelete = (row: Row, hard: boolean) => {
    const label = TABLE_SINGULAR[table]
    const permanent = hard || !softDelete
    modals.openConfirmModal({
      title: permanent ? `Ștergi definitiv ${label} #${row.id}?` : `Ștergi ${label} #${row.id}?`,
      children: (
        <Text size="sm">
          {permanent
            ? 'Înregistrarea va fi eliminată definitiv din baza de date. Acțiunea nu poate fi anulată.'
            : 'Înregistrarea va fi marcată ca ștearsă (soft delete) și poate fi vizualizată cu „Include șterse”.'}
        </Text>
      ),
      labels: { confirm: permanent ? 'Șterge definitiv' : 'Șterge', cancel: 'Anulează' },
      confirmProps: { color: 'red' },
      onConfirm: async () => {
        let result: Awaited<ReturnType<typeof deleteRow>> | undefined
        const ok = await run(
          async () => {
            result = await deleteRow(table, row.id, hard)
          },
          () => (result?.hard ?? permanent ? 'Înregistrare ștearsă definitiv.' : 'Înregistrare ștearsă (poate fi restaurată).'),
        )
        if (ok && viewId === row.id && (result?.hard ?? permanent)) closeView()
      },
    })
  }
  const restore = (row: Row) => void run(() => restoreRow(table, row.id), 'Înregistrare restaurată.')

  const ctx: RowActionContext = {
    refresh: () => void query.refetch(),
    openEdit: (row) => setEditing(row),
    openView,
    confirmDelete: (row, hard = false) => confirmDelete(row, hard),
    restore,
    run,
  }

  const handleSave = async (payload: Record<string, unknown>) => {
    if (editing === 'new') await createRow(table, payload)
    else if (editing) await updateRow(table, editing.id, payload)
    const created = editing === 'new'
    setEditing(null)
    await run(async () => undefined, created ? 'Înregistrare adăugată.' : 'Modificări salvate.')
  }

  const filterCols =
    props.filterColumns ??
    readable
      .filter((c) => {
        const k = fieldKind(c)
        return (k === 'enum' || k === 'bool') && c.name !== 'id' && c.filterable !== false
      })
      .map((c) => c.name)
      .slice(0, 4)
  const extraFilters = Object.entries(filters).filter(([k]) => !filterCols.includes(k) && !toolbarFilterKeys?.includes(k))
  const hasActiveFilters = Boolean(q) || Object.keys(filters).length > 0 || deletedMode !== 'active'
  const labelOf = (name: string) => {
    const col = schema.columns.find((c) => c.name === name)
    return col ? schemaColumnLabel(col) : columnLabel(name)
  }

  const sortIcon = (name: string) => {
    if (sort !== name) return <IconSelector size={13} opacity={0.5} />
    return order === 'asc' ? <IconArrowUp size={13} /> : <IconArrowDown size={13} />
  }
  const toggleSort = (name: string) => {
    if (sort === name) updateParams({ sort: name, order: order === 'asc' ? 'desc' : 'asc' })
    else updateParams({ sort: name, order: 'asc' })
  }

  const from = total === 0 ? 0 : (page - 1) * perPage + 1
  const to = Math.min(total, page * perPage)

  return (
    <>
      {!hideHeader && (
        <PageHeader
          title={title}
          description={description}
          actions={
            <>
              {headerActions}
              {canCreate && (
                <Button leftSection={<IconPlus size={16} />} onClick={() => setEditing('new')}>
                  Adaugă
                </Button>
              )}
            </>
          }
        />
      )}

      <Card p={0}>
        {/* Bară de unelte */}
        <Stack gap="xs" p="md" pb="sm">
          <Group gap="xs" wrap="wrap">
            <TextInput
              aria-label="Caută"
              placeholder="Caută…"
              leftSection={<IconSearch size={16} />}
              value={search}
              onChange={(e) => {
                setSearch(e.currentTarget.value)
                pushSearch(e.currentTarget.value)
              }}
              rightSection={
                search ? (
                  <CloseButton
                    size="sm"
                    aria-label="Șterge căutarea"
                    onClick={() => {
                      setSearch('')
                      updateParams({ q: null })
                    }}
                  />
                ) : null
              }
              style={{ flex: '1 1 220px', maxWidth: 360 }}
            />
            {toolbarFilters}
            {filterCols.map((name) => {
              const col = schema.columns.find((c) => c.name === name)
              if (!col) return null
              const kind = fieldKind(col)
              const data =
                kind === 'bool'
                  ? [
                      { value: 'true', label: 'Da' },
                      { value: 'false', label: 'Nu' },
                    ]
                  : (col.enum ?? []).map((v) => ({ value: v, label: enumLabel(name, v) }))
              return (
                <Select
                  key={name}
                  aria-label={schemaColumnLabel(col)}
                  placeholder={schemaColumnLabel(col)}
                  data={data}
                  value={filters[name] ?? null}
                  onChange={(v) => updateParams({ [name]: v })}
                  clearable
                  w={170}
                  comboboxProps={{ withinPortal: true }}
                />
              )
            })}
            {hasActiveFilters && query.data && (
              <Text size="sm" c="dimmed" className="tabular" data-testid="filtered-total">
                {formatNumber(total)} {total === 1 ? 'rezultat' : 'rezultate'}
              </Text>
            )}
            <Group gap={6} ml="auto" wrap="nowrap">
              {softDelete && (
                <SegmentedControl
                  size="xs"
                  radius="xl"
                  aria-label="Înregistrări șterse"
                  value={deletedMode}
                  onChange={(v) =>
                    updateParams({ include_deleted: v === 'include' ? '1' : null, only_deleted: v === 'only' ? '1' : null })
                  }
                  data={[
                    { value: 'active', label: 'Active' },
                    { value: 'include', label: 'Include șterse' },
                    { value: 'only', label: 'Doar șterse' },
                  ]}
                  mr="xs"
                />
              )}
              <Menu shadow="md" width={240} closeOnItemClick={false} position="bottom-end">
                <Menu.Target>
                  <Tooltip label="Coloane">
                    <ActionIcon variant="default" size="lg" aria-label="Alege coloanele">
                      <IconColumns3 size={18} />
                    </ActionIcon>
                  </Tooltip>
                </Menu.Target>
                <Menu.Dropdown mah={420} style={{ overflowY: 'auto' }}>
                  <Menu.Label>Coloane vizibile</Menu.Label>
                  {readable.map((c) => (
                    <Menu.Item key={c.name} onClick={() => toggleColumn(c.name)}>
                      <Checkbox
                        size="xs"
                        readOnly
                        checked={visibleCols.includes(c.name)}
                        label={schemaColumnLabel(c)}
                        styles={{ input: { cursor: 'pointer' }, label: { cursor: 'pointer' } }}
                      />
                    </Menu.Item>
                  ))}
                  <Menu.Divider />
                  <Menu.Item onClick={resetColumns}>Resetează coloanele</Menu.Item>
                </Menu.Dropdown>
              </Menu>
              {hideHeader && canCreate && (
                <Button size="sm" leftSection={<IconPlus size={16} />} onClick={() => setEditing('new')}>
                  Adaugă
                </Button>
              )}
              <Tooltip label="Reîncarcă">
                <ActionIcon variant="default" size="lg" aria-label="Reîncarcă" onClick={() => query.refetch()} loading={query.isFetching && !query.isLoading}>
                  <IconRefresh size={18} />
                </ActionIcon>
              </Tooltip>
            </Group>
          </Group>
          {extraFilters.length > 0 && (
            <Group gap={6}>
              {extraFilters.map(([k, v]) => (
                <Badge
                  key={k}
                  variant="outline"
                  size="lg"
                  style={{ textTransform: 'none' }}
                  rightSection={<CloseButton size="xs" aria-label={`Elimină filtrul ${labelOf(k)}`} onClick={() => updateParams({ [k]: null })} />}
                >
                  {labelOf(k)}: {v === 'null' ? '(gol)' : relationTable(schema.columns.find((c) => c.name === k) ?? { name: k }) ? `#${v}` : enumLabel(k, v)}
                </Badge>
              ))}
            </Group>
          )}
        </Stack>

        {/* Tabel */}
        {schemaError ? (
          <Stack p="md">
            <ErrorState error={schemaError} onRetry={refetchSchema} />
          </Stack>
        ) : query.isError ? (
          <Stack p="md">
            <ErrorState error={query.error} onRetry={() => query.refetch()} />
          </Stack>
        ) : query.isLoading || schemaLoading ? (
          <TableSkeleton cols={Math.min(visibleCols.length + 1, 7)} />
        ) : rows.length === 0 ? (
          <EmptyState
            title={hasActiveFilters ? 'Niciun rezultat pentru filtrele alese' : 'Nicio înregistrare'}
            description={hasActiveFilters ? 'Modifică sau resetează filtrele.' : `Tabela ${TABLE_LABELS[table].toLowerCase()} este goală.`}
            action={
              hasActiveFilters ? (
                <Button
                  variant="light"
                  size="xs"
                  onClick={() => {
                    setSearch('')
                    setParams(new URLSearchParams(), { replace: true })
                  }}
                >
                  Resetează filtrele
                </Button>
              ) : canCreate ? (
                <Button size="xs" leftSection={<IconPlus size={14} />} onClick={() => setEditing('new')}>
                  Adaugă
                </Button>
              ) : null
            }
          />
        ) : (
          <Table.ScrollContainer minWidth={760}>
            <Table className="sv-table" highlightOnHover verticalSpacing="sm" horizontalSpacing="md" style={{ opacity: query.isPlaceholderData ? 0.6 : 1 }}>
              <Table.Thead>
                <Table.Tr>
                  {colDefs.map((col) => (
                    <Table.Th key={col.name}>
                      {columnNames.has(col.name) && isSortable(col) ? (
                        <button
                          type="button"
                          className="sv-sort-btn"
                          onClick={() => toggleSort(col.name)}
                          aria-label={`Sortează după ${schemaColumnLabel(col)}`}
                        >
                          {schemaColumnLabel(col)}
                          {sortIcon(col.name)}
                        </button>
                      ) : (
                        schemaColumnLabel(col)
                      )}
                    </Table.Th>
                  ))}
                  <Table.Th className="sv-actions" style={{ textAlign: 'right' }}>
                    Acțiuni
                  </Table.Th>
                </Table.Tr>
              </Table.Thead>
              <Table.Tbody>
                {rows.map((row) => (
                  <Table.Tr
                    key={row.id}
                    className={row.deleted_at ? 'sv-row-deleted' : undefined}
                    onClick={() => openView(row)}
                    style={{ cursor: 'pointer' }}
                    data-testid={`row-${row.id}`}
                  >
                    {colDefs.map((col) => (
                      <Table.Td key={col.name}>
                        {renderers?.[col.name] ? renderers[col.name](row) : <CellValue column={col} row={row} />}
                      </Table.Td>
                    ))}
                    <Table.Td className="sv-actions" onClick={(e) => e.stopPropagation()}>
                      <Group gap={4} justify="flex-end" wrap="nowrap">
                        {Boolean(row.deleted_at) && (
                          <Badge color="red" variant="light" size="sm">
                            Șters
                          </Badge>
                        )}
                        {inlineActions?.(row, ctx)}
                        <Tooltip label="Vezi">
                          <ActionIcon variant="subtle" color="gray" aria-label="Vezi" onClick={() => openView(row)}>
                            <IconEye size={18} />
                          </ActionIcon>
                        </Tooltip>
                        {canRestore && Boolean(row.deleted_at) && (
                          <Tooltip label="Restaurează">
                            <ActionIcon variant="light" color="teal" aria-label="Restaurează" onClick={() => restore(row)}>
                              <IconArrowBackUp size={18} />
                            </ActionIcon>
                          </Tooltip>
                        )}
                        {canEdit && (
                          <Tooltip label="Editează">
                            <ActionIcon variant="subtle" color="gray" aria-label="Editează" onClick={() => setEditing(row)}>
                              <IconEdit size={18} />
                            </ActionIcon>
                          </Tooltip>
                        )}
                        <Menu shadow="md" width={220} position="bottom-end" withinPortal>
                          <Menu.Target>
                            <ActionIcon variant="subtle" color="gray" aria-label="Mai multe acțiuni">
                              <IconDots size={18} />
                            </ActionIcon>
                          </Menu.Target>
                          <Menu.Dropdown>
                            {rowActions?.(row, ctx)}
                            {canRestore && Boolean(row.deleted_at) && (
                              <Menu.Item color="teal" leftSection={<IconArrowBackUp size={16} />} onClick={() => restore(row)}>
                                Restaurează
                              </Menu.Item>
                            )}
                            {rowActions && canDelete && <Menu.Divider />}
                            {canDelete && softDelete && !row.deleted_at && (
                              <Menu.Item color="red" leftSection={<IconTrash size={16} />} onClick={() => confirmDelete(row, false)}>
                                Șterge
                              </Menu.Item>
                            )}
                            {canDelete && (
                              <Menu.Item color="red" leftSection={<IconTrashX size={16} />} onClick={() => confirmDelete(row, true)}>
                                Șterge definitiv
                              </Menu.Item>
                            )}
                          </Menu.Dropdown>
                        </Menu>
                      </Group>
                    </Table.Td>
                  </Table.Tr>
                ))}
              </Table.Tbody>
            </Table>
          </Table.ScrollContainer>
        )}

        {/* Paginare */}
        <Group justify="space-between" p="md" pt="sm" gap="sm" style={{ borderTop: '1px solid var(--mantine-color-default-border)' }}>
          <Text size="sm" c="dimmed" className="tabular">
            {total > 0 ? `${formatNumber(from)}–${formatNumber(to)} din ${formatNumber(total)}` : '0 înregistrări'}
          </Text>
          <Group gap="sm">
            <Select
              aria-label="Rânduri pe pagină"
              data={['10', '20', '50', '100']}
              value={String(perPage)}
              onChange={(v) => updateParams({ per_page: v })}
              w={86}
              size="xs"
              allowDeselect={false}
            />
            <Pagination total={totalPages} value={Math.min(page, totalPages)} onChange={(p) => updateParams({ page: String(p) }, false)} size="sm" siblings={1} />
          </Group>
        </Group>
      </Card>

      {/* Vezi */}
      {renderView ? (
        viewId !== null && renderView({ id: viewId, close: closeView, ctx })
      ) : (
        <RecordDrawer
          table={table}
          schema={schema}
          id={viewId}
          onClose={closeView}
          onEdit={canEdit ? (row) => setEditing(row) : undefined}
          onDelete={canDelete ? (row) => confirmDelete(row, false) : undefined}
          onRestore={canRestore ? restore : undefined}
          extra={viewExtra ? (row) => viewExtra(row, ctx) : undefined}
          actions={viewActions ? (row) => viewActions(row, ctx) : undefined}
          hiddenFields={viewHiddenFields}
          size={viewSize}
        />
      )}

      {/* Adaugă / Editează */}
      <Modal
        opened={editOpen}
        onClose={() => setEditing(null)}
        size="xl"
        title={
          <Text fw={700} fz="lg">
            {editing === 'new' ? `Adaugă ${TABLE_SINGULAR[table]}` : `Editează ${TABLE_SINGULAR[table]} #${editing?.id ?? ''}`}
          </Text>
        }
      >
        {editing !== null && (
          <RecordForm
            key={editSeq}
            table={table}
            schema={schema}
            mode={editing === 'new' ? 'create' : 'edit'}
            initial={editing === 'new' ? undefined : editing}
            defaults={editing === 'new' ? createDefaults : undefined}
            onSubmit={handleSave}
            onCancel={() => setEditing(null)}
          />
        )}
      </Modal>
    </>
  )
}
