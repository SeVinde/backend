import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { Route, Routes } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { api, tokenStore } from '../api/client'
import { renderWithProviders } from '../test/utils'
import { LoginPage } from './LoginPage'

afterEach(() => vi.restoreAllMocks())

function setup() {
  renderWithProviders(
    <Routes>
      <Route path="/login" element={<LoginPage />} />
      <Route path="/" element={<div>Dashboard încărcat</div>} />
    </Routes>,
    { route: '/login' },
  )
}

async function fillAndSubmit(email: string) {
  const user = userEvent.setup()
  await user.type(screen.getByLabelText('Email'), email)
  await user.type(screen.getByLabelText('Parolă'), 'Parola123!')
  await user.click(screen.getByRole('button', { name: /autentificare/i }))
}

describe('LoginPage', () => {
  it('refuză conturile fără rol de admin', async () => {
    const post = vi.spyOn(api, 'post').mockResolvedValue({
      data: { user: { id: 2, name: 'Ioana', email: 'ioana@sevinde.ro', role: 'user', status: 'active' }, access_token: 'a', refresh_token: 'r' },
    })
    setup()
    await fillAndSubmit('ioana@sevinde.ro')
    expect(await screen.findByText('Acest cont nu are drepturi de administrator')).toBeInTheDocument()
    expect(post).toHaveBeenCalledWith('/auth/login', { email: 'ioana@sevinde.ro', password: 'Parola123!' })
    expect(tokenStore.getAccess()).toBeNull()
  })

  it('autentifică administratorii și redirecționează', async () => {
    vi.spyOn(api, 'post').mockResolvedValue({
      data: { user: { id: 1, name: 'Admin', email: 'admin@sevinde.ro', role: 'admin', status: 'active' }, access_token: 'acc', refresh_token: 'ref' },
    })
    setup()
    await fillAndSubmit('admin@sevinde.ro')
    await waitFor(() => expect(screen.getByText('Dashboard încărcat')).toBeInTheDocument())
    expect(tokenStore.getAccess()).toBe('acc')
  })
})
