#!/usr/bin/env node
// npm audit con excepciones documentadas (docs/compliance/policies/vulnerability-management.md).
//
//   node ../scripts/npm-audit.mjs            # desde frontend/ o mobile/
//
// Falla si hay vulnerabilidades altas o críticas en dependencias de producción
// que no estén en scripts/npm-audit-allowlist.json, o si una excepción venció.
// Cada excepción lleva el motivo por el que no es explotable y una fecha de
// vencimiento: obliga a revisarla en vez de olvidarla.
import { execFileSync } from 'node:child_process'
import { readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const here = dirname(fileURLToPath(import.meta.url))
const allow = JSON.parse(readFileSync(join(here, 'npm-audit-allowlist.json'), 'utf8')).exceptions
const today = new Date().toISOString().slice(0, 10)

let raw
try {
  raw = execFileSync('npm', ['audit', '--omit=dev', '--json'], { encoding: 'utf8', stdio: ['ignore', 'pipe', 'inherit'] })
} catch (e) {
  raw = e.stdout // npm audit sale con código 1 cuando encuentra algo
}
const report = JSON.parse(raw)

const advisories = new Map() // url -> {title, severity, packages}
for (const [name, v] of Object.entries(report.vulnerabilities ?? {})) {
  if (v.severity !== 'high' && v.severity !== 'critical') continue
  for (const via of v.via) {
    // Solo cuentan las advertencias altas o críticas por sí mismas, no las
    // moderadas que comparten paquete con una alta.
    if (typeof via !== 'object' || (via.severity !== 'high' && via.severity !== 'critical')) continue
    const a = advisories.get(via.url) ?? { title: via.title, severity: via.severity, packages: new Set() }
    a.packages.add(name)
    advisories.set(via.url, a)
  }
}

let failed = false
for (const ex of allow) {
  if (ex.expires < today) {
    console.error(`✗ La excepción ${ex.id} venció el ${ex.expires}: revísala o quítala.`)
    failed = true
  }
}
for (const [url, a] of advisories) {
  const ex = allow.find((e) => url.endsWith(e.id))
  if (ex && ex.expires >= today) {
    console.log(`• ${a.severity} ${ex.id} permitida hasta ${ex.expires}: ${ex.reason}`)
    continue
  }
  console.error(`✗ ${a.severity}: ${a.title} (${url}) en ${[...a.packages].join(', ')}`)
  failed = true
}
if (failed) process.exit(1)
console.log(`npm audit: sin vulnerabilidades altas o críticas fuera de las excepciones (${advisories.size} permitidas).`)
