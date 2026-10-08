import {
  Anchor,
  AspectRatio,
  Avatar,
  Badge,
  Button,
  Card,
  Drawer,
  Group,
  Image,
  ScrollArea,
  SimpleGrid,
  Skeleton,
  Stack,
  Table,
  Text,
  Title,
  UnstyledButton,
} from '@mantine/core'
import { IconArrowBackUp, IconCheck, IconEdit, IconEye, IconHeart, IconMapPin, IconPhoto, IconRocket, IconTrash, IconTrashX, IconX } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { Link } from 'react-router-dom'
import { approveListing, getRow, promoteListing, removeListing } from '../api/admin'
import { formatDateTime, formatNumber, formatPrice, initials } from '../lib/format'
import { routeFor } from '../lib/routes'
import { enumLabel } from '../lib/schema'
import { EnumBadge } from './CellValue'
import { approveLabel, embeddedCover } from '../lib/listing'
import type { PhotoItem } from '../lib/photos'
import { ListingPhotos } from './ListingPhotos'
import { ErrorState } from './States'
import type { RowActionContext } from './TableManager'

function s(v: unknown) {
  return v === null || v === undefined ? '' : String(v)
}

interface Props {
  id: number
  onClose: () => void
  ctx: RowActionContext
}

export function ListingPreviewDrawer({ id, onClose, ctx }: Props) {
  const [active, setActive] = useState(0)
  const listing = useQuery({ queryKey: ['admin', 'listings', 'row', id], queryFn: () => getRow('listings', id) })
  const row = listing.data
  const sellerId = row?.user_id as number | undefined
  const seller = useQuery({
    queryKey: ['admin', 'users', 'row', sellerId],
    queryFn: () => getRow('users', sellerId!),
    enabled: Boolean(sellerId),
  })
  const categoryId = row?.category_id as number | undefined
  // `GET /admin/listings/:id` preîncarcă `images` și `specs` (ordonate după sort_order).
  const bySort = (a: { sort_order?: number }, b: { sort_order?: number }) => (a.sort_order ?? 0) - (b.sort_order ?? 0)
  const rowImages = [...((row?.images as PhotoItem[] | undefined) ?? [])].sort(bySort)
  const imageUrls: string[] = rowImages.length ? rowImages.map((i) => i.url) : row && embeddedCover(row) ? [embeddedCover(row)!] : []
  const specRows = [...((row?.specs as { key: string; value: string; sort_order?: number }[] | undefined) ?? [])].sort(bySort)
  const deleted = Boolean(row?.deleted_at)

  return (
    <Drawer
      opened
      onClose={onClose}
      position="right"
      size="xl"
      title={
        <Text fw={700} fz="lg">
          Previzualizare anunț{' '}
          <Text span className="mono" c="dimmed">
            {row?.ref ? s(row.ref) : `#${id}`}
          </Text>
        </Text>
      }
      scrollAreaComponent={ScrollArea.Autosize}
    >
      {listing.isError && <ErrorState error={listing.error} onRetry={() => listing.refetch()} />}
      {listing.isLoading && (
        <Stack>
          <Skeleton h={320} radius="lg" />
          <Skeleton h={28} w="40%" />
          <Skeleton h={18} />
          <Skeleton h={18} w="70%" />
        </Stack>
      )}
      {row && (
        <Stack gap="lg">
          {/* Acțiuni */}
          <Group gap="xs">
            {approveLabel(row) && (
              <Button size="xs" leftSection={<IconCheck size={14} />} onClick={() => void ctx.run(() => approveListing(row.id), 'Anunț activat.')}>
                {approveLabel(row)}
              </Button>
            )}
            {!deleted && row.status !== 'removed' && (
              <Button size="xs" variant="light" color="orange" leftSection={<IconX size={14} />} onClick={() => void ctx.run(() => removeListing(row.id), 'Anunț eliminat.')}>
                Elimină
              </Button>
            )}
            {!deleted && (
              <Button
                size="xs"
                variant="light"
                color="grape"
                leftSection={<IconRocket size={14} />}
                onClick={() => void ctx.run(() => promoteListing(row.id), row.is_promoted ? 'Promovare oprită.' : 'Anunț promovat.')}
              >
                {row.is_promoted ? 'Oprește promovarea' : 'Promovează'}
              </Button>
            )}
            <Button size="xs" variant="default" leftSection={<IconEdit size={14} />} onClick={() => ctx.openEdit(row)}>
              Editează
            </Button>
            {deleted ? (
              <>
                <Button size="xs" variant="light" color="teal" leftSection={<IconArrowBackUp size={14} />} onClick={() => ctx.restore(row)}>
                  Restaurează
                </Button>
                <Button size="xs" variant="subtle" color="red" leftSection={<IconTrashX size={14} />} onClick={() => ctx.confirmDelete(row, true)}>
                  Șterge definitiv
                </Button>
              </>
            ) : (
              <Button size="xs" variant="subtle" color="red" leftSection={<IconTrash size={14} />} onClick={() => ctx.confirmDelete(row)}>
                Șterge
              </Button>
            )}
          </Group>

          {/* Galerie */}
          <Stack gap="xs">
            <AspectRatio ratio={16 / 10}>
              {imageUrls.length ? (
                <Image src={imageUrls[Math.min(active, imageUrls.length - 1)]} radius="lg" fit="cover" alt={s(row.title)} />
              ) : (
                <Card className="sv-thumb-placeholder" radius="lg" withBorder={false} shadow="none">
                  <Stack align="center" justify="center" h="100%" c="dimmed">
                    <IconPhoto size={40} />
                    <Text size="sm">Fără imagini</Text>
                  </Stack>
                </Card>
              )}
            </AspectRatio>
            {imageUrls.length > 1 && (
              <SimpleGrid cols={{ base: 5, sm: 8 }} spacing={6}>
                {imageUrls.map((url, i) => (
                  <UnstyledButton
                    key={url + i}
                    onClick={() => setActive(i)}
                    aria-label={`Imaginea ${i + 1}`}
                    style={{ outline: i === active ? '2px solid var(--mantine-primary-color-filled)' : undefined, borderRadius: 10 }}
                  >
                    <Image src={url} h={52} radius="md" fit="cover" alt="" />
                  </UnstyledButton>
                ))}
              </SimpleGrid>
            )}
            {imageUrls.length > 0 && (
              <Text size="xs" c="dimmed" ta="center">
                {Math.min(active, imageUrls.length - 1) + 1} / {imageUrls.length}
              </Text>
            )}
          </Stack>

          {/* Fotografii: upload / ștergere / ordine */}
          <ListingPhotos listingId={row.id} photos={rowImages} run={ctx.run} />

          {/* Antet */}
          <Stack gap={6}>
            <Group gap="xs">
              <EnumBadge column="status" value={s(row.status)} size="md" />
              {deleted && (
                <Badge color="red" size="md" variant="filled">
                  Șters {formatDateTime(s(row.deleted_at))}
                </Badge>
              )}
              {Boolean(row.is_promoted) && (
                <Badge color="grape" size="md" leftSection={<IconRocket size={12} />}>
                  Promovat
                </Badge>
              )}
              {Boolean(row.accepts_offers) && (
                <Badge color="brand" size="md">
                  Acceptă oferte
                </Badge>
              )}
              {row.condition ? <Badge color="gray" size="md">{enumLabel('condition', s(row.condition))}</Badge> : null}
            </Group>
            <Text fz={30} fw={700} className="tabular" style={{ letterSpacing: -0.8 }}>
              {formatPrice(row.price as number, s(row.currency))}
            </Text>
            <Title order={3} fz={20}>
              {s(row.title)}
            </Title>
            <Group gap="md" c="dimmed">
              <Group gap={4}>
                <IconMapPin size={14} />
                <Text size="sm">{[s(row.city), s(row.area)].filter(Boolean).join(', ') || '—'}</Text>
              </Group>
              <Group gap={4}>
                <IconEye size={14} />
                <Text size="sm">{formatNumber(row.views_count as number)} vizualizări</Text>
              </Group>
              <Group gap={4}>
                <IconHeart size={14} />
                <Text size="sm">{formatNumber(row.favorites_count as number)}</Text>
              </Group>
            </Group>
            <Text size="sm" c="dimmed">
              Categorie:{' '}
              {categoryId ? (
                <Anchor component={Link} to={routeFor('categories', categoryId)} size="sm">
                  {s(row.category_name) || `#${categoryId}`}
                </Anchor>
              ) : (
                '—'
              )}{' '}
              · Publicat: {formatDateTime(s(row.published_at))} · Expiră: {formatDateTime(s(row.expires_at))}
            </Text>
          </Stack>

          {/* Specificații */}
          <Card padding="md">
            <Title order={5} mb="xs">
              Specificații
            </Title>
            {specRows.length === 0 ? (
              <Text size="sm" c="dimmed">
                Nicio specificație.
              </Text>
            ) : (
              <Table verticalSpacing={6}>
                <Table.Tbody>
                  {specRows.map((sp, i) => (
                    <Table.Tr key={`${sp.key}-${i}`}>
                      <Table.Td c="dimmed" w="45%">
                        {sp.key}
                      </Table.Td>
                      <Table.Td fw={500}>{sp.value}</Table.Td>
                    </Table.Tr>
                  ))}
                </Table.Tbody>
              </Table>
            )}
          </Card>

          {/* Descriere */}
          <Card padding="md">
            <Title order={5} mb="xs">
              Descriere
            </Title>
            <Text size="sm" style={{ whiteSpace: 'pre-wrap' }}>
              {s(row.description) || '—'}
            </Text>
          </Card>

          {/* Vânzător */}
          <Card padding="md">
            <Title order={5} mb="sm">
              Vânzător
            </Title>
            {seller.isLoading ? (
              <Skeleton h={44} />
            ) : (
              <Group justify="space-between">
                <Group gap="sm">
                  <Avatar src={s(seller.data?.avatar_url) || undefined} radius="xl" size={44} color="brand">
                    {initials(s(seller.data?.name))}
                  </Avatar>
                  <Stack gap={0}>
                    <Text fw={600}>{s(seller.data?.name) || `Utilizator #${sellerId ?? '—'}`}</Text>
                    <Text size="xs" c="dimmed">
                      {[s(seller.data?.email), s(seller.data?.phone), s(seller.data?.city)].filter(Boolean).join(' · ')}
                    </Text>
                  </Stack>
                </Group>
                {sellerId && (
                  <Group gap="xs">
                    {seller.data?.status ? <EnumBadge column="status" value={s(seller.data.status)} /> : null}
                    <Button component={Link} to={routeFor('users', sellerId)} size="xs" variant="light">
                      Vezi profilul
                    </Button>
                  </Group>
                )}
              </Group>
            )}
          </Card>

          <Text size="xs" c="dimmed">
            Creat {formatDateTime(s(row.created_at))} · Actualizat {formatDateTime(s(row.updated_at))}
            {row.buyer_id ? (
              <>
                {' '}
                · Cumpărător:{' '}
                <Anchor component={Link} to={routeFor('users', s(row.buyer_id))} size="xs">
                  #{s(row.buyer_id)} {s(row.buyer_name)}
                </Anchor>
              </>
            ) : null}
          </Text>
        </Stack>
      )}
    </Drawer>
  )
}
