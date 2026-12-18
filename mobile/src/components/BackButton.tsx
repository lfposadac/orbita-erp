import { Pressable, Text } from 'react-native'
import { router, type Href } from 'expo-router'
import Svg, { Path } from 'react-native-svg'
import { t } from '@/i18n'
import { c } from '@/lib/theme'

/**
 * Botón «Volver» de la cabecera. Si hay historial, regresa a la pantalla
 * anterior; si la persona entró directo por un enlace (web), va a `fallback`
 * en lugar de dejarla sin salida.
 */
export function BackButton({ fallback }: { fallback: Href }) {
  return (
    <Pressable
      onPress={() => (router.canGoBack() ? router.back() : router.replace(fallback))}
      accessibilityRole="button"
      accessibilityLabel={t('Volver')}
      hitSlop={10}
      style={({ pressed }) => ({ flexDirection: 'row', alignItems: 'center', gap: 4, paddingRight: 12, opacity: pressed ? 0.6 : 1 })}
    >
      <Svg width={18} height={18} viewBox="0 0 24 24" fill="none" stroke={c.ink} strokeWidth={2} strokeLinecap="square">
        <Path d="M15 5l-7 7 7 7" />
      </Svg>
      <Text style={{ color: c.ink, fontWeight: '600', fontSize: 15 }}>{t('Volver')}</Text>
    </Pressable>
  )
}
