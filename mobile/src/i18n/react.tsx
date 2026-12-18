import { createContext, use, useEffect, useMemo, useState, type ReactNode } from 'react'
import { Pressable, Text, View } from 'react-native'
import { getLang, LANGS, onLangChange, setLang, t, type Lang } from './index'
import { prefStore } from '@/lib/storage'
import { c } from '@/lib/theme'

const Ctx = createContext<{ lang: Lang; setLang: (l: Lang) => void }>({ lang: getLang(), setLang })

/**
 * Re-monta la navegación al cambiar de idioma (key={lang}) para que todas las
 * pantallas, que llaman a t() al renderizar, tomen el idioma nuevo. Antes de
 * mostrar nada aplica la preferencia guardada, si la hay.
 */
export function I18nProvider({ children }: { children: ReactNode }) {
  const [lang, setState] = useState<Lang>(getLang())
  const [ready, setReady] = useState(false)
  useEffect(() => {
    const off = onLangChange(() => setState(getLang()))
    prefStore
      .get('lang')
      .then((saved) => {
        if (saved === 'es' || saved === 'en') setLang(saved)
      })
      .finally(() => setReady(true))
    return off
  }, [])
  const value = useMemo(
    () => ({
      lang,
      setLang: (l: Lang) => {
        setLang(l)
        void prefStore.set('lang', l)
      },
    }),
    [lang],
  )
  if (!ready) return null
  return (
    <Ctx value={value}>
      <View key={lang} style={{ flex: 1 }}>
        {children}
      </View>
    </Ctx>
  )
}

export const useLang = () => use(Ctx)

/** Selector ES/EN de botones rectos. */
export function LangSwitch() {
  const { lang, setLang: change } = useLang()
  return (
    <View accessibilityRole="radiogroup" accessibilityLabel={t('Idioma')} style={{ flexDirection: 'row', borderWidth: 1, borderColor: c.line, alignSelf: 'flex-start' }}>
      {LANGS.map((l, i) => (
        <Pressable
          key={l}
          onPress={() => change(l)}
          accessibilityRole="radio"
          accessibilityState={{ selected: lang === l }}
          accessibilityLabel={l === 'es' ? 'Español' : 'English'}
          style={{ paddingHorizontal: 12, paddingVertical: 6, backgroundColor: lang === l ? c.violet : 'transparent', borderLeftWidth: i ? 1 : 0, borderLeftColor: c.line }}
        >
          <Text style={{ color: lang === l ? '#fff' : c.muted, fontWeight: '700', fontSize: 12, letterSpacing: 1 }}>{l.toUpperCase()}</Text>
        </Pressable>
      ))}
    </View>
  )
}
