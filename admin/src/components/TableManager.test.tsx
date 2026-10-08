import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { api } from '../api/client'
import { renderWithProviders } from '../test/utils'
import { TableManager } from './TableManager'

afterEach(() => vi.restoreAllMocks())

const schema = {
  tables: {
    listings: {
      columns: [
        { name: 'id', type: 'uint', editable: false },
        { name: 'title', type: 'string', editable: true },
        { name: 'price', type: 'float', editable: true },
        { name: 'status', type: 'string', editable: true, enum: ['draft', 'pending', 'active', 'sold'] },
        { name: 'user_id', type: 'uint', editable: true },
        { name: 'created_at', type: 'datetime', editable: false },
        { name: 'deleted_at', type: 'datetime', editable: false },
      ],
    },
  },
}

const page = {
  items: [
    { id: 7, title: 'Bicicletă Pegas Strada 1', price: 1200, currency: 'RON', status: 'active', user_id: 3, created_at: '2026-10-01T10:00:00Z' },
    { id: 8, title: 'iPhone 13 128GB albastru', price: 2350, currency: 'RON', status: 'pending', user_id: 4, created_at: '2026-10-02T10:00:00Z' },
  ],
  total: 42,
  page: 1,
  per_page: 20,
}

function mockApi() {
  return vi.spyOn(api, 'get').mockImplementation(async (url: string) => {
    if (url === '/admin/schema') return { data: schema }
    if (url === '/admin/listings') return { data: page }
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
})
