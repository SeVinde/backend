import { BarChart, LineChart } from '@mantine/charts'
import {
  Anchor,
  Avatar,
  Card,
  Chip,
  Grid,
  Group,
  SegmentedControl,
  SimpleGrid,
  Skeleton,
  Stack,
  Table,
  Text,
  ThemeIcon,
  Title,
} from '@mantine/core'
import {
  IconArrowsExchange,
  IconCoins,
  IconEye,
  IconFlag,
  IconMessage,
  IconMessages,
  IconShoppingBagCheck,
  IconSpeakerphone,
  IconStar,
  IconUsers,
  type Icon,
} from '@tabler/icons-react'
import { useQueries, useQuery } from '@tanstack/react-query'
import dayjs from 'dayjs'
import { useMemo, useState, type ReactNode } from 'react'
import { Link } from 'react-router-dom'
import { getOverview, getTimeseries } from '../api/admin'
import type { OverviewStats, Row, TimeseriesMetric, TopCategory } from '../api/types'
import { EnumBadge, Thumb } from '../components/CellValue'
import { PageHeader } from '../components/PageHeader'
import { EmptyState, ErrorState } from '../components/States'
import { formatDateTime, formatNumber, formatPrice, formatRelative, initials } from '../lib/format'
import { embeddedCover } from '../lib/listing'
import { routeFor, tablePath } from '../lib/routes'

const METRICS: { value: TimeseriesMetric; label: string; color: string }[] = [
  { value: 'users', label: 'Utilizatori', color: 'brand.6' },
  { value: 'listings', label: 'Anunțuri', color: 'blue.6' },
  { value: 'messages', label: 'Mesaje', color: 'orange.6' },
  { value: 'offers', label: 'Oferte', color: 'grape.6' },
  { value: 'transactions', label: 'Tranzacții', color: 'teal.6' },
]

interface KpiProps {
  label: string
  value: ReactNode
  sub?: ReactNode
  icon: Icon
  color?: string
  to?: string
}

function Kpi({ label, value, sub, icon: IconCmp, color = 'brand', to }: KpiProps) {
  const body = (
    <Card padding="md" h="100%" style={to ? { cursor: 'pointer' } : undefined}>
      <Group justify="space-between" align="flex-start" wrap="nowrap">
        <Stack gap={4}>
          <Text size="xs" c="dimmed" fw={600} tt="uppercase" style={{ letterSpacing: 0.4 }}>
            {label}
          </Text>
          <Text fz={26} fw={700} className="tabular" style={{ letterSpacing: -0.6, lineHeight: 1.15 }}>
            {value}
          </Text>
          {sub && (
            <Text size="xs" c="dimmed">
              {sub}
            </Text>
          )}
        </Stack>
        <ThemeIcon size={40} radius="lg" variant="light" color={color}>
          <IconCmp size={22} stroke={1.7} />
        </ThemeIcon>
      </Group>
    </Card>
  )
  return to ? (
    <Link to={to} style={{ textDecoration: 'none', color: 'inherit' }}>
      {body}
    </Link>
  ) : (
    body
  )
}

function KpiGrid({ s }: { s: OverviewStats }) {
  const acceptedPct = s.offers_total ? Math.round((s.offers_accepted / s.offers_total) * 100) : 0
  return (
    <SimpleGrid cols={{ base: 2, md: 3, lg: 5 }} spacing="md">
      <Kpi label="Utilizatori" value={formatNumber(s.users_total)} sub={`+${formatNumber(s.users_new_7d)} în ultimele 7 zile`} icon={IconUsers} to={tablePath('users')} />
      <Kpi
        label="Anunțuri"
        value={formatNumber(s.listings_total)}
        sub={`${formatNumber(s.listings_active)} active · +${formatNumber(s.listings_new_7d)} noi (7 zile)`}
        icon={IconSpeakerphone}
        color="blue"
        to={tablePath('listings')}
      />
      <Kpi label="Vândute" value={formatNumber(s.listings_sold)} sub="anunțuri marcate vândute" icon={IconShoppingBagCheck} color="violet" to={`${tablePath('listings')}?status=sold`} />
      <Kpi label="Conversații" value={formatNumber(s.conversations_total)} icon={IconMessages} color="cyan" to={tablePath('conversations')} />
      <Kpi label="Mesaje" value={formatNumber(s.messages_total)} icon={IconMessage} color="orange" to={tablePath('messages')} />
      <Kpi
        label="Oferte"
        value={formatNumber(s.offers_total)}
        sub={`${formatNumber(s.offers_accepted)} acceptate (${acceptedPct}%)`}
        icon={IconArrowsExchange}
        color="grape"
        to={tablePath('offers')}
      />
      <Kpi
        label="Rapoarte deschise"
        value={formatNumber(s.reports_open)}
        sub={s.reports_open > 0 ? 'necesită atenție' : 'nimic de verificat'}
        icon={IconFlag}
        color={s.reports_open > 0 ? 'red' : 'gray'}
        to={`${tablePath('reports')}?status=open`}
      />
      <Kpi
        label="Tranzacții"
        value={formatNumber(s.transactions_total)}
        sub={`volum ${formatPrice(s.transactions_volume)}`}
        icon={IconCoins}
        color="teal"
        to={tablePath('transactions')}
      />
      <Kpi label="Vizualizări" value={formatNumber(s.views_total)} sub="total pe anunțuri" icon={IconEye} color="indigo" />
      <Kpi label="Recenzii" value={formatNumber(s.reviews_total)} icon={IconStar} color="yellow" to={tablePath('reviews')} />
    </SimpleGrid>
  )
}

