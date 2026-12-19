# Plan de respuesta a incidentes

> Plantilla. Versión [1.0] · Responsable [ ].

## Severidad

| Nivel | Ejemplos | Respuesta inicial |
| --- | --- | --- |
| Crítico | Acceso de una empresa a datos de otra; fuga de la base; secreto de producción expuesto | Inmediata, 24/7 |
| Alto | Cuenta de administrador comprometida; vulnerabilidad explotable sin parche | Menos de 4 horas |
| Medio | Ataques de fuerza bruta sostenidos; servicio degradado | Mismo día hábil |
| Bajo | Evento aislado sin impacto | Próximo día hábil |

Señales en Órbita: eventos `refresh_reuse_detected`, `mfa_locked`, ráfagas de `login_failed` (nivel `warn` en los logs, categoría `security`).

## Pasos

1. **Detectar y registrar**: abrir el registro del incidente con hora, fuente y quién lo reporta.
2. **Contener**: desactivar usuarios afectados (revoca sus sesiones); cerrar sesiones; rotar `JWT_SECRET` (invalida todos los access tokens) o la contraseña de la base; bloquear IP en el proxy.
3. **Preservar evidencia**: exportar la bitácora de la empresa (`GET /api/tenant/export`) y los logs del servidor antes de cambiar nada más.
4. **Erradicar y recuperar**: corregir la causa, desplegar por el proceso normal de cambios y, si hace falta, restaurar un respaldo verificado.
5. **Notificar**:
   - Titulares afectados, sin demora injustificada.
   - Superintendencia de Industria y Comercio, cuando se violen los códigos de seguridad y exista riesgo para los datos personales (Ley 1581 de 2012, art. 17, literal n). La SIC pide reportarlo en su Registro Nacional de Bases de Datos dentro de los 15 días hábiles siguientes a la detección; confirme el plazo vigente en sus instrucciones.
   - Clientes (empresas) cuyos datos estén afectados, según los términos.
   - Autoridad de control europea en 72 horas si aplica el RGPD.
6. **Aprender**: análisis posterior sin culpables en 5 días hábiles; acciones con dueño y fecha; actualizar el registro de riesgos.

## Contactos

| Quién | Contacto |
| --- | --- |
| Responsable de seguridad | [ ] |
| SIC, protección de datos | www.sic.gov.co |
| colCERT | www.colcert.gov.co |
| Render / GitHub soporte de seguridad | [ ] |
