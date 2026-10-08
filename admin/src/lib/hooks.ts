import { useQuery } from '@tanstack/react-query'
import { getSchema, listAllRows, type AdminTable } from '../api/admin'
import type { Row, TableSchema } from '../api/types'
import { resolveTableSchema } from './schema'

export const schemaQueryKey = ['admin', 'schema'] as const

/** Schema unei tabele din `GET /admin/schema` (serverul este sursa de adevăr). */
export function useTableSchema(table: AdminTable): {
  schema: TableSchema
  isLoading: boolean
  error: unknown
  refetch: () => void
} {
  const q = useQuery({ queryKey: schemaQueryKey, queryFn: getSchema, staleTime: Infinity, retry: 1 })
  return {
    schema: resolveTableSchema(table, q.data),
    isLoading: q.isLoading,
    error: q.isError ? q.error : null,
    refetch: () => void q.refetch(),
  }
}

export interface CategoryRow extends Row {
  name: string
  slug?: string
  parent_id?: number | null
  sort_order?: number
  is_active?: boolean
  icon?: string
}

export const categoriesQueryKey = ['admin', 'categories', 'all'] as const

/** Toate categoriile (pentru selecturi și arbore). */
export function useAllCategories(enabled = true) {
  return useQuery({
    queryKey: categoriesQueryKey,
    queryFn: () => listAllRows<CategoryRow>('categories', { sort: 'sort_order', order: 'asc' }),
    staleTime: 60_000,
    enabled,
  })
}

/** Etichete „Electronice › Telefoane” pentru selecturi. */
export function categoryOptions(rows: CategoryRow[] | undefined, excludeId?: number) {
  if (!rows) return []
  const byId = new Map(rows.map((r) => [r.id, r]))
  const label = (r: CategoryRow): string => {
    const parent = r.parent_id ? byId.get(r.parent_id) : undefined
    return parent ? `${parent.name} › ${r.name}` : r.name
  }
  return rows
    .filter((r) => r.id !== excludeId)
    .map((r) => ({ value: String(r.id), label: label(r) }))
    .sort((a, b) => a.label.localeCompare(b.label, 'ro'))
}
