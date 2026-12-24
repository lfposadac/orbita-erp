# Accesibilidad (WCAG 2.2 AA)

Revisión del 19 de diciembre de 2026 de la web (React) y la app (Expo).

## Método

1. **Automático**: axe-core 4 (reglas WCAG 2.0, 2.1 y 2.2 A y AA) sobre 13 pantallas con datos reales de la demo: inicio de sesión, registro, documentos legales, tablero, las cinco pestañas de Ajustes, pipeline, contactos y ventas; además el código QR de MFA y el segundo paso del login.
2. **Contraste calculado** para cada par de colores del sistema de diseño (fórmula de luminancia relativa de WCAG).
3. **Flujos con teclado**: registro con casillas, activación de MFA, inicio de sesión con código de recuperación, exportación y eliminación de la empresa, y cambio de etapa en el pipeline sin arrastrar.

## Resultado

| Antes | Después |
| --- | --- |
| 3 a 4 tipos de violación por pantalla | **0 violaciones en las 13 pantallas** |

### Hallazgos corregidos

| Criterio | Hallazgo | Corrección |
| --- | --- | --- |
| 1.4.3 Contraste (texto) | Texto blanco sobre el violeta de los botones principales: 4,23:1 | Fondo `#7c3aed`: 5,7:1 (7,1:1 al pasar el mouse). Igual en el selector de idioma, la paginación, los mensajes del usuario en el asistente y el avatar de la app |
| 1.4.3 Contraste (texto) | Enlace «Saltar al contenido» blanco sobre rosado: 3,53:1 | Fondo `#be185d`: 6,04:1 |
| 1.4.3 Contraste (texto) | Texto de ejemplo en campos: 3,69:1 | `#8a80a0`: 5,35:1 |
| 1.4.11 Contraste de elementos no textuales | Borde de los campos: 1,24:1, casi invisible | `#76688c`: 3,69:1 sobre la superficie (web y app) |
| 1.4.1 Uso del color | Enlaces dentro de un texto se distinguían solo por el color | Subrayados dentro de párrafos, listas y avisos |
| 2.5.3 Etiqueta en el nombre | El logo del menú tenía un nombre accesible que no incluía el nombre visible de la empresa | El nombre accesible empieza por el texto visible y agrega «ir al inicio» oculto visualmente |
| 2.5.8 Tamaño del objetivo | Enlaces legales, títulos y contactos de las tarjetas del pipeline de menos de 24 px | Alto mínimo de 24 px |
| 2.1.1 Teclado y 2.5.7 Movimientos de arrastre | Cambiar la etapa de un negocio solo se podía arrastrando | Selector de etapa en cada tarjeta; se quitó `aria-grabbed`, que está obsoleto |

### Ya cumplía

- Enlace para saltar al contenido, encabezados jerárquicos, `lang` del documento según el idioma elegido.
- Foco visible en todos los controles, con anillo rosado de 5,6:1.
- Diálogos con `<dialog>` nativo (foco atrapado y cierre con Esc).
- Pestañas con roles ARIA y flechas del teclado; paginación con estado accesible.
- `prefers-reduced-motion` desactiva animaciones.
- Gráficos con descripción textual.

### Nuevas pantallas, accesibles desde el inicio

- Código QR con texto alternativo, y la clave también como texto para quien no puede escanear.
- Campo de código con `autocomplete="one-time-code"` e `inputmode="numeric"`.
- Casillas de consentimiento con etiqueta completa y enlaces subrayados; en la app, rol `checkbox` con estado.
- Tablas de los documentos legales desplazables con teclado (región con nombre y `tabindex`).
- El aviso de almacenamiento no bloquea la pantalla ni roba el foco.

## Tema claro (diciembre de 2026)

La web pasó a un tema claro. Los pares de color se recalcularon y ahora los verifica una prueba (`frontend/src/contrast.test.ts`): texto principal 17:1, texto secundario 6,4:1 sobre blanco, blanco sobre el violeta de la acción principal 7,1:1, estados de documentos ≥4,5:1 sobre su fondo, borde de campos 3,6:1 y anillo de foco rosado 4,6:1.

## Pendiente

- Prueba manual con lectores de pantalla (NVDA, VoiceOver y TalkBack); las herramientas automáticas detectan alrededor de un tercio de los problemas.
- Tema claro en la app (la web ya lo tiene) y modo de alto contraste.
- Revisión con zoom al 400 % en todas las pantallas (WCAG 1.4.10).
