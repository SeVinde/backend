import { describe, expect, it } from 'vitest'
import { renderMarkdown } from './markdown'

describe('renderMarkdown', () => {
  it('randează titluri, liste, tabele și linkuri', () => {
    const html = renderMarkdown('# Titlu\n\n- unu\n- **doi**\n\n| a | b |\n|---|---|\n| 1 | 2 |\n\n[Termeni](terms)')
    expect(html).toContain('<h1>Titlu</h1>')
    expect(html).toContain('<li><strong>doi</strong></li>')
    expect(html).toContain('<table>')
    expect(html).toContain('<a target="_blank" rel="noopener noreferrer" href="terms">Termeni</a>')
  })

  it('elimină scripturile și handler-ele de evenimente', () => {
    const html = renderMarkdown('Salut <script>alert(1)</script><img src="x" onerror="alert(2)"> [x](javascript:alert(3))')
    expect(html).not.toContain('<script')
    expect(html).not.toContain('onerror')
    expect(html).not.toContain('javascript:')
  })
})
