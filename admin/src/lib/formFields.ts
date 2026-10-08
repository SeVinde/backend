import type { AdminTable } from '../api/admin'
import type { SchemaColumn, TableSchema } from '../api/types'
import { fieldKind, type FieldKind } from './schema'

const SYSTEM_FIELDS = new Set(['id', 'created_at', 'updated_at', 'deleted_at'])

/** Câmpuri text editate ca Markdown (Textarea mare + previzualizare). */
export const MARKDOWN_FIELDS: Partial<Record<AdminTable, readonly string[]>> = {
  pages: ['body'],
}

export function isMarkdownField(table: AdminTable, name: string): boolean {
  return Boolean(MARKDOWN_FIELDS[table]?.includes(name))
}

export type FormValue = string | number | boolean | Date | null

export interface FormField {
  name: string
  kind: FieldKind
  column: SchemaColumn
  virtual?: boolean
}

/** Câmpurile editabile pentru formular, generate din schemă. */
export function buildFields(table: AdminTable, schema: TableSchema, mode: 'create' | 'edit'): FormField[] {
  const fields: FormField[] = schema.columns
    .filter((c) => c.editable && !SYSTEM_FIELDS.has(c.name) && !c.name.endsWith('_hash'))
    .map((c) => ({ name: c.name, kind: fieldKind(c), column: c }))
  // `users.password` vine din schemă ca și coloană virtuală `write_only` (scriere în clar → bcrypt pe server).
  // O afișăm imediat după email/nume, nu la finalul formularului.
  const pw = fields.findIndex((f) => f.name === 'password')
  if (pw >= 0) {
    const [field] = fields.splice(pw, 1)
    fields.splice(Math.min(2, fields.length), 0, { ...field, virtual: Boolean(field.column.write_only) })
  } else if (table === 'users') {
    const col: SchemaColumn = { name: 'password', type: 'string', editable: true, required: mode === 'create', write_only: true }
    fields.splice(Math.min(2, fields.length), 0, { name: 'password', kind: 'string', column: col, virtual: true })
  }
  return fields
}

export function defaultValue(field: FormField, table: AdminTable): FormValue {
  const { name, kind, column } = field
  if (name === 'currency') return 'RON'
  if (name === 'is_active' || name === 'alerts_enabled' || name === 'is_published') return true
  if (kind === 'bool') return column.nullable ? null : false
  if (kind === 'enum') {
    if (column.nullable) return null
    if (name === 'status' && table === 'listings') return 'active'
    return column.enum?.[0] ?? null
  }
  if (kind === 'datetime' || kind === 'int' || kind === 'float') return null
  return ''
}

export function toFormValue(field: FormField, raw: unknown): FormValue {
  if (raw === undefined || raw === null) return field.kind === 'bool' ? (field.column.nullable ? null : false) : field.kind === 'string' || field.kind === 'text' || field.kind === 'json' ? '' : null
  switch (field.kind) {
    case 'datetime':
      return new Date(String(raw))
    case 'json':
      return typeof raw === 'string' ? raw : JSON.stringify(raw, null, 2)
    case 'bool':
      return Boolean(raw)
    case 'int':
    case 'float':
    case 'id':
      return typeof raw === 'number' ? raw : Number(raw)
    default:
      return String(raw)
  }
}

/** Convertește valoarea din formular în payload-ul API. */
export function toPayloadValue(field: FormField, value: FormValue): unknown {
  switch (field.kind) {
    case 'int':
    case 'id':
      return value === '' || value === null ? null : Math.trunc(Number(value))
    case 'float':
      return value === '' || value === null ? null : Number(value)
    case 'bool':
      return value === null ? null : Boolean(value)
    case 'datetime':
      return value instanceof Date ? value.toISOString() : value ? String(value) : null
    case 'enum':
      return value === '' ? null : value
    case 'json':
      return value === '' ? null : value
    default:
      if ((value === '' || value === null) && field.column.nullable) return null
      return value ?? ''
  }
}
