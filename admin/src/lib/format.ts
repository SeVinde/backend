import dayjs from 'dayjs'

/** Grupează cifrele cu spațiu ca separator de mii: 1234567 → "1 234 567". */
export function groupThousands(intPart: string): string {
  return intPart.replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
}

/** Formatează un număr în stil românesc (mii cu spațiu, zecimale cu virgulă). */
export function formatNumber(value: number | string | null | undefined, decimals?: number): string {
  if (value === null || value === undefined || value === '') return '—'
  const n = typeof value === 'number' ? value : Number(value)
  if (!Number.isFinite(n)) return String(value)
  const negative = n < 0
  const abs = Math.abs(n)
  const fixed = decimals !== undefined ? abs.toFixed(decimals) : Number.isInteger(abs) ? abs.toFixed(0) : abs.toFixed(2)
  const [int, frac] = fixed.split('.')
  return `${negative ? '-' : ''}${groupThousands(int)}${frac ? `,${frac}` : ''}`
}

export function currencyLabel(currency?: string | null): string {
  if (!currency || currency.toUpperCase() === 'RON') return 'lei'
  return currency.toUpperCase()
}

/** Preț afișat ca în aplicație: 850 → "850 lei", 1200 → "1 200 lei". */
export function formatPrice(value: number | string | null | undefined, currency?: string | null): string {
  if (value === null || value === undefined || value === '') return '—'
  return `${formatNumber(value)} ${currencyLabel(currency)}`
}

/** Dată/oră în format DD.MM.YYYY HH:mm (fus orar local). */
export function formatDateTime(value: string | null | undefined): string {
  if (!value) return '—'
  const d = dayjs(value)
  return d.isValid() ? d.format('DD.MM.YYYY HH:mm') : String(value)
}

export function formatDate(value: string | null | undefined): string {
  if (!value) return '—'
  const d = dayjs(value)
  return d.isValid() ? d.format('DD.MM.YYYY') : String(value)
}

/** Text relativ scurt: „acum 5 min”, „acum 3 h”, „acum 2 zile”. */
export function formatRelative(value: string | null | undefined): string {
  if (!value) return '—'
  const d = dayjs(value)
  if (!d.isValid()) return String(value)
  const diffMin = dayjs().diff(d, 'minute')
  if (diffMin < 1) return 'chiar acum'
  if (diffMin < 60) return `acum ${diffMin} min`
  const diffH = Math.floor(diffMin / 60)
  if (diffH < 24) return `acum ${diffH} h`
  const diffD = Math.floor(diffH / 24)
  if (diffD < 30) return `acum ${diffD} ${diffD === 1 ? 'zi' : 'zile'}`
  return formatDate(value)
}

export function initials(name?: string | null): string {
  if (!name) return '?'
  return name
    .split(/\s+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((p) => p[0]!.toUpperCase())
    .join('')
}

export function truncate(text: string, max = 80): string {
  return text.length > max ? `${text.slice(0, max - 1)}…` : text
}
