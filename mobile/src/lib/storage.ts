import { Platform } from 'react-native'
import * as SecureStore from 'expo-secure-store'

// En el teléfono el token va al llavero del sistema (SecureStore);
// en la web, a localStorage, igual que el frontend React.
const KEY = 'orbita.token'

export const tokenStore = {
  async get(): Promise<string | null> {
    if (Platform.OS === 'web') return globalThis.localStorage?.getItem(KEY) ?? null
    return SecureStore.getItemAsync(KEY)
  },
  async set(v: string): Promise<void> {
    if (Platform.OS === 'web') return globalThis.localStorage?.setItem(KEY, v)
    await SecureStore.setItemAsync(KEY, v)
  },
  async clear(): Promise<void> {
    if (Platform.OS === 'web') return globalThis.localStorage?.removeItem(KEY)
    await SecureStore.deleteItemAsync(KEY)
  },
}
