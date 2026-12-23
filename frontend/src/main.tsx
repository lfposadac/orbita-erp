import { StrictMode, Suspense } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter, Navigate, Route, Routes } from 'react-router'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { AuthProvider, useAuth } from './lib/auth'
import { ApiError } from './lib/api'
import { setCurrency } from './lib/format'
import { pages } from './lib/routes'
import { Skeleton, ToastProvider } from './components/ui'
import { Layout } from './components/Layout'
import { StorageNotice } from './components/StorageNotice'
import { t } from './i18n'
import { I18nProvider } from './i18n/react'
import { LoginPage, SignupPage } from './features/auth/AuthPages'
import { DashboardPage } from './features/dashboard/DashboardPage'
import './styles.css'

// Anti-clickjacking en hosting estático (GitHub Pages no permite enviar
// X-Frame-Options ni frame-ancestors): si alguien incrusta la app en un iframe,
// la app se niega a mostrarse y sale del marco.
//
// La demo pública lo desactiva (VITE_ALLOW_EMBED=true) para que se pueda ver
// en simuladores de teléfono y portafolios. Es seguro ahí porque la sesión no
// es «ambiental»: no hay cookies, el token va en una cabecera y el navegador
// aísla el sessionStorage del iframe, así que un sitio que enmarque la app no
// hereda ninguna sesión que pueda secuestrar con clics engañosos.
if (window.top !== window.self && import.meta.env.VITE_ALLOW_EMBED !== 'true') {
  document.body.textContent = t('Órbita no se puede mostrar dentro de otro sitio.')
  try {
    window.top!.location.href = window.location.href
  } catch {
    /* el sitio que nos enmarca bloqueó la navegación: igual no mostramos nada */
  }
  throw new Error('Carga dentro de un iframe bloqueada')
}

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 30_000,
      refetchOnWindowFocus: false,
      retry: (count, err) => !(err instanceof ApiError && err.status > 0 && err.status < 500) && count < 2,
    },
  },
})

const AuthorPage = pages.author

/** La app Expo se publica en /app/; si GitHub Pages cae en el 404 de la SPA, se redirige allá. */
function ExpoAppRedirect() {
  window.location.replace(`${import.meta.env.BASE_URL}app/`)
  return null
}

function Routed() {
  const { me, loading } = useAuth()
  if (loading) return <Skeleton rows={6} label={t('Recuperando tu sesión…')} />
  if (me) setCurrency(me.currency)
  return (
    <Suspense fallback={<Skeleton rows={6} />}>
      <Routes>
        <Route path="autor" element={<AuthorPage />} />
        <Route path="legal/:doc" element={<pages.legal />} />
        <Route path="app/*" element={<ExpoAppRedirect />} />
        {!me ? (
          <>
            <Route path="registro" element={<SignupPage />} />
            <Route path="*" element={<LoginPage />} />
          </>
        ) : (
          <Route element={<Layout />}>
            <Route index element={<DashboardPage />} />
            <Route path="contactos" element={<pages.contacts />} />
            <Route path="contactos/:id" element={<pages.contactDetail />} />
            <Route path="pipeline" element={<pages.pipeline />} />
            <Route path="actividades" element={<pages.activities />} />
            <Route path="productos" element={<pages.products />} />
            <Route path="ventas" element={<pages.documents />} />
            <Route path="ventas/nueva" element={<pages.documentEditor />} />
            <Route path="ventas/:id" element={<pages.documentDetail />} />
            <Route path="ventas/:id/editar" element={<pages.documentEditor />} />
            <Route path="compras" element={<pages.purchases />} />
            <Route path="compras/nueva" element={<pages.purchaseEditor />} />
            <Route path="compras/:id" element={<pages.purchaseDetail />} />
            <Route path="compras/:id/editar" element={<pages.purchaseEditor />} />
            <Route path="asistente" element={<pages.assistant />} />
            <Route path="ajustes" element={<pages.settings />} />
            <Route path="*" element={<Navigate to="/" replace />} />
          </Route>
        )}
      </Routes>
    </Suspense>
  )
}

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <BrowserRouter basename={import.meta.env.BASE_URL.replace(/\/$/, '')}>
        <AuthProvider>
          <ToastProvider>
            <I18nProvider>
              <Routed />
              <StorageNotice />
            </I18nProvider>
          </ToastProvider>
        </AuthProvider>
      </BrowserRouter>
    </QueryClientProvider>
  </StrictMode>,
)