function ActivityChart() {
  const [metrics, setMetrics] = useState<string[]>(['users', 'listings', 'messages'])
  const [days, setDays] = useState('30')
  const results = useQueries({
    queries: metrics.map((m) => ({
      queryKey: ['admin', 'timeseries', m, days],
      queryFn: () => getTimeseries(m as TimeseriesMetric, Number(days)),
      staleTime: 60_000,
    })),
  })
  const loading = results.some((r) => r.isLoading)
  const error = results.find((r) => r.isError)?.error

  const data = useMemo(() => {
    const byDate = new Map<string, Record<string, number | string>>()
    const n = Number(days)
    for (let i = n - 1; i >= 0; i--) {
      const d = dayjs().subtract(i, 'day').format('YYYY-MM-DD')
      byDate.set(d, { date: dayjs(d).format('DD.MM') })
    }
    metrics.forEach((m, idx) => {
      for (const p of results[idx]?.data?.points ?? []) {
        const key = dayjs(p.date).format('YYYY-MM-DD')
        const entry = byDate.get(key) ?? { date: dayjs(p.date).format('DD.MM') }
        entry[m] = p.value
        byDate.set(key, entry)
      }
    })
    const rows = [...byDate.entries()].sort(([a], [b]) => a.localeCompare(b)).map(([, v]) => v)
    for (const row of rows) for (const m of metrics) if (row[m] === undefined) row[m] = 0
    return rows
  }, [results, metrics, days])

  return (
    <Card h="100%">
      <Group justify="space-between" mb="md" gap="sm">
        <Title order={4}>Activitate</Title>
        <SegmentedControl
          size="xs"
          radius="xl"
          value={days}
          onChange={setDays}
          data={[
            { value: '7', label: '7 zile' },
            { value: '30', label: '30 zile' },
            { value: '90', label: '90 zile' },
          ]}
        />
      </Group>
      <Chip.Group multiple value={metrics} onChange={(v) => v.length && setMetrics(v)}>
        <Group gap={6} mb="md">
          {METRICS.map((m) => (
            <Chip key={m.value} value={m.value} size="xs" color={m.color.split('.')[0]}>
              {m.label}
            </Chip>
          ))}
        </Group>
      </Chip.Group>
      {error ? (
        <ErrorState error={error} />
      ) : loading ? (
        <Skeleton h={280} radius="lg" />
      ) : (
        <LineChart
          h={280}
          data={data}
          dataKey="date"
          series={METRICS.filter((m) => metrics.includes(m.value)).map((m) => ({ name: m.value, label: m.label, color: m.color }))}
          curveType="monotone"
          withLegend
          withDots={Number(days) <= 30}
          strokeWidth={2}
          gridAxis="y"
          tickLine="none"
          valueFormatter={(v) => formatNumber(v)}
        />
      )}
    </Card>
  )
}

function categoryName(c: TopCategory['category']): string {
  return typeof c === 'string' ? c : c?.name ?? '—'
}

function TopCategoriesChart({ items }: { items: TopCategory[] }) {
  const data = items.slice(0, 8).map((t) => ({ category: categoryName(t.category), count: t.count }))
  return (
    <Card h="100%">
      <Title order={4} mb="md">
        Top categorii
      </Title>
      {data.length === 0 ? (
        <EmptyState title="Nicio categorie cu anunțuri" />
      ) : (
        <BarChart
          h={Math.max(220, data.length * 38)}
          data={data}
          dataKey="category"
          orientation="vertical"
          yAxisProps={{ width: 120 }}
          series={[{ name: 'count', label: 'Anunțuri', color: 'brand.6' }]}
          gridAxis="x"
          tickLine="none"
          barProps={{ radius: 6 }}
          valueFormatter={(v) => formatNumber(v)}
        />
      )}
    </Card>
  )
}

function str(v: unknown): string {
  return v === null || v === undefined ? '' : String(v)
}

