import { useState } from 'react'
import { Text, View } from 'react-native'
import { router } from 'expo-router'
import { useQuery } from '@tanstack/react-query'
import { api, qs } from '@/lib/api'
import { date, money } from '@/lib/format'
import type { DocKind, SalesDocument } from '@/lib/types'
import { Card, Chips, ErrorText, ListRow, Loading, Screen, StatusBadge, s } from '@/components/ui'

export default function Ventas() {
  const [kind, setKind] = useState<DocKind>('invoice')
  const [status, setStatus] = useState('')
  const list = useQuery({
    queryKey: ['documents', kind, status],
    queryFn: () => api.get<SalesDocument[]>('/documents' + qs({ kind, status, limit: 100 })),
  })
  const statuses: Record<DocKind, { value: string; label: string }[]> = {
    quote: [{ value: '', label: 'Todas' }, { value: 'draft', label: 'Borrador' }, { value: 'sent', label: 'Enviadas' }],
    order: [{ value: '', label: 'Todos' }, { value: 'confirmed', label: 'Por facturar' }],
    invoice: [{ value: '', label: 'Todas' }, { value: 'overdue', label: 'Vencidas' }, { value: 'partial', label: 'Pago parcial' }, { value: 'paid', label: 'Pagadas' }],
  }
  return (
    <Screen refreshing={list.isRefetching} onRefresh={list.refetch}>
      <Chips
        value={kind}
        onChange={(k) => {
          setKind(k)
          setStatus('')
        }}
        options={[{ value: 'quote', label: 'Cotizaciones' }, { value: 'order', label: 'Pedidos' }, { value: 'invoice', label: 'Facturas' }]}
      />
      <Chips value={status} onChange={setStatus} options={statuses[kind]} />
      <ErrorText error={list.error} />
      {list.isLoading ? (
        <Loading />
      ) : (
        <Card>
          {!list.data?.length && <ListRow first title="No hay documentos con este filtro." />}
          {list.data?.map((d, i) => (
            <ListRow
              key={d.id}
              first={i === 0}
              title={`${d.number}  ${d.contact_name}`}
              subtitle={`${date(d.issue_date)}${d.kind === 'invoice' && d.balance > 0 ? `, saldo ${money(d.balance)}` : ''}`}
              right={
                <View style={{ alignItems: 'flex-end', gap: 4 }}>
                  <Text style={s.money}>{money(d.total)}</Text>
                  <StatusBadge status={d.status} overdue={d.overdue} />
                </View>
              }
              onPress={() => router.push({ pathname: '/documento/[id]', params: { id: d.id } })}
            />
          ))}
        </Card>
      )}
    </Screen>
  )
}
