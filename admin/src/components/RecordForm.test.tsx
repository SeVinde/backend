import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { TableSchema } from '../api/types'
import { renderWithProviders } from '../test/utils'
import { RecordForm } from './RecordForm'

const pagesSchema: TableSchema = {
  columns: [
    { name: 'id', type: 'int', editable: false },
    { name: 'slug', label: 'Slug', type: 'string', editable: true, required: true },
    { name: 'title', label: 'Titlu', type: 'string', editable: true, required: true },
    { name: 'body', label: 'Conținut', type: 'text', editable: true, required: true },
    { name: 'is_published', label: 'Publicată', type: 'bool', editable: true },
  ],
}

describe('RecordForm – Markdown', () => {
  it('editează body-ul paginii într-un Textarea mare, cu previzualizare', async () => {
    const onSubmit = vi.fn().mockResolvedValue(undefined)
    const user = userEvent.setup()
    renderWithProviders(
      <RecordForm table="pages" schema={pagesSchema} mode="edit" initial={{ id: 3, slug: 'help', title: 'Ajutor', body: '# Ajutor', is_published: true }} onSubmit={onSubmit} />,
    )
    const editor = screen.getByRole('textbox', { name: 'Conținut' })
    expect(editor.closest('.sv-markdown-editor')).not.toBeNull()
    await user.type(editor, '\n\n## Cum public?\n\n- **pasul 1**')

    await user.click(screen.getByText('Previzualizare'))
    const preview = await screen.findByTestId('markdown-preview')
    expect(preview.querySelector('h2')?.textContent).toBe('Cum public?')
    expect(preview.querySelector('li strong')?.textContent).toBe('pasul 1')

    await user.click(screen.getByRole('button', { name: 'Salvează' }))
    await waitFor(() => expect(onSubmit).toHaveBeenCalledWith({ body: '# Ajutor\n\n## Cum public?\n\n- **pasul 1**' }))
  })
})
