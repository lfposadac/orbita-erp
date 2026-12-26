# Facturación electrónica DIAN

Órbita prepara la factura electrónica de venta según el anexo técnico 1.9 de la DIAN (Resolución 000165 de 2023). La firma digital y la transmisión las hace un **proveedor tecnológico autorizado**: hasta conectar uno, las facturas quedan generadas, con número, CUFE, XML y QR, pero **sin validez fiscal**. La decisión y sus razones están en el [ADR 0014](adr/0014-facturacion-electronica-dian.md).

## Qué hace Órbita y qué hace el proveedor

| Paso | Quién | Dónde |
| --- | --- | --- |
| Datos fiscales del emisor (NIT y DV, responsabilidades del RUT, dirección con códigos DANE) | Órbita | Ajustes → Facturación electrónica · `PUT /api/einvoicing/profile` |
| Resoluciones de numeración con su clave técnica (cifrada) y alertas de agotamiento y vencimiento | Órbita | `POST /api/einvoicing/resolutions` |
| Número consecutivo sin huecos ni repetidos | Órbita | Bloqueo de la resolución en la emisión |
| CUFE (SHA-384) | Órbita | `einvoicing.Cufe`, probado con el ejemplo del anexo |
| XML UBL 2.1 con `DianExtensions` | Órbita | `einvoicing.BuildXML` · `GET /api/documents/{id}/einvoice/xml` |
| Código QR y representación gráfica (impresión o PDF) | Órbita | Detalle de la factura |
| Firma XAdES-EPES con el certificado digital del emisor | Proveedor | — |
| `SoftwareProvider` y `SoftwareSecurityCode` del XML | Proveedor | Los completa con su software habilitado |
| Transmisión a la DIAN, validación y respuesta | Proveedor | Interfaz `einvoicing.Provider` |
| Entrega al adquirente (`AttachedDocument`) y eventos RADIAN | Proveedor | Fuera de Órbita por ahora |

## Configurar una empresa

1. **Habilitación ante la DIAN.** La empresa se registra como facturador electrónico en el portal de la DIAN, elige su proveedor tecnológico y supera el set de pruebas. Órbita no hace este trámite.
2. **Datos fiscales.** En Ajustes → Facturación electrónica (dueño o administrador): NIT sin DV (Órbita calcula y verifica el dígito), razón social, tipo de persona, responsabilidades de la casilla 53 del RUT (`O-13;O-15`, o `R-99-PN` si no tiene), tributo (`01` IVA o `ZZ`), dirección, municipio y departamento con sus códigos DANE y correo de facturación.
3. **Ambiente.** Empieza en **pruebas**; pasa a **producción** solo cuando la DIAN te habilite. El ambiente cambia el CUFE, el `ProfileExecutionID` y la URL del QR.
4. **Resolución de numeración.** Registra la que te dio la DIAN: número, prefijo (hasta 4 caracteres), rango, vigencia y **clave técnica**. La clave se guarda cifrada y no se vuelve a mostrar. Si vienes de otro sistema, indica el siguiente número para no repetir los ya usados. Solo hay una resolución activa: registrar una nueva desactiva la anterior.
5. **Emitir.** En el detalle de una factura, **Emitir factura electrónica**. Puede hacerlo cualquier rol con escritura (ventas incluido); configurar es solo de dueños y administradores.

La demo trae todo esto configurado en **pruebas** con la resolución y la clave técnica públicas del set de habilitación de la DIAN (`SETP990000000` a `SETP995000000`).

## Reglas

- **Una sola vez.** El número y el CUFE se fijan al emitir. Emitir de nuevo devuelve la misma factura electrónica, y reenviarla al proveedor (`POST /api/documents/{id}/einvoice/send`) usa el mismo XML: un reintento nunca crea otro documento ante la DIAN.
- **Sin huecos.** La resolución activa se bloquea (`FOR UPDATE`) mientras se asigna el número; si algo falla (por ejemplo, el NIT del cliente tiene el dígito errado), la transacción se revierte y el número no se pierde. `TestEInvoiceConcurrentEmissionsGetDistinctNumbers` lo prueba con emisiones simultáneas.
- **No se anula.** Una factura que ya tiene factura electrónica no se puede anular en Órbita (`409`): ante la DIAN se corrige con una nota crédito.
- **Resolución vigente.** No se emite con una resolución agotada, vencida o que todavía no rige. Ajustes avisa cuando quedan menos del 10 % o menos de 100 números, o cuando vence en 30 días o menos.
- **Adquirente.** Se toma del documento del contacto: `900123456-7` es un NIT y se verifica el dígito; un número sin guion es NIT si el contacto es empresa y cédula (13) si es persona; vacío es consumidor final (`222222222222`).

