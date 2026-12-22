import { defineConfig } from 'vitest/config'

// Pruebas unitarias de la lógica sin pantalla de la app (idiomas). La sesión y
// la renovación de tokens se prueban en @orbita/api-client, que la app comparte.
export default defineConfig({
  test: {
    environment: 'node',
    include: ['src/**/*.test.ts'],
    restoreMocks: true,
  },
})
