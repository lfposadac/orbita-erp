import { defineConfig, loadEnv, type Plugin } from 'vite'
import react from '@vitejs/plugin-react'

/**
 * Content-Security-Policy como <meta> en el HTML del build.
 *
 * Detrás de nginx la CSP ya llega como cabecera (security-headers.conf), pero en
 * hosting estático como GitHub Pages no se pueden enviar cabeceras: el <meta> es
 * la única forma de restringir de dónde se cargan scripts y a dónde se conecta la app.
 * connect-src permite solo el propio origen y, si existe, el origen de la API.
 * Solo se aplica al build: en desarrollo Vite inyecta scripts en línea.
 */
function cspMeta(apiUrl: string): Plugin {
  const apiOrigin = apiUrl ? new URL(apiUrl).origin : ''
  const policy = [
    "default-src 'self'",
    "script-src 'self'",
    "style-src 'self'",
    "img-src 'self' data:",
    "font-src 'self'",
    `connect-src 'self'${apiOrigin ? ' ' + apiOrigin : ''}`,
    "object-src 'none'",
    "base-uri 'self'",
    "form-action 'self'",
  ].join('; ')
  return {
    name: 'orbita-csp-meta',
    apply: 'build',
    transformIndexHtml: (html) =>
      html.replace(
        '<meta charset="UTF-8" />',
        `<meta charset="UTF-8" />\n    <meta http-equiv="Content-Security-Policy" content="${policy}" />\n    <meta name="referrer" content="no-referrer" />`,
      ),
  }
}

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), 'VITE_')
  return {
    // En GitHub Pages la app vive en /orbita-erp/; con nginx, en la raíz.
    base: process.env.BASE_PATH ?? '/',
    plugins: [react(), cspMeta(env.VITE_API_URL ?? '')],
    server: {
      port: 5173,
      // En desarrollo, /api se redirige al backend Go para evitar CORS.
      proxy: { '/api': { target: process.env.VITE_API_PROXY ?? 'http://localhost:8080', changeOrigin: true } },
    },
    build: { sourcemap: false, chunkSizeWarningLimit: 700 },
  }
})
