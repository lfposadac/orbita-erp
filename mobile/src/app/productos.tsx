import { useState } from 'react'
import { Text, View } from 'react-native'
import { useQuery } from '@tanstack/react-query'
import { api, qs } from '@/lib/api'
import { money, num } from '@/lib/format'
import type { Product } from '@/lib/types'
import { Badge, Card, Chips, ErrorText, ListRow, Loading, Pager, Screen, s, usePaged } from '@/components/ui'
import { t } from '@/i18n'

export default function Productos() {
  const [filter, setFilter] = useState<'all' | 'low'>('all')
  const list = useQuery({
    queryKey: ['products', filter],
    queryFn: () => api.get<Product[]>('/products' + qs({ low: filter === 'low' ? 1 : undefined, limit: 200 })),
  })
  const paged = usePaged(list.data, 8, filter)
  return (
    <Screen refreshing={list.isRefetching} onRefresh={list.refetch}>
      <Chips value={filter} onChange={setFilter} options={[{ value: 'all', label: t('Todos') }, { value: 'low', label: t('Por reponer') }]} />
      <ErrorText error={list.error} />
      {list.isLoading ? (
        <Loading />
      ) : (
        <Card>
          {paged.slice.map((p, i) => (
            <ListRow
              key={p.id}
              first={i === 0}
              title={p.name}
              subtitle={`${p.sku}, ${money(p.unit_price)}`}
              right={
                <View style={{ alignItems: 'flex-end' }}>
                  {p.track_stock ? (
                    p.low_stock ? <Badge color="amber" label={t('{stock} / mín {min}', { stock: num(p.stock, 0), min: num(p.min_stock, 0) })} /> : <Text style={s.money}>{t('{qty} uds', { qty: num(p.stock, 0) })}</Text>
                  ) : (
                    <Text style={s.muted}>{t('Servicio')}</Text>
                  )}
                </View>
              }
            />
          ))}
          <Pager {...paged} />
        </Card>
      )}
    </Screen>
  )
}
