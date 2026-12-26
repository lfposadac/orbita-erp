import type { ReactNode } from 'react'
import { useState } from 'react'
import { ActivityIndicator, Pressable, RefreshControl, ScrollView, StyleSheet, Text, TextInput, View, type TextInputProps, type ViewStyle } from 'react-native'
import { c, radius, space } from '@/lib/theme'
import { statusLabel } from '@/lib/format'
import { t } from '@/i18n'

export function Screen(props: { children: ReactNode; refreshing?: boolean; onRefresh?: () => void; padded?: boolean }) {
  return (
    <ScrollView
      style={{ flex: 1, backgroundColor: c.canvas }}
      contentContainerStyle={[{ gap: space.l, paddingBottom: 40 }, props.padded !== false && { padding: space.l }, s.maxWidth]}
      refreshControl={props.onRefresh ? <RefreshControl refreshing={!!props.refreshing} onRefresh={props.onRefresh} tintColor={c.brand} /> : undefined}
    >
      {props.children}
    </ScrollView>
  )
}

export function Card(props: { children: ReactNode; style?: ViewStyle; title?: string; action?: ReactNode }) {
  return (
    <View style={[s.card, props.style]}>
      {props.title && (
        <View style={s.cardHead}>
          <Text style={s.h2}>{props.title}</Text>
          {props.action}
        </View>
      )}
      {props.children}
    </View>
  )
}

export function ListRow(props: { title: string; subtitle?: string; right?: ReactNode; onPress?: () => void; first?: boolean }) {
  const body = (
    <View style={[s.row, !props.first && s.rowBorder]}>
      <View style={{ flex: 1, gap: 2 }}>
        <Text style={s.rowTitle} numberOfLines={2}>
          {props.title}
        </Text>
        {props.subtitle ? (
          <Text style={s.muted} numberOfLines={2}>
            {props.subtitle}
          </Text>
        ) : null}
      </View>
      {props.right}
    </View>
  )
  if (!props.onPress) return body
  return (
    <Pressable onPress={props.onPress} accessibilityRole="button" style={({ pressed }) => pressed && { backgroundColor: c.surface2 }}>
      {body}
    </Pressable>
  )
}

const tone: Record<string, [string, string]> = {
  green: [c.greenSoft, c.green],
  amber: [c.amberSoft, c.amber],
  red: [c.redSoft, c.red],
  brand: [c.violetSoft, c.violetText],
  pink: [c.pinkSoft, c.pinkText],
  neutral: [c.surface3, c.ink2],
}

export function Badge({ label, color = 'neutral' }: { label: string; color?: keyof typeof tone }) {
  const [bg, fg] = tone[color] ?? tone.neutral
  return (
    <View style={[s.badge, { backgroundColor: bg, borderLeftColor: fg }]}>
      <Text style={[s.badgeText, { color: fg }]}>{label}</Text>
    </View>
  )
}

const statusTone: Record<string, keyof typeof tone> = {
  paid: 'green', accepted: 'green', delivered: 'green', invoiced: 'brand', converted: 'brand', confirmed: 'brand',
  sent: 'brand', partial: 'pink', issued: 'amber', rejected: 'red', cancelled: 'red', void: 'red', credited: 'brand',
}

export function StatusBadge({ status, overdue, kind }: { status: string; overdue?: boolean; kind?: string }) {
  if (overdue) return <Badge label={t('Vencida')} color="red" />
  // Una nota crédito emitida no está pendiente de nada: ya corrigió su factura.
  if (kind === 'credit_note') return <Badge label={t('Emitida')} color="brand" />
  return <Badge label={statusLabel(status)} color={statusTone[status] ?? 'neutral'} />
}

