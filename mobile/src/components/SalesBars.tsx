import { t } from '@/i18n'
import { useState } from 'react'
import { Platform, View } from 'react-native'
import Svg, { Defs, Line, Pattern, Rect, Text as SvgText } from 'react-native-svg'
import { c } from '@/lib/theme'
import { monthShort, moneyShort } from '@/lib/format'
import type { MonthSales } from '@/lib/types'

/** Ventas por mes: una serie, un color; el mes en curso más claro porque está incompleto. */
export function SalesBars({ data }: { data: MonthSales[] }) {
  const [w, setW] = useState(320)
  const H = 170
  const top = 20
  const bottom = 22
  const font = Platform.select({ web: 'system-ui, -apple-system, Segoe UI, Roboto, sans-serif', default: undefined })
  const max = Math.max(1, ...data.map((d) => d.total))
  const slot = w / Math.max(1, data.length)
  const barW = Math.min(44, slot * 0.6)
  const label = data.map((d) => `${monthShort(d.month)} ${moneyShort(d.total)}`).join(', ')
  return (
    <View onLayout={(e) => setW(e.nativeEvent.layout.width)} accessible accessibilityLabel={t('Ventas por mes. {summary}', { summary: label })}>
      <Svg width={w} height={H}>
        <Defs>
          <Pattern id="current" width="6" height="6" patternUnits="userSpaceOnUse" patternTransform="rotate(45)">
            <Rect width="6" height="6" fill={c.surface3} />
            <Rect width="2.5" height="6" fill={c.pink} />
          </Pattern>
        </Defs>
        <Line x1={0} x2={w} y1={H - bottom} y2={H - bottom} stroke={c.line} />
        {data.map((d, i) => {
          const h = ((H - top - bottom) * d.total) / max
          const x = i * slot + (slot - barW) / 2
          const y = H - bottom - h
          const last = i === data.length - 1
          return [
            <Rect key={`r${i}`} x={x} y={y} width={barW} height={Math.max(h, d.total > 0 ? 2 : 0)} fill={last ? 'url(#current)' : c.violet} stroke={last ? c.pink : undefined} strokeWidth={last ? 1 : 0} />,
            <SvgText key={`v${i}`} x={x + barW / 2} y={y - 5} fontFamily={font} fontSize={10} fontWeight="600" fill={c.ink2} textAnchor="middle">
              {d.total > 0 ? moneyShort(d.total).replace('$', '') : ''}
            </SvgText>,
            <SvgText key={`m${i}`} x={x + barW / 2} y={H - 6} fontFamily={font} fontSize={11} fill={c.muted} textAnchor="middle">
              {monthShort(d.month)}
            </SvgText>,
          ]
        })}
      </Svg>
    </View>
  )
}
