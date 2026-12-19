import { Pressable, Text } from 'react-native'
import { router } from 'expo-router'
import { t } from '@/i18n'
import { c } from '@/lib/theme'
import { Logo } from './icons'

/** Logo de Órbita en la cabecera: lleva al inicio (tablero) desde cualquier pantalla. */
export function HomeButton({ withName = false }: { withName?: boolean }) {
  return (
    <Pressable
      onPress={() => router.navigate('/')}
      accessibilityRole="button"
      accessibilityLabel={t('Órbita, ir al inicio')}
      hitSlop={10}
      style={({ pressed }) => ({ flexDirection: 'row', alignItems: 'center', gap: 8, paddingHorizontal: 12, opacity: pressed ? 0.6 : 1 })}
    >
      <Logo size={24} />
      {withName && <Text style={{ color: c.ink, fontWeight: '800', fontSize: 16 }}>Órbita</Text>}
    </Pressable>
  )
}
