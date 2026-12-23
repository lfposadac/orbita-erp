# Auditoría legal, de privacidad y de accesibilidad

Fecha: 19 de diciembre de 2026. Alcance: web, app móvil, API, repositorio y demo pública. Normas consultadas: Ley 1581 de 2012 y Decreto 1074 de 2015 (datos personales), Ley 1480 de 2011 modificada por la Ley 2439 de 2024 y la sentencia C-192 de 2026 (consumidor), RGPD y WCAG 2.2.

> Esta auditoría es técnica y no reemplaza la revisión de un abogado. Los documentos legales están redactados para la situación actual (sin cobros, demo pública) y deben revisarse antes de vender el servicio.

## Resumen

| Tema | Hallazgo | Acción |
| --- | --- | --- |
| Política de privacidad | No existía | **Agregada** (es/en) con el contenido mínimo del art. 2.2.2.25.3.1 del Decreto 1074 |
| Términos y condiciones | No existían | **Agregados** (es/en) |
| Política de reembolsos | No existía; tampoco hay cobros | **Agregada**: declara que hoy no se cobra y fija compromisos para el futuro (retracto, reversión, cancelación fácil) |
| Política de cookies | No existía | **Agregada**: Órbita no usa cookies; lista cada clave guardada en el navegador o el teléfono |
| Banner de cookies | No existía | **Aviso informativo, no de consentimiento** (ver abajo) |
| Consentimiento en formularios | El registro no pedía autorización de datos | **Agregado**: dos casillas sin marcar, guardadas con versión, fecha, IP y navegador; re-aceptación si cambia la versión |
| Recolección innecesaria | La bitácora inmutable guardaba nombres de contactos y correos de usuarios | **Quitado**: ahora guarda identificadores |
| SDK de terceros | Ninguno con rastreo | Sin cambios; ver inventario |
| Patrones oscuros | Ninguno grave; riesgo potencial en un banner de cookies | Evitado por diseño; ver lista |
| Cobros ocultos | No hay cobros | Declarado en términos y reembolsos |
| Reseñas falsas | No hay reseñas ni testimonios | Ninguna acción |
| Afirmaciones sin respaldo | «Sesión segura»; proveedores de IA presentados como probados; facturas sin aclarar que no son DIAN | **Corregidas** |
| Texto alternativo | Faltaba el QR (nuevo) | **Agregado** |
| Colores | 4 contrastes por debajo de AA | **Corregidos** |
| Navegación con teclado | El pipeline dependía del arrastre | **Corregido** |
| Datos de negocio | Datos de demo ficticios | Verificado |

## Por qué el aviso no pide «Aceptar cookies»

Órbita solo guarda la sesión y el idioma, que son estrictamente necesarios. Ni la normativa europea ni la colombiana exigen consentimiento para eso, y un botón «Aceptar cookies» pediría permiso para algo que no ocurre, lo que en sí es engañoso. Por eso el aviso:

- informa qué se guarda y enlaza la política;
- no bloquea la pantalla y se cierra con un clic;
- no vuelve a aparecer.

El registro `frontend/src/lib/storage.ts` está preparado para el día en que se agregue algo opcional: el aviso pasaría a pedir permiso con **Aceptar** y **Rechazar** igual de visibles, todo apagado por defecto, y el panel de Ajustes > Privacidad permitiría cambiar la decisión.

## Inventario de SDK y servicios de terceros

| Componente | Dónde | ¿Envía datos a terceros? | Veredicto |
| --- | --- | --- | --- |
| React, React Router, TanStack Query | Web y app | No | Conservar |
| react-markdown, remark-gfm | Web | No. En el asistente se bloquean imágenes externas | Conservar |
| @fontsource (Bricolage Grotesque, Geist) | Web | No: fuentes empaquetadas, sin Google Fonts | Conservar |
| Expo (router, constants, linking, localization, secure-store, status-bar) | App | No en tiempo de ejecución. La telemetría de la CLI de Expo solo corre en la máquina de desarrollo; se puede apagar con `EXPO_NO_TELEMETRY=1` | Conservar |
| react-native-svg, safe-area-context, screens, react-native-web | App | No | Conservar |
| pgx, chi, golang-jwt, x/crypto, rsc.io/qr | API | No | Conservar |
| GitHub Pages | Hospedaje web | IP del visitante en sus registros | Declarado en la política |
| Render | API y base | Todos los datos del servicio | Declarado en la política |
| Proveedor de IA | Opcional, lo elige cada empresa | Preguntas y datos de negocio | Declarado; apagado en la demo |

