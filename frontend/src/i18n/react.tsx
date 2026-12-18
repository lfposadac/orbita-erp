import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from 'react'
import { getLang, LANGS, onLangChange, setLang, t, type Lang } from './index'

const Ctx = createContext<{ lang: Lang; setLang: (l: Lang) => void }>({ lang: getLang(), setLang })

/**
 * Vuelve a montar la app al cambiar de idioma (key={lang}): como t() es una
 * función normal y no un hook, así todo el árbol se re-renderiza con el idioma
 * nuevo. Las consultas de TanStack Query viven fuera y no se pierden.
 */
export function I18nProvider({ children }: { children: ReactNode }) {
  const [lang, setState] = useState<Lang>(getLang())
  useEffect(() => onLangChange(() => setState(getLang())), [])
  useEffect(() => {
    document.documentElement.lang = lang
    document.title = t('Órbita | ERP y CRM')
    document.querySelector('meta[name="description"]')?.setAttribute('content', t('ERP y CRM para pymes: clientes, inventario, ventas y facturación.'))
  }, [lang])
  const change = useCallback((l: Lang) => setLang(l), [])
  const value = useMemo(() => ({ lang, setLang: change }), [lang, change])
  return (
    <Ctx.Provider value={value}>
      <div key={lang} style={{ display: 'contents' }}>
        {children}
      </div>
    </Ctx.Provider>
  )
}

export const useLang = () => useContext(Ctx)

/** Selector ES/EN con botones (estado accesible con aria-pressed). */
export function LangSwitch({ className = '' }: { className?: string }) {
  const { lang, setLang: change } = useLang()
  return (
    <div className={`lang-switch ${className}`} role="group" aria-label={t('Idioma')}>
      {LANGS.map((l) => (
        <button key={l} type="button" aria-pressed={lang === l} onClick={() => change(l)} lang={l} title={l === 'es' ? 'Español' : 'English'}>
          {l.toUpperCase()}
        </button>
      ))}
    </div>
  )
}
