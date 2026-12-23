import { useDeferredValue, useEffect, useMemo, useRef, useState } from 'react'
import { useNavigate } from 'react-router'
import { useQueries } from '@tanstack/react-query'
import { api, qs } from '../lib/api'
import { docKindLabel, money } from '../lib/format'
import type { Contact, Product, SalesDocument } from '../lib/types'
import { preloadByPath } from '../lib/routes'
import { t } from '../i18n'

interface Item {
  id: string
  group: string
  label: string
  hint?: string
  to: string
}

const shortcuts = (): Item[] => [
  { id: 'nav-home', group: t('Ir a'), label: t('Inicio'), to: '/' },
  { id: 'nav-contacts', group: t('Ir a'), label: t('Contactos'), to: '/contactos' },
  { id: 'nav-pipeline', group: t('Ir a'), label: t('Pipeline'), to: '/pipeline' },
  { id: 'nav-sales', group: t('Ir a'), label: t('Ventas'), to: '/ventas' },
  { id: 'nav-products', group: t('Ir a'), label: t('Productos'), to: '/productos' },
  { id: 'nav-purchases', group: t('Ir a'), label: t('Compras'), to: '/compras' },
  { id: 'nav-assistant', group: t('Ir a'), label: t('Asistente'), to: '/asistente' },
  { id: 'new-quote', group: t('Crear'), label: t('Nueva cotización'), to: '/ventas/nueva' },
  { id: 'new-purchase', group: t('Crear'), label: t('Nueva orden de compra'), to: '/compras/nueva' },
]

/**
 * Paleta de comandos (Ctrl/⌘ + K). Patrones de React aplicados:
 * - useDeferredValue: escribir nunca se bloquea; la búsqueda usa el valor diferido.
 * - useQueries: las tres búsquedas corren en paralelo (sin cascada) y con caché.
 * - Navegación por teclado con roles ARIA de listbox/option.
 */
export function CommandPalette({ open, onClose }: { open: boolean; onClose: () => void }) {
  const ref = useRef<HTMLDialogElement>(null)
  const inputRef = useRef<HTMLInputElement>(null)
  const navigate = useNavigate()
  const [query, setQuery] = useState('')
  const [active, setActive] = useState(0)
  const deferred = useDeferredValue(query.trim())
  const enabled = open && deferred.length >= 2

  useEffect(() => {
    const d = ref.current
    if (!d) return
    if (open && !d.open) {
      d.showModal()
      inputRef.current?.focus()
    }
    if (!open && d.open) d.close()
  }, [open])

  const [contacts, products, docs] = useQueries({
    queries: [
      { queryKey: ['palette', 'contacts', deferred], queryFn: () => api.get<Contact[]>('/contacts' + qs({ q: deferred, limit: 5 })), enabled },
      { queryKey: ['palette', 'products', deferred], queryFn: () => api.get<Product[]>('/products' + qs({ q: deferred, limit: 5 })), enabled },
      { queryKey: ['palette', 'documents', deferred], queryFn: () => api.get<SalesDocument[]>('/documents' + qs({ q: deferred, limit: 5 })), enabled },
    ],
  })

  const items = useMemo<Item[]>(() => {
    const q = deferred.toLowerCase()
    const nav = shortcuts().filter((s) => !q || s.label.toLowerCase().includes(q))
    if (!enabled) return nav
    return [
      ...nav,
      ...(contacts.data ?? []).map((c) => ({ id: c.id, group: t('Contactos'), label: c.name, hint: c.city, to: `/contactos/${c.id}` })),
      ...(docs.data ?? []).map((d) => ({ id: d.id, group: t('Documentos'), label: `${docKindLabel(d.kind)} ${d.number}`, hint: `${d.contact_name}, ${money(d.total)}`, to: `/ventas/${d.id}` })),
      ...(products.data ?? []).map((p) => ({ id: p.id, group: t('Productos'), label: p.name, hint: p.sku, to: `/productos?q=${encodeURIComponent(p.sku)}` })),
    ]
  }, [deferred, enabled, contacts.data, docs.data, products.data])

  const selected = Math.min(active, Math.max(items.length - 1, 0))

  function go(item: Item | undefined) {
    if (!item) return
    onClose()
    setQuery('')
    setActive(0)
    navigate(item.to)
  }

  function onKeyDown(e: React.KeyboardEvent) {
    if (e.key === 'ArrowDown') {
      e.preventDefault()
      setActive((i) => Math.min(i + 1, items.length - 1))
    } else if (e.key === 'ArrowUp') {
      e.preventDefault()
      setActive((i) => Math.max(i - 1, 0))
    } else if (e.key === 'Enter') {
      e.preventDefault()
      go(items[selected])
    }
  }

  const loading = enabled && (contacts.isFetching || products.isFetching || docs.isFetching)

  return (
    <dialog ref={ref} className="palette" onClose={onClose} aria-label={t('Buscar en Órbita')} onClick={(e) => e.target === ref.current && onClose()}>
      {open && (
        <div onKeyDown={onKeyDown}>
          <input
            ref={inputRef}
            value={query}
            onChange={(e) => {
              setQuery(e.target.value)
              setActive(0)
            }}
            placeholder={t('Busca clientes, facturas, productos o pantallas…')}
            aria-label={t('Buscar')}
            role="combobox"
            aria-expanded="true"
            aria-controls="palette-list"
            aria-activedescendant={items[selected] ? `opt-${items[selected].id}` : undefined}
            autoComplete="off"
            spellCheck={false}
            maxLength={100}
          />
          <ul id="palette-list" role="listbox">
            {items.map((it, i) => {
              const header = i === 0 || items[i - 1]?.group !== it.group ? <li className="group" role="presentation">{it.group}</li> : null
              return (
                <ItemRow key={`${it.group}-${it.id}`} header={header} item={it} selected={i === selected} onHover={() => setActive(i)} onPick={() => go(it)} />
              )
            })}
            {items.length === 0 && <li className="group" role="presentation">{t('Sin resultados para “{q}”.', { q: deferred })}</li>}
            {loading && <li className="group" role="presentation">{t('Buscando…')}</li>}
          </ul>
          <div className="hint" aria-hidden="true">
            <span><kbd>↑</kbd> <kbd>↓</kbd> {t('moverse')}</span>
            <span><kbd>Enter</kbd> {t('abrir')}</span>
            <span><kbd>Esc</kbd> {t('cerrar')}</span>
          </div>
        </div>
      )}
    </dialog>
  )
}

function ItemRow(props: { header: React.ReactNode; item: Item; selected: boolean; onHover: () => void; onPick: () => void }) {
  return (
    <>
      {props.header}
      <li
        id={`opt-${props.item.id}`}
        role="option"
        aria-selected={props.selected}
        onMouseEnter={() => {
          props.onHover()
          preloadByPath['/' + props.item.to.split('/')[1]]?.preload()
        }}
        onClick={props.onPick}
      >
        <span className="truncate">{props.item.label}</span>
        {props.item.hint && <span className="muted small truncate">{props.item.hint}</span>}
      </li>
    </>
  )
}
