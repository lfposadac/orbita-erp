# Política de control de acceso

> Plantilla. Versión [1.0] · Aprobada por [ ] el [ ].

## Acceso a la aplicación

| Rol | Puede |
| --- | --- |
| Dueño | Todo, incluido exportar y eliminar la empresa, borrar administradores y exigir MFA |
| Administrador | Configuración, usuarios (excepto dueño y otros administradores), auditoría |
| Ventas | Crear y editar contactos, negocios, documentos e inventario |
| Solo lectura | Consultar |

- Cada persona tiene su usuario. Prohibido compartir credenciales.
- Dueños y administradores con MFA obligatoria: activar **Exigir verificación en dos pasos a dueños y administradores** en Ajustes > Empresa.
- Contraseñas: mínimo 10 caracteres, sin datos personales, no comunes (lo valida la API).

## Altas, cambios y bajas

- **Alta**: la solicita el jefe directo; la ejecuta un administrador con el rol mínimo necesario. La contraseña temporal se entrega por un canal distinto al correo del usuario.
- **Cambio de funciones**: se ajusta el rol el mismo día.
- **Retiro**: se desactiva el usuario el último día de trabajo (revoca sus sesiones al instante). Si no hay razón para conservar su identidad, se elimina.
- **Revisión trimestral**: un administrador revisa la lista de usuarios y roles y deja constancia.

## Acceso a la infraestructura

- Consolas de Render, GitHub y del proveedor de base de datos: MFA obligatoria, cuentas nominales, sin credenciales compartidas.
- Secretos (`JWT_SECRET`, `DATA_ENCRYPTION_KEY`, contraseña de la base, clave de respaldos) solo en el gestor de secretos del proveedor. Rotación anual o inmediata ante sospecha.
- Acceso directo a la base de producción solo para incidentes, registrado en el ticket.

## Código fuente

- Rama principal protegida: cambios por PR, CI en verde y, si hay más de una persona, revisión de otra.
- Push protection y escaneo de secretos de GitHub activos.
