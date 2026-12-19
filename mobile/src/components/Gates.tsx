import { useState } from 'react'
import { Linking, Text, View } from 'react-native'
import { router } from 'expo-router'
import { api, WEB_URL } from '@/lib/api'
import { useAuth } from '@/lib/auth'
import { space } from '@/lib/theme'
import { Button, Card, ErrorText, Screen, s } from '@/components/ui'
import { CheckRow } from '@/components/Legal'
import { t } from '@/i18n'

/** Requisitos antes de usar la app: documentos legales vigentes y MFA exigida por la empresa. */
export function Gate({ children }: { children: React.ReactNode }) {
  const { me } = useAuth()
  if (me?.pending_consents?.length) return <ConsentGate pending={me.pending_consents} />
  if (me?.mfa_setup_required) return <MfaGate />
  return children
}

function ConsentGate({ pending }: { pending: ('terms' | 'privacy')[] }) {
  const { refresh, logout } = useAuth()
  const [terms, setTerms] = useState(!pending.includes('terms'))
  const [privacy, setPrivacy] = useState(!pending.includes('privacy'))
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<unknown>(null)
  async function accept() {
    setBusy(true)
    setError(null)
    try {
      await api.post('/me/consents', { kinds: pending })
      await refresh()
    } catch (e) {
      setError(e)
    } finally {
      setBusy(false)
    }
  }
  return (
    <Screen>
      <Card title={t('Antes de seguir')}>
        <View style={{ padding: space.l, gap: space.l }}>
          <Text style={s.body}>{t('Para usar Órbita necesitamos que aceptes la versión vigente de estos documentos. Léelos con calma: se abren en otra pestaña.')}</Text>
          <ErrorText error={error} />
          {pending.includes('terms') && <CheckRow checked={terms} onChange={setTerms} label={t('Acepto los')} linkLabel={t('términos y condiciones')} slug="terminos" />}
          {pending.includes('privacy') && <CheckRow checked={privacy} onChange={setPrivacy} label={t('Autorizo el tratamiento de mis datos según la')} linkLabel={t('política de privacidad')} slug="privacidad" />}
          <Button label={t('Continuar')} kind="primary" disabled={!terms || !privacy} busy={busy} onPress={accept} />
          <Button label={t('No acepto, cerrar sesión')} onPress={() => void logout().then(() => router.replace('/login'))} />
        </View>
      </Card>
    </Screen>
  )
}

function MfaGate() {
  const { logout } = useAuth()
  return (
    <Screen>
      <Card title={t('Activa la verificación en dos pasos')}>
        <View style={{ padding: space.l, gap: space.l }}>
          <Text style={s.body}>{t('Tu empresa exige la verificación en dos pasos para tu rol. Actívala en la versión web, en Ajustes > Seguridad, y vuelve a entrar.')}</Text>
          <Button label={t('Abrir la versión web')} kind="primary" onPress={() => void Linking.openURL(`${WEB_URL}/ajustes?tab=security`)} />
          <Button label={t('Cerrar sesión')} onPress={() => void logout().then(() => router.replace('/login'))} />
        </View>
      </Card>
    </Screen>
  )
}
