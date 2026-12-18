import { Platform } from 'react-native'
import { Stack } from 'expo-router'
import { StatusBar } from 'expo-status-bar'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { SafeAreaProvider } from 'react-native-safe-area-context'
import { AuthProvider } from '@/lib/auth'
import { ApiError } from '@/lib/api'
import { c } from '@/lib/theme'

// En la web, la app no se deja incrustar en iframes ajenos (clickjacking).
// GitHub Pages no permite enviar X-Frame-Options, así que se hace aquí.
if (Platform.OS === 'web' && typeof window !== 'undefined' && window.top !== window.self) {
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
          <StatusBar style="light" />
          <Stack
            screenOptions={{
              headerStyle: { backgroundColor: c.bgSidebar },
              headerTintColor: '#fff',
              headerTitleStyle: { fontWeight: '700' },
              contentStyle: { backgroundColor: c.bg },
              headerShadowVisible: false,
              headerBackTitle: 'Atrás',
            }}
          >
            <Stack.Screen name="(tabs)" options={{ headerShown: false }} />
            <Stack.Screen name="login" options={{ headerShown: false }} />
            <Stack.Screen name="autor" options={{ title: 'Autor' }} />
            <Stack.Screen name="contacto/[id]" options={{ title: 'Contacto' }} />
            <Stack.Screen name="documento/[id]" options={{ title: 'Documento' }} />
            <Stack.Screen name="productos" options={{ title: 'Productos' }} />
            <Stack.Screen name="asistente" options={{ title: 'Asistente' }} />
          </Stack>
        </AuthProvider>
      </QueryClientProvider>
    </SafeAreaProvider>
  )
}
