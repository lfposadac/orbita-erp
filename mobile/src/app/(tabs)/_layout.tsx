import { Redirect, Tabs } from 'expo-router'
import { useAuth } from '@/lib/auth'
import { t } from '@/i18n'
import { HomeButton } from '@/components/HomeButton'
import { c } from '@/lib/theme'
import { Loading } from '@/components/ui'
import { IconDoc, IconHome, IconMore, IconPipeline, IconUsers } from '@/components/icons'
import { Gate } from '@/components/Gates'

export default function TabsLayout() {
  const { me, ready } = useAuth()
  if (!ready) return <Loading />
  if (!me) return <Redirect href="/login" />
  return (
    <Gate>
    <Tabs
      screenOptions={{
        headerStyle: { backgroundColor: c.brandStrong },
        headerTintColor: '#fff',
        headerTitleStyle: { fontWeight: '700' },
        headerLeft: () => <HomeButton />,
        headerShadowVisible: false,
        tabBarActiveTintColor: c.pink,
        tabBarInactiveTintColor: c.muted,
        tabBarStyle: { backgroundColor: c.bgSidebar, borderTopColor: c.line },
        sceneStyle: { backgroundColor: c.bg },
      }}
    >
      <Tabs.Screen name="index" options={{ title: t('Inicio'), headerTitle: me.company, tabBarIcon: ({ color }) => <IconHome color={String(color)} /> }} />
      <Tabs.Screen name="contactos" options={{ title: t('Clientes'), tabBarIcon: ({ color }) => <IconUsers color={String(color)} /> }} />
      <Tabs.Screen name="pipeline" options={{ title: t('Pipeline'), tabBarIcon: ({ color }) => <IconPipeline color={String(color)} /> }} />
      <Tabs.Screen name="ventas" options={{ title: t('Ventas'), tabBarIcon: ({ color }) => <IconDoc color={String(color)} /> }} />
      <Tabs.Screen name="mas" options={{ title: t('Más'), tabBarIcon: ({ color }) => <IconMore color={String(color)} /> }} />
    </Tabs>
    </Gate>
  )
}
