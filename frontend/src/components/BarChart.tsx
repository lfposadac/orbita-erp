import { useId } from 'react'
import { monthShort, moneyShort } from '../lib/format'
import type { MonthSales } from '../lib/types'
import { t } from '../i18n'

/**
 * Barras de ventas por mes en un solo color. El mes en curso va rayado (no
 * relleno) porque aún está incompleto y no debe leerse como una caída.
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
    <svg className="bars" viewBox={`0 0 ${W} ${H}`} role="img" aria-label={t('Ventas por mes. {summary}', { summary })}>
      <defs>
        <pattern id={gid} width="6" height="6" patternUnits="userSpaceOnUse" patternTransform="rotate(45)">
          <rect width="6" height="6" fill="#241c30" />
          <rect width="2.5" height="6" fill="#ec4899" />
        </pattern>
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
            <rect x={x} y={y} width={barW} height={Math.max(h, d.total > 0 ? 2 : 0)} fill={current ? `url(#${gid})` : '#8b5cf6'} stroke={current ? '#ec4899' : undefined} strokeWidth={current ? 1 : undefined} />
            <text className="value-label" x={x + barW / 2} y={y - 7} textAnchor="middle">
              {d.total > 0 ? moneyShort(d.total) : ''}
            </text>
            <text x={x + barW / 2} y={H - 7} textAnchor="middle">
              {monthShort(d.month)}
              {current ? t(' (en curso)') : ''}
            </text>
          </g>
        )
      })}
    </svg>
  )
}