export function Button(props: { label: string; onPress: () => void; kind?: 'primary' | 'default' | 'danger'; disabled?: boolean; busy?: boolean }) {
  const kind = props.kind ?? 'default'
  return (
    <Pressable
      onPress={props.onPress}
      disabled={props.disabled || props.busy}
      accessibilityRole="button"
      style={({ pressed }) => [s.btn, kind === 'primary' && s.btnPrimary, (props.disabled || props.busy) && { opacity: 0.5 }, pressed && { opacity: 0.85 }]}
    >
      {props.busy ? (
        <ActivityIndicator color={kind === 'primary' ? '#fff' : c.violet} />
      ) : (
        <Text style={[s.btnText, kind === 'primary' && { color: '#fff' }, kind === 'danger' && { color: c.red }]}>{props.label}</Text>
      )}
    </Pressable>
  )
}

export function Field(props: TextInputProps & { label: string }) {
  const { label, style, ...rest } = props
  return (
    <View style={{ gap: 5 }}>
      <Text style={s.label}>{label}</Text>
      <TextInput placeholderTextColor={c.muted} style={[s.input, style]} accessibilityLabel={label} {...rest} />
    </View>
  )
}

export function Chips<T extends string>(props: { value: T; options: { value: T; label: string }[]; onChange: (v: T) => void }) {
  return (
    <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={{ gap: 8 }}>
      {props.options.map((o) => {
        const on = o.value === props.value
        return (
          <Pressable key={o.value} onPress={() => props.onChange(o.value)} accessibilityRole="button" accessibilityState={{ selected: on }} style={[s.chip, on && s.chipOn]}>
            <Text style={[s.chipText, on && { color: '#fff', fontWeight: '700' }]}>{o.label}</Text>
          </Pressable>
        )
      })}
    </ScrollView>
  )
}

export function Loading({ label }: { label?: string }) {
  return (
    <View style={{ padding: 40, alignItems: 'center', gap: 10 }}>
      <ActivityIndicator color={c.brand} size="large" />
      <Text style={s.muted}>{label ?? t('Cargando…')}</Text>
    </View>
  )
}

export function ErrorText({ error }: { error: unknown }) {
  if (!error) return null
  return (
    <View style={s.alert} accessibilityRole="alert">
      <Text style={{ color: c.red, fontWeight: '600' }}>{error instanceof Error ? error.message : t('Algo salió mal.')}</Text>
    </View>
  )
}

export function Empty({ text }: { text: string }) {
  return <Text style={[s.muted, { padding: space.l, textAlign: 'center' }]}>{text}</Text>
}

/**
 * Paginación en el cliente: muestra `size` elementos por página en lugar de
 * una lista infinita. Vuelve a la página 1 cuando cambia `resetKey` (filtros).
 */
export function usePaged<T>(items: T[] | undefined, size = 8, resetKey = '') {
  const [state, setState] = useState({ page: 1, key: resetKey })
  const page0 = state.key === resetKey ? state.page : 1
  const total = items?.length ?? 0
  const pages = Math.max(1, Math.ceil(total / size))
  const page = Math.min(page0, pages)
  return {
    slice: (items ?? []).slice((page - 1) * size, page * size),
    page,
    pages,
    total,
    from: total ? (page - 1) * size + 1 : 0,
    to: Math.min(page * size, total),
    setPage: (n: number) => setState({ page: n, key: resetKey }),
  }
}

export function Pager(p: { page: number; pages: number; total: number; from: number; to: number; setPage: (n: number) => void }) {
  if (p.total === 0) return null
  return (
    <View style={s.pager} accessibilityRole="toolbar" accessibilityLabel={t('Paginación')}>
      <Text style={s.muted}>{t('{from}–{to} de {total}', { from: p.from, to: p.to, total: p.total })}</Text>
      {p.pages > 1 && (
        <View style={{ flexDirection: 'row' }}>
          <PagerBtn label="‹" a11y={t('Página anterior')} disabled={p.page <= 1} onPress={() => p.setPage(p.page - 1)} />
          <View style={[s.pagerBtn, s.pagerCurrent]}>
            <Text style={{ color: '#fff', fontWeight: '700' }}>{t('{page} / {pages}', { page: p.page, pages: p.pages })}</Text>
          </View>
          <PagerBtn label="›" a11y={t('Página siguiente')} disabled={p.page >= p.pages} onPress={() => p.setPage(p.page + 1)} />
        </View>
      )}
    </View>
  )
}

