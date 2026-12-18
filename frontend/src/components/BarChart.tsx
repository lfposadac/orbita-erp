import { useId } from 'react'
import { monthShort, moneyShort } from '../lib/format'
import type { MonthSales } from '../lib/types'

/**
 * Barras de ventas por mes. Una sola serie con el degradado de la marca; el mes
 * en curso va translúcido porque aún está incompleto y no debe leerse como caída.
 * Accesible: role="img" con el resumen completo en aria-label.
 */
export function SalesBars({ data }: { data: MonthSales[] }) {
  const gid = useId()
  const W = 560
  const H = 200
  const top = 24
  const bottom = 24
  const max = Math.max(1, ...data.map((d) => d.total))
  const slot = W / Math.max(1, data.length)
  const barW = Math.min(54, slot * 0.56)
  const summary = data.map((d) => `${monthShort(d.month)}: ${moneyShort(d.total)}`).join(', ')

  return (
    <svg className="bars" viewBox={`0 0 ${W} ${H}`} role="img" aria-label={`Ventas por mes. ${summary}`}>
      <defs>
        <linearGradient id={gid} x1="0" y1="1" x2="0" y2="0">
          <stop offset="0" stopColor="#8b5cf6" />
          <stop offset="1" stopColor="#ec4899" />
        </linearGradient>
      </defs>
      {[0.25, 0.5, 0.75].map((f) => (
        <line key={f} x1="0" x2={W} y1={top + (H - top - bottom) * f} y2={top + (H - top - bottom) * f} stroke="#211a2c" />
      ))}
      <line x1="0" x2={W} y1={H - bottom} y2={H - bottom} stroke="#2b2238" />
      {data.map((d, i) => {
        const h = ((H - top - bottom) * d.total) / max
        const x = i * slot + (slot - barW) / 2
        const y = H - bottom - h
        const current = i === data.length - 1
        return (
          <g key={d.month}>
            <rect x={x} y={y} width={barW} height={Math.max(h, d.total > 0 ? 2 : 0)} fill={`url(#${gid})`} opacity={current ? 0.45 : 1} />
            <text className="value-label" x={x + barW / 2} y={y - 7} textAnchor="middle">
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
