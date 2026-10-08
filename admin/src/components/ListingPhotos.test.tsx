import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { api } from '../api/client'
import { renderWithProviders } from '../test/utils'
import { ListingPhotos } from './ListingPhotos'

afterEach(() => vi.restoreAllMocks())

const photos = [
  { id: 11, url: '/uploads/listings/5/a.jpg', sort_order: 0, width: 800, height: 600 },
  { id: 12, url: '/uploads/listings/5/b.jpg', sort_order: 1, width: 640, height: 480 },
]

function setup() {
  const run = vi.fn(async (fn: () => Promise<unknown>) => {
    await fn()
    return true
  })
  renderWithProviders(<ListingPhotos listingId={5} photos={photos} run={run} />)
  return run
}

describe('ListingPhotos', () => {
  it('marchează coperta și reordonează cu săgețile', async () => {
    const put = vi.spyOn(api, 'put').mockResolvedValue({ data: { images: [] } })
    const user = userEvent.setup()
    setup()
    expect(screen.getByText('Copertă')).toBeInTheDocument()
    expect(screen.getByText('2 / 10 · prima este coperta')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Mută fotografia 1 la stânga' })).toBeDisabled()

    await user.click(screen.getByRole('button', { name: 'Mută fotografia 1 la dreapta' }))
    await waitFor(() => expect(put).toHaveBeenCalledWith('/admin/listings/5/images/order', { image_ids: [12, 11] }))
  })

  it('șterge o fotografie după confirmare', async () => {
    const del = vi.spyOn(api, 'delete').mockResolvedValue({ data: { images: [] } })
    const user = userEvent.setup()
    setup()
    await user.click(screen.getByRole('button', { name: 'Șterge fotografia 2' }))
    expect(await screen.findByText('Ștergi fotografia 2?')).toBeInTheDocument()
    expect(del).not.toHaveBeenCalled()
    await user.click(screen.getByRole('button', { name: 'Șterge' }))
    await waitFor(() => expect(del).toHaveBeenCalledWith('/admin/listings/5/images/12'))
  })

  it('încarcă fișierele ca multipart files[]', async () => {
    const post = vi.spyOn(api, 'post').mockResolvedValue({ data: { images: [] } })
    const user = userEvent.setup()
    setup()
    const input = document.body.querySelector('input[type="file"]') as HTMLInputElement
    const file = new File([new Uint8Array([0x89, 0x50, 0x4e, 0x47])], 'poza.png', { type: 'image/png' })
    await user.upload(input, file)
    await waitFor(() => expect(post).toHaveBeenCalled())
    const [url, body, config] = post.mock.calls[0]
    expect(url).toBe('/admin/listings/5/images')
    expect((body as FormData).getAll('files[]')).toHaveLength(1)
    expect(config).toEqual({ headers: { 'Content-Type': 'multipart/form-data' } })
  })
})
