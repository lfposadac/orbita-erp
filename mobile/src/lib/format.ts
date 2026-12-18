// Formato regional (es-CO por defecto). La moneda viene de la configuración de la empresa.

let currency = 'COP'
export const setCurrency = (c: string) => {
  currency = c
}

const cache = new Map<string, Intl.NumberFormat>()
function nf(key: string, opts: Intl.NumberFormatOptions) {
  let f = cache.get(key)
  if (!f) {
    f = new Intl.NumberFormat('es-CO', opts)
    cache.set(key, f)
  }
  return f
}

export function money(n: number): string {
  const decimals = currency === 'COP' || currency === 'CLP' ? 0 : 2
  return nf(`m-${currency}-${decimals}`, { style: 'currency', currency, maximumFractionDigits: decimals, minimumFractionDigits: decimals }).format(n)
}

/** $1,2 M / $340 mil — para titulares y gráficos. */
export function moneyShort(n: number): string {
  const abs = Math.abs(n)
  const sign = n < 0 ? '-' : ''
  if (abs >= 1e9) return `${sign}$${nf('s1', { maximumFractionDigits: 1 }).format(abs / 1e9)} mil M`
  if (abs >= 1e6) return `${sign}$${nf('s1', { maximumFractionDigits: 1 }).format(abs / 1e6)} M`
  if (abs >= 1e3) return `${sign}$${nf('s0', { maximumFractionDigits: 0 }).format(abs / 1e3)} mil`
  return money(n)
}

export function num(n: number, digits = 2): string {
  return nf(`n${digits}`, { maximumFractionDigits: digits }).format(n)
}

export function pct(n: number): string {
  return `${nf('p', { maximumFractionDigits: 1 }).format(n)} %`
}

const dateFmt = new Intl.DateTimeFormat('es-CO', { day: 'numeric', month: 'short', year: 'numeric' })
const dateTimeFmt = new Intl.DateTimeFormat('es-CO', { day: 'numeric', month: 'short', hour: 'numeric', minute: '2-digit' })
const dayMonthFmt = new Intl.DateTimeFormat('es-CO', { day: 'numeric', month: 'short' })
const monthFmt = new Intl.DateTimeFormat('es-CO', { month: 'short' })
const monthLongFmt = new Intl.DateTimeFormat('es-CO', { month: 'long' })

/** Fechas AAAA-MM-DD se interpretan como fecha local, no UTC. */
function parse(d: string): Date {
  return /^\d{4}-\d{2}-\d{2}$/.test(d) ? new Date(`${d}T00:00:00`) : new Date(d)
}

export const date = (d: string | null | undefined) => (d ? dateFmt.format(parse(d)) : '—')
export const dateShort = (d: string | null | undefined) => (d ? dayMonthFmt.format(parse(d)).replace('.', '') : '—')
export const dateTime = (d: string | null | undefined) => (d ? dateTimeFmt.format(parse(d)) : '—')
export const monthShort = (ym: string) => monthFmt.format(parse(`${ym}-01`)).replace('.', '')
export const monthLong = (d: Date) => monthLongFmt.format(d)

export function today(): string {
  const d = new Date()
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

export const docKindLabel: Record<string, string> = { quote: 'Cotización', order: 'Pedido', invoice: 'Factura' }

export const statusLabel: Record<string, string> = {
  draft: 'Borrador',
  sent: 'Enviada',
  accepted: 'Aceptada',
  rejected: 'Rechazada',
  converted: 'Convertida',
  confirmed: 'Confirmado',
  delivered: 'Entregado',
  invoiced: 'Facturado',
  cancelled: 'Anulado',
  issued: 'Pendiente',
  partial: 'Pago parcial',
  paid: 'Pagada',
  void: 'Anulada',
}

export const roleLabel: Record<string, string> = { owner: 'Dueño', admin: 'Administrador', sales: 'Ventas', viewer: 'Solo lectura' }

export const activityLabel: Record<string, string> = { call: 'Llamada', meeting: 'Reunión', task: 'Tarea', note: 'Nota', email: 'Correo' }
