import { Button, Card, Code, Group, Text, Title } from '@mantine/core'
import { IconEye, IconEyeOff } from '@tabler/icons-react'
import { updateRow } from '../api/admin'
import type { Row } from '../api/types'
import { MarkdownPreview } from '../components/MarkdownPreview'
import { TableManager } from '../components/TableManager'
import { formatNumber } from '../lib/format'

function s(v: unknown) {
  return v === null || v === undefined ? '' : String(v)
}

export function PagesPage() {
  return (
    <TableManager
      table="pages"
      description={
        <>
          Paginile de conținut afișate în aplicații (termeni, confidențialitate, ajutor, despre). Conținutul se scrie în Markdown;
          doar paginile publicate sunt servite public la <Code>GET /api/v1/pages/:slug</Code>.
        </>
      }
      columns={['id', 'slug', 'title', 'is_published', 'sort_order', 'updated_at']}
      filterColumns={['is_published']}
      defaultSort={{ sort: 'sort_order', order: 'asc' }}
      createDefaults={{ is_published: true }}
      viewSize="xl"
      viewHiddenFields={['body']}
      renderers={{
        slug: (row) => <Code>{s(row.slug)}</Code>,
        title: (row) => (
          <Text size="sm" fw={600}>
            {s(row.title)}
          </Text>
        ),
      }}
      viewActions={(row: Row, ctx) => (
        <Button
          size="xs"
          variant="light"
          color={row.is_published ? 'orange' : 'green'}
          leftSection={row.is_published ? <IconEyeOff size={14} /> : <IconEye size={14} />}
          onClick={() =>
            void ctx.run(
              () => updateRow('pages', row.id, { is_published: !row.is_published }),
              row.is_published ? 'Pagina a fost ascunsă.' : 'Pagina a fost publicată.',
            )
          }
        >
          {row.is_published ? 'Ascunde' : 'Publică'}
        </Button>
      )}
      viewExtra={(row) => (
        <Card padding="lg" withBorder>
          <Group justify="space-between" mb="sm">
            <Title order={5}>Previzualizare</Title>
            <Text size="xs" c="dimmed">
              {formatNumber(s(row.body).length)} caractere Markdown
            </Text>
          </Group>
          <MarkdownPreview source={s(row.body)} />
        </Card>
      )}
    />
  )
}
