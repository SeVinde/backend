import { Alert, Button, Center, Skeleton, Stack, Table, Text, ThemeIcon } from '@mantine/core'
import { IconAlertTriangle, IconDatabaseOff, IconRefresh } from '@tabler/icons-react'
import type { ReactNode } from 'react'

export function EmptyState({ title = 'Nicio înregistrare', description, action }: { title?: string; description?: ReactNode; action?: ReactNode }) {
  return (
    <Center py={48}>
      <Stack align="center" gap={8} maw={360} ta="center">
        <ThemeIcon size={52} radius="xl" variant="light" color="gray">
          <IconDatabaseOff size={26} />
        </ThemeIcon>
        <Text fw={600}>{title}</Text>
        {description && (
          <Text size="sm" c="dimmed">
            {description}
          </Text>
        )}
        {action}
      </Stack>
    </Center>
  )
}

export function ErrorState({ error, onRetry }: { error: unknown; onRetry?: () => void }) {
  const message = error instanceof Error ? error.message : 'A apărut o eroare.'
  return (
    <Alert color="red" variant="light" radius="lg" icon={<IconAlertTriangle size={18} />} title="Nu am putut încărca datele">
      <Stack gap="xs" align="flex-start">
        <Text size="sm">{message}</Text>
        {onRetry && (
          <Button size="xs" variant="white" color="red" leftSection={<IconRefresh size={14} />} onClick={onRetry}>
            Reîncearcă
          </Button>
        )}
      </Stack>
    </Alert>
  )
}

export function TableSkeleton({ rows = 8, cols = 6 }: { rows?: number; cols?: number }) {
  return (
    <Table>
      <Table.Tbody>
        {Array.from({ length: rows }).map((_, r) => (
          <Table.Tr key={r}>
            {Array.from({ length: cols }).map((__, c) => (
              <Table.Td key={c}>
                <Skeleton height={14} radius="sm" width={c === 0 ? 40 : `${60 + ((r * 7 + c * 13) % 35)}%`} />
              </Table.Td>
            ))}
          </Table.Tr>
        ))}
      </Table.Tbody>
    </Table>
  )
}
