# Roadmap

Lo que existe hoy es un núcleo comercial completo. Lo siguiente está ordenado por valor para una pyme colombiana que lo pague.

## Próximo

- **Facturación electrónica DIAN** a través de un proveedor tecnológico autorizado (integración por API, CUFE y representación gráfica). Es requisito legal para vender en Colombia y el principal diferenciador comercial.
- **Compras y proveedores:** órdenes de compra que al recibirse suman stock y registran costo.
- **Envío de cotizaciones y facturas por correo** con PDF adjunto y enlace público firmado para aceptar la cotización.
- **Seguridad de sesión:** cookie `HttpOnly`, refresh tokens con revocación, MFA para administradores ([security.md](security.md#limitaciones-conocidas-y-hoja-de-ruta)).

## Después

- Multi-bodega y traslados entre bodegas.
- Listas de precios por cliente y descuentos por volumen.
- Notas crédito y devoluciones.
- Importación de clientes y productos desde Excel/CSV.
- Etapas del pipeline configurables por empresa.
- Herramientas de escritura en el asistente con confirmación explícita del usuario ("crea una cotización para…").
- Row-Level Security en PostgreSQL como defensa en profundidad.

## Para vender como SaaS

- Planes y facturación recurrente (Wompi, Mercado Pago o Stripe).
- Panel de administración de tenants y límites por plan.
- Subdominio por empresa y marca blanca.
- Exportación completa de datos de la empresa (portabilidad).
