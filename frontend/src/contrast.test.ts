// @vitest-environment node
import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'

// Lee la paleta de styles.css y verifica contraste WCAG 2.2 AA: texto 4,5:1 y
// bordes de controles 3:1. Si alguien cambia un color, la prueba lo dice.
const css = readFileSync(new URL('./styles.css', import.meta.url), 'utf8')
const WHITE = '#ffffff'
const color = (name: string) => {
  if (name === 'white') return WHITE
  const m = css.match(new RegExp(`--${name}:\\s*(#[0-9a-f]{6})`, 'i'))
  if (!m?.[1]) throw new Error(`falta --${name}`)
  return m[1]
}
const lum = (hex: string) => {
  const [r, g, b] = [1, 3, 5]
    .map((i) => parseInt(hex.slice(i, i + 2), 16) / 255)
    .map((c) => (c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4))
  return 0.2126 * r! + 0.7152 * g! + 0.0722 * b!
}
const ratio = (a: string, b: string) => {
  const [hi, lo] = [lum(color(a)), lum(color(b))].sort((x, y) => y - x)
  return (hi! + 0.05) / (lo! + 0.05)
}

describe('contraste del tema', () => {
  it.each([
    ['text', 'bg'], ['text', 'surface'], ['text-2', 'surface-2'],
    ['muted', 'bg'], ['muted', 'surface'], ['muted', 'surface-2'],
    ['link', 'surface'], ['link-hover', 'surface'],
    ['white', 'violet-strong'], ['white', 'violet'], ['violet-strong', 'violet-soft'],
    ['green', 'green-soft'], ['amber', 'amber-soft'], ['red', 'red-soft'],
  ])('%s sobre %s ≥ 4,5', (fg, bg) => expect(ratio(fg, bg)).toBeGreaterThanOrEqual(4.5))

  it.each([['control-line', 'surface'], ['control-line', 'bg'], ['pink', 'surface']])(
    'borde %s sobre %s ≥ 3',
    (fg, bg) => expect(ratio(fg, bg)).toBeGreaterThanOrEqual(3),
  )
})
