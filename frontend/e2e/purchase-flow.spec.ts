import { expect, test } from '@playwright/test'

// Compra completa con la empresa demo: orden → enviada → recepción parcial →
// recepción del resto. Cada recepción suma inventario (lo verifica la API en
// las pruebas de integración); aquí se prueba el flujo de pantallas.

const EMAIL = process.env.E2E_EMAIL ?? 'demo@orbita.dev'
const PASSWORD = process.env.E2E_PASSWORD ?? 'demo-orbita-2026'

test('orden de compra → enviada → recepción parcial → recibida', async ({ page }) => {
  await page.goto('/')
  await page.getByRole('button', { name: 'Entendido' }).click()
  await page.getByLabel('Correo').fill(EMAIL)
  await page.getByLabel('Contraseña').fill(PASSWORD)
  const login = page.waitForResponse((r) => r.url().endsWith('/api/auth/login'))
  await page.getByRole('button', { name: 'Entrar' }).click()
  expect((await login).status()).toBe(200)
  await expect(page.getByLabel('Contraseña')).toBeHidden()

  await page.getByRole('link', { name: 'Compras' }).first().click()
  await page.getByRole('link', { name: 'Nueva orden de compra' }).click()
  await expect(page.getByRole('heading', { name: 'Nueva orden de compra' })).toBeVisible()

  const supplier = page.getByRole('combobox', { name: 'Proveedor', exact: true })
  await expect(supplier.locator('option')).not.toHaveCount(1)
  await supplier.selectOption({ index: 1 })
  const product = page.getByRole('combobox', { name: 'Producto línea 1' })
  await expect(product.locator('option')).not.toHaveCount(1)
  await product.selectOption({ index: 1 })
  await page.getByLabel('Cantidad', { exact: true }).first().fill('10')
  await page.getByRole('button', { name: 'Guardar', exact: true }).click()

  await expect(page).toHaveURL(/\/compras\/[0-9a-f-]{36}$/)
  await expect(page.getByText(/^OC-\d{5}$/)).toBeVisible()

  await page.getByRole('button', { name: 'Marcar enviada' }).click()
  await expect(page.getByText('Enviada', { exact: true })).toBeVisible()

  // Llega una parte.
  await page.getByRole('button', { name: 'Recibir mercancía' }).click()
  let dialog = page.getByRole('dialog')
  await dialog.getByLabel(/^Cantidad recibida de/).fill('4')
  await dialog.getByRole('button', { name: 'Registrar recepción' }).click()
  await expect(page.getByRole('status').getByText(/Recepción parcial registrada/)).toBeVisible()
  await expect(page.getByText('Recibida parcial', { exact: true })).toBeVisible()

  // Llega el resto: el formulario propone lo pendiente.
  await page.getByRole('button', { name: 'Recibir mercancía' }).click()
  dialog = page.getByRole('dialog')
  await expect(dialog.getByLabel(/^Cantidad recibida de/)).toHaveValue('6')
  await dialog.getByRole('button', { name: 'Registrar recepción' }).click()
  await expect(page.getByText('Recibida', { exact: true })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Recibir mercancía' })).toBeHidden()
})
