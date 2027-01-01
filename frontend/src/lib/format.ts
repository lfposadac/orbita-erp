// Formato regional según el idioma activo (es-CO o en-US). La moneda viene de
// la configuración de la empresa y no cambia con el idioma.
import { locale, onLangChange, t } from '../i18n'

let currency = 'COP'
export const setCurrency = (c: string) => {
  currency = c
}

const cache = new Map<string, Intl.NumberFormat>()
const dcache = new Map<string, Intl.DateTimeFormat>()
onLangChange(() => {
  cache.clear()
  dcache.clear()
})
function nf(key: string, opts: Intl.NumberFormatOptions) {
  let f = cache.get(key)
  if (!f) {
    f = new Intl.NumberFormat(locale(), opts)
    cache.set(key, f)
  }
  return f
}
function df(key: string, opts: Intl.DateTimeFormatOptions) {
  let f = dcache.get(key)
  if (!f) {
    f = new Intl.DateTimeFormat(locale(), opts)
    dcache.set(key, f)
  }
  return f
}

export function money(n: number): string {
  const decimals = currency === 'COP' || currency === 'CLP' ? 0 : 2
  return nf(`m-${currency}-${decimals}`, { style: 'currency', currency, currencyDisplay: 'narrowSymbol', maximumFractionDigits: decimals, minimumFractionDigits: decimals }).format(n)
}

/** $1,2 M / $340 mil en español; $1.2M / $340K en inglés. Para titulares y gráficos. */
export function moneyShort(n: number): string {
  const abs = Math.abs(n)
  const sign = n < 0 ? '-' : ''
  const one = nf('s1', { maximumFractionDigits: 1 })
  const zero = nf('s0', { maximumFractionDigits: 0 })
  if (abs >= 1e9) return `${sign}$${one.format(abs / 1e9)}${t(' mil M')}`
  if (abs >= 1e6) return `${sign}$${one.format(abs / 1e6)}${t(' M')}`
  if (abs >= 1e3) return `${sign}$${zero.format(abs / 1e3)}${t(' mil')}`
  return money(n)
}

export function num(n: number, digits = 2): string {
  return nf(`n${digits}`, { maximumFractionDigits: digits }).format(n)
}

export function pct(n: number): string {
  return `${nf('p', { maximumFractionDigits: 1 }).format(n)}${t(' %')}`
}

/** Fechas AAAA-MM-DD se interpretan como fecha local, no UTC. */
function parse(d: string): Date {
  return /^\d{4}-\d{2}-\d{2}$/.test(d) ? new Date(`${d}T00:00:00`) : new Date(d)
}

export const date = (d: string | null | undefined) => (d ? df('d', { day: 'numeric', month: 'short', year: 'numeric' }).format(parse(d)) : '—')
export const dateShort = (d: string | null | undefined) => (d ? df('dm', { day: 'numeric', month: 'short' }).format(parse(d)).replace('.', '') : '—')
export const dateTime = (d: string | null | undefined) => (d ? df('dt', { day: 'numeric', month: 'short', hour: 'numeric', minute: '2-digit' }).format(parse(d)) : '—')
export const monthShort = (ym: string) => df('m', { month: 'short' }).format(parse(`${ym}-01`)).replace('.', '')
export const monthLong = (d: Date) => df('ml', { month: 'long' }).format(d)
export const time = (ms: number) => df('t', { hour: 'numeric', minute: '2-digit' }).format(new Date(ms))

export function today(): string {
  const d = new Date()
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

// Etiquetas de estados y tipos. Son funciones (no objetos) para que tomen el
// idioma activo en cada render.
const docKinds = (): Record<string, string> => ({ quote: t('Cotización'), order: t('Pedido'), invoice: t('Factura'), credit_note: t('Nota crédito'), debit_note: t('Nota débito') })
const statuses = (): Record<string, string> => ({
  draft: t('Borrador'),
  sent: t('Enviada'),
  accepted: t('Aceptada'),
  rejected: t('Rechazada'),
  converted: t('Convertida'),
  confirmed: t('Confirmado'),
  delivered: t('Entregado'),
  invoiced: t('Facturado'),
  cancelled: t('Anulado'),
  issued: t('Pendiente'),
  partial: t('Pago parcial'),
  paid: t('Pagada'),
  void: t('Anulada'),
  credited: t('Acreditada'),
})
const roles = (): Record<string, string> => ({ owner: t('Dueño'), admin: t('Administrador'), sales: t('Ventas'), viewer: t('Solo lectura') })
const activities = (): Record<string, string> => ({ call: t('Llamada'), meeting: t('Reunión'), task: t('Tarea'), note: t('Nota'), email: t('Correo') })

const label = (map: () => Record<string, string>) => (k: string) => map()[k] ?? k
export const docKindLabel = label(docKinds)
export const statusLabel = label(statuses)
export const roleLabel = label(roles)
export const activityLabel = label(activities)

/**
 * Las etapas por defecto se crean en español al registrar la empresa. Se
 * traducen al mostrarlas; las que la empresa renombre o cree se muestran tal cual.
 */
export function stageLabel(name: string): string {
  const known: Record<string, string> = {
    Prospecto: t('Prospecto'),
    Calificado: t('Calificado'),
    Propuesta: t('Propuesta'),
    Negociación: t('Negociación'),
    Ganado: t('Ganado'),
    Perdido: t('Perdido'),
  }
  return known[name] ?? name
}
