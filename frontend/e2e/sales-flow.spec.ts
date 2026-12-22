import { expect, test, type Page } from '@playwright/test'

// Ciclo de venta completo con la empresa demo (docker compose run --rm api /seed):
// cotización → pedido (descuenta inventario) → factura → pago parcial.

const EMAIL = process.env.E2E_EMAIL ?? 'demo@orbita.dev'
const PASSWORD = process.env.E2E_PASSWORD ?? 'demo-orbita-2026'

/** Convierte "$ 1.234.567" o "$ 1.234,50" (es-CO) en número. */
function parseMoney(text: string): number {
  const clean = text.replace(/[^\d,.-]/g, '').replace(/\./g, '').replace(',', '.')
  return Number(clean)
}

async function amount(page: Page, label: string): Promise<number> {
  const row = page.locator('.doc-totals > div').filter({ has: page.getByText(label, { exact: true }) }).first()
  return parseMoney(await row.locator('span, strong').last().innerText())
}

test('cotización → pedido → factura → pago parcial', async ({ page }) => {
  await page.goto('/')
  await page.getByRole('button', { name: 'Entendido' }).click() // aviso de almacenamiento local
  await page.getByLabel('Correo').fill(EMAIL)
  await page.getByLabel('Contraseña').fill(PASSWORD)
  const login = page.waitForResponse((r) => r.url().endsWith('/api/auth/login'))
  await page.getByRole('button', { name: 'Entrar' }).click()
  expect((await login).status()).toBe(200)
  await expect(page.getByLabel('Contraseña')).toBeHidden()

  // 1. Cotización con un producto del catálogo. Recargar la página también
  // prueba que la sesión sobrevive con el refresh token.
  await page.goto('/ventas/nueva')
  await expect(page.getByRole('heading', { name: 'Nueva cotización' })).toBeVisible()
  const client = page.getByRole('combobox', { name: 'Cliente', exact: true })
  await expect(client.locator('option')).not.toHaveCount(1) // cargaron los clientes
  await client.selectOption({ index: 1 })
  const product = page.getByRole('combobox', { name: 'Producto línea 1' })
  await expect(product.locator('option')).not.toHaveCount(1)
  await product.selectOption({ index: 1 })
  await page.getByLabel('Cantidad', { exact: true }).first().fill('2')
  await page.getByRole('button', { name: 'Guardar', exact: true }).click()

  await expect(page).toHaveURL(/\/ventas\/[0-9a-f-]{36}$/)
  await expect(page.getByText('Borrador', { exact: true }).or(page.getByText('Cotización', { exact: true })).first()).toBeVisible()
  const quoteUrl = page.url()
  const total = await amount(page, 'Total')
  expect(total).toBeGreaterThan(0)

  // 2. Pedido: un documento nuevo, con el mismo total.
  await page.getByRole('button', { name: 'Convertir en pedido' }).click()
  await expect(page).not.toHaveURL(quoteUrl)
  await expect(page.getByRole('button', { name: 'Facturar' })).toBeVisible()
  expect(await amount(page, 'Total')).toBe(total)
  const orderUrl = page.url()

  // 3. Factura a 30 días.
  await page.getByRole('button', { name: 'Facturar' }).click()
  await expect(page).not.toHaveURL(orderUrl)
  await expect(page.getByRole('button', { name: 'Registrar pago' })).toBeVisible()
  expect(await amount(page, 'Total')).toBe(total)

  // 4. Pago parcial: la mitad del saldo.
  await page.getByRole('button', { name: 'Registrar pago' }).click()
  const dialog = page.getByRole('dialog')
  const half = Math.floor(total / 2) // entero: COP se muestra sin decimales
  await dialog.getByLabel('Monto').fill(String(half))
  await dialog.getByLabel('Referencia').fill('E2E-001')
  await dialog.getByRole('button', { name: 'Registrar pago' }).click()

  await expect(page.getByRole('status').getByText(/Pago registrado\. Saldo:/)).toBeVisible()
  await expect(dialog).toBeHidden()
  await expect(page.getByText('Pago parcial', { exact: true }).first()).toBeVisible()
  await expect(page.getByRole('heading', { name: 'Pagos recibidos' })).toBeVisible()
  await expect(page.getByText('E2E-001')).toBeVisible()
  await expect.poll(() => amount(page, 'Pagado')).toBe(half)
  await expect.poll(() => amount(page, 'Saldo')).toBe(total - half)

  // El pedido y la cotización quedan enlazados a la factura.
  await expect(page.getByText('Relacionado:')).toBeVisible()
})
