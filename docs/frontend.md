# Frontend: web (React) y app (Expo)

Órbita tiene dos clientes sobre la misma API:

| | Web | App |
| --- | --- | --- |
| Carpeta | `frontend/` | `mobile/` |
| Base | React 19 + TypeScript + Vite | React Native 0.88 + Expo SDK 58 + Expo Router |
| Datos remotos | TanStack Query | TanStack Query |
| Publicación de la demo | `https://lfposadac.github.io/orbita-erp/` | `https://lfposadac.github.io/orbita-erp/app/` (export web); iOS/Android con Expo Go |
| Producción con Docker | nginx sin privilegios, mismo origen que la API | EAS Build o Expo Go |

## Arquitectura

```
frontend/src/
├── main.tsx              # raíz: QueryClient → Router → Auth → Toasts → I18n → rutas
├── i18n/                 # t(), tn(), catálogo en.ts, I18nProvider y LangSwitch
├── lib/
│   ├── api.ts            # fetch + renovación de tokens + errores
│   ├── tokens.ts         # dónde viven access y refresh token
│   ├── auth.tsx          # sesión: login, logout, inactividad, pestañas
│   ├── format.ts         # Intl por idioma, etiquetas de estados
│   └── routes.ts         # pantallas diferidas con precarga
├── components/           # Layout, ui (Modal, Pager, Tabs, BackLink…), CommandPalette, BarChart, SafeMarkdown
└── features/<dominio>/   # una carpeta por pantalla: contacts, deals, sales, purchases, einvoicing, products…
```

La app replica la misma separación (`src/i18n`, `src/lib`, `src/components`) con las rutas en `src/app` según Expo Router.

**Regla:** las pantallas no hablan con `fetch` ni con el almacenamiento; usan `api` y `useAuth`. Así la política de tokens y errores vive en un solo lugar (responsabilidad única).

## Patrones de React

| Patrón | Dónde | Por qué |
| --- | --- | --- |
| **Estado del servidor con TanStack Query** | todas las pantallas | Caché, deduplicación, reintentos y estados de carga sin `useEffect` manuales. Tras mutar se invalidan las claves (`['documents']`, `['products']`, `['dashboard']`). |
| **Actualización optimista con reversión** | pipeline (arrastrar tarjeta) | La tarjeta se mueve al instante; si la API falla, se restaura el estado anterior (`onMutate` / `onError`). |
| **Consultas en paralelo** (`useQueries`) | ficha de contacto, paleta de comandos | Evita cascadas: cinco peticiones independientes salen a la vez. |
| **Estado en la URL** | filtros, búsqueda, página y pestaña | Se puede recargar, compartir el enlace o volver atrás sin perder el contexto (`?kind=invoice&status=overdue&page=2`). |
| **`useDeferredValue`** | búsquedas, paleta de comandos | Escribir nunca se traba: la lista se actualiza con el valor diferido. |
| **Carga diferida con precarga** | `lib/routes.ts` | `React.lazy` por pantalla; al pasar el mouse o enfocar un enlace del menú se precarga el código, así la navegación se siente instantánea. |
| **Límites de error por ruta** | `ErrorBoundary` en `Layout` | Un fallo de render en una pantalla no tumba la app; se puede reintentar sin recargar. |
| **Esqueletos** | listas y tablero | Reservan el espacio del contenido y evitan saltos de diseño. |
| **Componentes genéricos** | `Pager` + `usePaged`, `Tabs`, `Segmented`, `BackLink` | Abiertos a nuevas pantallas sin modificarse (principio abierto/cerrado). |
| **Paleta de comandos** | `Ctrl/⌘ + K` | Navegación y búsqueda global por teclado con roles ARIA de combobox/listbox. |

### Menos scroll

- **Paginación** de 10 filas en contactos, productos, ventas, actividades, movimientos de inventario y auditoría (8 en la app). La página va en la URL y se reinicia al cambiar filtros.
- **Selectores en lugar de paneles apilados:** los pendientes del tablero (vencidas, stock, actividades), el historial de la ficha de contacto y las secciones de Ajustes son pestañas.
- **Columnas del pipeline** muestran 4 tarjetas y se despliegan con «Ver N más».
- **Volver:** las pantallas de detalle tienen un botón que regresa a la pantalla anterior (conservando filtros y página) o, si se entró por un enlace directo, a la lista de la sección.
- **Logo = inicio:** el logo de Órbita lleva al tablero desde cualquier pantalla (menú lateral en la web; cabecera de la app, a la izquierda en las pestañas y a la derecha en las pantallas de detalle).

## Internacionalización

