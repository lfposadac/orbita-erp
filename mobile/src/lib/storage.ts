import { Platform } from 'react-native'
import * as SecureStore from 'expo-secure-store'
import type { TokenStorage } from '@orbita/api-client'

// En el teléfono el refresh token va al llavero del sistema (SecureStore:
// Keychain en iOS, Keystore en Android). En la web va a sessionStorage, igual
// que el frontend React: se borra al cerrar la pestaña. El access token nunca
// se guarda: vive en memoria (ver lib/api.ts).
const KEY = 'orbita.refresh'
const WEB_KEY = 'orbita.app.refresh'

function web(): Storage | undefined {
  try {
    // Limpia los tokens de larga vida que guardaban versiones anteriores.
    globalThis.localStorage?.removeItem('orbita.token')
    globalThis.sessionStorage?.removeItem('orbita.app.session')
    return globalThis.sessionStorage
  } catch {
    return undefined
  }
}

export const tokenStore: TokenStorage = {
  async load(): Promise<string | null> {
    if (Platform.OS === 'web') return web()?.getItem(WEB_KEY) ?? null
    return SecureStore.getItemAsync(KEY)
  },
  async save(v: string): Promise<void> {
    if (Platform.OS === 'web') return web()?.setItem(WEB_KEY, v)
    await SecureStore.setItemAsync(KEY, v)
  },
  async clear(): Promise<void> {
    if (Platform.OS === 'web') return web()?.removeItem(WEB_KEY)
    await Promise.all([SecureStore.deleteItemAsync(KEY), SecureStore.deleteItemAsync('orbita.token')])
  },
}

/** Preferencias no sensibles (idioma). */
export const prefStore = {
  async get(k: string): Promise<string | null> {
    if (Platform.OS === 'web') {
      try {
        return globalThis.localStorage?.getItem(`orbita.app.${k}`) ?? null
      } catch {
        return null
      }
    }
    return SecureStore.getItemAsync(`orbita.pref.${k}`)
  },
  async set(k: string, v: string): Promise<void> {
    if (Platform.OS === 'web') {
      try {
        globalThis.localStorage?.setItem(`orbita.app.${k}`, v)
      } catch {
        /* sin almacenamiento */
      }
      return
    }
    await SecureStore.setItemAsync(`orbita.pref.${k}`, v)
  },
}
