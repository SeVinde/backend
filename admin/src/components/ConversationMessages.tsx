import { Anchor, Badge, Box, Card, Group, Paper, Skeleton, Stack, Text, Title } from '@mantine/core'
import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router-dom'
import { listAllRows } from '../api/admin'
import type { Row } from '../api/types'
import { formatDateTime, formatPrice } from '../lib/format'
import { routeFor } from '../lib/routes'
import { EnumBadge } from './CellValue'
import { EmptyState, ErrorState } from './States'

function s(v: unknown) {
  return v === null || v === undefined ? '' : String(v)
}

/** Firul de mesaje al unei conversații (cumpărător în stânga, vânzător în dreapta, sistem centrat). */
export function ConversationMessages({ conversation }: { conversation: Row }) {
  const id = conversation.id
  const messages = useQuery({
    queryKey: ['admin', 'messages', 'conversation', id],
    queryFn: () => listAllRows('messages', { conversation_id: id, sort: 'id', order: 'asc' }),
  })
  const offers = useQuery({
    queryKey: ['admin', 'offers', 'conversation', id],
    queryFn: () => listAllRows('offers', { conversation_id: id, sort: 'id', order: 'asc' }),
  })
  const offerById = new Map((offers.data ?? []).map((o) => [o.id, o]))
  const sellerId = conversation.seller_id

  return (
    <Stack gap="sm">
      <Group justify="space-between">
        <Title order={5}>Mesaje ({messages.data?.length ?? '…'})</Title>
        <Anchor component={Link} to={`/messages?conversation_id=${id}`} size="sm">
          Deschide în tabel
        </Anchor>
      </Group>
      {messages.isError && <ErrorState error={messages.error} onRetry={() => messages.refetch()} />}
      {messages.isLoading && (
        <Stack>
          {Array.from({ length: 5 }).map((_, i) => (
            <Skeleton key={i} h={40} w={i % 2 ? '60%' : '70%'} ml={i % 2 ? 'auto' : 0} radius="lg" />
          ))}
        </Stack>
      )}
      {messages.data?.length === 0 && <EmptyState title="Niciun mesaj" />}
      <Box p="sm" style={{ background: 'var(--sv-bg)', borderRadius: 18 }}>
        <Stack gap={8}>
          {messages.data?.map((m) => {
            if (m.type === 'system' || m.sender_id === null || m.sender_id === undefined)
              return (
                <Group key={m.id} justify="center">
                  <Badge variant="light" color="brand" size="lg" style={{ textTransform: 'none', fontWeight: 500 }}>
                    {s(m.text)}
                  </Badge>
                </Group>
              )
            const fromSeller = m.sender_id === sellerId
            const offer = m.offer_id ? offerById.get(m.offer_id as number) : undefined
            return (
              <Group key={m.id} justify={fromSeller ? 'flex-end' : 'flex-start'}>
                <Stack gap={2} maw="78%" align={fromSeller ? 'flex-end' : 'flex-start'}>
                  {m.type === 'offer' ? (
                    <Card padding="sm" w={240} withBorder>
                      <Text size="xs" c="dimmed" fw={600} tt="uppercase">
                        {fromSeller ? 'Contraofertă vânzător' : 'Ofertă cumpărător'}
                      </Text>
                      <Text fz={22} fw={700} className="tabular">
                        {offer ? formatPrice(offer.amount as number, s(offer.currency)) : s(m.text)}
                      </Text>
                      <Group justify="space-between" mt={4}>
                        {offer?.status ? <EnumBadge column="status" value={s(offer.status)} /> : <span />}
                        {Boolean(m.offer_id) && (
                          <Anchor component={Link} to={routeFor('offers', s(m.offer_id))} size="xs">
                            #{s(m.offer_id)}
                          </Anchor>
                        )}
                      </Group>
                    </Card>
                  ) : (
                    <Paper
                      px="md"
                      py={8}
                      radius={16}
                      style={{
                        background: fromSeller ? 'var(--mantine-primary-color-filled)' : 'var(--sv-surf)',
                        color: fromSeller ? 'var(--mantine-primary-color-contrast)' : undefined,
                        border: fromSeller ? undefined : '1px solid var(--sv-line)',
                      }}
                    >
                      <Text size="sm" style={{ whiteSpace: 'pre-wrap', wordBreak: 'break-word' }}>
                        {s(m.text)}
                      </Text>
                    </Paper>
                  )}
                  <Text size="10px" c="dimmed">
                    {fromSeller ? 'Vânzător' : 'Cumpărător'} · {formatDateTime(s(m.created_at))}
                    {m.read_at ? ' · citit' : ''}
                  </Text>
                </Stack>
              </Group>
            )
          })}
        </Stack>
      </Box>
    </Stack>
  )
}
