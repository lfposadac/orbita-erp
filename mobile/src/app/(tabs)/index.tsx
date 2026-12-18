import { StyleSheet, Text, View } from 'react-native'
import { router } from 'expo-router'
import { useQuery } from '@tanstack/react-query'
import { api } from '@/lib/api'
import { useAuth } from '@/lib/auth'
import { money, moneyShort, monthLong, num, pct } from '@/lib/format'
import type { Dashboard } from '@/lib/types'
import { c, space } from '@/lib/theme'
import { Badge, Card, ErrorText, ListRow, Loading, Screen, s } from '@/components/ui'
import { SalesBars } from '@/components/SalesBars'

export default function Inicio() {
  const { me } = useAuth()
  const q = useQuery({ queryKey: ['dashboard'], queryFn: () => api.get<Dashboard>('/dashboard') })
  if (q.isLoading) return <Loading label="Cargando tablero…" />
  if (!q.data) return <Screen><ErrorText error={q.error} /></Screen>
  const k = q.data.kpis
  const now = new Date()
  const prev = monthLong(new Date(now.getFullYear(), now.getMonth() - 1, 1))
  const open = q.data.pipeline.filter((p) => !p.is_won && !p.is_lost)
  const maxStage = Math.max(1, ...open.map((p) => p.value))

  return (
    <Screen refreshing={q.isRefetching} onRefresh={q.refetch}>
      <Text style={s.muted}>Hola, {me?.name.split(' ')[0]}.</Text>
      <Card>
        <View style={{ padding: space.l, gap: 4 }}>
          <Text style={s.muted}>Facturado en {monthLong(now)}</Text>
          <Text style={st.big}>{moneyShort(k.sales_month)}</Text>
          <Text style={s.body}>
            {k.invoices_month} facturas hasta hoy. {prev[0]?.toUpperCase() + prev.slice(1)} cerró en <Text style={{ fontWeight: '700' }}>{moneyShort(k.sales_prev_month)}</Text>.
          </Text>
        </View>
        <View style={{ paddingHorizontal: space.l, paddingBottom: space.m }}>
          <SalesBars data={q.data.sales_by_month} />
        </View>
        <View style={st.kpis}>
          <Kpi label="Por cobrar" value={moneyShort(k.receivable)} hint={k.overdue_count ? `${moneyShort(k.overdue_amount)} vencido` : 'Nada vencido'} warn={k.overdue_count > 0} />
          <Kpi label="Pipeline" value={moneyShort(k.open_pipeline)} hint={`${moneyShort(k.weighted_pipeline)} ponderado`} />
          <Kpi label="Ganado este mes" value={moneyShort(k.won_month)} hint="negocios cerrados" />
          <Kpi label="Tasa de cierre" value={pct(k.win_rate)} hint="últimos 90 días" />
        </View>
      </Card>

      <Card title="Pipeline por etapa">
        <View style={{ padding: space.l, gap: 10 }}>
          {open.map((p) => (
            <View key={p.stage_id} style={{ gap: 4 }}>
              <View style={{ flexDirection: 'row', justifyContent: 'space-between' }}>
                <Text style={s.body}>{p.stage}</Text>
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

      <Card title="Facturas vencidas">
        {q.data.overdue.length === 0 && <ListRow first title="Ninguna. Buen trabajo de cartera." />}
        {q.data.overdue.slice(0, 5).map((o, i) => (
          <ListRow
            key={o.id}
            first={i === 0}
            title={o.number}
            subtitle={`${o.customer}, ${o.days_late} días de mora`}
            right={<Text style={s.money}>{money(o.balance)}</Text>}
            onPress={() => router.push({ pathname: '/documento/[id]', params: { id: o.id } })}
          />
        ))}
      </Card>

      <Card title="Stock por reponer">
        {q.data.low_stock.length === 0 && <ListRow first title="Todo está sobre el mínimo." />}
        {q.data.low_stock.map((p, i) => (
          <ListRow key={p.id} first={i === 0} title={p.name} subtitle={p.sku} right={<Badge color="amber" label={`${num(p.stock, 0)} / mín ${num(p.min_stock, 0)}`} />} />
        ))}
      </Card>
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
  big: { fontSize: 42, fontWeight: '700', color: c.brandStrong, letterSpacing: -1 },
  kpis: { flexDirection: 'row', flexWrap: 'wrap', borderTopWidth: 1, borderTopColor: c.lineSoft },
  kpi: { width: '50%', minWidth: 150, flexGrow: 1, padding: space.l, borderColor: c.lineSoft, borderRightWidth: 1, borderBottomWidth: 1, gap: 2 },
  kpiValue: { fontSize: 20, fontWeight: '700', color: c.ink },
  track: { height: 8, backgroundColor: c.lineSoft, borderRadius: 4, overflow: 'hidden' },
  fill: { height: '100%', backgroundColor: c.brand, borderRadius: 4 },
})
