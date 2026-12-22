// Antepone al archivo generado un aviso para que nadie lo edite a mano.
import { readFileSync, writeFileSync } from 'node:fs'

const file = new URL('../src/schema.ts', import.meta.url)
const banner = '// GENERADO desde docs/openapi.yaml con `npm run api:generate`. No editar a mano.\n'
const src = readFileSync(file, 'utf8')
if (!src.startsWith(banner)) writeFileSync(file, banner + src)