Verificado en el build: el JavaScript y el CSS publicados no contienen dominios de analítica, publicidad ni redes sociales. Los únicos dominios externos son enlaces que el usuario abre (GitHub, LinkedIn) y un texto de ejemplo de configuración.

## Patrones oscuros revisados

| Patrón | Estado |
| --- | --- |
| Casillas premarcadas | No hay: las del registro y las de re-aceptación empiezan sin marcar |
| Consentimiento agrupado | Separado: términos por un lado, autorización de datos por otro |
| Avergonzar al que rechaza | La alternativa a aceptar dice «No acepto, cerrar sesión», sin culpas |
| Banner que obliga a aceptar | No hay banner de consentimiento; el aviso informativo no bloquea |
| Cancelar más difícil que suscribirse | No hay suscripciones; compromiso escrito de cancelar desde la app |
| Costos que aparecen al final | No hay cobros; compromiso de precio total con impuestos antes de pagar |
| Urgencia falsa, contadores, escasez | No hay |
| Eliminar la cuenta escondido o imposible | Ajustes > Privacidad, con confirmación proporcional al daño (nombre de la empresa y contraseña) |
| Marketing por defecto | No se envía publicidad ni se pide permiso para hacerlo |

## Datos de negocio

- La demo usa una empresa ficticia («Andina Tech Supply»), personas ficticias y correos de dominios reservados (`orbita.dev` para usuarios de prueba, `ejemplo.com` para contactos). Se borra y recrea en cada arranque.
- Las cifras del tablero salen de esos datos; no se presentan como métricas reales de clientes.
- No hay logos de clientes, testimonios, número de usuarios ni premios.
- Las facturas son documentos comerciales internos: ahora se aclara en el README y en los términos que **no es facturación electrónica DIAN**.
- Revisado al agregar la facturación electrónica (diciembre de 2026): la cláusula de los términos sigue siendo cierta, porque Órbita prepara número, CUFE, XML y QR pero no está autorizada por la DIAN ni transmite sin un proveedor tecnológico. Se mantiene sin cambiar la versión de los términos. **Al conectar un proveedor** hay que reescribirla (qué hace Órbita, qué hace el proveedor, conservación de facturas) y subir la versión, lo que pide aceptarlos de nuevo.

## Pendientes del responsable

| Pendiente | Por qué | Dónde |
| --- | --- | --- |
| Publicar **teléfono y dirección** del responsable | Los exige el art. 2.2.2.25.3.1 del Decreto 1074 de 2015. Se dejó «Pendiente de publicación» porque se pidió publicar solo correo y LinkedIn | `frontend/src/lib/author.ts`, campo `legal` |
| Revisión por un abogado antes de cobrar | Precios, facturación, responsabilidad y contrato de transmisión de datos con cada empresa cliente | `frontend/src/legal/` |
| Registro Nacional de Bases de Datos | Obligatorio para sociedades y entidades con activos totales superiores a 100.000 UVT; revisar si aplica al operar comercialmente | SIC |
| Acuerdos de tratamiento de datos con Render y GitHub | Transmisión internacional (Ley 1581, arts. 25 y 26) | [policies/suppliers.md](policies/suppliers.md) |
| Licencia del código | El repositorio no tiene archivo LICENSE: por defecto, todos los derechos reservados. Los términos lo dicen; decide si quieres publicar una licencia | Raíz del repositorio |

Accesibilidad en detalle: [accessibility.md](accessibility.md). Datos personales en detalle: [data-inventory.md](data-inventory.md).
