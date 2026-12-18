import { useEffect, useState } from 'react'
import { FlatList, Text, View } from 'react-native'
import { router } from 'expo-router'
import { useQuery } from '@tanstack/react-query'
import { api, qs } from '@/lib/api'
import type { Contact } from '@/lib/types'
import { c, space } from '@/lib/theme'
import { Chips, ErrorText, Field, ListRow, Loading, s } from '@/components/ui'

export default function Contactos() {
  const [q, setQ] = useState('')
  const [search, setSearch] = useState('')
  const [kind, setKind] = useState<'' | 'company' | 'person'>('')
  useEffect(() => {
    const t = setTimeout(() => setSearch(q), 300)
    return () => clearTimeout(t)
  }, [q])
  const list = useQuery({
    queryKey: ['contacts', search, kind],
    queryFn: () => api.get<Contact[]>('/contacts' + qs({ q: search, kind, limit: 200 })),
  })
  return (
    <FlatList
      style={{ backgroundColor: c.canvas }}
      contentContainerStyle={[s.maxWidth, { paddingBottom: 40 }]}
      data={list.data ?? []}
      keyExtractor={(x) => x.id}
      refreshing={list.isRefetching}
      onRefresh={list.refetch}
      ListHeaderComponent={
        <View style={{ padding: space.l, gap: space.m }}>
          <Field label="Buscar" placeholder="Nombre, NIT, correo o ciudad" value={q} onChangeText={setQ} autoCapitalize="none" />
          <Chips value={kind} onChange={setKind} options={[{ value: '', label: 'Todos' }, { value: 'company', label: 'Empresas' }, { value: 'person', label: 'Personas' }]} />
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
            subtitle={[item.kind === 'company' ? (item.tax_id ? `NIT ${item.tax_id}` : 'Empresa') : item.company_name || 'Persona', item.city].filter(Boolean).join(', ')}
            right={<Text style={s.muted}>{item.owner_name.split(' ')[0]}</Text>}
            onPress={() => router.push({ pathname: '/contacto/[id]', params: { id: item.id } })}
          />
        </View>
      )}
      ListEmptyComponent={list.isLoading ? undefined : <Text style={[s.muted, { textAlign: 'center', padding: 24 }]}>Sin resultados.</Text>}
    />
  )
}
