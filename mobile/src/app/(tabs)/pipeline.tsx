import { useState } from 'react'
import { Modal, Pressable, Text } from 'react-native'
import { useMutation, useQueries, useQueryClient } from '@tanstack/react-query'
import { api } from '@/lib/api'
import { useAuth } from '@/lib/auth'
import { dateShort, moneyShort, stageLabel } from '@/lib/format'
import type { Deal, Stage } from '@/lib/types'
import { c, space } from '@/lib/theme'
import { Button, Card, Chips, ErrorText, ListRow, Loading, Screen, s, Pager, usePaged } from '@/components/ui'
import { t, tn } from '@/i18n'

export default function Pipeline() {
  const { canWrite } = useAuth()
  const qc = useQueryClient()
  const [stages, deals] = useQueries({
    queries: [
      { queryKey: ['stages'], queryFn: () => api.get<Stage[]>('/stages') },
      { queryKey: ['deals'], queryFn: () => api.get<Deal[]>('/deals') },
    ],
  })
  const [stageId, setStageId] = useState<string>('')
  const [moving, setMoving] = useState<Deal | null>(null)
  const current0 = stageId || stages.data?.[0]?.id || ''
  const paged = usePaged(deals.data?.filter((d) => d.stage_id === current0), 8, current0)

  const move = useMutation({
    mutationFn: (v: { id: string; stage_id: string }) => api.patch<Deal>(`/deals/${v.id}/stage`, { stage_id: v.stage_id }),
    onSuccess: () => {
      setMoving(null)
      qc.invalidateQueries({ queryKey: ['deals'] })
      qc.invalidateQueries({ queryKey: ['dashboard'] })
    },
  })

  if (stages.isLoading || deals.isLoading) return <Loading />
  if (!stages.data || !deals.data) return <Screen><ErrorText error={stages.error ?? deals.error} /></Screen>
  const current = stageId || stages.data[0]?.id || ''
  const items = deals.data.filter((d) => d.stage_id === current)
  const total = items.reduce((a, d) => a + d.value, 0)

  return (
    <Screen refreshing={deals.isRefetching} onRefresh={deals.refetch}>
      <Chips
        value={current}
        onChange={setStageId}
        options={stages.data.map((st) => ({ value: st.id, label: `${stageLabel(st.name)} (${deals.data.filter((d) => d.stage_id === st.id).length})` }))}
      />
      <Text style={s.muted}>
        {tn(items.length, '{n} negocio por {amount}.', '{n} negocios por {amount}.', { amount: moneyShort(total) })}
        {canWrite ? ' ' + t('Toca uno para moverlo de etapa.') : ''}
      </Text>
      <Card>
        {items.length === 0 && <ListRow first title={t('Sin negocios en esta etapa.')} />}
        {paged.slice.map((d, i) => (
          <ListRow
            key={d.id}
            first={i === 0}
            title={d.title}
            subtitle={`${d.contact_name || t('Sin cliente')}, ${t('cierre {date}', { date: dateShort(d.closed_at ?? d.expected_close) })}`}
            right={<Text style={s.money}>{moneyShort(d.value)}</Text>}
            onPress={canWrite ? () => setMoving(d) : undefined}
          />
        ))}
        <Pager {...paged} />
      </Card>

      <Modal visible={!!moving} transparent animationType="fade" onRequestClose={() => setMoving(null)}>
        <Pressable style={{ flex: 1, backgroundColor: 'rgba(7,6,10,.72)', justifyContent: 'flex-end' }} onPress={() => setMoving(null)}>
          <Pressable style={{ backgroundColor: c.surface, padding: space.xl, gap: space.s, borderTopWidth: 2, borderTopColor: c.pink, width: '100%', maxWidth: 560, alignSelf: 'center' }}>
            <Text style={s.h2}>{t('Mover «{title}»', { title: moving?.title ?? '' })}</Text>
            <ErrorText error={move.error} />
            {stages.data.map((st) => (
              <Button
                key={st.id}
                label={`${stageLabel(st.name)}${st.id === moving?.stage_id ? ` (${t('actual')})` : ''}`}
                kind={st.is_won ? 'primary' : st.is_lost ? 'danger' : 'default'}
                disabled={st.id === moving?.stage_id}
                busy={move.isPending && move.variables?.stage_id === st.id}
                onPress={() => moving && move.mutate({ id: moving.id, stage_id: st.id })}
              />
            ))}
          </Pressable>
        </Pressable>
      </Modal>
    </Screen>
  )
}
