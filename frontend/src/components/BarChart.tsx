import { monthShort, moneyShort } from '../lib/format'
import type { MonthSales } from '../lib/types'

/**
 * Barras de ventas por mes. Una sola serie, un solo color; el mes en curso va
 * más claro porque aún está incompleto y no debe leerse como una caída.
 */
export function SalesBars({ data }: { data: MonthSales[] }) {
  const W = 560
  const H = 190
  const top = 22
  const bottom = 24
  const max = Math.max(1, ...data.map((d) => d.total))
  const slot = W / Math.max(1, data.length)
  const barW = Math.min(56, slot * 0.58)
  const summary = data.map((d) => `${monthShort(d.month)}: ${moneyShort(d.total)}`).join(', ')

  return (
    <svg className="bars" viewBox={`0 0 ${W} ${H}`} preserveAspectRatio="none" role="img" aria-label={`Ventas por mes. ${summary}`}>
      <line x1="0" x2={W} y1={H - bottom} y2={H - bottom} stroke="var(--line)" />
      {data.map((d, i) => {
        const h = ((H - top - bottom) * d.total) / max
        const x = i * slot + (slot - barW) / 2
        const y = H - bottom - h
        const current = i === data.length - 1
        return (
          <g key={d.month}>
            <rect x={x} y={y} width={barW} height={Math.max(h, d.total > 0 ? 2 : 0)} rx="3" fill={current ? 'var(--brand-ink)' : 'var(--brand)'} />
            <text className="value-label" x={x + barW / 2} y={y - 6} textAnchor="middle">
              {d.total > 0 ? moneyShort(d.total) : ''}
            </text>
            <text x={x + barW / 2} y={H - 7} textAnchor="middle">
              {monthShort(d.month)}
              {current ? ' (en curso)' : ''}
            </text>
          </g>
        )
      })}
    </svg>
  )
}
