// Verifica que cada texto pasado a t() / tn() tenga traducción en el catálogo
// inglés. Uso: node scripts/i18n-check.mjs <carpeta-src> <archivo-en.ts> [--missing]
// Lo comparten la web (frontend/) y la app (mobile/).
import { readFileSync, readdirSync, statSync } from 'node:fs'
import { join } from 'node:path'

const [srcDir = 'src', catalog = 'src/i18n/en.ts', flag] = process.argv.slice(2)

function walk(dir, out = []) {
  for (const name of readdirSync(dir)) {
    const p = join(dir, name)
    if (statSync(p).isDirectory()) walk(p, out)
    // Las pruebas usan textos inventados a propósito (p. ej. uno sin traducción).
    else if (/\.(tsx?|jsx?)$/.test(name) && !/\.test\.[jt]sx?$/.test(name) && !p.includes('i18n/en.')) out.push(p)
  }
  return out
}

// Literal de cadena JS entre comillas simples, dobles o backticks sin ${}.
const STR = String.raw`'(?:[^'\\]|\\.)*'|"(?:[^"\\]|\\.)*"|` + '`(?:[^`\\\\$]|\\\\.)*`'
const callT = new RegExp(String.raw`\bt\(\s*(${STR})`, 'g')
const callTn = new RegExp(String.raw`\btn\(\s*[^,]+,\s*(${STR})\s*,\s*(${STR})`, 'g')

const unquote = (s) => {
  const body = s.slice(1, -1)
  return body.replace(/\\(.)/g, (_, c) => ({ n: '\n', t: '\t' })[c] ?? c)
}

const used = new Map()
for (const file of walk(srcDir)) {
  const code = readFileSync(file, 'utf8')
  for (const m of code.matchAll(callT)) used.set(unquote(m[1]), file)
  for (const m of code.matchAll(callTn)) {
    used.set(unquote(m[1]), file)
    used.set(unquote(m[2]), file)
  }
}

const src = readFileSync(catalog, 'utf8')
const keys = new Set()
for (const m of src.matchAll(new RegExp(String.raw`^\s*(${STR})\s*:`, 'gm'))) keys.add(unquote(m[1]))

const missing = [...used.keys()].filter((k) => !keys.has(k))
const unused = [...keys].filter((k) => !used.has(k))

if (flag === '--missing') {
  console.log(JSON.stringify(missing, null, 1))
  process.exit(0)
}
for (const k of missing) console.error(`Falta traducción: ${JSON.stringify(k)}  (${used.get(k)})`)
if (unused.length) console.warn(`Aviso: ${unused.length} traducciones sin uso: ${unused.slice(0, 5).map((k) => JSON.stringify(k)).join(', ')}${unused.length > 5 ? '…' : ''}`)
if (missing.length) process.exit(1)
console.log(`i18n: ${used.size} textos, todos traducidos.`)
