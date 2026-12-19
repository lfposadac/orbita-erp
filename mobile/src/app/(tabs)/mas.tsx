import { useState } from 'react'
import { Platform, Share, Text, View } from 'react-native'
import { router } from 'expo-router'
import { useAuth } from '@/lib/auth'
import { author } from '@/lib/author'
import { roleLabel } from '@/lib/format'
import { space } from '@/lib/theme'
import { Button, Card, ListRow, Screen, s } from '@/components/ui'
import { t } from '@/i18n'
import { LangSwitch } from '@/i18n/react'
import { api } from '@/lib/api'
import { LegalLinks } from '@/components/Legal'

export default function Mas() {
  const { me, logout } = useAuth()
  const [exporting, setExporting] = useState(false)

  // Derecho de acceso y portabilidad: en la web descarga el archivo; en el
  // teléfono lo entrega a la hoja de compartir del sistema.
  async function exportMine() {
    setExporting(true)
    try {
      const json = JSON.stringify(await api.get<unknown>('/me/export'), null, 2)
      if (Platform.OS === 'web') {
        const url = URL.createObjectURL(new Blob([json], { type: 'application/json' }))
        const a = Object.assign(document.createElement('a'), { href: url, download: 'orbita-mis-datos.json' })
        a.click()
        setTimeout(() => URL.revokeObjectURL(url), 1000)
      } else {
        await Share.share({ title: 'orbita-mis-datos.json', message: json })
      }
    } finally {
      setExporting(false)
    }
  }
  return (
    <Screen>
      <Card>
        <ListRow first title={t('Productos e inventario')} subtitle={t('Catálogo, stock y alertas de reposición')} onPress={() => router.push('/productos')} />
        <ListRow title={t('Asistente de IA')} subtitle={t('Pregunta por ventas, cartera o inventario')} onPress={() => router.push('/asistente')} />
        <ListRow title={t('Autor')} subtitle={t('{name}, contacto y proyecto', { name: author.name })} onPress={() => router.push('/autor')} />
      </Card>
      <Card title={t('Idioma')}>
        <View style={{ padding: space.l, gap: space.s }}>
          <Text style={s.muted}>{t('Por defecto se usa el idioma del teléfono o del navegador.')}</Text>
          <LangSwitch />
        </View>
      </Card>
      <Card title={t('Privacidad')}>
        <View style={{ padding: space.l, gap: space.m }}>
          <Text style={s.muted}>{t('Descarga en un archivo todo lo que Órbita guarda sobre ti: perfil, consentimientos, sesiones y actividad. Es gratis y puedes hacerlo cuando quieras.')}</Text>
          <Button label={t('Descargar mis datos')} onPress={() => void exportMine()} busy={exporting} />
          <LegalLinks />
        </View>
      </Card>
      <Card title={t('Sesión')}>
        <View style={{ padding: space.l, gap: space.m }}>
          <Text style={s.body}>
            {t('{name} ({role}) en {company}', { name: me?.name ?? '', role: me ? roleLabel(me.role) : '', company: me?.company ?? '' })}
          </Text>
          <Button label={t('Cerrar sesión')} kind="danger" onPress={() => void logout().then(() => router.replace('/login'))} />
        </View>
      </Card>
    </Screen>
  )
}