- Idioma inicial: el del navegador (`navigator.languages`) o el del teléfono (`expo-localization`). Si no es español ni inglés, inglés.
- Selector ES/EN en el login, el menú lateral (web) y «Más» (app). La elección se recuerda (`localStorage` en web; `SecureStore` en la app).
- `t('Texto en español', { variable })` y `tn(n, 'singular', 'plural')`. El texto español es la clave; `i18n/en.ts` la traduce. Si falta una traducción, se ve el español (nunca una clave rota).
- `npm run i18n:check` extrae todos los `t('…')` del código y falla si alguno no está en `en.ts`. Corre dentro de `npm run lint` y en CI.
- Las peticiones envían `Accept-Language`, así los errores de la API llegan en el mismo idioma.
- Al cambiar de idioma se vuelve a montar el árbol de la app (`key={lang}`): `t()` es una función normal, no un hook, y así no hace falta suscribir cada componente. La caché de TanStack Query vive fuera y no se pierde.

## Sistema de diseño

Tema claro para pymes. Órbita la usan dueños, vendedores y contadores durante toda la jornada, como Alegra, Siigo o Bind ERP: fondo claro, tarjetas blancas, el violeta de la marca para la acción y poco ruido. Tokens en `frontend/src/styles.css`. La app (`mobile/src/lib/theme.ts`) conserva por ahora el tema oscuro.

| Token | Valor | Uso |
| --- | --- | --- |
| `--bg` | `#f6f5fb` | fondo |
| `--surface` / `-2` / `-3` | `#ffffff` / `#f4f2fa` / `#e9e5f4` | tarjetas, encabezados de tabla, estados hover |
| `--line` / `--line-soft` | `#e2ddee` / `#eeebf5` | bordes y separadores |
| `--control-line` | `#8b81a3` | borde de campos (3,6:1 sobre blanco) |
| `--text` / `--text-2` / `--muted` | `#1c1530` / `#3f3656` / `#625a7a` | texto |
| `--violet` | `#7c3aed` | barras, acentos, página actual |
| `--violet-strong` | `#6d28d9` | acción principal (blanco encima: 7,1:1) y menú activo |
| `--violet-soft` | `#efe9fe` | fondo del menú activo, avisos informativos |
| `--pink` | `#db2777` | foco y mes en curso del gráfico |
| `--link` / `--link-hover` | `#6d28d9` / `#be185d` | enlaces |
| verde / ámbar / rojo | `#047857` / `#a14a07` / `#be123c` sobre `-soft` | estados de documentos |
| `--radius` / `--radius-lg` | `8px` / `12px` | controles / tarjetas y diálogos |

- **Colores planos.** El violeta marca la acción; el rosado, el foco. El mes en curso del gráfico va rayado (no transparente) para que no se lea como una caída. Sombras mínimas (`--shadow`) solo para separar tarjetas del fondo.
- **Esquinas suaves y jerarquía:** 8 px en botones y campos, 12 px en tarjetas, tablas y diálogos, pastillas en insignias. El menú activo es una pastilla violeta clara.
- **Contraste verificado.** `src/contrast.test.ts` lee la paleta de `styles.css` y falla si un par de texto baja de 4,5:1 o un borde de control de 3:1.
- Tipografía: Bricolage Grotesque (titulares y cifras grandes), Geist (interfaz), Geist Mono (números de documento, SKU, paginación). Empaquetadas con `@fontsource`, sin CDN.
- Foco visible rosado en todos los controles; `prefers-reduced-motion` desactiva animaciones; estilos de impresión para facturas.

## Seguridad en el cliente

Defensa en profundidad: el servidor valida todo igual, pero el cliente no debe facilitar ataques.

