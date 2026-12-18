import { useState } from 'react'
import { StyleSheet, Text, View } from 'react-native'
import { router } from 'expo-router'
import { useQuery } from '@tanstack/react-query'
import { api } from '@/lib/api'
import { useAuth } from '@/lib/auth'
import { money, moneyShort, monthLong, num, pct, stageLabel } from '@/lib/format'
import type { Dashboard } from '@/lib/types'
import { c, space } from '@/lib/theme'
import { Badge, Card, Chips, ErrorText, ListRow, Loading, Screen, s } from '@/components/ui'
import { SalesBars } from '@/components/SalesBars'
import { t, tn } from '@/i18n'

export default function Inicio() {
  const { me } = useAuth()
  const q = useQuery({ queryKey: ['dashboard'], queryFn: () => api.get<Dashboard>('/dashboard') })
  // Pendientes en un selector, no en tarjetas apiladas: menos scroll.
  const [tab, setTab] = useState<'overdue' | 'stock'>('overdue')
  if (q.isLoading) return <Loading label={t('Cargando tablero…')} />
  if (!q.data) return <Screen><ErrorText error={q.error} /></Screen>
  const k = q.data.kpis
  const now = new Date()
  const prev = monthLong(new Date(now.getFullYear(), now.getMonth() - 1, 1))
  const open = q.data.pipeline.filter((p) => !p.is_won && !p.is_lost)
  const maxStage = Math.max(1, ...open.map((p) => p.value))

  return (
    <Screen refreshing={q.isRefetching} onRefresh={q.refetch}>
      <Text style={s.muted}>{t('Hola, {name}.', { name: me?.name.split(' ')[0] ?? '' })}</Text>
      <Card>
        <View style={{ padding: space.l, gap: 4 }}>
          <Text style={s.muted}>{t('Facturado en {month}', { month: monthLong(now) })}</Text>
          <Text style={st.big}>{moneyShort(k.sales_month)}</Text>
          <Text style={s.body}>
            {tn(k.invoices_month, '{n} factura hasta hoy.', '{n} facturas hasta hoy.')} {t('{month} cerró en', { month: prev[0]?.toUpperCase() + prev.slice(1) })}{' '}
            <Text style={{ fontWeight: '700' }}>{moneyShort(k.sales_prev_month)}</Text>.
          </Text>
        </View>
        <View style={{ paddingHorizontal: space.l, paddingBottom: space.m }}>
          <SalesBars data={q.data.sales_by_month} />
        </View>
        <View style={st.kpis}>
          <Kpi label={t('Por cobrar')} value={moneyShort(k.receivable)} hint={k.overdue_count ? t('{amount} vencido', { amount: moneyShort(k.overdue_amount) }) : t('Nada vencido')} warn={k.overdue_count > 0} />
          <Kpi label={t('Pipeline')} value={moneyShort(k.open_pipeline)} hint={t('{amount} ponderado', { amount: moneyShort(k.weighted_pipeline) })} />
          <Kpi label={t('Ganado este mes')} value={moneyShort(k.won_month)} hint={t('negocios cerrados')} />
          <Kpi label={t('Tasa de cierre')} value={pct(k.win_rate)} hint={t('últimos 90 días')} />
        </View>
      </Card>

      <Card title={t('Pipeline por etapa')}>
        <View style={{ padding: space.l, gap: 10 }}>
          {open.map((p) => (
            <View key={p.stage_id} style={{ gap: 4 }}>
              <View style={{ flexDirection: 'row', justifyContent: 'space-between' }}>
                <Text style={s.body}>{stageLabel(p.stage)}</Text>
                <Text style={s.money}>
                  {moneyShort(p.value)} <Text style={s.muted}>({p.deals})</Text>
                </Text>
              </View>
              <View style={st.track}>
                <View style={[st.fill, { width: `${(p.value / maxStage) * 100}%` }]} />
              </View>
            </View>
          ))}
        </View>
      </Card>

      <View style={{ gap: space.s }}>
        <Chips
          value={tab}
          onChange={setTab}
          options={[
            { value: 'overdue', label: t('Vencidas ({n})', { n: q.data.overdue.length }) },
            { value: 'stock', label: t('Por reponer ({n})', { n: q.data.low_stock.length }) },
          ]}
        />
      </View>

      {tab === 'overdue' && (
      <Card title={t('Facturas vencidas')}>
        {q.data.overdue.length === 0 && <ListRow first title={t('Ninguna. Buen trabajo de cartera.')} />}
        {q.data.overdue.slice(0, 5).map((o, i) => (
          <ListRow
            key={o.id}
            first={i === 0}
            title={o.number}
            subtitle={`${o.customer}, ${tn(o.days_late, '{n} día de mora', '{n} días de mora')}`}
            right={<Text style={s.money}>{money(o.balance)}</Text>}
            onPress={() => router.push({ pathname: '/documento/[id]', params: { id: o.id } })}
          />
        ))}
      </Card>
      )}

      {tab === 'stock' && (
      <Card title={t('Stock por reponer')}>
        {q.data.low_stock.length === 0 && <ListRow first title={t('Todo está sobre el mínimo.')} />}
        {q.data.low_stock.slice(0, 5).map((p, i) => (
          <ListRow key={p.id} first={i === 0} title={p.name} subtitle={p.sku} right={<Badge color="amber" label={t('{stock} / mín {min}', { stock: num(p.stock, 0), min: num(p.min_stock, 0) })} />} />
        ))}
      </Card>
      )}
    </Screen>
  )
}

function Kpi(props: { label: string; value: string; hint: string; warn?: boolean }) {
  return (
    <View style={st.kpi}>
      <Text style={s.muted}>{props.label}</Text>
      <Text style={st.kpiValue}>{props.value}</Text>
      <Text style={[s.muted, props.warn && { color: c.amber }]}>{props.hint}</Text>
    </View>
  )
}

const st = StyleSheet.create({
  big: { fontSize: 44, fontWeight: '800', color: c.pinkText, letterSpacing: -1.5 },
  kpis: { flexDirection: 'row', flexWrap: 'wrap', borderTopWidth: 1, borderTopColor: c.lineSoft },
  kpi: { width: '50%', minWidth: 150, flexGrow: 1, padding: space.l, borderColor: c.lineSoft, borderRightWidth: 1, borderBottomWidth: 1, gap: 2 },
  kpiValue: { fontSize: 20, fontWeight: '700', color: c.ink },
  track: { height: 8, backgroundColor: c.surface3, overflow: 'hidden' },
  fill: { height: '100%', backgroundColor: c.violet },
})
