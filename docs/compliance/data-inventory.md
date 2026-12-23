# Inventario de datos personales

Registro de actividades de tratamiento (RGPD art. 30; base para el Registro Nacional de Bases de Datos de la SIC cuando aplique). Fuente de verdad del esquema: `backend/internal/platform/database/migrations/`.

## Órbita como responsable: cuentas de usuario

| Dato | Tabla / lugar | Finalidad | Base | Retención | Protección |
| --- | --- | --- | --- | --- | --- |
| Nombre, correo, rol | `users` | Cuenta e identificación ante el equipo | Autorización y contrato | Mientras exista la cuenta | Aislamiento por empresa |
| Nombre de la empresa | `tenants` | Cuenta | Contrato | Ídem | Ídem |
| Contraseña | `users.password_hash` | Autenticación | Contrato | Ídem | bcrypt costo 12; nunca en claro ni en exportaciones |
| Secreto TOTP | `users.mfa_secret` | Segundo factor | Contrato | Hasta desactivar MFA | AES-256-GCM con clave aparte y el id del usuario como dato asociado |
| Códigos de recuperación | `mfa_recovery_codes` | Recuperar acceso | Contrato | Hasta desactivar MFA o regenerar | SHA-256; un solo uso |
| Sesiones | `refresh_tokens` | Mantener la sesión | Contrato | 1 día después de vencer | Solo hash SHA-256 |
| IP, navegador, fecha y resultado de accesos y acciones | `audit_log` (`ip`, `user_agent`) | Seguridad y auditoría | Interés legítimo / deber de seguridad | 730 días (configurable) | Solo inserción; visible a dueños y administradores de la misma empresa |
| Uso del asistente de IA | Log de la API (`ai chat`, `ai tool`) | Costo, latencia y abuso | Interés legítimo | Lo que retenga el agregador de logs | Solo identificadores (empresa, usuario, petición), herramientas, duración y tokens; nunca la pregunta ni la respuesta |
| Consentimientos | `consents` | Prueba de la autorización | Obligación legal | Mientras exista la cuenta | Solo inserción por versión |
| Idioma | Navegador (`orbita.lang`) o teléfono | Preferencia | Necesario | Hasta que la persona lo borre | No sale del dispositivo |

**Datos que no se recolectan:** documento de identidad, teléfono, dirección, fecha de nacimiento, ubicación, datos sensibles, analítica de uso, huella del dispositivo.

## Demo pública: conteo de uso

| Dato | Tabla | Finalidad | Retención | Protección |
| --- | --- | --- | --- | --- |
| Aperturas de la demo, inicios de sesión y personas distintas por día | `demo_visits` | Saber si la demo se usa y cuántos la abren sin entrar | 365 días | Solo totales |
| Huella del visitante (HMAC-SHA256 de fecha + IP con clave del servidor) | `demo_visitors` | No contar dos veces a la misma persona el mismo día | Se borra al cambiar de día | Irreversible sin la clave; no guarda la IP |

Las aperturas las avisa la pantalla de inicio con `POST /api/demo/visit`, sin cookies ni almacenamiento en el navegador. Consulta pública de los totales: `GET /api/demo/stats` (solo con `DEMO_MODE`).

## Órbita como encargado: datos que registra cada empresa

| Dato | Tabla | Titulares | Observación |
| --- | --- | --- | --- |
| Nombre, correo, teléfono, documento, ciudad, dirección, notas, etiquetas | `contacts` | Clientes y contactos de la empresa | Todos opcionales salvo el nombre. La empresa debe tener la autorización de sus titulares |
| Negocios, actividades, documentos, pagos | `deals`, `activities`, `documents`, `document_lines`, `payments` | Los mismos | Datos comerciales vinculados al contacto |
| Órdenes de compra | `purchase_orders`, `purchase_order_lines` | Proveedores (contactos) | Datos comerciales vinculados al proveedor |
| Facturas electrónicas: XML con nombre, documento, dirección, ciudad, teléfono y correo del adquirente | `einvoices` | Clientes de la empresa | Se guardan para reenviarlas y por la obligación de conservar facturas; viajan al proveedor tecnológico cuando haya uno. Se borran solo al eliminar la empresa |
| Datos fiscales del emisor (NIT, dirección, teléfono, correo) | `einvoice_profiles` | La empresa; si es persona natural, su titular | Necesarios para facturar electrónicamente. Exportables con la empresa |

La bitácora no copia datos personales de los contactos: guarda el identificador, no el nombre ni el correo (minimización aplicada en esta auditoría).

## Flujos hacia terceros

| Destino | Qué | Cuándo |
| --- | --- | --- |
| Render (EE. UU.) | Todo lo anterior | Siempre (hospedaje) |
| GitHub Pages (EE. UU.) | IP y datos técnicos de la visita | Al cargar la web |
| Proveedor de IA elegido por la empresa | Pregunta y resultados de las herramientas de consulta | Solo si la empresa activa el asistente |
| Proveedor tecnológico de facturación electrónica y DIAN | XML de cada factura electrónica (emisor, adquirente, líneas, totales) | Solo si se configura un proveedor (`EINVOICE_PROVIDER`); hoy ninguno |

## Ejercicio de derechos

| Derecho | Cómo |
| --- | --- |
| Acceso y portabilidad | Ajustes > Privacidad > Descargar mis datos (`GET /api/me/export`); empresa completa: `GET /api/tenant/export` (dueño) |
| Rectificación | El administrador edita el usuario o el titular escribe al correo del responsable |
| Supresión | `DELETE /api/users/{id}` (administrador) o `DELETE /api/tenant` (dueño); respaldos en 30 días |
| Revocación | Por correo; implica cerrar la cuenta, porque los datos son necesarios para prestar el servicio |
| Prueba de autorización | Incluida en la exportación (sección `consents`) |
