import { lazy, type ComponentType, type LazyExoticComponent } from 'react'

// Rutas cargadas bajo demanda (code splitting) que además se pueden precargar
// al pasar el mouse o enfocar un enlace del menú: cuando el usuario hace clic,
// el código ya está descargado (regla bundle-preload de vercel-react-best-practices).

type Loader = () => Promise<{ default: ComponentType }>
export type PreloadableComponent = LazyExoticComponent<ComponentType> & { preload: Loader }

function lazyWithPreload(load: Loader): PreloadableComponent {
  let promise: ReturnType<Loader> | null = null
  const once: Loader = () => (promise ??= load())
  return Object.assign(lazy(once), { preload: once })
}

export const pages = {
  contacts: lazyWithPreload(() => import('../features/contacts/ContactsPage')),
  contactDetail: lazyWithPreload(() => import('../features/contacts/ContactDetailPage')),
  pipeline: lazyWithPreload(() => import('../features/deals/PipelinePage')),
  activities: lazyWithPreload(() => import('../features/activities/ActivitiesPage')),
  products: lazyWithPreload(() => import('../features/products/ProductsPage')),
  documents: lazyWithPreload(() => import('../features/sales/DocumentsPage')),
  documentEditor: lazyWithPreload(() => import('../features/sales/DocumentEditorPage')),
  documentDetail: lazyWithPreload(() => import('../features/sales/DocumentDetailPage')),
  purchases: lazyWithPreload(() => import('../features/purchases/PurchasesPage')),
  purchaseEditor: lazyWithPreload(() => import('../features/purchases/PurchaseEditorPage')),
  purchaseDetail: lazyWithPreload(() => import('../features/purchases/PurchaseDetailPage')),
  assistant: lazyWithPreload(() => import('../features/assistant/AssistantPage')),
  settings: lazyWithPreload(() => import('../features/settings/SettingsPage')),
  author: lazyWithPreload(() => import('../features/author/AuthorPage')),
  legal: lazyWithPreload(() => import('../features/legal/LegalPage')),
}

/** Ruta del menú → componente a precargar. */
export const preloadByPath: Record<string, PreloadableComponent> = {
  '/contactos': pages.contacts,
  '/pipeline': pages.pipeline,
  '/actividades': pages.activities,
  '/ventas': pages.documents,
  '/compras': pages.purchases,
  '/productos': pages.products,
  '/asistente': pages.assistant,
  '/ajustes': pages.settings,
  '/autor': pages.author,
}
