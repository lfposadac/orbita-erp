# 0014. Facturación electrónica DIAN: Órbita genera y un proveedor autorizado firma y transmite

**Estado:** aceptada

## Contexto

Vender en Colombia exige factura electrónica validada por la DIAN (anexo técnico 1.9, Resolución 000165 de 2023). Hay dos caminos: ser "software propio" (firmar con el certificado del emisor, pasar la habilitación como software y hablar directo con los servicios web de la DIAN) o trabajar con un proveedor tecnológico autorizado que firma y transmite por API. Órbita no tiene certificado, habilitación ni un proveedor elegido, y una pyme casi siempre llega con un proveedor ya contratado.

## Decisión

- **Órbita hace lo que no depende de nadie más:** datos fiscales del emisor, resoluciones de numeración, número consecutivo, CUFE, XML UBL 2.1 sin firmar, QR y representación gráfica. Todo vive en el módulo `einvoicing`, sin depender de `sales` (lee las facturas por SQL).
- **El proveedor es una interfaz** (`einvoicing.Provider`) elegida con `EINVOICE_PROVIDER`. Por defecto `none`: genera y no transmite. Agregar uno es implementar `Send` y registrarlo ([guía](../einvoicing.md#conectar-un-proveedor)).
- **Número y CUFE una sola vez.** Se asignan en una transacción que bloquea la resolución activa y se guardan con el XML en `einvoices`. Emitir de nuevo devuelve lo mismo; reenviar usa el mismo XML. Un error revierte la transacción y el número no se pierde.
- **La clave técnica va cifrada** con AES-256-GCM (`secretbox`, la clave de los secretos MFA) y la empresa como dato asociado. Nunca sale por la API ni en la exportación.
- **Una factura electrónica no se anula** en Órbita; se corregirá con una nota crédito.
- **El QR lleva la URL de consulta de la DIAN**, porque lo que la DIAN pide al adquirente es escanearlo para llegar a la validación.
- **Hora de Colombia fija** (UTC-5) para el CUFE: Colombia no tiene horario de verano y así no se depende de la base de zonas horarias de la imagen.
- **Importes como texto** desde `numeric(14,2)` y sumas en centavos enteros: el CUFE se calcula sobre el texto exacto, y un `float64` mal redondeado lo cambiaría.

## Alternativas

- **Software propio:** control total, pero exige certificado digital, firma XAdES, habilitación del software y responder por la disponibilidad ante la DIAN. Demasiado para una pyme y para el alcance actual.
- **Integrar ya un proveedor concreto:** ataría el producto a un contrato y a credenciales que no existen. La interfaz permite hacerlo después sin tocar la numeración ni el CUFE.
- **Generar el XML en el proveedor:** algunos aceptan JSON y arman el XML. Aun así Órbita necesita el número y el CUFE propios para la representación gráfica y para que un reintento no duplique; el XML queda como respaldo y para proveedores que lo reciben.

## Consecuencias

- Sin proveedor, las facturas electrónicas no tienen validez fiscal; la pantalla y el ambiente de pruebas lo dicen, y los términos del servicio siguen aclarando que Órbita no es un sistema autorizado por la DIAN.
- El CUFE está probado contra el ejemplo del anexo; un cambio de formato lo rompe en `go test`.
- Cambiar `DATA_ENCRYPTION_KEY` vuelve ilegibles las claves técnicas (igual que los secretos MFA): la emisión responde `409` y pide registrar de nuevo la resolución.
- Quedan por hacer: notas crédito y débito, conexión con un proveedor real (y moverla a una cola), envío al adquirente, eventos RADIAN, otros impuestos y tipos de documento. Ver [límites](../einvoicing.md#límites-conocidos).