## CUFE

```
CUFE = SHA-384(NumFac + FecFac + HorFac + ValFac + "01" + ValIva + "04" + ValInc + "03" + ValIca
               + ValTot + NitOFE + NumAdq + ClTec + TipoAmbiente)
```

Fecha `AAAA-MM-DD`, hora `HH:MM:SS-05:00` (hora de Colombia, fija, sin depender de la base de zonas horarias del sistema), valores con punto y dos decimales, `TipoAmbiente` 1 en producción y 2 en pruebas. Con los datos del ejemplo del anexo (factura `323200000129` del 2019-01-16 a las 10:53:10) el resultado es `8bb918b1…5bd9b4`; `TestCufeMatchesDianExample` lo verifica en cada `go test`.

## Código QR

Contiene la URL de consulta del documento en la DIAN: `https://catalogo-vpfe.dian.gov.co/document/searchqr?documentkey=<CUFE>` en producción y `catalogo-vpfe-hab` en pruebas. Al escanearlo se llega directo a la validación, que es lo que la DIAN pide verificar. La misma URL va en `sts:QRCode` del XML. Si un proveedor exige el formato largo (NumFac, FecFac, NitFac…), se cambia en `QRURL` y en `BuildXML`.

## XML

`BuildXML` genera el XML UBL 2.1 sin firmar: `DianExtensions` (resolución, país, autorizador DIAN y QR), un segundo `UBLExtension` reservado para la firma, encabezado (`CustomizationID` 10, `ProfileExecutionID`, número, CUFE como `UUID`, fecha y hora), emisor y adquirente con `PartyTaxScheme` y `PartyLegalEntity`, forma de pago (contado o crédito con vencimiento), IVA agrupado por tarifa, totales y líneas con descuento como `AllowanceCharge`. Los importes vienen de PostgreSQL como texto y se suman en centavos enteros, sin `float64`.

## Conectar un proveedor

1. Implementa `einvoicing.Provider` en un archivo propio del paquete (`Name` y `Send`). `Send` recibe número, CUFE, ambiente y XML; devuelve `sent`, `accepted` o `rejected` con la referencia del proveedor y su mensaje. Debe ser idempotente por número y CUFE.
2. Regístralo en `einvoicing.NewProvider` y agrega su nombre a `config.EInvoiceProviders`.
3. Sus credenciales van en variables de entorno propias (`EINVOICE_<PROVEEDOR>_…`), documentadas aquí y en [deployment.md](deployment.md). Nunca en la base de datos sin cifrar.
4. Agrega una prueba de integración como `TestEInvoiceIsTransmittedThroughTheProvider`, que usa un proveedor falso con `testify/mock`.
5. Hoy la transmisión ocurre dentro de la petición de emitir. Con un proveedor real conviene moverla a una cola (ver [escalabilidad](scaling.md)).

Mientras `EINVOICE_PROVIDER=none` (por defecto), nada sale del servidor y la pantalla lo dice.

## Antes de facturar en producción

- [ ] Habilitación en la DIAN superada con el proveedor elegido, y proveedor conectado.
- [ ] Datos fiscales revisados contra el RUT vigente, ambiente en **producción** y resolución de producción registrada.
- [ ] Contactos con NIT o cédula correctos; los NIT con su dígito de verificación.
- [ ] `DATA_ENCRYPTION_KEY` respaldada: si cambia, las claves técnicas guardadas ya no se pueden leer y hay que registrar de nuevo la resolución.
- [ ] Términos del servicio actualizados (hoy dicen, con razón, que Órbita no es un sistema de facturación electrónica autorizado) y revisión legal.
- [ ] Plan de conservación: las facturas electrónicas se guardan el tiempo que exija la ley tributaria (confírmalo con tu contador). Eliminar la empresa en Órbita las borra; exporta antes (`GET /api/tenant/export`).

## Límites conocidos

- La nota crédito comercial existe (`POST /documents/{id}/credit-notes`), pero todavía no se genera como nota crédito electrónica (`CreditNote` UBL 2.1 con su CUDE). Tampoco hay notas débito, documento soporte, documento equivalente POS ni eventos RADIAN.
- Todo impuesto de línea se trata como IVA; no hay INC, ICA ni retenciones.
- Unidad de medida fija (`94`, unidad) y medio de pago simplificado (contado en efectivo o crédito).
- El tipo de documento del adquirente se deduce del contacto (NIT o cédula); no hay cédula de extranjería, pasaporte ni NIT de otro país.
- Sin envío por correo al adquirente ni contingencia.
- La representación gráfica muestra los datos fiscales actuales del emisor; el XML guarda los del momento de la emisión.
