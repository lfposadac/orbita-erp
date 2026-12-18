import { useState } from 'react'
import { Text, View } from 'react-native'
import { useQuery } from '@tanstack/react-query'
import { api, qs } from '@/lib/api'
import { money, num } from '@/lib/format'
import type { Product } from '@/lib/types'
import { Badge, Card, Chips, ErrorText, ListRow, Loading, Screen, s } from '@/components/ui'

export default function Productos() {
  const [filter, setFilter] = useState<'all' | 'low'>('all')
  const list = useQuery({
    queryKey: ['products', filter],
    queryFn: () => api.get<Product[]>('/products' + qs({ low: filter === 'low' ? 1 : undefined, limit: 200 })),
  })
  return (
    <Screen refreshing={list.isRefetching} onRefresh={list.refetch}>
      <Chips value={filter} onChange={setFilter} options={[{ value: 'all', label: 'Todos' }, { value: 'low', label: 'Por reponer' }]} />
      <ErrorText error={list.error} />
      {list.isLoading ? (
        <Loading />
      ) : (
        <Card>
          {list.data?.map((p, i) => (
            <ListRow
              key={p.id}
              first={i === 0}
              title={p.name}
              subtitle={`${p.sku}, ${money(p.unit_price)}`}
              right={
                <View style={{ alignItems: 'flex-end' }}>
                  {p.track_stock ? (
                    p.low_stock ? <Badge color="amber" label={`${num(p.stock, 0)} / mín ${num(p.min_stock, 0)}`} /> : <Text style={s.money}>{num(p.stock, 0)} uds</Text>
                  ) : (
                    <Text style={s.muted}>Servicio</Text>
                  )}
                </View>
              }
            />
          ))}
        </Card>
      )}
    </Screen>
  )
}
