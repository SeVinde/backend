import { describe, expect, it } from 'vitest'
import { buildCategoryTree, categoryTreeOptions, reorderSiblings } from './categories'

const rows = [
  { id: 1, name: 'Electronice', parent_id: null, sort_order: 30 },
  { id: 2, name: 'Auto', parent_id: null, sort_order: 10 },
  { id: 3, name: 'Telefoane', parent_id: 1, sort_order: 10 },
  { id: 4, name: 'Laptopuri', parent_id: 1, sort_order: 5 },
  { id: 5, name: 'Orfan', parent_id: 99, sort_order: 50 },
]

describe('buildCategoryTree', () => {
  it('grupează după parent_id și sortează după sort_order', () => {
    const tree = buildCategoryTree(rows)
    expect(tree.map((n) => n.name)).toEqual(['Auto', 'Electronice', 'Orfan'])
    const electronice = tree[1]
    expect(electronice.children.map((n) => n.name)).toEqual(['Laptopuri', 'Telefoane'])
    expect(electronice.children[0].depth).toBe(1)
  })

  it('reordonează frații cu pas de 10', () => {
    const siblings = rows.filter((r) => r.parent_id === null)
    // Auto(10), Electronice(30) → mutăm Electronice în sus
    expect(reorderSiblings(siblings, 1, -1)).toEqual([
      [1, 10],
      [2, 20],
    ])
    expect(reorderSiblings(siblings, 2, -1)).toEqual([])
  })
})

describe('categoryTreeOptions', () => {
  it('ordinea arborelui, cu calea părinte › copil și adâncimea', () => {
    const opts = categoryTreeOptions([...rows, { id: 6, name: 'Huse', parent_id: 3, sort_order: 1 }])
    expect(opts.map((o) => o.label)).toEqual([
      'Auto',
      'Electronice',
      'Electronice › Laptopuri',
      'Electronice › Telefoane',
      'Electronice › Telefoane › Huse',
      'Orfan',
    ])
    expect(opts.map((o) => o.depth)).toEqual([0, 0, 1, 1, 2, 0])
    expect(opts[1]).toMatchObject({ value: '1', name: 'Electronice', childCount: 2 })
    expect(categoryTreeOptions(undefined)).toEqual([])
  })
})
