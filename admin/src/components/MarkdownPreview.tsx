import { Text, TypographyStylesProvider } from '@mantine/core'
import { useMemo } from 'react'
import { renderMarkdown } from '../lib/markdown'

/** Previzualizarea unui conținut Markdown (paginile legale / de ajutor). */
export function MarkdownPreview({ source, minHeight }: { source: string; minHeight?: number }) {
  const html = useMemo(() => renderMarkdown(source), [source])
  if (!source.trim())
    return (
      <Text size="sm" c="dimmed">
        Conținut gol.
      </Text>
    )
  return (
    <TypographyStylesProvider className="sv-markdown" style={{ minHeight }} data-testid="markdown-preview">
      <div dangerouslySetInnerHTML={{ __html: html }} />
    </TypographyStylesProvider>
  )
}
