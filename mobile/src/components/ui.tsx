import type { ReactNode } from 'react'
import { ActivityIndicator, Pressable, RefreshControl, ScrollView, StyleSheet, Text, TextInput, View, type TextInputProps, type ViewStyle } from 'react-native'
import { LinearGradient } from 'expo-linear-gradient'
import { c, gradient, radius, space } from '@/lib/theme'
import { statusLabel } from '@/lib/format'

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
  sent: 'brand', partial: 'pink', issued: 'amber', rejected: 'red', cancelled: 'red', void: 'red',
}

export function StatusBadge({ status, overdue }: { status: string; overdue?: boolean }) {
  if (overdue) return <Badge label="Vencida" color="red" />
  return <Badge label={statusLabel[status] ?? status} color={statusTone[status] ?? 'neutral'} />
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
      {kind === 'primary' && <LinearGradient colors={gradient} start={{ x: 0, y: 0.5 }} end={{ x: 1, y: 0.5 }} style={StyleSheet.absoluteFill} />}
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

export function Loading({ label = 'Cargando…' }: { label?: string }) {
  return (
    <View style={{ padding: 40, alignItems: 'center', gap: 10 }}>
      <ActivityIndicator color={c.brand} size="large" />
      <Text style={s.muted}>{label}</Text>
    </View>
  )
}

export function ErrorText({ error }: { error: unknown }) {
  if (!error) return null
  return (
    <View style={s.alert} accessibilityRole="alert">
      <Text style={{ color: c.red, fontWeight: '600' }}>{error instanceof Error ? error.message : 'Algo salió mal.'}</Text>
    </View>
  )
}

export function Empty({ text }: { text: string }) {
  return <Text style={[s.muted, { padding: space.l, textAlign: 'center' }]}>{text}</Text>
}

export const s = StyleSheet.create({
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
  btnPrimary: { borderColor: 'transparent' },
  btnText: { fontWeight: '700', fontSize: 15, color: c.ink },
  label: { fontSize: 13, fontWeight: '600', color: c.ink2 },
  input: { borderWidth: 1, borderColor: c.line, borderRadius: radius.s, paddingHorizontal: 12, paddingVertical: 10, fontSize: 16, color: c.ink, backgroundColor: c.bg },
  chip: { paddingHorizontal: 14, paddingVertical: 7, borderWidth: 1, borderColor: c.line, backgroundColor: c.surface },
  chipOn: { backgroundColor: c.violetSoft, borderColor: c.violet, borderBottomColor: c.pink, borderBottomWidth: 2 },
  chipText: { color: c.ink2, fontSize: 14 },
  alert: { backgroundColor: c.redSoft, padding: space.m, borderLeftWidth: 3, borderLeftColor: c.red },
  money: { fontWeight: '700', color: c.ink, fontVariant: ['tabular-nums'] },
})
