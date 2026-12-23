import { describe, expect, it } from 'vitest'
import { nitCheckDigit } from './nit'

describe('nitCheckDigit', () => {
  it('coincide con NIT conocidos y con la API', () => {
    expect(nitCheckDigit('800197268')).toBe('4') // DIAN
    expect(nitCheckDigit('860.034.313')).toBe('7')
    expect(nitCheckDigit('1')).toBe('8')
  })
  it('rechaza lo que no es un NIT', () => {
    expect(nitCheckDigit('')).toBeNull()
    expect(nitCheckDigit('80019726A')).toBeNull()
    expect(nitCheckDigit('1234567890123456')).toBeNull()
  })
})
