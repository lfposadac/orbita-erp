import { Linking, Text, View } from 'react-native'
import { Stack, router, useLocalSearchParams } from 'expo-router'
import { useQueries } from '@tanstack/react-query'
import { api, qs } from '@/lib/api'
import { activityLabel, date, docKindLabel, money, moneyShort } from '@/lib/format'
import type { Activity, Contact, SalesDocument } from '@/lib/types'
import { c, space } from '@/lib/theme'
import { Card, ErrorText, ListRow, Loading, Screen, StatusBadge, s } from '@/components/ui'

export default function ContactoDetalle() {
  const { id } = useLocalSearchParams<{ id: string }>()
  // Consultas independientes en paralelo, sin cascada.
  const [contact, docs, acts] = useQueries({
    queries: [
      { queryKey: ['contacts', 'one', id], queryFn: () => api.get<Contact>(`/contacts/${id}`) },
      { queryKey: ['documents', { contact: id }], queryFn: () => api.get<SalesDocument[]>('/documents' + qs({ contact_id: id, limit: 50 })) },
      { queryKey: ['activities', { contact: id }], queryFn: () => api.get<Activity[]>('/activities' + qs({ contact_id: id })) },
    ],
  })
  if (contact.isLoading) return <Loading />
  if (!contact.data) return <Screen><ErrorText error={contact.error} /></Screen>
  const ct = contact.data
  const invoices = (docs.data ?? []).filter((d) => d.kind === 'invoice' && d.status !== 'void')
  const invoiced = invoices.reduce((a, d) => a + d.total, 0)
  const balance = invoices.reduce((a, d) => a + d.balance, 0)

  return (
    <Screen>
      <Stack.Screen options={{ title: ct.name }} />
      <View style={{ gap: 4 }}>
        <Text style={s.h1}>{ct.name}</Text>
        <Text style={s.muted}>{[ct.kind === 'company' ? 'Empresa' : 'Persona', ct.tax_id && `NIT ${ct.tax_id}`, ct.city].filter(Boolean).join(', ')}</Text>
      </View>
      <View style={{ flexDirection: 'row', gap: space.m }}>
        <Card style={{ flex: 1 }}>
          <View style={{ padding: space.l }}>
            <Text style={s.muted}>Facturado</Text>
            <Text style={{ fontSize: 22, fontWeight: '700', color: c.ink }}>{moneyShort(invoiced)}</Text>
          </View>
        </Card>
        <Card style={{ flex: 1 }}>
          <View style={{ padding: space.l }}>
            <Text style={s.muted}>Por cobrar</Text>
            <Text style={{ fontSize: 22, fontWeight: '700', color: balance > 0 ? c.amber : c.ink }}>{moneyShort(balance)}</Text>
          </View>
        </Card>
      </View>
      <Card title="Datos">
        {ct.email ? <ListRow first title={ct.email} subtitle="Correo" onPress={() => Linking.openURL(`mailto:${ct.email}`)} /> : null}
        {ct.phone ? <ListRow title={ct.phone} subtitle="Teléfono" onPress={() => Linking.openURL(`tel:${ct.phone.replace(/\s/g, '')}`)} /> : null}
        <ListRow title={ct.owner_name || '—'} subtitle="Responsable" />
        {ct.company_name ? <ListRow title={ct.company_name} subtitle="Empresa" onPress={() => ct.company_id && router.push({ pathname: '/contacto/[id]', params: { id: ct.company_id } })} /> : null}
      </Card>
      <Card title="Actividad">
        {!acts.data?.length && <ListRow first title="Sin actividades." />}
        {acts.data?.map((a, i) => (
          <ListRow key={a.id} first={i === 0} title={a.subject} subtitle={`${activityLabel[a.kind]}${a.done ? ', hecha' : ''}`} />
        ))}
      </Card>
      <Card title="Documentos de venta">
        {!docs.data?.length && <ListRow first title="Sin cotizaciones, pedidos ni facturas." />}
        {docs.data?.map((d, i) => (
          <ListRow
            key={d.id}
            first={i === 0}
            title={`${docKindLabel[d.kind]} ${d.number}`}
            subtitle={date(d.issue_date)}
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
    </Screen>
  )
}
