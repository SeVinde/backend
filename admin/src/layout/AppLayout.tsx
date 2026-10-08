import {
  ActionIcon,
  AppShell,
  Avatar,
  Burger,
  Center,
  Group,
  Loader,
  Menu,
  NavLink,
  ScrollArea,
  Text,
  Tooltip,
  UnstyledButton,
  useComputedColorScheme,
  useMantineColorScheme,
} from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconChevronDown, IconLogout, IconMoon, IconSun } from '@tabler/icons-react'
import { Suspense } from 'react'
import { Link, Outlet, useLocation } from 'react-router-dom'
import { useAuth } from '../auth/context'
import { Logo } from '../components/Logo'
import { initials } from '../lib/format'
import { GlobalSearch } from './GlobalSearch'
import { NAV_GROUPS } from './nav'

export function ThemeToggle() {
  const { setColorScheme } = useMantineColorScheme()
  const computed = useComputedColorScheme('light', { getInitialValueInEffect: false })
  const next = computed === 'dark' ? 'light' : 'dark'
  return (
    <Tooltip label={computed === 'dark' ? 'Temă luminoasă' : 'Temă întunecată'}>
      <ActionIcon variant="default" size="lg" radius="xl" aria-label="Schimbă tema" onClick={() => setColorScheme(next)}>
        {computed === 'dark' ? <IconSun size={18} /> : <IconMoon size={18} />}
      </ActionIcon>
    </Tooltip>
  )
}

export function AppLayout() {
  const [opened, { toggle, close }] = useDisclosure()
  const { user, logout } = useAuth()
  const location = useLocation()

  const isActive = (path: string) => (path === '/' ? location.pathname === '/' : location.pathname.startsWith(path))

  return (
    <AppShell
      header={{ height: 64 }}
      navbar={{ width: 260, breakpoint: 'sm', collapsed: { mobile: !opened } }}
      padding="lg"
      styles={{
        main: { background: 'var(--sv-bg)' },
        header: { background: 'var(--sv-surf)', borderColor: 'var(--sv-line)' },
        navbar: { background: 'var(--sv-surf)', borderColor: 'var(--sv-line)' },
      }}
    >
      <AppShell.Header px="md">
        <Group h="100%" justify="space-between" wrap="nowrap" gap="md">
          <Group gap="sm" wrap="nowrap" w={{ base: 'auto', sm: 228 }}>
            <Burger opened={opened} onClick={toggle} hiddenFrom="sm" size="sm" aria-label="Meniu" />
            <Link to="/" style={{ textDecoration: 'none', color: 'inherit' }} onClick={close}>
              <Logo size={30} suffix="admin" />
            </Link>
          </Group>
          <Group style={{ flex: 1 }} visibleFrom="xs">
            <GlobalSearch />
          </Group>
          <Group gap="xs" wrap="nowrap">
            <ThemeToggle />
            <Menu shadow="md" width={220} position="bottom-end">
              <Menu.Target>
                <UnstyledButton aria-label="Meniu utilizator">
                  <Group gap={8} wrap="nowrap">
                    <Avatar src={user?.avatar_url || undefined} radius="xl" size={34} color="brand">
                      {initials(user?.name)}
                    </Avatar>
                    <Text size="sm" fw={600} visibleFrom="md" maw={140} truncate>
                      {user?.name}
                    </Text>
                    <IconChevronDown size={14} />
                  </Group>
                </UnstyledButton>
              </Menu.Target>
              <Menu.Dropdown>
                <Menu.Label>
                  <Text size="sm" fw={600} c="var(--mantine-color-text)" truncate>
                    {user?.name}
                  </Text>
                  <Text size="xs" c="dimmed" truncate>
                    {user?.email}
                  </Text>
                </Menu.Label>
                <Menu.Divider />
                <Menu.Item color="red" leftSection={<IconLogout size={16} />} onClick={() => void logout()}>
                  Deconectare
                </Menu.Item>
              </Menu.Dropdown>
            </Menu>
          </Group>
        </Group>
      </AppShell.Header>

      <AppShell.Navbar p="sm">
        <AppShell.Section hiddenFrom="xs" mb="sm">
          <GlobalSearch />
        </AppShell.Section>
        <AppShell.Section grow component={ScrollArea} type="scroll">
          <nav aria-label="Navigare principală">
            {NAV_GROUPS.map((group) => (
              <div key={group.label ?? 'main'}>
                {group.label && <div className="sv-nav-group">{group.label}</div>}
                {group.items.map((item) => (
                  <NavLink
                    key={item.path}
                    component={Link}
                    to={item.path}
                    label={item.label}
                    leftSection={<item.icon size={18} stroke={1.7} />}
                    active={isActive(item.path)}
                    onClick={close}
                    variant="light"
                    style={{ borderRadius: 12, marginBottom: 2 }}
                    fw={500}
                  />
                ))}
              </div>
            ))}
          </nav>
        </AppShell.Section>
        <AppShell.Section pt="sm">
          <Text size="xs" c="dimmed" px="xs">
            SeVinde Admin · v0.1
          </Text>
        </AppShell.Section>
      </AppShell.Navbar>

      <AppShell.Main>
        <div style={{ maxWidth: 1440, margin: '0 auto' }}>
          <Suspense
            fallback={
              <Center py={80}>
                <Loader />
              </Center>
            }
          >
            <Outlet />
          </Suspense>
        </div>
      </AppShell.Main>
    </AppShell>
  )
}
