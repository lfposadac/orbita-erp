# Roadmap

Lo que existe hoy es un núcleo comercial completo. Lo siguiente está ordenado por valor para una pyme colombiana que lo pague.

## Próximo

- **Facturación electrónica DIAN, segunda parte.** Lo de Órbita ya está (resoluciones, CUFE, XML UBL 2.1, QR y representación gráfica; [guía](einvoicing.md)). Falta conectar un proveedor tecnológico autorizado, mover la transmisión a una cola, la nota crédito electrónica (la comercial ya existe) y la nota débito, envío al adquirente (`AttachedDocument`) y eventos RADIAN. Es requisito legal para vender en Colombia y el principal diferenciador comercial.
- **Envío de cotizaciones y facturas por correo** con PDF adjunto y enlace público firmado para aceptar la cotización.
- **Seguridad de sesión:** ya hay access token corto y refresh token rotativo con revocación ([ADR 0008](adr/0008-access-y-refresh-tokens.md)) y verificación en dos pasos, que la empresa puede exigir a dueños y administradores ([ADR 0010](adr/0010-mfa-totp.md)). Falta: refresh token en cookie `HttpOnly` cuando web y API compartan dominio, y llaves de acceso (WebAuthn/passkeys) como segundo factor.
- **Escalar más allá de 500 personas:** límites compartidos en Redis y réplica de lectura para reportes ([scaling.md](scaling.md#pendientes-para-escalar-más)).

## Después

- Multi-bodega y traslados entre bodegas.
- Listas de precios por cliente y descuentos por volumen.
- Devoluciones a proveedores (las notas crédito a clientes, con devolución al inventario, ya existen).
- Cuentas por pagar: facturas de proveedor y pagos sobre las órdenes de compra.
- Importación de clientes y productos desde Excel/CSV.
- Etapas del pipeline configurables por empresa.
- Herramientas de escritura en el asistente con confirmación explícita del usuario ("crea una cotización para…").
- Row-Level Security en PostgreSQL como defensa en profundidad.

## Para vender como SaaS

La exportación completa de los datos de la empresa (portabilidad) ya existe: `GET /api/tenant/export`.


- Planes y facturación recurrente (Wompi, Mercado Pago o Stripe).
- Panel de administración de tenants y límites por plan.
- Subdominio por empresa y marca blanca.
