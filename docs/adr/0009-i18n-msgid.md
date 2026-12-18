# 0009. Internacionalización con el texto español como clave

**Estado:** aceptada

## Contexto

La plataforma debe mostrarse en inglés o español según el idioma del navegador o del teléfono, con opción de cambiarlo. Ya existían unos 460 textos en la web y 175 en la app, escritos en español.

## Decisión

- Patrón *msgid* (como gettext): `t('Nuevo contacto')`. El texto español es la clave y `i18n/en.ts` tiene la traducción.
- Implementación propia de ~60 líneas, sin dependencias: `t()`, `tn()` para plurales simples, variables `{nombre}`.
- Un script (`npm run i18n:check`) extrae los `t('…')` y falla si falta una traducción; corre en `lint` y en CI.
- La API traduce sus mensajes según `Accept-Language` en un único punto (`httpx.Error`), y una prueba recorre el código Go con `go/ast` para exigir traducción de cada mensaje literal.
- Fechas y números con `Intl` según el idioma; la moneda la define la empresa.

## Alternativas

- **i18next / react-intl con claves (`contacts.new`):** más funciones (ICU, plurales complejos, carga perezosa), pero obliga a inventar claves, a leer el código con indirección y agrega dependencias. Con dos idiomas no compensa.
- **Claves en inglés:** el equipo y el producto trabajan en español; el código se leería peor.

## Consecuencias

- Cambiar un texto en español cambia su clave: hay que actualizar `en.ts`. El chequeo lo detecta (traducción faltante y aviso de traducción sin uso).
- Plurales solo para español e inglés (singular/plural). Un tercer idioma con reglas más complejas justificaría migrar a ICU.
- Los datos del negocio no se traducen; las etapas por defecto del pipeline sí, porque las crea el sistema.
