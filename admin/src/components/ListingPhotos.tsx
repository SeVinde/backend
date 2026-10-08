import { ActionIcon, AspectRatio, Badge, Card, Group, Image, SimpleGrid, Stack, Text, Title, Tooltip } from '@mantine/core'
import { Dropzone, type FileRejection } from '@mantine/dropzone'
import { modals } from '@mantine/modals'
import { notifications } from '@mantine/notifications'
import { IconChevronLeft, IconChevronRight, IconPhotoPlus, IconTrash, IconUpload, IconX } from '@tabler/icons-react'
import { useState } from 'react'
import { deleteListingImage, reorderListingImages, uploadListingImages } from '../api/admin'
import { IMAGE_TYPES, MAX_IMAGE_BYTES, MAX_LISTING_IMAGES, movePhoto, type PhotoItem } from '../lib/photos'
import type { RowActionContext } from './TableManager'

function rejectionMessage(r: FileRejection): string {
  const code = r.errors[0]?.code
  if (code === 'file-too-large') return `${r.file.name}: depășește 8 MB`
  if (code === 'file-invalid-type') return `${r.file.name}: sunt acceptate doar JPG, PNG sau WEBP`
  if (code === 'too-many-files') return `Poți adăuga maxim ${MAX_LISTING_IMAGES} fotografii`
  return `${r.file.name}: ${r.errors[0]?.message ?? 'fișier respins'}`
}

interface Props {
  listingId: number
  photos: PhotoItem[]
  run: RowActionContext['run']
}

/** Secțiunea „Fotografii” din previzualizarea anunțului: upload, ștergere, ordine (prima = copertă). */
export function ListingPhotos({ listingId, photos, run }: Props) {
  const [busy, setBusy] = useState(false)
  const remaining = Math.max(0, MAX_LISTING_IMAGES - photos.length)
  const ids = photos.map((p) => p.id)

  const exec = async (fn: () => Promise<unknown>, message: string) => {
    setBusy(true)
    try {
      await run(fn, message)
    } finally {
      setBusy(false)
    }
  }

  const onDrop = (files: File[]) => {
    if (files.length > remaining) {
      notifications.show({ color: 'red', title: 'Prea multe fotografii', message: `Mai poți adăuga ${remaining} din ${MAX_LISTING_IMAGES}.` })
      return
    }
    void exec(() => uploadListingImages(listingId, files), files.length === 1 ? 'Fotografie încărcată.' : `${files.length} fotografii încărcate.`)
  }

  const onReject = (rejections: FileRejection[]) => {
    notifications.show({
      color: 'red',
      title: 'Fișiere respinse',
      message: rejections.slice(0, 4).map(rejectionMessage).join('\n'),
      autoClose: 6000,
    })
  }

  const move = (index: number, direction: -1 | 1) => {
    const next = movePhoto(ids, index, direction)
    if (next) void exec(() => reorderListingImages(listingId, next), next[0] !== ids[0] ? 'Coperta a fost schimbată.' : 'Ordinea a fost salvată.')
  }

  const confirmDelete = (photo: PhotoItem, index: number) =>
    modals.openConfirmModal({
      title: index === 0 ? 'Ștergi fotografia de copertă?' : `Ștergi fotografia ${index + 1}?`,
      children: (
        <Stack gap="sm">
          <Image src={photo.url} h={160} radius="md" fit="contain" alt="" />
          <Text size="sm">
            Fotografia și fișierul de pe server vor fi șterse definitiv.
            {index === 0 && photos.length > 1 ? ' Următoarea fotografie devine coperta.' : ''}
          </Text>
        </Stack>
      ),
      labels: { confirm: 'Șterge', cancel: 'Anulează' },
      confirmProps: { color: 'red' },
      onConfirm: () => void exec(() => deleteListingImage(listingId, photo.id), 'Fotografie ștearsă.'),
    })

  return (
    <Card padding="md">
      <Group justify="space-between" mb="sm">
        <Title order={5}>Fotografii</Title>
        <Text size="xs" c="dimmed" className="tabular">
          {photos.length} / {MAX_LISTING_IMAGES} · prima este coperta
        </Text>
      </Group>

      {photos.length > 0 && (
        <SimpleGrid cols={{ base: 2, sm: 4 }} spacing="sm" mb="sm" data-testid="listing-photos">
          {photos.map((p, i) => (
            <Stack key={p.id} gap={4}>
              <div className={i === 0 ? 'sv-photo sv-photo-cover' : 'sv-photo'}>
                <AspectRatio ratio={4 / 3}>
                  <Image src={p.url} fit="cover" alt={`Fotografia ${i + 1}`} />
                </AspectRatio>
                {i === 0 && (
                  <Badge size="xs" variant="filled" style={{ position: 'absolute', top: 6, left: 6 }}>
                    Copertă
                  </Badge>
                )}
              </div>
              <Group gap={2} justify="space-between" wrap="nowrap">
                <Group gap={2} wrap="nowrap">
                  <Tooltip label="Mută la stânga">
                    <ActionIcon
                      size="sm"
                      variant="subtle"
                      color="gray"
                      aria-label={`Mută fotografia ${i + 1} la stânga`}
                      disabled={busy || i === 0}
                      onClick={() => move(i, -1)}
                    >
                      <IconChevronLeft size={16} />
                    </ActionIcon>
                  </Tooltip>
                  <Tooltip label="Mută la dreapta">
                    <ActionIcon
                      size="sm"
                      variant="subtle"
                      color="gray"
                      aria-label={`Mută fotografia ${i + 1} la dreapta`}
                      disabled={busy || i === photos.length - 1}
                      onClick={() => move(i, 1)}
                    >
                      <IconChevronRight size={16} />
                    </ActionIcon>
                  </Tooltip>
                </Group>
                <Text size="xs" c="dimmed" className="tabular">
                  {p.width && p.height ? `${p.width}×${p.height}` : `#${i + 1}`}
                </Text>
                <Tooltip label="Șterge">
                  <ActionIcon
                    size="sm"
                    variant="subtle"
                    color="red"
                    aria-label={`Șterge fotografia ${i + 1}`}
                    disabled={busy}
                    onClick={() => confirmDelete(p, i)}
                  >
                    <IconTrash size={15} />
                  </ActionIcon>
                </Tooltip>
              </Group>
            </Stack>
          ))}
        </SimpleGrid>
      )}

      <Dropzone
        onDrop={onDrop}
        onReject={onReject}
        accept={IMAGE_TYPES}
        maxSize={MAX_IMAGE_BYTES}
        maxFiles={remaining || 1}
        multiple
        loading={busy}
        disabled={remaining === 0}
        aria-label="Încarcă fotografii"
        radius="md"
        p="md"
      >
        <Group justify="center" gap="md" mih={64} style={{ pointerEvents: 'none' }}>
          <Dropzone.Accept>
            <IconUpload size={32} stroke={1.5} />
          </Dropzone.Accept>
          <Dropzone.Reject>
            <IconX size={32} stroke={1.5} />
          </Dropzone.Reject>
          <Dropzone.Idle>
            <IconPhotoPlus size={32} stroke={1.5} opacity={0.6} />
          </Dropzone.Idle>
          <Stack gap={2}>
            <Text size="sm" fw={500}>
              {remaining === 0 ? 'Limita de 10 fotografii a fost atinsă' : 'Trage fotografiile aici sau apasă pentru a alege'}
            </Text>
            <Text size="xs" c="dimmed">
              JPG, PNG sau WEBP, maxim 8 MB fiecare · mai poți adăuga {remaining}
            </Text>
          </Stack>
        </Group>
      </Dropzone>
    </Card>
  )
}
