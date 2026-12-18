import { Linking, Pressable, StyleSheet, Text, View } from 'react-native'
import { router } from 'expo-router'
import { author } from '@/lib/author'
import { c, space } from '@/lib/theme'
import { Button, Card, Screen, s } from '@/components/ui'

const links = [
  { label: 'Correo', value: author.email, url: `mailto:${author.email}?subject=${encodeURIComponent('Contacto desde Órbita')}` },
  { label: 'WhatsApp', value: author.phone, url: `https://wa.me/${author.phoneE164}` },
  { label: 'Teléfono', value: author.phone, url: `tel:+${author.phoneE164}` },
  { label: 'LinkedIn', value: 'luis-fernando-posada-cano', url: author.linkedin },
  { label: 'GitHub', value: 'lfposadac', url: author.github },
]

const highlights = [
  'Backend en Go con arquitectura de monolito modular y PostgreSQL',
  'Multiempresa con aislamiento por tenant y pruebas que intentan cruzar datos',
  'Inventario sin sobreventa bajo concurrencia (bloqueos de fila, probado)',
  'Asistente de IA agnóstico de proveedor: Ollama, OpenAI, Groq…',
  'Web en React + TypeScript y esta app en React Native con Expo',
  'Docker distroless, CI con gosec y govulncheck, documentación y ADRs',
]

export default function Autor() {
  return (
    <Screen>
      <View style={st.head}>
        <View style={st.avatar} accessibilityElementsHidden>
          <Text style={st.initials}>LP</Text>
        </View>
        <Text style={s.h1}>{author.name}</Text>
        <Text style={st.title}>{author.title}</Text>
        <Text style={[s.muted, { textAlign: 'center' }]}>{author.stack}</Text>
        <Text style={[s.muted, { textAlign: 'center' }]}>{author.city}</Text>
      </View>

      <Button kind="primary" label="Probar la demo de Órbita" onPress={() => router.navigate('/')} />

      <Card title="Contacto">
        {links.map((l, i) => (
          <Pressable
            key={l.label}
            onPress={() => Linking.openURL(l.url)}
            accessibilityRole="link"
            accessibilityLabel={`${l.label}: ${l.value}`}
            style={({ pressed }) => [s.row, i > 0 && s.rowBorder, pressed && { backgroundColor: '#f3f6f4' }]}
          >
            <Text style={[s.muted, { width: 80 }]}>{l.label}</Text>
            <Text style={[s.rowTitle, { color: c.brand, flex: 1 }]} numberOfLines={1}>
              {l.value}
            </Text>
          </Pressable>
        ))}
      </Card>

      <Card title="Sobre Órbita">
        <View style={{ padding: space.l, gap: space.s }}>
          {highlights.map((h) => (
            <Text key={h} style={s.body}>
              • {h}
            </Text>
          ))}
          <Pressable onPress={() => Linking.openURL(author.repo)} accessibilityRole="link" style={{ marginTop: space.s }}>
            <Text style={{ color: c.brand, fontWeight: '700' }}>Ver código fuente en GitHub</Text>
          </Pressable>
        </View>
      </Card>
    </Screen>
  )
}

const st = StyleSheet.create({
  head: { alignItems: 'center', gap: 4, paddingVertical: space.l },
  avatar: { width: 84, height: 84, borderRadius: 42, backgroundColor: c.brandStrong, alignItems: 'center', justifyContent: 'center', marginBottom: space.s },
  initials: { color: c.sun, fontSize: 30, fontWeight: '700' },
  title: { fontSize: 16, fontWeight: '600', color: c.brand },
})
