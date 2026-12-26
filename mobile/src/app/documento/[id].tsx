import { useState } from 'react'
import { Text, View } from 'react-native'
import { Stack, router, useLocalSearchParams } from 'expo-router'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '@/lib/api'
import { useAuth } from '@/lib/auth'
import { date, docKindLabel, money, num, pct } from '@/lib/format'
import type { SalesDocument } from '@/lib/types'
import { space } from '@/lib/theme'
import { Button, Card, ErrorText, Field, ListRow, Loading, Screen, StatusBadge, s } from '@/components/ui'
import { t } from '@/i18n'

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
      // La factura electrónica responde otro objeto, sin id: no cambia de pantalla.
      if (res.id && res.id !== id) router.replace({ pathname: '/documento/[id]', params: { id: res.id } })
    },
  })

  if (doc.isLoading) return <Loading />
  if (!doc.data) return <Screen><ErrorText error={doc.error} /></Screen>
  const d = doc.data
  const busy = act.isPending
  const canConvertQuote = d.kind === 'quote' && ['draft', 'sent', 'accepted'].includes(d.status)
  const canInvoice = d.kind === 'order' && ['confirmed', 'delivered'].includes(d.status)
  const canPay = d.kind === 'invoice' && ['issued', 'partial'].includes(d.status)
  const canEmit = d.kind === 'invoice' && !d.einvoice && ['issued', 'partial', 'paid'].includes(d.status)
  const einvoiceStatus: Record<string, string> = {
    generated: t('Generada, sin transmitir'), sent: t('Enviada a la DIAN'), accepted: t('Validada por la DIAN'), rejected: t('Rechazada por la DIAN'),
  }

  return (
    <Screen>
      <Stack.Screen options={{ title: d.number }} />
      <View style={{ gap: 6 }}>
        <Text style={s.muted}>{docKindLabel(d.kind)}</Text>
        <Text style={s.h1}>{d.number}</Text>
        <View style={{ flexDirection: 'row', gap: 8, alignItems: 'center' }}>
          <StatusBadge status={d.status} overdue={d.overdue} kind={d.kind} />
          <Text style={s.muted}>
            {date(d.issue_date)}
            {d.due_date ? `, ${t('vence {date}', { date: date(d.due_date) })}` : ''}
          </Text>
        </View>
        <Text style={s.body}>
          {d.contact_name}
          {d.contact_tax_id ? `, ${t('NIT')} ${d.contact_tax_id}` : ''}
        </Text>
      </View>

      <Card title={t('Líneas')}>
        {d.lines?.map((l, i) => (
          <ListRow
            key={l.id}
            first={i === 0}
            title={l.description}
            subtitle={`${num(l.qty)} × ${money(l.unit_price)}${l.discount_pct ? `, −${pct(l.discount_pct)}` : ''}, ${t('IVA')} ${pct(l.tax_rate)}`}
            right={<Text style={s.money}>{money(l.subtotal)}</Text>}
          />
        ))}
        <View style={{ padding: space.l, gap: 4, alignItems: 'flex-end' }}>
          <Text style={s.body}>{t('Subtotal')} {money(d.subtotal)}</Text>
          <Text style={s.body}>{t('IVA')} {money(d.tax_total)}</Text>
          <Text style={[s.h2, { fontSize: 20 }]}>{t('Total')} {money(d.total)}</Text>
          {d.kind === 'invoice' && d.paid_total > 0 && <Text style={s.body}>{t('Saldo')} {money(d.balance)}</Text>}
        </View>
      </Card>

      {d.einvoice && (
        <Card title={t('Factura electrónica')}>
          <View style={{ padding: space.l, gap: 6 }}>
            <Text style={s.h2}>{d.einvoice.number}</Text>
            <Text style={s.body}>{einvoiceStatus[d.einvoice.status] ?? d.einvoice.status}</Text>
            {d.einvoice.environment === 'test' && <Text style={s.muted}>{t('Ambiente de pruebas: sin validez fiscal')}</Text>}
            <Text style={s.muted}>{t('CUFE')}</Text>
            <Text style={[s.body, { fontFamily: 'monospace', fontSize: 12 }]} selectable>{d.einvoice.cufe}</Text>
          </View>
        </Card>
      )}

      {canWrite && (canConvertQuote || canInvoice || canPay || canEmit) && (
        <Card title={t('Acciones')}>
          <View style={{ padding: space.l, gap: space.m }}>
            <ErrorText error={act.error} />
            {canConvertQuote && <Button kind="primary" label={t('Convertir en pedido (descuenta inventario)')} busy={busy} onPress={() => act.mutate({ path: 'convert' })} />}
            {canEmit && <Button label={t('Emitir factura electrónica')} busy={busy} onPress={() => act.mutate({ path: 'einvoice' })} />}
            {canInvoice && <Button kind="primary" label={t('Facturar pedido')} busy={busy} onPress={() => act.mutate({ path: 'convert', body: { due_days: 30 } })} />}
            {canPay && (
              <>
                <Field label={t('Registrar pago (saldo {amount})', { amount: money(d.balance) })} keyboardType="numeric" placeholder={String(d.balance)} value={amount} onChangeText={setAmount} />
                <Button
                  kind="primary"
                  label={amount ? t('Registrar {amount}', { amount: money(Number(amount) || 0) }) : t('Pagar saldo completo')}
                  busy={busy}
                  onPress={() => act.mutate({ path: 'payments', body: { amount: amount ? Number(amount) : d.balance, method: 'transfer' } })}
                />
              </>
            )}
          </View>
        </Card>
      )}

      {d.related && d.related.length > 0 && (
        <Card title={t('Relacionados')}>
          {d.related.map((r, i) => (
            <ListRow key={r.id} first={i === 0} title={`${docKindLabel(r.kind)} ${r.number}`} right={<StatusBadge status={r.status} />} onPress={() => router.push({ pathname: '/documento/[id]', params: { id: r.id } })} />
          ))}
        </Card>
      )}
    </Screen>
  )
}
