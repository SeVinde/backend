import {
  Button,
  Group,
  JsonInput,
  NumberInput,
  Paper,
  PasswordInput,
  SegmentedControl,
  ScrollArea,
  Select,
  SimpleGrid,
  Stack,
  Switch,
  Text,
  Textarea,
  TextInput,
} from '@mantine/core'
import { DateTimePicker } from '@mantine/dates'
import { useForm, type UseFormReturnType } from '@mantine/form'
import { useMemo, useState } from 'react'
import type { AdminTable } from '../api/admin'
import { ApiError } from '../api/client'
import type { Row, TableSchema } from '../api/types'
import { buildFields, defaultValue, isMarkdownField, toFormValue, toPayloadValue, type FormField, type FormValue } from '../lib/formFields'
import { categoryOptions, useAllCategories } from '../lib/hooks'
import { formatNumber, truncate } from '../lib/format'
import { enumLabel, relationTable, schemaColumnLabel } from '../lib/schema'
import { MarkdownPreview } from './MarkdownPreview'

/** Textarea mare pentru Markdown, cu comutator Editare / Previzualizare. */
function MarkdownField({
  label,
  required,
  inputProps,
}: {
  label: string
  required: boolean
  inputProps: ReturnType<UseFormReturnType<Record<string, FormValue>>['getInputProps']>
}) {
  const [mode, setMode] = useState<'edit' | 'preview'>('edit')
  const value = (inputProps.value as string) ?? ''
  return (
    <Stack gap={6}>
      <Group justify="space-between" align="flex-end">
        <Text size="sm" fw={500}>
          {label}
          {required && (
            <Text span c="red">
              {' '}
              *
            </Text>
          )}
          <Text span size="xs" c="dimmed" ml={8}>
            Markdown: # titlu, ## secțiune, **bold**, - listă, [link](url), tabele
          </Text>
        </Text>
        <SegmentedControl
          size="xs"
          value={mode}
          onChange={(v) => setMode(v as 'edit' | 'preview')}
          data={[
            { value: 'edit', label: 'Editare' },
            { value: 'preview', label: 'Previzualizare' },
          ]}
        />
      </Group>
      {mode === 'edit' ? (
        <Textarea
          aria-label={label}
          className="sv-markdown-editor"
          autosize
          minRows={18}
          maxRows={34}
          {...inputProps}
          value={value}
        />
      ) : (
        <ScrollArea.Autosize mah={620} type="auto" offsetScrollbars>
          <Paper withBorder p="md" radius="md" mih={200}>
            <MarkdownPreview source={value} />
          </Paper>
        </ScrollArea.Autosize>
      )}
      <Text size="xs" c="dimmed" ta="right" className="tabular">
        {formatNumber(value.length)} caractere
      </Text>
    </Stack>
  )
}

/** Coloane cu index unic în backend (409 la duplicat). */
const UNIQUE_FIELDS = ['email', 'slug', 'ref']

interface RecordFormProps {
  table: AdminTable
  schema: TableSchema
  mode: 'create' | 'edit'
  initial?: Partial<Row>
  /** Valori impuse la creare (ex. `parent_id` pentru subcategorie). */
  defaults?: Record<string, unknown>
  onSubmit: (payload: Record<string, unknown>) => Promise<unknown>
  onCancel?: () => void
  submitLabel?: string
}

