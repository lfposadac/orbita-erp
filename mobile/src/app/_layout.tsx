import { Platform } from 'react-native'
import { Stack } from 'expo-router'
import { StatusBar } from 'expo-status-bar'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { SafeAreaProvider } from 'react-native-safe-area-context'
import { AuthProvider } from '@/lib/auth'
import { ApiError } from '@/lib/api'
import { c } from '@/lib/theme'
import { t } from '@/i18n'
import { I18nProvider } from '@/i18n/react'
import { BackButton } from '@/components/BackButton'
import { HomeButton } from '@/components/HomeButton'

// En la web, la app no se deja incrustar en iframes ajenos (clickjacking).
// GitHub Pages no permite enviar X-Frame-Options, así que se hace aquí. La demo
// pública lo permite (EXPO_PUBLIC_ALLOW_EMBED=true) para verse en simuladores de
// teléfono: sin cookies ni sesión compartida, no hay sesión que secuestrar.
if (Platform.OS === 'web' && typeof window !== 'undefined' && window.top !== window.self && process.env.EXPO_PUBLIC_ALLOW_EMBED !== 'true') {
  window.top!.location.href = window.location.href
}

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 30_000,
      retry: (n, err) => !(err instanceof ApiError && err.status > 0 && err.status < 500) && n < 2,
    },
  },
})

export default function RootLayout() {
  return (
    <SafeAreaProvider>
      <QueryClientProvider client={queryClient}>
        <AuthProvider>
          <I18nProvider>
          <StatusBar style="light" />
          <Stack
            screenOptions={{
              headerStyle: { backgroundColor: c.bgSidebar },
              headerTintColor: '#fff',
              headerTitleStyle: { fontWeight: '700' },
              contentStyle: { backgroundColor: c.bg },
              headerShadowVisible: false,
            }}
          >
            <Stack.Screen name="(tabs)" options={{ headerShown: false }} />
            <Stack.Screen name="login" options={{ headerShown: false }} />
            <Stack.Screen name="autor" options={{ title: t('Autor'), headerLeft: () => <BackButton fallback="/" />, headerRight: () => <HomeButton /> }} />
            <Stack.Screen name="contacto/[id]" options={{ title: t('Contacto'), headerLeft: () => <BackButton fallback="/contactos" />, headerRight: () => <HomeButton /> }} />
            <Stack.Screen name="documento/[id]" options={{ title: t('Documento'), headerLeft: () => <BackButton fallback="/ventas" />, headerRight: () => <HomeButton /> }} />
            <Stack.Screen name="productos" options={{ title: t('Productos'), headerLeft: () => <BackButton fallback="/mas" />, headerRight: () => <HomeButton /> }} />
            <Stack.Screen name="asistente" options={{ title: t('Asistente'), headerLeft: () => <BackButton fallback="/mas" />, headerRight: () => <HomeButton /> }} />
          </Stack>
          </I18nProvider>
        </AuthProvider>
      </QueryClientProvider>
    </SafeAreaProvider>
  )
}
