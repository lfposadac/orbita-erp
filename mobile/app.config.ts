import type { ConfigContext, ExpoConfig } from 'expo/config'

// La web se publica en GitHub Pages bajo /orbita-erp. En desarrollo no hay subruta.
export default ({ config }: ConfigContext): ExpoConfig => ({
  ...(config as ExpoConfig),
  experiments: {
    ...config.experiments,
    ...(process.env.EXPO_BASE_URL ? { baseUrl: process.env.EXPO_BASE_URL } : {}),
  },
})
