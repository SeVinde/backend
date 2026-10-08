import { describe, expect, it } from 'vitest'
import type { SchemaResponse } from '../api/types'
import { buildFields } from './formFields'
import { hasAction, hasSoftDelete, readableColumns, relationTable, resolveTableSchema, schemaColumnLabel } from './schema'

const server: SchemaResponse = {
  tables: {
    users: {
      soft_delete: true,
      actions: [{ name: 'ban', label: 'Blochează', confirm: true }, { name: 'restore', label: 'Restaurează' }],
      columns: [
        { name: 'id', type: 'int', editable: false },
        { name: 'email', label: 'Email', type: 'string', editable: true, required: true },
        { name: 'name', label: 'Nume', type: 'string', editable: true, required: true },
        { name: 'phone', label: 'Telefon', type: 'string', editable: true },
        { name: 'password', label: 'Parolă', type: 'string', editable: true, required: true, write_only: true },
      ],
    },
    refresh_tokens: {
      columns: [
        { name: 'id', type: 'int', editable: false },
        { name: 'user_id', type: 'int', editable: true, relation: { table: 'users', display_key: 'user_name' } },
        { name: 'token_hash', type: 'string', editable: true },
      ],
    },
    favorites: {
      columns: [{ name: 'price_at_save', label: 'price_at_save', type: 'float', editable: true }],
    },
  },
}

describe('schema (server-driven)', () => {
  it('folosește schema serverului și nu are fallback local', () => {
    expect(resolveTableSchema('users', server).columns).toHaveLength(5)
    expect(resolveTableSchema('listings', server).columns).toHaveLength(0)
    expect(resolveTableSchema('users', undefined).columns).toHaveLength(0)
  })

  it('hash-urile nu sunt niciodată editabile', () => {
    const col = resolveTableSchema('refresh_tokens', server).columns.find((c) => c.name === 'token_hash')
    expect(col?.editable).toBe(false)
  })

  it('soft delete, acțiuni, relații și etichete', () => {
    const users = resolveTableSchema('users', server)
    expect(hasSoftDelete(users)).toBe(true)
    expect(hasAction(users, 'restore')).toBe(true)
    expect(readableColumns(users).map((c) => c.name)).not.toContain('password')
    const userId = resolveTableSchema('refresh_tokens', server).columns[1]
    expect(relationTable(userId)).toBe('users')
    expect(schemaColumnLabel(users.columns[1])).toBe('Email')
    // eticheta brută (= numele coloanei) cade pe dicționarul local
    expect(schemaColumnLabel(resolveTableSchema('favorites', server).columns[0])).toBe('Preț la salvare')
  })

  it('parola write-only apare în formular după email și nume', () => {
    const fields = buildFields('users', resolveTableSchema('users', server), 'create')
    expect(fields.map((f) => f.name)).toEqual(['email', 'name', 'password', 'phone'])
  })
})
