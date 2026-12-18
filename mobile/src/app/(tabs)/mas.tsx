import { Text, View } from 'react-native'
import { router } from 'expo-router'
import { useAuth } from '@/lib/auth'
import { author } from '@/lib/author'
import { roleLabel } from '@/lib/format'
import { space } from '@/lib/theme'
import { Button, Card, ListRow, Screen, s } from '@/components/ui'

export default function Mas() {
  const { me, logout } = useAuth()
  return (
    <Screen>
      <Card>
        <ListRow first title="Productos e inventario" subtitle="Catálogo, stock y alertas de reposición" onPress={() => router.push('/productos')} />
        <ListRow title="Asistente de IA" subtitle="Pregunta por ventas, cartera o inventario" onPress={() => router.push('/asistente')} />
        <ListRow title="Autor" subtitle={`${author.name}, contacto y proyecto`} onPress={() => router.push('/autor')} />
      </Card>
      <Card title="Sesión">
        <View style={{ padding: space.l, gap: space.m }}>
          <Text style={s.body}>
            {me?.name} ({me && roleLabel[me.role]}) en {me?.company}
          </Text>
          <Button label="Cerrar sesión" kind="danger" onPress={() => void logout().then(() => router.replace('/login'))} />
        </View>
      </Card>
    </Screen>
  )
}
