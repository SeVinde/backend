import { Anchor, Avatar, Button, Group, Menu, Stack, Text, Title } from '@mantine/core'
import { modals } from '@mantine/modals'
import { IconBan, IconCircleCheck, IconListDetails, IconMessages, IconShieldStar, IconStar } from '@tabler/icons-react'
import { Link } from 'react-router-dom'
import { banUser, makeAdmin, unbanUser } from '../api/admin'
import type { Row } from '../api/types'
import { EnumBadge } from '../components/CellValue'
import { TableManager, type RowActionContext } from '../components/TableManager'
import { initials } from '../lib/format'
import { tablePath } from '../lib/routes'

function s(v: unknown) {
  return v === null || v === undefined ? '' : String(v)
}

function confirmBan(row: Row, ctx: RowActionContext) {
  modals.openConfirmModal({
    title: `Blochezi utilizatorul ${s(row.name) || `#${row.id}`}?`,
    children: <Text size="sm">Utilizatorul nu se va mai putea autentifica, iar sesiunile active vor fi revocate.</Text>,
    labels: { confirm: 'Blochează', cancel: 'Anulează' },
    confirmProps: { color: 'red' },
    onConfirm: () => void ctx.run(() => banUser(row.id), 'Utilizator blocat.'),
  })
}

function confirmMakeAdmin(row: Row, ctx: RowActionContext) {
  modals.openConfirmModal({
    title: `Faci administrator pe ${s(row.name) || `#${row.id}`}?`,
    children: <Text size="sm">Utilizatorul va avea acces complet la panoul de administrare.</Text>,
    labels: { confirm: 'Fă admin', cancel: 'Anulează' },
    onConfirm: () => void ctx.run(() => makeAdmin(row.id), 'Utilizatorul este acum administrator.'),
  })
}

function UserMenuActions({ row, ctx }: { row: Row; ctx: RowActionContext }) {
  if (row.deleted_at) return null
  return (
    <>
      {row.status === 'banned' ? (
        <Menu.Item leftSection={<IconCircleCheck size={16} />} onClick={() => void ctx.run(() => unbanUser(row.id), 'Utilizator deblocat.')}>
          Deblochează
        </Menu.Item>
      ) : (
        <Menu.Item leftSection={<IconBan size={16} />} color="orange" onClick={() => confirmBan(row, ctx)}>
          Blochează (ban)
        </Menu.Item>
      )}
      {row.role !== 'admin' && (
        <Menu.Item leftSection={<IconShieldStar size={16} />} onClick={() => confirmMakeAdmin(row, ctx)}>
          Fă admin
        </Menu.Item>
      )}
      <Menu.Item leftSection={<IconListDetails size={16} />} component={Link} to={`${tablePath('listings')}?user_id=${row.id}`}>
        Anunțurile utilizatorului
      </Menu.Item>
    </>
  )
}

function UserButtons({ row, ctx }: { row: Row; ctx: RowActionContext }) {
  if (row.deleted_at) return null
  return (
    <>
      {row.status === 'banned' ? (
        <Button size="xs" variant="light" leftSection={<IconCircleCheck size={14} />} onClick={() => void ctx.run(() => unbanUser(row.id), 'Utilizator deblocat.')}>
          Deblochează
        </Button>
      ) : (
        <Button size="xs" variant="light" color="orange" leftSection={<IconBan size={14} />} onClick={() => confirmBan(row, ctx)}>
          Ban
        </Button>
      )}
      {row.role !== 'admin' && (
        <Button size="xs" variant="light" color="grape" leftSection={<IconShieldStar size={14} />} onClick={() => confirmMakeAdmin(row, ctx)}>
          Fă admin
        </Button>
      )}
    </>
  )
}

function UserLinks({ row }: { row: Row }) {
  const links = [
    { label: 'Anunțuri', to: `${tablePath('listings')}?user_id=${row.id}`, icon: IconListDetails },
    { label: 'Conversații (cumpărător)', to: `${tablePath('conversations')}?buyer_id=${row.id}`, icon: IconMessages },
    { label: 'Conversații (vânzător)', to: `${tablePath('conversations')}?seller_id=${row.id}`, icon: IconMessages },
    { label: 'Recenzii primite', to: `${tablePath('reviews')}?seller_id=${row.id}`, icon: IconStar },
  ]
  return (
    <Stack gap={6}>
      <Title order={5}>Activitate</Title>
      <Group gap="md">
        {links.map((l) => (
          <Anchor key={l.to} component={Link} to={l.to} size="sm">
            <Group gap={4} wrap="nowrap">
              <l.icon size={14} />
              {l.label}
            </Group>
          </Anchor>
        ))}
      </Group>
    </Stack>
  )
}

export function UsersPage() {
  return (
    <TableManager
      table="users"
      description="Conturi, roluri și statusuri. Blochează conturile abuzive sau acordă drepturi de administrator."
      columns={['id', 'name', 'email', 'phone', 'city', 'role', 'status', 'email_verified', 'last_login_at', 'created_at']}
      filterColumns={['role', 'status', 'email_verified']}
      defaultSort={{ sort: 'created_at', order: 'desc' }}
      renderers={{
        name: (row) => (
          <Group gap="sm" wrap="nowrap">
            <Avatar src={s(row.avatar_url) || undefined} size={32} radius="xl" color="brand">
              {initials(s(row.name))}
            </Avatar>
            <Text size="sm" fw={600} lineClamp={1}>
              {s(row.name) || '—'}
            </Text>
          </Group>
        ),
        role: (row) => <EnumBadge column="role" value={s(row.role)} />,
        status: (row) => <EnumBadge column="status" value={s(row.status)} />,
      }}
      rowActions={(row, ctx) => <UserMenuActions row={row} ctx={ctx} />}
      viewActions={(row, ctx) => <UserButtons row={row} ctx={ctx} />}
      viewExtra={(row) => <UserLinks row={row} />}
    />
  )
}