| Control | Web | App |
| --- | --- | --- |
| **Tokens** | Access token solo en memoria; refresh token en `sessionStorage` (muere con la pestaña). Ver [security.md](security.md#sesiones-access-token--refresh-token). | Refresh token en Keychain/Keystore (`expo-secure-store`); en la web exportada, `sessionStorage`. |
| **Renovación** | 30 s antes de vencer y tras un 401, con una sola renovación en vuelo. | Igual. |
| **Logout** | Revoca la sesión en el servidor, borra la caché de datos y cierra las demás pestañas (`BroadcastChannel`). | Revoca en el servidor y borra el almacenamiento seguro. |
| **Inactividad** | Aviso a los 25 min, cierre a los 30. | Expira con el refresh token (24 h sin uso). |
| **CSP** | `<meta>` inyectada en el build: `script-src 'self'`, `connect-src` solo la API, `object-src 'none'`, `base-uri 'self'`. Con Docker, además como cabecera HTTP desde nginx. | `scripts/harden-web.mjs` la inserta en el export web (`style-src 'unsafe-inline'` porque react-native-web inyecta estilos). |
| **Clickjacking** | Por defecto la app se niega a mostrarse dentro de un iframe (GitHub Pages no permite `X-Frame-Options`); con Docker, nginx además envía `X-Frame-Options: DENY` y `frame-ancestors 'none'`. La demo pública lo permite (`VITE_ALLOW_EMBED=true`) para verse en simuladores de teléfono y portafolios: la sesión no es ambiental (sin cookies, token en cabecera, `sessionStorage` aislado por el navegador para el iframe), así que un sitio que la enmarque no hereda una sesión que secuestrar. | Igual en web (`EXPO_PUBLIC_ALLOW_EMBED`). |
| **Contenido del modelo de IA** | `SafeMarkdown`: sin HTML crudo, sin imágenes (evitan exfiltrar datos por URL), solo enlaces `http(s)`/`mailto`, abiertos con `rel="noopener noreferrer nofollow"`. | Texto plano. |
| **Enlaces externos** | `ExternalLink` con `noopener noreferrer`. | `Linking.openURL` solo con URLs propias. |
| **Formularios** | `maxLength`, `autocomplete` correcto, medidor de fuerza de contraseña. | `secureTextEntry`, `autoComplete`. |
| **Peticiones** | `credentials: 'omit'` (sin cookies, sin CSRF), `referrerPolicy: no-referrer`, tiempo límite con `AbortController`. | Tiempo límite con `AbortController`. |

## Accesibilidad

- Enlace «Saltar al contenido», `main` enfocable, landmarks (`nav`, `main`, `aside`).
- Modales con `<dialog>` nativo (foco atrapado y `Esc`).
- Pestañas con `role="tablist"`, `aria-selected`, flechas izquierda/derecha; paginación con `aria-current="page"`; filtros con `aria-pressed`.
- El gráfico de ventas es `role="img"` con el resumen completo en `aria-label`.
- En la app: `accessibilityRole`, `accessibilityState` y `accessibilityLabel` en botones, selectores y paginación.
- Contraste WCAG 2.2 AA verificado con axe-core en 13 pantallas (0 violaciones): botones principales en `#7c3aed`, bordes de campos en `#76688c`, enlaces subrayados dentro de textos, objetivos de 24 px y selector de etapa como alternativa al arrastre del pipeline. Ver [compliance/accessibility.md](compliance/accessibility.md).

## Privacidad y documentos legales

- **Sin cookies, analítica ni SDK de terceros.** Todo lo que se guarda en el navegador está declarado en `src/lib/storage.ts`, que alimenta el aviso de almacenamiento, el panel de Ajustes > Privacidad y la política de cookies.
- **Documentos legales** en Markdown por idioma (`src/legal/{es,en}/`), públicos en `/legal/:doc`, con los datos del responsable desde `lib/author.ts`. Su versión (`src/legal/version.ts`) debe coincidir con la del backend; una prueba de Go lo verifica.
- **Consentimiento**: casillas sin marcar en el registro; `Gates` pide aceptar una versión nueva (o activar MFA si la empresa lo exige) antes de mostrar la aplicación, con la opción de cerrar sesión.
- Detalle en [compliance/legal-privacy-audit.md](compliance/legal-privacy-audit.md).

## Skills usados

Instalados desde [skills.sh](https://skills.sh) en `.claude/skills/` (ver [skills.md](skills.md)):

| Skill | Para qué se usó aquí |
| --- | --- |
| `frontend-design` | Dirección visual: tema claro para pymes, jerarquía tipográfica, evitar la estética genérica de plantilla. |
| `vercel-react-best-practices` | Carga diferida con precarga, consultas en paralelo, `useDeferredValue`, evitar estados derivados en efectos. |
| `web-design-guidelines` | Revisión de foco visible, estados vacíos, textos de botones, `autocomplete`, contraste y movimiento reducido. |
| `webapp-testing` | Recorridos con Playwright y capturas en escritorio y móvil, en español e inglés. |
| `security-review` y `golang-security` | Revisión de la sesión (rotación y reutilización de refresh tokens), IP real tras proxy, CSP y anti-clickjacking. |
| `orbita-pre-merge` | Lista de verificación final: lint, i18n, pruebas, seguridad y documentación. |

## Comandos

```bash
npm install                         # una vez, en la raíz (npm workspaces)
npm run api:generate                # tipos desde docs/openapi.yaml
cd frontend && npm run dev          # http://localhost:5173
cd frontend && npm run lint         # eslint + verificación de traducciones
cd mobile && npm start              # Expo Go en el teléfono
cd mobile && npm run lint           # expo lint + verificación de traducciones
cd mobile && npm run export:web     # export estático con CSP
```
