import { useState } from 'react'
import { Text, View } from 'react-native'
import { Stack, router, useLocalSearchParams } from 'expo-router'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '@/lib/api'
import { useAuth } from '@/lib/auth'
import { date, docKindLabel, money, num } from '@/lib/format'
import type { SalesDocument } from '@/lib/types'
import { space } from '@/lib/theme'
import { Button, Card, ErrorText, Field, ListRow, Loading, Screen, StatusBadge, s } from '@/components/ui'

export default function DocumentoDetalle() {
  const { id } = useLocalSearchParams<{ id: string }>()
  const { canWrite } = useAuth()
  const qc = useQueryClient()
  const doc = useQuery({ queryKey: ['documents', 'one', id], queryFn: () => api.get<SalesDocument>(`/documents/${id}`) })
  const [amount, setAmount] = useState('')

  const act = useMutation({
    mutationFn: (v: { path: string; body?: unknown }) => api.post<SalesDocument>(`/documents/${id}/${v.path}`, v.body),
    onSuccess: (res) => {
      qc.invalidateQueries({ queryKey: ['documents'] })
      qc.invalidateQueries({ queryKey: ['dashboard'] })
      setAmount('')
      if (res.id !== id) router.replace({ pathname: '/documento/[id]', params: { id: res.id } })
    },
  })

  if (doc.isLoading) return <Loading />
  if (!doc.data) return <Screen><ErrorText error={doc.error} /></Screen>
  const d = doc.data
  const busy = act.isPending
  const canConvertQuote = d.kind === 'quote' && ['draft', 'sent', 'accepted'].includes(d.status)
  const canInvoice = d.kind === 'order' && ['confirmed', 'delivered'].includes(d.status)
  const canPay = d.kind === 'invoice' && ['issued', 'partial'].includes(d.status)

  return (
    <Screen>
      <Stack.Screen options={{ title: d.number }} />
      <View style={{ gap: 6 }}>
        <Text style={s.muted}>{docKindLabel[d.kind]}</Text>
        <Text style={s.h1}>{d.number}</Text>
        <View style={{ flexDirection: 'row', gap: 8, alignItems: 'center' }}>
          <StatusBadge status={d.status} overdue={d.overdue} />
          <Text style={s.muted}>
            {date(d.issue_date)}
            {d.due_date ? `, vence ${date(d.due_date)}` : ''}
          </Text>
        </View>
        <Text style={s.body}>
          {d.contact_name}
          {d.contact_tax_id ? `, NIT ${d.contact_tax_id}` : ''}
        </Text>
      </View>

      <Card title="Líneas">
        {d.lines?.map((l, i) => (
          <ListRow
            key={l.id}
            first={i === 0}
            title={l.description}
            subtitle={`${num(l.qty)} × ${money(l.unit_price)}${l.discount_pct ? `, −${num(l.discount_pct)} %` : ''}, IVA ${num(l.tax_rate)} %`}
            right={<Text style={s.money}>{money(l.subtotal)}</Text>}
          />
        ))}
        <View style={{ padding: space.l, gap: 4, alignItems: 'flex-end' }}>
          <Text style={s.body}>Subtotal {money(d.subtotal)}</Text>
          <Text style={s.body}>IVA {money(d.tax_total)}</Text>
          <Text style={[s.h2, { fontSize: 20 }]}>Total {money(d.total)}</Text>
          {d.kind === 'invoice' && d.paid_total > 0 && <Text style={s.body}>Saldo {money(d.balance)}</Text>}
        </View>
      </Card>

      {canWrite && (canConvertQuote || canInvoice || canPay) && (
        <Card title="Acciones">
          <View style={{ padding: space.l, gap: space.m }}>
            <ErrorText error={act.error} />
            {canConvertQuote && <Button kind="primary" label="Convertir en pedido (descuenta inventario)" busy={busy} onPress={() => act.mutate({ path: 'convert' })} />}
            {canInvoice && <Button kind="primary" label="Facturar pedido" busy={busy} onPress={() => act.mutate({ path: 'convert', body: { due_days: 30 } })} />}
            {canPay && (
              <>
                <Field label={`Registrar pago (saldo ${money(d.balance)})`} keyboardType="numeric" placeholder={String(d.balance)} value={amount} onChangeText={setAmount} />
                <Button
                  kind="primary"
                  label={amount ? `Registrar ${money(Number(amount) || 0)}` : 'Pagar saldo completo'}
                  busy={busy}
                  onPress={() => act.mutate({ path: 'payments', body: { amount: amount ? Number(amount) : d.balance, method: 'transfer' } })}
                />
              </>
            )}
          </View>
        </Card>
      )}

      {d.related && d.related.length > 0 && (
        <Card title="Relacionados">
          {d.related.map((r, i) => (
            <ListRow key={r.id} first={i === 0} title={`${docKindLabel[r.kind]} ${r.number}`} right={<StatusBadge status={r.status} />} onPress={() => router.push({ pathname: '/documento/[id]', params: { id: r.id } })} />
          ))}
        </Card>
      )}
    </Screen>
  )
}
