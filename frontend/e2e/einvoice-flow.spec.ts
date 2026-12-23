import { expect, test } from '@playwright/test'

// Factura electrónica con la empresa demo, que trae datos fiscales y la
// resolución de pruebas de la DIAN: emitir una factura y ver CUFE, QR y XML.

const EMAIL = process.env.E2E_EMAIL ?? 'demo@orbita.dev'
const PASSWORD = process.env.E2E_PASSWORD ?? 'demo-orbita-2026'

test('factura → factura electrónica con CUFE, QR y XML', async ({ page }) => {
  await page.goto('/')
  await page.getByRole('button', { name: 'Entendido' }).click()
  await page.getByLabel('Correo').fill(EMAIL)
  await page.getByLabel('Contraseña').fill(PASSWORD)
  const login = page.waitForResponse((r) => r.url().endsWith('/api/auth/login'))
  await page.getByRole('button', { name: 'Entrar' }).click()
  expect((await login).status()).toBe(200)
  await expect(page.getByLabel('Contraseña')).toBeHidden()

  // Ajustes muestra la resolución activa del set de pruebas.
  await page.goto('/ajustes?tab=einvoicing')
  await expect(page.getByRole('heading', { name: 'Resoluciones de numeración' })).toBeVisible()
  await expect(page.getByText('18760000001')).toBeVisible()
  await expect(page.getByLabel('NIT (sin dígito de verificación)')).toHaveValue('901888777')

  // Pedido directo → factura → factura electrónica.
  await page.goto('/ventas/nueva')
  await page.getByRole('button', { name: 'Pedido directo' }).click()
  const client = page.getByRole('combobox', { name: 'Cliente', exact: true })
  await expect(client.locator('option')).not.toHaveCount(1)
  await client.selectOption({ index: 1 })
  const product = page.getByRole('combobox', { name: 'Producto línea 1' })
  await expect(product.locator('option')).not.toHaveCount(1)
  await product.selectOption({ index: 2 })
  await page.getByRole('button', { name: 'Confirmar pedido' }).click()
  await expect(page.getByRole('button', { name: 'Facturar' })).toBeVisible()
  await page.getByRole('button', { name: 'Facturar' }).click()
  await expect(page.getByRole('button', { name: 'Emitir factura electrónica' })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Anular factura' })).toBeVisible()

  await page.getByRole('button', { name: 'Emitir factura electrónica' }).click()
  await expect(page.getByText(/^Factura electrónica de venta SETP\d+$/)).toBeVisible()
  await expect(page.locator('.cufe')).toHaveText(/^[0-9a-f]{96}$/)
  await expect(page.getByRole('img', { name: 'Código QR para consultar la factura en la DIAN' })).toBeVisible()
  await expect(page.getByText('Ambiente de pruebas: sin validez fiscal')).toBeVisible()
  // Ya no se anula: se corrige con nota crédito.
  await expect(page.getByRole('button', { name: 'Anular factura' })).toBeHidden()
  await expect(page.getByRole('button', { name: 'Emitir factura electrónica' })).toBeHidden()

  const download = page.waitForEvent('download')
  await page.getByRole('button', { name: 'Descargar XML' }).click()
  expect((await download).suggestedFilename()).toMatch(/^factura-SETP\d+\.xml$/)
})
