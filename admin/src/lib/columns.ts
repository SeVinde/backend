import type { TableSchema } from '../api/types'

const HIDDEN_BY_DEFAULT = new Set([
  'updated_at',
  'deleted_at',
  'lat',
  'lng',
  'password_hash',
  'token_hash',
  'description',
  'bio',
  'data',
  'user_agent',
  'width',
  'height',
])
const MAX_DEFAULT_COLS = 9

export function defaultColumns(schema: TableSchema): string[] {
  const cols = schema.columns.filter((c) => !c.write_only).map((c) => c.name).filter((n) => !HIDDEN_BY_DEFAULT.has(n))
  const hasCreated = cols.includes('created_at')
  const picked = cols.filter((n) => n !== 'created_at').slice(0, hasCreated ? MAX_DEFAULT_COLS - 1 : MAX_DEFAULT_COLS)
  return hasCreated ? [...picked, 'created_at'] : picked
}
