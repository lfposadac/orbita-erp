// Dígito de verificación del NIT (módulo 11 con los pesos de la DIAN). Es el
// mismo cálculo que hace la API (einvoicing.CheckDigit); aquí solo sirve para
// llenarlo mientras se escribe.
const WEIGHTS = [3, 7, 13, 17, 19, 23, 29, 37, 41, 43, 47, 53, 59, 67, 71]

export function nitCheckDigit(nit: string): string | null {
  const digits = nit.replace(/[.\s]/g, '')
  if (!/^\d{1,15}$/.test(digits)) return null
  let sum = 0
  for (let i = 0; i < digits.length; i++) sum += Number(digits[digits.length - 1 - i]) * (WEIGHTS[i] ?? 0)
  const r = sum % 11
  return String(r > 1 ? 11 - r : r)
}
