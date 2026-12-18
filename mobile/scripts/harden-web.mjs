// Endurece el export web de Expo: inserta una Content-Security-Policy y
// Referrer-Policy en dist/index.html. GitHub Pages no permite cabeceras HTTP
// propias, así que van como <meta>. react-native-web inyecta estilos en
// tiempo de ejecución, por eso style-src necesita 'unsafe-inline'; los scripts
// sí quedan limitados al mismo origen.
import { readFileSync, writeFileSync } from 'node:fs'

const file = new URL('../dist/index.html', import.meta.url)
const api = process.env.EXPO_PUBLIC_API_URL ?? 'http://localhost:8080'
const apiOrigin = new URL(api).origin

const csp = [
  "default-src 'self'",
  "script-src 'self'",
  "style-src 'self' 'unsafe-inline'",
  "img-src 'self' data: blob:",
  "font-src 'self' data:",
  `connect-src 'self' ${apiOrigin}`,
  "object-src 'none'",
  "base-uri 'self'",
  "form-action 'self'",
].join('; ')

let html = readFileSync(file, 'utf8')
if (!html.includes('Content-Security-Policy')) {
  html = html.replace(
    '<head>',
    `<head>\n    <meta http-equiv="Content-Security-Policy" content="${csp}" />\n    <meta name="referrer" content="no-referrer" />`,
  )
  writeFileSync(file, html)
}
console.log('CSP aplicada:', csp)