export function RecordForm({ table, schema, mode, initial, defaults, onSubmit, onCancel, submitLabel }: RecordFormProps) {
  const fields = useMemo(() => buildFields(table, schema, mode), [table, schema, mode])
  const needsCategories = fields.some((f) => relationTable(f.column) === 'categories')
  const categories = useAllCategories(needsCategories)
  const [submitting, setSubmitting] = useState(false)
  const [formError, setFormError] = useState<string | null>(null)

  const initialValues = useMemo(() => {
    const values: Record<string, FormValue> = {}
    for (const f of fields) {
      const src = initial && f.name in initial ? initial[f.name] : defaults && f.name in defaults ? defaults[f.name] : undefined
      values[f.name] = src !== undefined ? toFormValue(f, src) : mode === 'create' ? defaultValue(f, table) : toFormValue(f, null)
    }
    return values
  }, [fields, initial, defaults, mode, table])

  const form = useForm<Record<string, FormValue>>({
    mode: 'controlled',
    initialValues,
    validate: (values) => {
      const errors: Record<string, string> = {}
      for (const f of fields) {
        const v = values[f.name]
        if (mode === 'create' && f.column.required && f.kind !== 'bool' && f.name !== 'password' && (v === null || v === undefined || (typeof v === 'string' && !v.trim())))
          errors[f.name] = 'Câmp obligatoriu'
        if ((f.kind === 'int' || f.kind === 'float') && typeof v === 'number') {
          if (f.column.min !== undefined && v < f.column.min) errors[f.name] = `Valoarea minimă este ${f.column.min}`
          if (f.column.max !== undefined && v > f.column.max) errors[f.name] = `Valoarea maximă este ${f.column.max}`
        }
        if (f.name === 'password' && mode === 'create' && (!v || String(v).length < 8))
          errors[f.name] = 'Parola trebuie să aibă minim 8 caractere'
        else if (f.name === 'password' && mode === 'edit' && v && String(v).length < 8)
          errors[f.name] = 'Parola trebuie să aibă minim 8 caractere'
        if (f.kind === 'json' && typeof v === 'string' && v.trim()) {
          try {
            JSON.parse(v)
          } catch {
            errors[f.name] = 'JSON invalid'
          }
        }
        if (f.name === 'email' && typeof v === 'string' && v && !/^\S+@\S+\.\S+$/.test(v)) errors[f.name] = 'Email invalid'
        if (f.name === 'rating' && v !== null && v !== '' && (Number(v) < 1 || Number(v) > 5)) errors[f.name] = 'Nota trebuie să fie între 1 și 5'
      }
      return errors
    },
  })

  const handleSubmit = form.onSubmit(async (values) => {
    setFormError(null)
    const payload: Record<string, unknown> = {}
    for (const f of fields) {
      const value = values[f.name]
      if (f.name === 'password' && !value) continue
      // La editare trimitem doar câmpurile modificate (PATCH).
      if (mode === 'edit' && !form.isDirty(f.name)) continue
      const out = toPayloadValue(f, value)
      // La creare, câmpurile opționale goale rămân la valoarea implicită a serverului.
      if (mode === 'create' && !f.column.required && (out === null || out === '')) continue
      payload[f.name] = out
    }
    if (mode === 'create' && defaults) {
      for (const [k, v] of Object.entries(defaults)) if (!(k in payload)) payload[k] = v
    }
    if (mode === 'edit' && Object.keys(payload).length === 0) {
      setFormError('Nu ai modificat niciun câmp.')
      return
    }
    setSubmitting(true)
    try {
      await onSubmit(payload)
    } catch (err) {
      if (err instanceof ApiError) {
        if (Object.keys(err.fields).length) form.setErrors(err.fields)
        else if (err.status === 409) {
          // Conflict pe un index unic: marcăm câmpul unic trimis (email / slug / referință).
          const unique = UNIQUE_FIELDS.find((name) => name in payload)
          if (unique) form.setFieldError(unique, 'Valoarea există deja')
        }
        setFormError(err.message)
      } else setFormError('Salvarea a eșuat.')
    } finally {
      setSubmitting(false)
    }
  })

  const catOptions = useMemo(
    () => categoryOptions(categories.data, table === 'categories' && initial?.id ? Number(initial.id) : undefined),
    [categories.data, table, initial?.id],
  )

  /** „#3 · Radu Ionescu” pentru valoarea inițială a unei relații, altfel tabela țintă. */
  const relationHint = (displayKey: string | undefined, relation: string) => {
    const label = displayKey && initial ? initial[displayKey] : undefined
    return typeof label === 'string' && label ? `Acum: ${truncate(label, 48)}` : `ID din tabela ${relation}`
  }

  const renderField = (f: FormField) => {
    const label = schemaColumnLabel(f.column)
    const props = form.getInputProps(f.name, f.kind === 'bool' ? { type: 'checkbox' } : undefined)
    const required = mode === 'create' && Boolean(f.column.required)
    const relation = relationTable(f.column)

    if (f.name === 'password')
      return (
        <PasswordInput
          key={f.name}
          label={mode === 'create' ? 'Parolă' : 'Parolă nouă'}
          description={mode === 'edit' ? 'Lasă gol pentru a păstra parola actuală' : undefined}
          withAsterisk={mode === 'create'}
          autoComplete="new-password"
          {...props}
          value={(props.value as string) ?? ''}
        />
      )

    if (relation === 'categories')
      return (
        <Select
          key={f.name}
          label={label}
          placeholder={f.name === 'parent_id' ? 'Categorie rădăcină' : 'Alege categoria'}
          data={catOptions}
          searchable
          clearable
          nothingFoundMessage="Nicio categorie"
          withAsterisk={required}
          {...props}
          value={props.value === null || props.value === undefined || props.value === '' ? null : String(props.value)}
          onChange={(v) => form.setFieldValue(f.name, v === null ? null : Number(v))}
        />
      )

    switch (f.kind) {
      case 'bool':
        if (f.column.nullable)
          return (
            <Select
              key={f.name}
              label={label}
              data={[
                { value: 'true', label: 'Da' },
                { value: 'false', label: 'Nu' },
              ]}
              clearable
              placeholder="Nesetat"
              value={props.value === null || props.value === undefined ? null : String(props.value)}
              onChange={(v) => form.setFieldValue(f.name, v === null ? null : v === 'true')}
            />
          )
        return <Switch key={f.name} label={label} mt={26} {...props} />
      case 'enum':
        return (
          <Select
            key={f.name}
            label={label}
            data={(f.column.enum ?? []).map((v) => ({ value: v, label: enumLabel(f.name, v) }))}
            clearable={Boolean(f.column.nullable)}
            allowDeselect={Boolean(f.column.nullable)}
            withAsterisk={required}
            {...props}
          />
        )
      case 'int':
      case 'float':
      case 'id':
        return (
          <NumberInput
            key={f.name}
            label={label}
            description={relation ? relationHint(f.column.relation?.display_key, relation) : undefined}
            decimalScale={f.kind === 'float' ? (f.name === 'lat' || f.name === 'lng' ? 7 : 2) : 0}
            thousandSeparator=" "
            decimalSeparator=","
            allowNegative={f.name === 'lat' || f.name === 'lng' || (f.column.min !== undefined && f.column.min < 0)}
            min={f.column.min}
            max={f.column.max}
            withAsterisk={required}
            {...props}
            value={props.value ?? ''}
            onChange={(v) => form.setFieldValue(f.name, v === '' ? null : Number(v))}
          />
        )
      case 'datetime':
        return (
          <DateTimePicker
            key={f.name}
            label={label}
            valueFormat="DD.MM.YYYY HH:mm"
            clearable
            placeholder="Alege data"
            withAsterisk={required}
            {...props}
          />
        )
      case 'json':
        return (
          <JsonInput
            key={f.name}
            label={label}
            formatOnBlur
            autosize
            minRows={4}
            maxRows={12}
            validationError="JSON invalid"
            {...props}
            value={(props.value as string) ?? ''}
          />
        )
      case 'text':
        if (isMarkdownField(table, f.name)) return <MarkdownField key={f.name} label={label} required={required} inputProps={props} />
        return <Textarea key={f.name} label={label} autosize minRows={3} maxRows={10} withAsterisk={required} {...props} value={(props.value as string) ?? ''} />
      default:
        return <TextInput key={f.name} label={label} withAsterisk={required} {...props} value={(props.value as string) ?? ''} />
    }
  }

  const wide = fields.filter((f) => f.kind === 'text' || f.kind === 'json')
  const narrow = fields.filter((f) => f.kind !== 'text' && f.kind !== 'json')

  return (
    <form onSubmit={handleSubmit} noValidate>
      <Stack gap="md">
        <SimpleGrid cols={{ base: 1, sm: 2 }} spacing="md" verticalSpacing="sm">
          {narrow.map(renderField)}
        </SimpleGrid>
        {wide.map(renderField)}
        {fields.length === 0 && <Text c="dimmed">Această tabelă nu are câmpuri editabile.</Text>}
        {formError && (
          <Text c="red" size="sm" role="alert">
            {formError}
          </Text>
        )}
        <Group justify="flex-end" mt="xs">
          {onCancel && (
            <Button variant="default" onClick={onCancel}>
              Anulează
            </Button>
          )}
          <Button type="submit" loading={submitting} disabled={fields.length === 0}>
            {submitLabel ?? (mode === 'create' ? 'Adaugă' : 'Salvează')}
          </Button>
        </Group>
      </Stack>
    </form>
  )
}
