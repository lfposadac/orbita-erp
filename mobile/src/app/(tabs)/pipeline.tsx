import { useState } from 'react'
import { Modal, Pressable, Text } from 'react-native'
import { useMutation, useQueries, useQueryClient } from '@tanstack/react-query'
import { api } from '@/lib/api'
import { useAuth } from '@/lib/auth'
import { dateShort, moneyShort } from '@/lib/format'
import type { Deal, Stage } from '@/lib/types'
import { c, space } from '@/lib/theme'
import { Button, Card, Chips, ErrorText, ListRow, Loading, Screen, s } from '@/components/ui'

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
        options={stages.data.map((st) => ({ value: st.id, label: `${st.name} (${deals.data.filter((d) => d.stage_id === st.id).length})` }))}
      />
      <Text style={s.muted}>
        {items.length} negocios por {moneyShort(total)}
        {canWrite ? '. Toca uno para moverlo de etapa.' : ''}
      </Text>
      <Card>
        {items.length === 0 && <ListRow first title="Sin negocios en esta etapa." />}
        {items.map((d, i) => (
          <ListRow
            key={d.id}
            first={i === 0}
            title={d.title}
            subtitle={`${d.contact_name || 'Sin cliente'}, cierre ${dateShort(d.closed_at ?? d.expected_close)}`}
            right={<Text style={s.money}>{moneyShort(d.value)}</Text>}
            onPress={canWrite ? () => setMoving(d) : undefined}
          />
        ))}
      </Card>

      <Modal visible={!!moving} transparent animationType="fade" onRequestClose={() => setMoving(null)}>
        <Pressable style={{ flex: 1, backgroundColor: 'rgba(23,32,30,.45)', justifyContent: 'flex-end' }} onPress={() => setMoving(null)}>
          <Pressable style={{ backgroundColor: c.surface, padding: space.xl, gap: space.s, borderTopLeftRadius: 16, borderTopRightRadius: 16, width: '100%', maxWidth: 560, alignSelf: 'center' }}>
            <Text style={s.h2}>Mover “{moving?.title}”</Text>
            <ErrorText error={move.error} />
            {stages.data.map((st) => (
              <Button
                key={st.id}
                label={`${st.name}${st.id === moving?.stage_id ? ' (actual)' : ''}`}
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
