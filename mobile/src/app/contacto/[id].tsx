import { useState } from 'react'
import { Linking, Text, View } from 'react-native'
import { Stack, router, useLocalSearchParams } from 'expo-router'
import { useQueries } from '@tanstack/react-query'
import { api, qs } from '@/lib/api'
import { activityLabel, date, docKindLabel, money, moneyShort } from '@/lib/format'
import type { Activity, Contact, SalesDocument } from '@/lib/types'
import { c, space } from '@/lib/theme'
import { Card, ErrorText, ListRow, Loading, Screen, StatusBadge, s, Chips, Pager, usePaged } from '@/components/ui'
import { t } from '@/i18n'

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
  const [tab, setTab] = useState<'activity' | 'docs'>('docs')
  const actsPage = usePaged(acts.data, 6, tab)
  const docsPage = usePaged(docs.data, 6, tab)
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
        <Text style={s.muted}>{[ct.kind === 'company' ? t('Empresa') : t('Persona'), ct.tax_id && `${t('NIT')} ${ct.tax_id}`, ct.city].filter(Boolean).join(', ')}</Text>
      </View>
      <View style={{ flexDirection: 'row', gap: space.m }}>
        <Card style={{ flex: 1 }}>
          <View style={{ padding: space.l }}>
            <Text style={s.muted}>{t('Facturado')}</Text>
            <Text style={{ fontSize: 22, fontWeight: '700', color: c.ink }}>{moneyShort(invoiced)}</Text>
          </View>
        </Card>
        <Card style={{ flex: 1 }}>
          <View style={{ padding: space.l }}>
            <Text style={s.muted}>{t('Por cobrar')}</Text>
            <Text style={{ fontSize: 22, fontWeight: '700', color: balance > 0 ? c.amber : c.ink }}>{moneyShort(balance)}</Text>
          </View>
        </Card>
      </View>
      <Card title={t('Datos')}>
        {ct.email ? <ListRow first title={ct.email} subtitle={t('Correo')} onPress={() => Linking.openURL(`mailto:${ct.email}`)} /> : null}
        {ct.phone ? <ListRow title={ct.phone} subtitle={t('Teléfono')} onPress={() => Linking.openURL(`tel:${ct.phone.replace(/\s/g, '')}`)} /> : null}
        <ListRow title={ct.owner_name || '—'} subtitle={t('Responsable')} />
        {ct.company_name ? <ListRow title={ct.company_name} subtitle={t('Empresa')} onPress={() => ct.company_id && router.push({ pathname: '/contacto/[id]', params: { id: ct.company_id } })} /> : null}
      </Card>
      {/* Historial en un selector con paginación, en lugar de dos listas largas. */}
      <Chips
        value={tab}
        onChange={setTab}
        options={[
          { value: 'docs', label: t('Documentos ({n})', { n: docs.data?.length ?? 0 }) },
          { value: 'activity', label: t('Actividad ({n})', { n: acts.data?.length ?? 0 }) },
        ]}
      />
      {tab === 'activity' && (
        <Card>
          {!acts.data?.length && <ListRow first title={t('Sin actividades.')} />}
          {actsPage.slice.map((a, i) => (
            <ListRow key={a.id} first={i === 0} title={a.subject} subtitle={`${activityLabel(a.kind)}${a.done ? `, ${t('hecha')}` : ''}`} />
          ))}
          <Pager {...actsPage} />
        </Card>
      )}
      {tab === 'docs' && (
        <Card>
          {!docs.data?.length && <ListRow first title={t('Sin cotizaciones, pedidos ni facturas.')} />}
          {docsPage.slice.map((d, i) => (
            <ListRow
              key={d.id}
              first={i === 0}
              title={`${docKindLabel(d.kind)} ${d.number}`}
              subtitle={date(d.issue_date)}
              right={
                <View style={{ alignItems: 'flex-end', gap: 4 }}>
                  <Text style={s.money}>{money(d.total)}</Text>
                  <StatusBadge status={d.status} overdue={d.overdue} kind={d.kind} />
                </View>
              }
              onPress={() => router.push({ pathname: '/documento/[id]', params: { id: d.id } })}
            />
          ))}
          <Pager {...docsPage} />
        </Card>
      )}
    </Screen>
  )
}
