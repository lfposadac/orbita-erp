import { useEffect, useState } from 'react'
import { KeyboardAvoidingView, Platform, Pressable, ScrollView, StyleSheet, Text, View } from 'react-native'
import { Link, Redirect } from 'expo-router'
import { useSafeAreaInsets } from 'react-native-safe-area-context'
import { api } from '@/lib/api'
import { useAuth } from '@/lib/auth'
import { author } from '@/lib/author'
import { c, space } from '@/lib/theme'
import { Button, ErrorText, Field } from '@/components/ui'
import { Logo } from '@/components/icons'
import { t } from '@/i18n'
import { LangSwitch } from '@/i18n/react'

type ServerState = 'waking' | 'up' | 'down'

export default function Login() {
  const { me, ready, login } = useAuth()
  const insets = useSafeAreaInsets()
  const [email, setEmail] = useState('demo@orbita.dev')
  const [password, setPassword] = useState('demo-orbita-2026')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<unknown>(null)
  const [server, setServer] = useState<ServerState>('waking')

  // El plan gratis del servidor duerme sin tráfico: se despierta en cuanto se abre la app.
  useEffect(() => {
    api.wake().then(() => setServer('up')).catch(() => setServer('down'))
  }, [])

  if (ready && me) return <Redirect href="/" />

  async function submit() {
    setBusy(true)
    setError(null)
    try {
      await login(email.trim(), password)
    } catch (e) {
      setError(e)
    } finally {
      setBusy(false)
    }
  }

  return (
    <KeyboardAvoidingView style={{ flex: 1, backgroundColor: c.bgSidebar }} behavior={Platform.OS === 'ios' ? 'padding' : undefined}>
      <ScrollView contentContainerStyle={[st.wrap, { paddingTop: insets.top + 32, paddingBottom: insets.bottom + 24 }]} keyboardShouldPersistTaps="handled">
        <View style={[st.brand, { justifyContent: 'space-between' }]}>
          <View style={st.brand}>
          <Logo size={44} />
          <Text style={st.brandName}>Órbita</Text>
          </View>
          <LangSwitch />
        </View>
        <Text style={st.hero}>
          {t('Vende, factura y cobra')} <Text style={{ color: c.pink }}>{t('sin perder el hilo.')}</Text>
        </Text>
        <Text style={st.lead}>{t('ERP y CRM multiempresa: Go, PostgreSQL, React y React Native con Expo.')}</Text>

        <View style={st.card}>
          <Text style={st.cardTitle}>{t('Entrar a la demo')}</Text>
          <ServerBanner state={server} />
          <ErrorText error={error} />
          <Field label={t('Correo')} value={email} onChangeText={setEmail} autoCapitalize="none" keyboardType="email-address" autoComplete="email" />
          <Field label={t('Contraseña')} value={password} onChangeText={setPassword} secureTextEntry autoComplete="password" onSubmitEditing={submit} />
          <Button label={t('Entrar')} kind="primary" onPress={submit} busy={busy} />
          <Text style={st.hint}>{t('La demo se reinicia con datos de ejemplo cada vez que el servidor arranca. Puedes crear, convertir y facturar sin miedo.')}</Text>
        </View>

        <Link href="/autor" asChild>
          <Pressable style={st.author} accessibilityRole="link">
            <Text style={st.authorSmall}>{t('Desarrollado por')}</Text>
            <Text style={st.authorName}>{author.name}</Text>
            <Text style={st.authorSmall}>{t('{title}, ver perfil y contacto', { title: author.title })}</Text>
          </Pressable>
        </Link>
      </ScrollView>
    </KeyboardAvoidingView>
  )
}

function ServerBanner({ state }: { state: ServerState }) {
  if (state === 'up') return null
  const text =
    state === 'waking'
      ? t('Despertando el servidor gratuito… la primera visita puede tardar hasta un minuto.')
      : t('El servidor no respondió. Revisa tu conexión e intenta de nuevo.')
  return (
    <View style={{ backgroundColor: state === 'waking' ? c.amberSoft : c.redSoft, padding: space.m, borderLeftWidth: 3, borderLeftColor: state === 'waking' ? c.amber : c.red }}>
      <Text style={{ color: state === 'waking' ? c.amber : c.red, fontWeight: '600', fontSize: 13 }}>{text}</Text>
    </View>
  )
}

const st = StyleSheet.create({
  wrap: { paddingHorizontal: space.xl, gap: space.l, width: '100%', maxWidth: 460, alignSelf: 'center' },
  brand: { flexDirection: 'row', alignItems: 'center', gap: 10 },
  brandName: { color: '#fff', fontSize: 22, fontWeight: '700' },
  hero: { color: '#fff', fontSize: 30, fontWeight: '700', letterSpacing: -0.5, lineHeight: 36 },
  lead: { color: c.ink2, fontSize: 15, lineHeight: 21 },
  card: { backgroundColor: c.surface, borderWidth: 1, borderColor: c.line, borderTopWidth: 2, borderTopColor: c.pink, padding: space.xl, gap: space.m, marginTop: space.s },
  cardTitle: { fontSize: 20, fontWeight: '700', color: c.ink },
  hint: { color: c.muted, fontSize: 12, lineHeight: 17 },
  author: { alignItems: 'center', paddingVertical: space.m, gap: 2 },
  authorSmall: { color: c.muted, fontSize: 12 },
  authorName: { color: '#fff', fontSize: 16, fontWeight: '700' },
})
