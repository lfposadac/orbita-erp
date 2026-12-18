import { Platform } from 'react-native'
import * as SecureStore from 'expo-secure-store'

// En el teléfono el token va al llavero del sistema (SecureStore).
// En la web va a sessionStorage, igual que el frontend React: se borra al
// cerrar la pestaña y no queda en disco. Usa una clave propia porque ambas
// apps comparten origen en GitHub Pages.
const KEY = 'orbita.token'
const WEB_KEY = 'orbita.app.session'

function web(): Storage | undefined {
  try {
    // Limpia el token que versiones anteriores guardaban en localStorage.
    globalThis.localStorage?.removeItem(KEY)
    return globalThis.sessionStorage
  } catch {
    return undefined
  }
}

export const tokenStore = {
  async get(): Promise<string | null> {
    if (Platform.OS === 'web') return web()?.getItem(WEB_KEY) ?? null
    return SecureStore.getItemAsync(KEY)
  },
  async set(v: string): Promise<void> {
    if (Platform.OS === 'web') return web()?.setItem(WEB_KEY, v)
    await SecureStore.setItemAsync(KEY, v)
  },
  async clear(): Promise<void> {
    if (Platform.OS === 'web') return web()?.removeItem(WEB_KEY)
    await SecureStore.deleteItemAsync(KEY)
  },
}
