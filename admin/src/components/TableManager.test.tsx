import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { api } from '../api/client'
import { renderWithProviders } from '../test/utils'
import { TableManager } from './TableManager'

afterEach(() => vi.restoreAllMocks())

// Forma reală a `GET /admin/schema` (backend internal/handlers/admin/registry.go).
const schema = {
  order: ['users', 'listings'],
  tables: {
    listings: {
      name: 'listings',
      label: 'Anunțuri',
      soft_delete: true,
      searchable: ['title'],
      actions: [
        { name: 'approve', label: 'Aprobă', confirm: false },
        { name: 'restore', label: 'Restaurează', confirm: false },
      ],
      columns: [
        { name: 'id', label: 'ID', type: 'int', editable: false, sortable: true, filterable: true },
        { name: 'title', label: 'Titlu', type: 'string', editable: true, required: true, sortable: true, filterable: true },
        { name: 'price', label: 'Preț', type: 'float', editable: true, sortable: true, filterable: true, min: 0 },
        {
          name: 'status',
          label: 'Status',
          type: 'enum',
          editable: true,
          sortable: true,
          filterable: true,
          enum: ['draft', 'pending', 'active', 'sold'],
        },
        {
          name: 'user_id',
          label: 'Utilizator',
          type: 'int',
          editable: true,
          required: true,
          sortable: true,
          filterable: true,
          relation: { table: 'users', label_field: 'name', display_key: 'user_name' },
        },
        { name: 'created_at', label: 'Creat la', type: 'datetime', editable: false, sortable: true },
        { name: 'deleted_at', label: 'Șters la', type: 'datetime', editable: false, nullable: true, sortable: true },
      ],
    },
    users: {
      name: 'users',
      soft_delete: true,
      actions: [{ name: 'restore', label: 'Restaurează', confirm: false }],
      columns: [
        { name: 'id', label: 'ID', type: 'int', editable: false, sortable: true },
        { name: 'email', label: 'Email', type: 'string', editable: true, required: true, sortable: true },
        { name: 'name', label: 'Nume', type: 'string', editable: true, required: true, sortable: true },
        { name: 'deleted_at', label: 'Șters la', type: 'datetime', editable: false, nullable: true, sortable: true },
        { name: 'password', label: 'Parolă', type: 'string', editable: true, required: true, sortable: false, write_only: true },
      ],
    },
  },
}

const page = {
  items: [
    { id: 7, title: 'Bicicletă Pegas Strada 1', price: 1200, currency: 'RON', status: 'active', user_id: 3, user_name: 'Radu Ionescu', created_at: '2026-10-01T10:00:00Z' },
    { id: 8, title: 'iPhone 13 128GB albastru', price: 2350, currency: 'RON', status: 'pending', user_id: 4, created_at: '2026-10-02T10:00:00Z' },
  ],
  total: 42,
  page: 1,
  per_page: 20,
}

const deletedUsers = {
  items: [{ id: 9, email: 'sters@sevinde.ro', name: 'Cont șters', deleted_at: '2026-10-05T08:00:00Z' }],
  total: 1,
  page: 1,
  per_page: 20,
}

function mockApi() {
  return vi.spyOn(api, 'get').mockImplementation(async (url: string) => {
    if (url === '/admin/schema') return { data: schema }
    if (url === '/admin/listings') return { data: page }
    if (url === '/admin/users') return { data: deletedUsers }
    throw new Error(`neașteptat: ${url}`)
  })
}

describe('TableManager', () => {
  it('randează coloanele din schemă și rândurile paginate', async () => {
    const get = mockApi()
    renderWithProviders(<TableManager table="listings" />, { route: '/listings' })

    const row = await screen.findByTestId('row-7')
    expect(within(row).getByText('Bicicletă Pegas Strada 1')).toBeInTheDocument()
    expect(within(row).getByText('1 200 lei')).toBeInTheDocument()
    expect(within(row).getByText('Activ')).toBeInTheDocument()
    expect(within(row).getByRole('link', { name: /#3/ })).toHaveAttribute('href', '/users?view=3')
    // eticheta relației vine din `relation.display_key` (user_name)
    expect(within(row).getByText('Radu Ionescu')).toBeInTheDocument()
    expect(within(screen.getByTestId('row-8')).getByText('În așteptare')).toBeInTheDocument()
    expect(screen.getByText('1–20 din 42')).toBeInTheDocument()
    expect(screen.getByRole('columnheader', { name: /titlu/i })).toBeInTheDocument()

    expect(get).toHaveBeenCalledWith('/admin/listings', {
      params: { page: 1, per_page: 20, sort: 'id', order: 'desc' },
    })
  })

  it('trimite sortarea și căutarea către server', async () => {
    const get = mockApi()
    const user = userEvent.setup()
    renderWithProviders(<TableManager table="listings" />, { route: '/listings' })
    await screen.findByTestId('row-7')

    await user.click(screen.getByRole('button', { name: 'Sortează după Preț' }))
    await waitFor(() =>
      expect(get).toHaveBeenLastCalledWith('/admin/listings', { params: expect.objectContaining({ sort: 'price', order: 'asc' }) }),
    )

    await user.type(screen.getByLabelText('Caută'), 'pegas')
    await waitFor(() => expect(get).toHaveBeenLastCalledWith('/admin/listings', { params: expect.objectContaining({ q: 'pegas', sort: 'price' }) }))
  })

  it('ascunde coloanele write-only și restaurează rândurile soft-șterse (only_deleted)', async () => {
    const get = mockApi()
    const post = vi.spyOn(api, 'post').mockResolvedValue({ data: { ...deletedUsers.items[0], deleted_at: null } })
    const user = userEvent.setup()
    renderWithProviders(<TableManager table="users" />, { route: '/users?only_deleted=1' })

    const row = await screen.findByTestId('row-9')
    expect(get).toHaveBeenCalledWith('/admin/users', { params: expect.objectContaining({ only_deleted: 1 }) })
    expect(screen.queryByRole('columnheader', { name: /parolă/i })).not.toBeInTheDocument()
    expect(within(row).getByText('Șters')).toBeInTheDocument()

    await user.click(within(row).getByRole('button', { name: 'Restaurează' }))
    await waitFor(() => expect(post).toHaveBeenCalledWith('/admin/users/9/restore'))
  })
})
