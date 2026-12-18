import { StrictMode, Suspense, lazy } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter, Navigate, Route, Routes } from 'react-router'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { AuthProvider, useAuth } from './lib/auth'
import { ApiError } from './lib/api'
import { setCurrency } from './lib/format'
import { ToastProvider } from './components/ui'
import { Layout } from './components/Layout'
import { LoginPage, SignupPage } from './features/auth/AuthPages'
import { DashboardPage } from './features/dashboard/DashboardPage'
import './styles.css'

// Las pantallas menos frecuentes se cargan bajo demanda para aligerar el bundle inicial.
const ContactsPage = lazy(() => import('./features/contacts/ContactsPage'))
const ContactDetailPage = lazy(() => import('./features/contacts/ContactDetailPage'))
const PipelinePage = lazy(() => import('./features/deals/PipelinePage'))
const ActivitiesPage = lazy(() => import('./features/activities/ActivitiesPage'))
const ProductsPage = lazy(() => import('./features/products/ProductsPage'))
const DocumentsPage = lazy(() => import('./features/sales/DocumentsPage'))
const DocumentEditorPage = lazy(() => import('./features/sales/DocumentEditorPage'))
const DocumentDetailPage = lazy(() => import('./features/sales/DocumentDetailPage'))
const AssistantPage = lazy(() => import('./features/assistant/AssistantPage'))
const SettingsPage = lazy(() => import('./features/settings/SettingsPage'))

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 30_000,
      refetchOnWindowFocus: false,
      retry: (count, err) => !(err instanceof ApiError && err.status < 500) && count < 2,
    },
  },
})

function Routed() {
  const { me, loading } = useAuth()
  if (loading) return <div className="loading">Cargando…</div>
  if (!me) {
    return (
      <Routes>
        <Route path="/registro" element={<SignupPage />} />
        <Route path="*" element={<LoginPage />} />
      </Routes>
    )
  }
  setCurrency(me.currency)
  return (
    <Suspense fallback={<div className="loading">Cargando…</div>}>
      <Routes>
        <Route element={<Layout />}>
          <Route index element={<DashboardPage />} />
          <Route path="contactos" element={<ContactsPage />} />
          <Route path="contactos/:id" element={<ContactDetailPage />} />
          <Route path="pipeline" element={<PipelinePage />} />
          <Route path="actividades" element={<ActivitiesPage />} />
          <Route path="productos" element={<ProductsPage />} />
          <Route path="ventas" element={<DocumentsPage />} />
          <Route path="ventas/nueva" element={<DocumentEditorPage />} />
          <Route path="ventas/:id" element={<DocumentDetailPage />} />
          <Route path="ventas/:id/editar" element={<DocumentEditorPage />} />
          <Route path="asistente" element={<AssistantPage />} />
          <Route path="ajustes" element={<SettingsPage />} />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Route>
      </Routes>
    </Suspense>
  )
}

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <BrowserRouter>
        <AuthProvider>
          <ToastProvider>
            <Routed />
          </ToastProvider>
        </AuthProvider>
      </BrowserRouter>
    </QueryClientProvider>
  </StrictMode>,
)
