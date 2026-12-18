import { Text, View } from 'react-native'
import { router } from 'expo-router'
import { useAuth } from '@/lib/auth'
import { author } from '@/lib/author'
import { roleLabel } from '@/lib/format'
import { space } from '@/lib/theme'
import { Button, Card, ListRow, Screen, s } from '@/components/ui'
import { t } from '@/i18n'
import { LangSwitch } from '@/i18n/react'

export default function Mas() {
  const { me, logout } = useAuth()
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
