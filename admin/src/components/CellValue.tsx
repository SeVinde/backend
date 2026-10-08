import { Anchor, Avatar, Badge, Code, Group, Image, Text, Tooltip } from '@mantine/core'
import { IconCheck, IconPhoto, IconStarFilled, IconX } from '@tabler/icons-react'
import { Link } from 'react-router-dom'
import type { AdminTable } from '../api/admin'
import type { Row, SchemaColumn } from '../api/types'
import { formatDateTime, formatNumber, formatPrice, truncate } from '../lib/format'
import { enumColor, enumLabel, fieldKind, IMAGE_COLS, MONEY_COLS, relationTable } from '../lib/schema'
import { useAllCategories } from '../lib/hooks'
import { routeFor } from '../lib/routes'

export function Dash() {
  return (
    <Text span c="dimmed">
      —
    </Text>
  )
}

export function EnumBadge({ column, value, size = 'sm' }: { column: string; value: string; size?: 'xs' | 'sm' | 'md' }) {
  return (
    <Badge color={enumColor(column, value)} size={size} variant="light" style={{ textTransform: 'none' }}>
      {enumLabel(column, value)}
    </Badge>
  )
}

export function BoolBadge({ value }: { value: boolean }) {
  return value ? (
    <Badge color="green" size="sm" variant="light" leftSection={<IconCheck size={12} />} style={{ textTransform: 'none' }}>
      Da
    </Badge>
  ) : (
    <Badge color="gray" size="sm" variant="light" leftSection={<IconX size={12} />} style={{ textTransform: 'none' }}>
      Nu
    </Badge>
  )
}

export function Thumb({ url, size = 40, radius = 'md' }: { url?: string | null; size?: number; radius?: string }) {
  if (!url)
    return (
      <Avatar size={size} radius={radius} className="sv-thumb-placeholder" color="gray">
        <IconPhoto size={size * 0.45} />
      </Avatar>
    )
  return <Image src={url} w={size} h={size} radius={radius} fit="cover" alt="" loading="lazy" />
}

/** Caută un obiect încorporat pentru o coloană relațională (ex. `user_id` → `row.user`). */
function embeddedLabel(row: Row, column: string, displayKey?: string): string | undefined {
  if (displayKey) {
    const v = row[displayKey]
    if (typeof v === 'string' && v) return v
    if (typeof v === 'number') return String(v)
  }
  const candidates = [column.replace(/_id$/, ''), column.replace(/_by$/, ''), column.replace(/_user_id$/, '_user')]
  if (column === 'resolved_by') candidates.push('resolver')
  for (const key of candidates) {
    const obj = row[key]
    if (obj && typeof obj === 'object') {
      const o = obj as Record<string, unknown>
      const label = o.name ?? o.title ?? o.email
      if (typeof label === 'string') return label
    }
  }
  const flat = row[`${column.replace(/_id$/, '')}_name`] ?? row[`${column.replace(/_id$/, '')}_title`]
  return typeof flat === 'string' ? flat : undefined
}

export function RelationLink({ table, id, label }: { table: AdminTable; id: number | string; label?: string }) {
  return (
    <Anchor component={Link} to={routeFor(table, id)} size="sm" onClick={(e) => e.stopPropagation()}>
      <Text span className="mono" c="dimmed">
        #{id}
      </Text>
      {label && <Text span ml={6}>{truncate(label, 32)}</Text>}
    </Anchor>
  )
}

/** Categoriile sunt puține și sunt deja în cache → afișăm numele. */
function CategoryLink({ id, fallback }: { id: number | string; fallback?: string }) {
  const cats = useAllCategories()
  const name = cats.data?.find((c) => String(c.id) === String(id))?.name
  return <RelationLink table="categories" id={id} label={name ?? fallback} />
}

interface CellValueProps {
  column: SchemaColumn
  row: Row
  /** Afișare completă (în detalii) în loc de trunchiere. */
  full?: boolean
}

export function CellValue({ column, row, full = false }: CellValueProps) {
  const name = column.name
  const value = row[name]
  const kind = fieldKind(column)

  if (value === null || value === undefined || value === '') return <Dash />

  if (kind === 'id') return <Text span className="mono">#{String(value)}</Text>

  const relation = relationTable(column)
  const displayKey = column.relation?.display_key
  if (relation === 'categories' && (typeof value === 'number' || typeof value === 'string')) {
    return <CategoryLink id={value} fallback={embeddedLabel(row, name, displayKey)} />
  }
  if (relation && (typeof value === 'number' || typeof value === 'string')) {
    return <RelationLink table={relation} id={value} label={embeddedLabel(row, name, displayKey)} />
  }

  if (IMAGE_COLS.has(name) && typeof value === 'string') {
    return full ? (
      <Group gap="sm" wrap="nowrap">
        <Thumb url={value} size={72} />
        <Anchor href={value} target="_blank" rel="noreferrer" size="xs" style={{ wordBreak: 'break-all' }}>
          {value}
        </Anchor>
      </Group>
    ) : (
      <Tooltip label={value} openDelay={400}>
        <span>
          <Thumb url={value} size={36} />
        </span>
      </Tooltip>
    )
  }

  if (MONEY_COLS.has(name)) {
    return (
      <Text span fw={600} className="tabular">
        {formatPrice(value as number, (row.currency as string) ?? 'RON')}
      </Text>
    )
  }

  if (name === 'rating' && typeof value === 'number') {
    return (
      <Group gap={4} wrap="nowrap">
        <IconStarFilled size={14} color="var(--mantine-color-yellow-6)" />
        <Text span className="tabular">
          {value}
        </Text>
      </Group>
    )
  }

  switch (kind) {
    case 'enum':
      return <EnumBadge column={name} value={String(value)} />
    case 'bool':
      return <BoolBadge value={Boolean(value)} />
    case 'datetime':
      return (
        <Text span className="tabular" size="sm" style={{ whiteSpace: 'nowrap' }}>
          {formatDateTime(String(value))}
        </Text>
      )
    case 'int':
    case 'float':
      return (
        <Text span className="tabular">
          {typeof value === 'number' ? formatNumber(value) : String(value)}
        </Text>
      )
    case 'json': {
      const text = typeof value === 'string' ? value : JSON.stringify(value, null, full ? 2 : 0)
      if (full) {
        let pretty = text
        try {
          pretty = JSON.stringify(JSON.parse(text), null, 2)
        } catch {
          /* afișăm brut */
        }
        return (
          <Code block style={{ maxHeight: 240, overflow: 'auto' }}>
            {pretty}
          </Code>
        )
      }
      return <Code>{truncate(text, 40)}</Code>
    }
    default: {
      const text = typeof value === 'object' ? JSON.stringify(value) : String(value)
      if (full) return <Text size="sm" style={{ whiteSpace: 'pre-wrap', wordBreak: 'break-word' }}>{text}</Text>
      if (name === 'ref' || name.endsWith('_hash') || name === 'slug')
        return (
          <Text span className="mono">
            {truncate(text, 24)}
          </Text>
        )
      return text.length > 60 ? (
        <Tooltip label={truncate(text, 400)} multiline w={320} openDelay={300}>
          <Text span size="sm">
            {truncate(text, 60)}
          </Text>
        </Tooltip>
      ) : (
        <Text span size="sm">
          {text}
        </Text>
      )
    }
  }
}