function LatestListings({ rows }: { rows: Row[] }) {
  return (
    <Card p={0} h="100%">
      <Group justify="space-between" p="md" pb="xs">
        <Title order={4}>Ultimele anunțuri</Title>
        <Anchor component={Link} to={tablePath('listings')} size="sm">
          Toate
        </Anchor>
      </Group>
      {rows.length === 0 ? (
        <EmptyState title="Niciun anunț" />
      ) : (
        <Table.ScrollContainer minWidth={480}>
          <Table verticalSpacing="xs" horizontalSpacing="md" highlightOnHover>
            <Table.Tbody>
              {rows.slice(0, 8).map((r) => (
                <Table.Tr key={r.id}>
                  <Table.Td>
                    <Group gap="sm" wrap="nowrap">
                      <Thumb url={embeddedCover(r)} size={36} />
                      <Stack gap={0} style={{ minWidth: 0 }}>
                        <Anchor component={Link} to={routeFor('listings', r.id)} size="sm" fw={600} lineClamp={1}>
                          {str(r.title) || `Anunț #${r.id}`}
                        </Anchor>
                        <Text size="xs" c="dimmed">
                          {formatRelative(str(r.created_at))}
                          {r.city ? ` · ${str(r.city)}` : ''}
                        </Text>
                      </Stack>
                    </Group>
                  </Table.Td>
                  <Table.Td ta="right">
                    <Text size="sm" fw={600} className="tabular" style={{ whiteSpace: 'nowrap' }}>
                      {formatPrice(r.price as number, str(r.currency))}
                    </Text>
                  </Table.Td>
                  <Table.Td ta="right">{r.status ? <EnumBadge column="status" value={str(r.status)} /> : null}</Table.Td>
                </Table.Tr>
              ))}
            </Table.Tbody>
          </Table>
        </Table.ScrollContainer>
      )}
    </Card>
  )
}

function LatestUsers({ rows }: { rows: Row[] }) {
  return (
    <Card p={0} h="100%">
      <Group justify="space-between" p="md" pb="xs">
        <Title order={4}>Ultimii utilizatori</Title>
        <Anchor component={Link} to={tablePath('users')} size="sm">
          Toți
        </Anchor>
      </Group>
      {rows.length === 0 ? (
        <EmptyState title="Niciun utilizator" />
      ) : (
        <Table.ScrollContainer minWidth={420}>
          <Table verticalSpacing="xs" horizontalSpacing="md" highlightOnHover>
            <Table.Tbody>
              {rows.slice(0, 8).map((u) => (
                <Table.Tr key={u.id}>
                  <Table.Td>
                    <Group gap="sm" wrap="nowrap">
                      <Avatar src={str(u.avatar_url) || undefined} radius="xl" size={34} color="brand">
                        {initials(str(u.name))}
                      </Avatar>
                      <Stack gap={0} style={{ minWidth: 0 }}>
                        <Anchor component={Link} to={routeFor('users', u.id)} size="sm" fw={600} lineClamp={1}>
                          {str(u.name) || `Utilizator #${u.id}`}
                        </Anchor>
                        <Text size="xs" c="dimmed" truncate>
                          {str(u.email)}
                        </Text>
                      </Stack>
                    </Group>
                  </Table.Td>
                  <Table.Td ta="right">{u.role ? <EnumBadge column="role" value={str(u.role)} /> : null}</Table.Td>
                  <Table.Td ta="right">
                    <Text size="xs" c="dimmed" style={{ whiteSpace: 'nowrap' }}>
                      {formatDateTime(str(u.created_at))}
                    </Text>
                  </Table.Td>
                </Table.Tr>
              ))}
            </Table.Tbody>
          </Table>
        </Table.ScrollContainer>
      )}
    </Card>
  )
}

export function DashboardPage() {
  const q = useQuery({ queryKey: ['admin', 'overview'], queryFn: getOverview, staleTime: 30_000 })
  const s = q.data

  return (
    <>
      <PageHeader title="Dashboard" description="Privire de ansamblu asupra platformei SeVinde." />
      <Stack gap="lg">
        {q.isError ? (
          <ErrorState error={q.error} onRetry={() => q.refetch()} />
        ) : !s ? (
          <SimpleGrid cols={{ base: 2, md: 3, lg: 5 }} spacing="md">
            {Array.from({ length: 10 }).map((_, i) => (
              <Skeleton key={i} h={104} radius="xl" />
            ))}
          </SimpleGrid>
        ) : (
          <KpiGrid s={s} />
        )}
        <Grid gutter="lg">
          <Grid.Col span={{ base: 12, lg: 8 }}>
            <ActivityChart />
          </Grid.Col>
          <Grid.Col span={{ base: 12, lg: 4 }}>
            {s ? <TopCategoriesChart items={s.top_categories ?? []} /> : <Skeleton h={380} radius="xl" />}
          </Grid.Col>
          <Grid.Col span={{ base: 12, md: 7 }}>
            {s ? <LatestListings rows={s.latest_listings ?? []} /> : <Skeleton h={360} radius="xl" />}
          </Grid.Col>
          <Grid.Col span={{ base: 12, md: 5 }}>
            {s ? <LatestUsers rows={s.latest_users ?? []} /> : <Skeleton h={360} radius="xl" />}
          </Grid.Col>
        </Grid>
      </Stack>
    </>
  )
}
