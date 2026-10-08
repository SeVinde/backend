import { describe, expect, it } from 'vitest'
import { formatDateTime, formatNumber, formatPrice } from './format'

describe('formatPrice', () => {
  it('afișează lei cu spațiu ca separator de mii', () => {
    expect(formatPrice(850)).toBe('850 lei')
    expect(formatPrice(1200)).toBe('1 200 lei')
    expect(formatPrice(1234567)).toBe('1 234 567 lei')
    expect(formatPrice(0)).toBe('0 lei')
  })

  it('tratează zecimalele, moneda și valorile lipsă', () => {
    expect(formatPrice(1899.5)).toBe('1 899,50 lei')
    expect(formatPrice(250, 'EUR')).toBe('250 EUR')
    expect(formatPrice('1500', 'RON')).toBe('1 500 lei')
    expect(formatPrice(null)).toBe('—')
  })

  it('formatează numere negative', () => {
    expect(formatNumber(-12500)).toBe('-12 500')
  })
})

describe('formatDateTime', () => {
  it('folosește formatul DD.MM.YYYY HH:mm', () => {
    const local = new Date(2026, 9, 1, 9, 5) // 1 oct 2026, 09:05 ora locală
    expect(formatDateTime(local.toISOString())).toBe('01.10.2026 09:05')
    expect(formatDateTime(null)).toBe('—')
  })
})
