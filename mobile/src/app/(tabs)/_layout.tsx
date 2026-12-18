import { Redirect, Tabs } from 'expo-router'
import { useAuth } from '@/lib/auth'
import { c } from '@/lib/theme'
import { Loading } from '@/components/ui'
import { IconDoc, IconHome, IconMore, IconPipeline, IconUsers } from '@/components/icons'

export default function TabsLayout() {
  const { me, ready } = useAuth()
  if (!ready) return <Loading />
  if (!me) return <Redirect href="/login" />
  return (
    <Tabs
      screenOptions={{
        headerStyle: { backgroundColor: c.brandStrong },
        headerTintColor: '#fff',
        headerTitleStyle: { fontWeight: '700' },
        headerShadowVisible: false,
        tabBarActiveTintColor: c.pink,
        tabBarInactiveTintColor: c.muted,
        tabBarStyle: { backgroundColor: c.bgSidebar, borderTopColor: c.line },
        sceneStyle: { backgroundColor: c.bg },
      }}
    >
      <Tabs.Screen name="index" options={{ title: 'Inicio', headerTitle: me.company, tabBarIcon: ({ color }) => <IconHome color={String(color)} /> }} />
      <Tabs.Screen name="contactos" options={{ title: 'Clientes', tabBarIcon: ({ color }) => <IconUsers color={String(color)} /> }} />
      <Tabs.Screen name="pipeline" options={{ title: 'Pipeline', tabBarIcon: ({ color }) => <IconPipeline color={String(color)} /> }} />
      <Tabs.Screen name="ventas" options={{ title: 'Ventas', tabBarIcon: ({ color }) => <IconDoc color={String(color)} /> }} />
      <Tabs.Screen name="mas" options={{ title: 'Más', tabBarIcon: ({ color }) => <IconMore color={String(color)} /> }} />
    </Tabs>
  )
}
