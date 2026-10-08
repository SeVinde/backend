import {
  ActionIcon,
  Badge,
  Box,
  Button,
  Card,
  Collapse,
  Group,
  Modal,
  SegmentedControl,
  Skeleton,
  Stack,
  Switch,
  Text,
  Tooltip,
} from '@mantine/core'
import { modals } from '@mantine/modals'
import {
  IconArrowDown,
  IconArrowUp,
  IconChevronRight,
  IconEdit,
  IconFolder,
  IconPlus,
  IconTrash,
} from '@tabler/icons-react'
import { useQueryClient } from '@tanstack/react-query'
import { useMemo, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { createRow, deleteRow, updateRow } from '../api/admin'
import { PageHeader } from '../components/PageHeader'
import { RecordDrawer } from '../components/RecordDrawer'
import { RecordForm } from '../components/RecordForm'
import { EmptyState, ErrorState } from '../components/States'
import { TableManager } from '../components/TableManager'
import { buildCategoryTree, reorderSiblings, type CategoryNode } from '../lib/categories'
import { useAllCategories, useTableSchema, type CategoryRow } from '../lib/hooks'
import { notifyError, notifySuccess } from '../lib/notify'

type Editing = { mode: 'create'; parentId: number | null } | { mode: 'edit'; row: CategoryRow } | null

interface NodeProps {
  node: CategoryNode
  siblings: CategoryNode[]
  expanded: Set<number>
  toggle: (id: number) => void
  onAdd: (parentId: number) => void
  onEdit: (row: CategoryRow) => void
  onDelete: (row: CategoryRow) => void
  onMove: (siblings: CategoryNode[], id: number, dir: -1 | 1) => void
  onToggleActive: (row: CategoryRow, active: boolean) => void
}

function TreeNode(props: NodeProps) {
  const { node, siblings, expanded, toggle, onAdd, onEdit, onDelete, onMove, onToggleActive } = props
  const isOpen = expanded.has(node.id)
  const idx = siblings.findIndex((s) => s.id === node.id)
  const hasChildren = node.children.length > 0
  return (
    <>
      <Group
        gap="xs"
        wrap="nowrap"
        py={8}
        px="sm"
        pl={12 + node.depth * 28}
        style={{ borderBottom: '1px solid var(--sv-line)', opacity: node.is_active === false ? 0.6 : 1 }}
        data-testid={`category-${node.id}`}
      >
        <ActionIcon
          variant="subtle"
          color="gray"
          size="sm"
          onClick={() => toggle(node.id)}
          disabled={!hasChildren}
          aria-label={isOpen ? 'Restrânge' : 'Extinde'}
          style={{ transform: isOpen ? 'rotate(90deg)' : undefined, transition: 'transform 150ms', visibility: hasChildren ? 'visible' : 'hidden' }}
        >
          <IconChevronRight size={16} />
        </ActionIcon>
        <IconFolder size={18} color="var(--sv-acc)" stroke={1.6} />
        <Box style={{ flex: 1, minWidth: 0 }}>
          <Group gap={8} wrap="nowrap">
            <Text fw={node.depth === 0 ? 600 : 500} size="sm" truncate>
              {node.name}
            </Text>
            <Text size="xs" c="dimmed" className="mono" visibleFrom="sm">
              {node.slug}
            </Text>
            {hasChildren && (
              <Badge size="xs" color="gray" variant="light">
                {node.children.length}
              </Badge>
            )}
          </Group>
        </Box>
        <Text size="xs" c="dimmed" className="mono" w={36} ta="right" visibleFrom="sm">
          {node.sort_order ?? 0}
        </Text>
        <Tooltip label={node.is_active === false ? 'Inactivă' : 'Activă'}>
          <Switch size="xs" checked={node.is_active !== false} onChange={(e) => onToggleActive(node, e.currentTarget.checked)} aria-label="Activă" />
        </Tooltip>
        <Group gap={2} wrap="nowrap">
          <ActionIcon variant="subtle" color="gray" size="sm" disabled={idx <= 0} onClick={() => onMove(siblings, node.id, -1)} aria-label="Mută în sus">
            <IconArrowUp size={15} />
          </ActionIcon>
          <ActionIcon
            variant="subtle"
            color="gray"
            size="sm"
            disabled={idx === siblings.length - 1}
            onClick={() => onMove(siblings, node.id, 1)}
            aria-label="Mută în jos"
          >
            <IconArrowDown size={15} />
          </ActionIcon>
          <Tooltip label="Adaugă subcategorie">
            <ActionIcon variant="subtle" color="brand" size="sm" onClick={() => onAdd(node.id)} aria-label="Adaugă subcategorie">
              <IconPlus size={15} />
            </ActionIcon>
          </Tooltip>
          <ActionIcon variant="subtle" color="gray" size="sm" onClick={() => onEdit(node)} aria-label="Editează">
            <IconEdit size={15} />
          </ActionIcon>
          <ActionIcon variant="subtle" color="red" size="sm" onClick={() => onDelete(node)} aria-label="Șterge">
            <IconTrash size={15} />
          </ActionIcon>
        </Group>
      </Group>
      {hasChildren && (
        <Collapse in={isOpen}>
          {node.children.map((child) => (
            <TreeNode key={child.id} {...props} node={child} siblings={node.children} />
          ))}
        </Collapse>
      )}
    </>
  )
}

function CategoryTree() {
  const queryClient = useQueryClient()
  const { schema } = useTableSchema('categories')
  const cats = useAllCategories()
  const tree = useMemo(() => buildCategoryTree(cats.data ?? []), [cats.data])
  const [expanded, setExpanded] = useState<Set<number>>(new Set())
  const [editing, setEditingState] = useState<Editing>(null)
  const [editOpen, setEditOpen] = useState(false)
  const [editSeq, setEditSeq] = useState(0)
  const setEditing = (target: Editing) => {
    if (target !== null) {
      setEditingState(target)
      setEditSeq((n) => n + 1)
    }
    setEditOpen(target !== null)
  }
  const [params, setParams] = useSearchParams()
  const viewParam = params.get('view')
  const viewId = viewParam && /^\d+$/.test(viewParam) ? Number(viewParam) : null

  const invalidate = () => queryClient.invalidateQueries({ queryKey: ['admin', 'categories'] })
  const toggle = (id: number) =>
    setExpanded((prev) => {
      const next = new Set(prev)
      if (next.has(id)) next.delete(id)
      else next.add(id)
      return next
    })
  const allIds = (cats.data ?? []).map((c) => c.id)

  const onMove = async (siblings: CategoryNode[], id: number, dir: -1 | 1) => {
    try {
      const changes = reorderSiblings(siblings, id, dir)
      await Promise.all(changes.map(([cid, order]) => updateRow('categories', cid, { sort_order: order })))
      await invalidate()
    } catch (err) {
      notifyError(err)
    }
  }

  const onToggleActive = async (row: CategoryRow, active: boolean) => {
    try {
      await updateRow('categories', row.id, { is_active: active })
      notifySuccess(active ? `„${row.name}” este activă.` : `„${row.name}” a fost dezactivată.`)
      await invalidate()
    } catch (err) {
      notifyError(err)
    }
  }

  const onDelete = (row: CategoryRow) =>
    modals.openConfirmModal({
      title: `Ștergi categoria „${row.name}”?`,
      children: <Text size="sm">Ștergerea este definitivă. Serverul o refuză dacă alte înregistrări (subcategorii, anunțuri) folosesc categoria – în acest caz dezactiveaz-o.</Text>,
      labels: { confirm: 'Șterge', cancel: 'Anulează' },
      confirmProps: { color: 'red' },
      onConfirm: async () => {
        try {
          await deleteRow('categories', row.id)
          notifySuccess('Categorie ștearsă.')
          await invalidate()
        } catch (err) {
          notifyError(err)
        }
      },
    })

  const onSubmit = async (payload: Record<string, unknown>) => {
    if (!editing) return
    if (editing.mode === 'create') {
      await createRow('categories', payload)
      notifySuccess('Categorie adăugată.')
      if (editing.parentId) setExpanded((prev) => new Set(prev).add(editing.parentId!))
    } else {
      await updateRow('categories', editing.row.id, payload)
      notifySuccess('Categorie actualizată.')
    }
    setEditing(null)
    await invalidate()
  }

  const nextOrder = (parentId: number | null) => {
    const siblings = (cats.data ?? []).filter((c) => (c.parent_id ?? null) === parentId)
    return (Math.max(0, ...siblings.map((c) => c.sort_order ?? 0)) || 0) + 10
  }

  return (
    <>
      <Card p={0}>
        <Group justify="space-between" p="md">
          <Group gap="xs">
            <Button variant="default" size="xs" onClick={() => setExpanded(new Set(allIds))}>
              Extinde tot
            </Button>
            <Button variant="default" size="xs" onClick={() => setExpanded(new Set())}>
              Restrânge tot
            </Button>
          </Group>
          <Button size="xs" leftSection={<IconPlus size={14} />} onClick={() => setEditing({ mode: 'create', parentId: null })}>
            Categorie rădăcină
          </Button>
        </Group>
        <Box style={{ borderTop: '1px solid var(--sv-line)' }}>
          {cats.isError ? (
            <Box p="md">
              <ErrorState error={cats.error} onRetry={() => cats.refetch()} />
            </Box>
          ) : cats.isLoading ? (
            <Stack p="md" gap="xs">
              {Array.from({ length: 8 }).map((_, i) => (
                <Skeleton key={i} h={30} />
              ))}
            </Stack>
          ) : tree.length === 0 ? (
            <EmptyState title="Nicio categorie" description="Adaugă prima categorie rădăcină." />
          ) : (
            tree.map((node) => (
              <TreeNode
                key={node.id}
                node={node}
                siblings={tree}
                expanded={expanded}
                toggle={toggle}
                onAdd={(parentId) => setEditing({ mode: 'create', parentId })}
                onEdit={(row) => setEditing({ mode: 'edit', row })}
                onDelete={onDelete}
                onMove={onMove}
                onToggleActive={onToggleActive}
              />
            ))
          )}
        </Box>
      </Card>

      <Modal
        opened={editOpen}
        onClose={() => setEditing(null)}
        size="lg"
        title={
          <Text fw={700} fz="lg">
            {editing?.mode === 'edit'
              ? `Editează „${editing.row.name}”`
              : editing?.parentId
                ? `Subcategorie nouă în „${cats.data?.find((c) => c.id === editing.parentId)?.name ?? ''}”`
                : 'Categorie rădăcină nouă'}
          </Text>
        }
      >
        {editing && (
          <RecordForm
            key={editSeq}
            table="categories"
            schema={schema}
            mode={editing.mode}
            initial={editing.mode === 'edit' ? editing.row : undefined}
            defaults={editing.mode === 'create' ? { parent_id: editing.parentId, sort_order: nextOrder(editing.parentId), is_active: true } : undefined}
            onSubmit={onSubmit}
            onCancel={() => setEditing(null)}
          />
        )}
      </Modal>

      <RecordDrawer
        table="categories"
        schema={schema}
        id={viewId}
        onClose={() =>
          setParams(
            (prev) => {
              const next = new URLSearchParams(prev)
              next.delete('view')
              return next
            },
            { replace: true },
          )
        }
        onEdit={(row) => setEditing({ mode: 'edit', row: row as CategoryRow })}
      />
    </>
  )
}

export function CategoriesPage() {
  const [mode, setMode] = useState<'tree' | 'table'>('tree')
  return (
    <>
      <PageHeader
        title="Categorii"
        description="Structura de categorii afișată în aplicație: ordine, activare și subcategorii."
        actions={
          <SegmentedControl
            value={mode}
            onChange={(v) => setMode(v as 'tree' | 'table')}
            data={[
              { value: 'tree', label: 'Arbore' },
              { value: 'table', label: 'Tabel' },
            ]}
            radius="xl"
          />
        }
      />
      {mode === 'tree' ? <CategoryTree /> : <TableManager table="categories" hideHeader defaultSort={{ sort: 'sort_order', order: 'asc' }} />}
    </>
  )
}
