# 0011. Privacidad por diseño y documentos legales versionados

**Estado:** aceptada

## Contexto

Órbita trata datos personales en Colombia (Ley 1581 de 2012, Decreto 1074 de 2015) y puede tener visitantes europeos (RGPD). Se pidió política de privacidad, términos, reembolsos, cookies, banner de consentimiento y eliminar patrones oscuros.

## Decisión

- **Sin cookies ni rastreadores.** Solo almacenamiento estrictamente necesario (sesión e idioma), declarado en un único registro (`frontend/src/lib/storage.ts`). Por eso el aviso es **informativo** y no pide «aceptar cookies»: pedir permiso para algo que no ocurre es engañoso. Si algún día hay algo opcional, el mismo registro activa un consentimiento con «Aceptar» y «Rechazar» igual de visibles y todo apagado por defecto.
- **Documentos como Markdown versionado por idioma** (`frontend/src/legal/{es,en}/`), con los datos del responsable desde `lib/author.ts`. La versión vive en el backend (`platform/legal`) y en el frontend, y una prueba de Go verifica que coincidan.
- **Consentimiento expreso**: casillas sin marcar en el registro, una para términos y otra para la autorización de datos. La API rechaza el registro sin ambas y guarda versión, fecha, IP y navegador. Si la versión cambia, `/me` lo indica y la app bloquea con la opción de aceptar o cerrar sesión.
- **Derechos en autoservicio**: exportar mis datos, exportar la empresa, eliminar usuario y eliminar la empresa, sin pedir permiso a nadie.
- **Minimización**: la bitácora guarda identificadores, no nombres ni correos, porque es inmutable y no se podría suprimir lo que guarde.
- **Retención automática** de la bitácora y de las sesiones.

## Consecuencias

- La dirección y el teléfono del responsable, exigidos por el Decreto 1074, quedan como «Pendiente de publicación» hasta completarlos en `lib/author.ts`.
- La app móvil abre los documentos en el navegador: una sola fuente de verdad.
