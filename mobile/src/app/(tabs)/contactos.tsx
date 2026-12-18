import { useEffect, useState } from 'react'
import { FlatList, Text, View } from 'react-native'
import { router } from 'expo-router'
import { useQuery } from '@tanstack/react-query'
import { api, qs } from '@/lib/api'
import type { Contact } from '@/lib/types'
import { c, space } from '@/lib/theme'
import { Chips, ErrorText, Field, ListRow, Loading, Pager, s, usePaged } from '@/components/ui'
import { t } from '@/i18n'

export default function Contactos() {
  const [q, setQ] = useState('')
  const [search, setSearch] = useState('')
  const [kind, setKind] = useState<'' | 'company' | 'person'>('')
  useEffect(() => {
    const timer = setTimeout(() => setSearch(q), 300)
    return () => clearTimeout(timer)
  }, [q])
  const list = useQuery({
    queryKey: ['contacts', search, kind],
    queryFn: () => api.get<Contact[]>('/contacts' + qs({ q: search, kind, limit: 200 })),
  })
  const paged = usePaged(list.data, 8, `${search}|${kind}`)
  return (
    <FlatList
      style={{ backgroundColor: c.canvas }}
      contentContainerStyle={[s.maxWidth, { paddingBottom: 40 }]}
      data={paged.slice}
      keyExtractor={(x) => x.id}
      refreshing={list.isRefetching}
      onRefresh={list.refetch}
      ListHeaderComponent={
        <View style={{ padding: space.l, gap: space.m }}>
          <Field label={t('Buscar')} placeholder={t('Nombre, NIT, correo o ciudad')} value={q} onChangeText={setQ} autoCapitalize="none" />
          <Chips value={kind} onChange={setKind} options={[{ value: '', label: t('Todos') }, { value: 'company', label: t('Empresas') }, { value: 'person', label: t('Personas') }]} />
          <ErrorText error={list.error} />
          {list.isLoading && <Loading />}
        </View>
      }
      ItemSeparatorComponent={() => <View style={{ height: 1, backgroundColor: c.lineSoft }} />}
      renderItem={({ item }) => (
        <View style={{ backgroundColor: c.surface }}>
          <ListRow
            first
            title={item.name}
            subtitle={[item.kind === 'company' ? (item.tax_id ? `${t('NIT')} ${item.tax_id}` : t('Empresa')) : item.company_name || t('Persona'), item.city].filter(Boolean).join(', ')}
            right={<Text style={s.muted}>{item.owner_name.split(' ')[0]}</Text>}
            onPress={() => router.push({ pathname: '/contacto/[id]', params: { id: item.id } })}
          />
        </View>
      )}
      ListFooterComponent={<Pager {...paged} />}
      ListEmptyComponent={list.isLoading ? undefined : <Text style={[s.muted, { textAlign: 'center', padding: 24 }]}>{t('Sin resultados.')}</Text>}
    />
  )
}
