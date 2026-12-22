import { defineConfig } from 'vitest/config'

// Pruebas unitarias de la web (lógica sin pantalla: sesión, tokens, idiomas).
// El flujo completo en el navegador lo cubre Playwright en e2e/.
export default defineConfig({
  test: {
    environment: 'jsdom',
    include: ['src/**/*.test.ts'],
    restoreMocks: true,
    unstubGlobals: true,
  },
})
