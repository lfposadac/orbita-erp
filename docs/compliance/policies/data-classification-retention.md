# Clasificación y retención de datos

> Plantilla. Versión [1.0].

## Clasificación

| Nivel | Ejemplos en Órbita | Tratamiento |
| --- | --- | --- |
| Restringida | `JWT_SECRET`, `DATA_ENCRYPTION_KEY`, clave de respaldos, contraseña de la base, secretos TOTP | Solo en el gestor de secretos o cifrada; nunca en el repositorio, logs ni chats |
| Confidencial | Datos de las empresas (clientes, documentos, pagos), datos personales de usuarios, bitácora | Aislada por empresa, acceso por rol, TLS, respaldos cifrados |
| Interna | Configuración no secreta, métricas | Acceso del equipo |
| Pública | Código abierto a consulta, documentación, documentos legales, demo | Sin restricción |

## Retención

| Dato | Plazo | Mecanismo |
| --- | --- | --- |
| Datos de la empresa y sus usuarios | Mientras la cuenta exista | Eliminación inmediata con «Eliminar la empresa» o «Eliminar usuario» |
| Bitácora de auditoría y seguridad | 730 días | Purga automática (`AUDIT_RETENTION_DAYS`) |
| Sesiones (refresh tokens) | 1 día después de vencer | Purga automática cada 6 horas |
| Prueba de consentimientos | Mientras la cuenta exista | Se borra con el usuario |
| Respaldos | 30 días | `scripts/backup/backup.sh` |
| Logs del servidor | Según el proveedor (Render: [ ] días) | Configuración del proveedor |

Los documentos comerciales de las empresas (facturas, pagos) pueden tener plazos legales propios (por ejemplo, 10 años para libros y papeles del comerciante, art. 28 de la Ley 962 de 2005): es la empresa, como responsable, quien decide conservarlos o exportarlos antes de eliminar su cuenta.
