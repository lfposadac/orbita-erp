import { Linking, Pressable, StyleSheet, Text, View } from 'react-native'
import { WEB_URL } from '@/lib/api'
import { c, space } from '@/lib/theme'
import { t } from '@/i18n'

// Los documentos legales viven en la web (una sola fuente, versionada); la app
// los abre en el navegador del sistema.
export const legalDocs = () => [
  { slug: 'privacidad', title: t('Privacidad') },
  { slug: 'terminos', title: t('Términos') },
  { slug: 'reembolsos', title: t('Reembolsos') },
  { slug: 'cookies', title: t('Cookies') },
]

export const openLegal = (slug: string) => void Linking.openURL(`${WEB_URL}/legal/${slug}`)

export function LegalLinks() {
  return (
    <View style={st.row} accessibilityRole="none" accessibilityLabel={t('Documentos legales')}>
      {legalDocs().map((d) => (
        <Pressable key={d.slug} onPress={() => openLegal(d.slug)} accessibilityRole="link" hitSlop={8} style={st.link}>
          <Text style={st.linkText}>{d.title}</Text>
        </Pressable>
      ))}
    </View>
  )
}

/** Casilla accesible (rol checkbox con estado), sin marcar por defecto. */
export function CheckRow(props: { checked: boolean; onChange: (v: boolean) => void; label: string; linkLabel: string; slug: string }) {
  return (
    <View style={st.check}>
      <Pressable
        onPress={() => props.onChange(!props.checked)}
        accessibilityRole="checkbox"
        accessibilityState={{ checked: props.checked }}
        accessibilityLabel={`${props.label} ${props.linkLabel}`}
        hitSlop={8}
        style={[st.box, props.checked && st.boxOn]}
      >
        {props.checked ? <Text style={st.tick}>✓</Text> : null}
      </Pressable>
      <Text style={st.checkText}>
        {props.label}{' '}
        <Text style={st.inlineLink} accessibilityRole="link" onPress={() => openLegal(props.slug)}>
          {props.linkLabel}
        </Text>
      </Text>
    </View>
  )
}

const st = StyleSheet.create({
  row: { flexDirection: 'row', flexWrap: 'wrap', justifyContent: 'center', gap: space.m },
  link: { minHeight: 44, justifyContent: 'center' },
  linkText: { color: c.ink2, fontSize: 13, textDecorationLine: 'underline' },
  check: { flexDirection: 'row', gap: space.m, alignItems: 'flex-start' },
  box: { width: 24, height: 24, borderWidth: 2, borderColor: c.controlLine, alignItems: 'center', justifyContent: 'center' },
  boxOn: { backgroundColor: c.action, borderColor: c.action },
  tick: { color: '#fff', fontWeight: '800', fontSize: 14 },
  checkText: { flex: 1, color: c.ink2, fontSize: 14, lineHeight: 20 },
  inlineLink: { color: c.violetText, textDecorationLine: 'underline' },
})
