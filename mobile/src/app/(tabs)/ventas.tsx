import { useState } from 'react'
import { Text, View } from 'react-native'
import { router } from 'expo-router'
import { useQuery } from '@tanstack/react-query'
import { api, qs } from '@/lib/api'
import { date, money } from '@/lib/format'
import type { DocKind, SalesDocument } from '@/lib/types'
import { Card, Chips, ErrorText, ListRow, Loading, Pager, Screen, StatusBadge, s, usePaged } from '@/components/ui'
import { t } from '@/i18n'

export default function Ventas() {
  const [kind, setKind] = useState<DocKind>('invoice')
  const [status, setStatus] = useState('')
  const list = useQuery({
    queryKey: ['documents', kind, status],
    queryFn: () => api.get<SalesDocument[]>('/documents' + qs({ kind, status, limit: 100 })),
  })
  const paged = usePaged(list.data, 8, `${kind}|${status}`)
  const statuses: Record<DocKind, { value: string; label: string }[]> = {
    quote: [{ value: '', label: t('Todas') }, { value: 'draft', label: t('Borrador') }, { value: 'sent', label: t('Enviadas') }],
    order: [{ value: '', label: t('Todos') }, { value: 'confirmed', label: t('Por facturar') }],
    invoice: [{ value: '', label: t('Todas') }, { value: 'overdue', label: t('Vencidas') }, { value: 'partial', label: t('Pago parcial') }, { value: 'paid', label: t('Pagadas') }],
    credit_note: [],
    debit_note: [{ value: '', label: t('Todas') }, { value: 'overdue', label: t('Vencidas') }, { value: 'paid', label: t('Pagadas') }],
  }
  return (
    <Screen refreshing={list.isRefetching} onRefresh={list.refetch}>
      <Chips
        value={kind}
        onChange={(k) => {
          setKind(k)
          setStatus('')
        }}
        options={[{ value: 'quote', label: t('Cotizaciones') }, { value: 'order', label: t('Pedidos') }, { value: 'invoice', label: t('Facturas') }, { value: 'credit_note', label: t('Notas crédito') }, { value: 'debit_note', label: t('Notas débito') }]}
      />
      {statuses[kind].length > 0 && <Chips value={status} onChange={setStatus} options={statuses[kind]} />}
      <ErrorText error={list.error} />
      {list.isLoading ? (
        <Loading />
      ) : (
        <Card>
          {!list.data?.length && <ListRow first title={t('No hay documentos con este filtro.')} />}
          {paged.slice.map((d, i) => (
            <ListRow
              key={d.id}
              first={i === 0}
              title={`${d.number}  ${d.contact_name}`}
              subtitle={`${date(d.issue_date)}${d.kind === 'invoice' && d.balance > 0 ? `, ${t('saldo {amount}', { amount: money(d.balance) })}` : ''}`}
              right={
                <View style={{ alignItems: 'flex-end', gap: 4 }}>
                  <Text style={s.money}>{money(d.total)}</Text>
                  <StatusBadge status={d.status} overdue={d.overdue} kind={d.kind} />
                </View>
              }
              onPress={() => router.push({ pathname: '/documento/[id]', params: { id: d.id } })}
            />
          ))}
          <Pager {...paged} />
        </Card>
      )}
    </Screen>
  )
}
