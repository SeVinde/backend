import type { CategoryRow } from './hooks'

export interface CategoryNode extends CategoryRow {
  children: CategoryNode[]
  depth: number
}

function byOrder(a: CategoryRow, b: CategoryRow) {
  const sa = a.sort_order ?? 0
  const sb = b.sort_order ?? 0
  return sa !== sb ? sa - sb : a.name.localeCompare(b.name, 'ro')
}

/** Construiește arborele din lista plată (`parent_id`). Nodurile orfane devin rădăcini. */
export function buildCategoryTree(rows: CategoryRow[]): CategoryNode[] {
  const nodes = new Map<number, CategoryNode>()
  for (const r of rows) nodes.set(r.id, { ...r, children: [], depth: 0 })
  const roots: CategoryNode[] = []
  for (const node of nodes.values()) {
    const parent = node.parent_id ? nodes.get(node.parent_id) : undefined
    if (parent && parent.id !== node.id) parent.children.push(node)
    else roots.push(node)
  }
  const finalize = (list: CategoryNode[], depth: number, seen: Set<number>) => {
    list.sort(byOrder)
    for (const n of list) {
      if (seen.has(n.id)) continue
      seen.add(n.id)
      n.depth = depth
      finalize(n.children, depth + 1, seen)
    }
  }
  finalize(roots, 0, new Set())
  return roots
}

/** Noua ordine după mutarea unui element în sus/jos: returnează perechile [id, sort_order] de actualizat. */
export function reorderSiblings(siblings: CategoryRow[], id: number, direction: -1 | 1): [number, number][] {
  const list = [...siblings].sort(byOrder)
  const idx = list.findIndex((c) => c.id === id)
  const target = idx + direction
  if (idx < 0 || target < 0 || target >= list.length) return []
  ;[list[idx], list[target]] = [list[target], list[idx]]
  const changes: [number, number][] = []
  list.forEach((c, i) => {
    const order = (i + 1) * 10
    if (c.sort_order !== order) changes.push([c.id, order])
  })
  return changes
}
