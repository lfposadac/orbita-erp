import { defineConfig, devices } from '@playwright/test'

// Pruebas de punta a punta contra el stack completo (nginx + API + PostgreSQL).
//   docker compose up -d --build --wait && docker compose run --rm api /seed
//   npm run e2e -w orbita-web
// E2E_BASE_URL cambia el destino (p. ej. http://localhost:5173 con `make api` y `make web`).
export default defineConfig({
  testDir: 'e2e',
  timeout: 60_000,
  expect: { timeout: 10_000 },
  fullyParallel: false,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 1 : 0,
  reporter: process.env.CI ? [['list'], ['html', { open: 'never' }]] : 'list',
  use: {
    baseURL: process.env.E2E_BASE_URL ?? 'http://localhost:8080',
    // La interfaz se muestra en el idioma del navegador: las pruebas usan el español.
    locale: 'es-CO',
    timezoneId: 'America/Bogota',
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
  },
  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'], locale: 'es-CO' } }],
})