function PagerBtn(p: { label: string; a11y: string; disabled: boolean; onPress: () => void }) {
  return (
    <Pressable onPress={p.onPress} disabled={p.disabled} accessibilityRole="button" accessibilityLabel={p.a11y} accessibilityState={{ disabled: p.disabled }} hitSlop={6} style={({ pressed }) => [s.pagerBtn, p.disabled && { opacity: 0.35 }, pressed && { backgroundColor: c.surface3 }]}>
      <Text style={{ color: c.ink, fontSize: 18, fontWeight: '700' }}>{p.label}</Text>
    </Pressable>
  )
}

export const s = StyleSheet.create({
  pager: { flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between', paddingHorizontal: space.l, paddingVertical: space.m, borderTopWidth: 1, borderTopColor: c.lineSoft, gap: space.m },
  pagerBtn: { minWidth: 40, height: 36, paddingHorizontal: 10, alignItems: 'center', justifyContent: 'center', borderWidth: 1, borderColor: c.line, backgroundColor: c.surface2, marginLeft: -1 },
  pagerCurrent: { backgroundColor: c.action, borderColor: c.action },
  maxWidth: { width: '100%', maxWidth: 960, alignSelf: 'center' },
  card: { backgroundColor: c.surface, borderRadius: radius.m, borderWidth: 1, borderColor: c.line, overflow: 'hidden' },
  cardHead: { flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center', paddingHorizontal: space.l, paddingVertical: space.m, borderBottomWidth: 1, borderBottomColor: c.lineSoft },
  h1: { fontSize: 26, fontWeight: '700', color: c.ink, letterSpacing: -0.3 },
  h2: { fontSize: 16, fontWeight: '700', color: c.ink },
  muted: { color: c.muted, fontSize: 13 },
  body: { color: c.ink, fontSize: 15, lineHeight: 21 },
  row: { flexDirection: 'row', alignItems: 'center', gap: space.m, paddingHorizontal: space.l, paddingVertical: space.m },
  rowBorder: { borderTopWidth: 1, borderTopColor: c.lineSoft },
  rowTitle: { fontSize: 15, fontWeight: '600', color: c.ink },
  badge: { paddingHorizontal: 8, paddingVertical: 2, borderLeftWidth: 2 },
  badgeText: { fontSize: 12, fontWeight: '700' },
  btn: { paddingVertical: 12, paddingHorizontal: 16, borderRadius: radius.s, borderWidth: 1, borderColor: c.line, backgroundColor: c.surface2, alignItems: 'center', overflow: 'hidden' },
  btnPrimary: { backgroundColor: c.action, borderColor: c.action, borderBottomWidth: 3, borderBottomColor: '#5b21b6' },
  btnText: { fontWeight: '700', fontSize: 15, color: c.ink },
  label: { fontSize: 13, fontWeight: '600', color: c.ink2 },
  input: { borderWidth: 1, borderColor: c.controlLine, borderRadius: radius.s, paddingHorizontal: 12, paddingVertical: 10, fontSize: 16, color: c.ink, backgroundColor: c.bg },
  chip: { paddingHorizontal: 14, paddingVertical: 7, borderWidth: 1, borderColor: c.line, backgroundColor: c.surface },
  chipOn: { backgroundColor: c.violetSoft, borderColor: c.violet, borderBottomColor: c.pink, borderBottomWidth: 2 },
  chipText: { color: c.ink2, fontSize: 14 },
  alert: { backgroundColor: c.redSoft, padding: space.m, borderLeftWidth: 3, borderLeftColor: c.red },
  money: { fontWeight: '700', color: c.ink, fontVariant: ['tabular-nums'] },
})
