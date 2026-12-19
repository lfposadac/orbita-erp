# Mapeo SOC 2 (Trust Services Criteria)

Relaciona cada criterio con los controles de Órbita y su evidencia. Los números ISO remiten a la [declaración de aplicabilidad](statement-of-applicability.md). «Org.» marca lo que depende de quien opere el servicio.

## Criterios comunes (seguridad)

| Criterio | Qué pide | Control en Órbita | Evidencia |
| --- | --- | --- | --- |
| CC1.1–CC1.5 Entorno de control | Integridad, supervisión, estructura, competencia, responsabilidad | Org.: política de seguridad, roles, formación | [policies/information-security.md](policies/information-security.md) |
| CC2.1 Información de calidad | Información relevante para el control interno | Bitácora inmutable, eventos de seguridad estructurados | `audit_log`, `httpx.SecurityEvent` |
| CC2.2 Comunicación interna | Comunicar responsabilidades | Org.: política y formación; `AGENTS.md` para desarrolladores | `AGENTS.md`, skills |
| CC2.3 Comunicación externa | Comunicar compromisos a usuarios | Términos, privacidad, cookies, reembolsos; `SECURITY.md` | `frontend/src/legal/`, `SECURITY.md` |
| CC3.1–CC3.4 Evaluación de riesgos | Objetivos, identificar y analizar riesgos, fraude, cambios | Registro de riesgos con tratamiento | [risk-register.md](risk-register.md) |
| CC4.1–CC4.2 Monitoreo | Evaluaciones continuas y comunicación de deficiencias | CI en cada cambio; Dependabot; CodeQL semanal. Org.: auditoría interna | `.github/workflows/` |
| CC5.1–CC5.3 Actividades de control | Seleccionar controles, controles sobre tecnología, políticas | Declaración de aplicabilidad; reglas de `AGENTS.md` | [statement-of-applicability.md](statement-of-applicability.md) |
| CC6.1 Acceso lógico | Software, infraestructura y arquitectura de acceso | Roles, aislamiento por empresa, JWT con audiencia, bcrypt, MFA, cifrado de secretos | `TestTenantIsolation`, `security_test.go` |
| CC6.2 Alta y baja de usuarios | Registrar y autorizar usuarios; retirar accesos | Alta por el dueño o admin, desactivación con revocación de sesiones, eliminación | `TestRolesAndDeactivation`, `TestDeleteUserRemovesPersonalDataButKeepsAnonymousAudit` |
| CC6.3 Mínimo privilegio | Autorizar, modificar o retirar accesos según funciones | Cuatro roles; acciones críticas solo del dueño | `TestTenantExportIsOwnerOnlyAndIsolated` |
| CC6.4 Acceso físico | Restringir acceso físico | Heredado de proveedores de nube | Informes SOC 2 de Render y GitHub (Org.) |
| CC6.5 Baja de activos | Eliminar datos al retirar activos | Eliminación de empresa y usuarios; retención | `TestDeleteTenantIsIrreversibleAndGuarded` |
| CC6.6 Amenazas externas | Proteger contra accesos externos | Límite de peticiones por IP y por cuenta, IP real solo de proxys de confianza, CORS cerrado, cabeceras de seguridad, CSP | `TestLoginRateLimitCannotBeBypassedWithSpoofedHeaders` |
| CC6.7 Transmisión | Proteger datos en tránsito | TLS, HSTS, sin cookies, `no-referrer` | `httpx/middleware.go`, `security-headers.conf` |
| CC6.8 Software no autorizado o malicioso | Prevenir y detectar | Imágenes inmutables distroless, solo lectura, SCA, SBOM, gitleaks | `compose.yaml`, `ci.yml` |
| CC7.1 Detección de vulnerabilidades y cambios de configuración | Monitorear configuraciones y vulnerabilidades | govulncheck, gosec, CodeQL, npm audit, Dependabot; validación de configuración en producción | `config.Validate`, `ci.yml`, `codeql.yml` |
| CC7.2 Monitoreo de anomalías | Detectar eventos anómalos | Eventos de inicio fallido, MFA fallida, bloqueo y reutilización de tokens con nivel `warn` | `TestRefreshRotatesAndDetectsReuse`, `TestSecurityEventsAreLoggedAndAuditIsAppendOnly` |
| CC7.3 Evaluación de eventos | Evaluar si un evento es incidente | Org.: clasificación de severidad | [policies/incident-response.md](policies/incident-response.md) |
| CC7.4 Respuesta | Contener, erradicar, recuperar | Revocar sesiones, desactivar usuarios, rotar secretos, restaurar respaldos | Plan de incidentes, `scripts/backup/` |
| CC7.5 Recuperación | Restablecer operaciones | Prueba de restauración automatizable | `scripts/backup/restore-test.sh` |
| CC8.1 Gestión de cambios | Autorizar, probar y aprobar cambios | PR con CI obligatorio, migraciones inmutables | [policies/change-management.md](policies/change-management.md) |
| CC9.1 Mitigación de riesgos de interrupción | Continuidad | Respaldos cifrados, RPO/RTO | [policies/backup-recovery.md](policies/backup-recovery.md) |
| CC9.2 Riesgos de proveedores | Evaluar y gestionar proveedores | Lista de proveedores y revisión anual (Org.) | [policies/suppliers.md](policies/suppliers.md) |

## Criterios adicionales

| Criterio | Control en Órbita | Evidencia |
| --- | --- | --- |
| A1.1 Capacidad | Prueba de carga y plan de escalamiento | `docs/scaling.md`, `loadtest/` |
| A1.2 Protección ambiental, respaldos e infraestructura de recuperación | Respaldos cifrados con retención; infraestructura heredada | `scripts/backup/backup.sh` |
| A1.3 Pruebas de recuperación | Restauración verificada en base temporal | `scripts/backup/restore-test.sh` |
| C1.1 Identificar y mantener información confidencial | Clasificación; aislamiento por empresa; secretos cifrados | [policies/data-classification-retention.md](policies/data-classification-retention.md) |
| C1.2 Eliminar información confidencial | Eliminar empresa; retención de bitácora y sesiones | `privacy.go`, `PurgeAudit` |
| PI1.1–PI1.5 Integridad del procesamiento | Totales calculados por la base (columnas generadas), stock con bloqueos de fila, numeración consecutiva, validación de entradas | `TestSalesFlowStockAndPayments`, `TestConcurrentOrdersNeverOversell`, ADR 0003 y 0005 |
| P1.1 Aviso de privacidad | Política de tratamiento y aviso en el inicio de sesión | `frontend/src/legal/*/privacidad.md` |
| P2.1 Elección y consentimiento | Casillas sin marcar, consentimiento versionado con IP; sin datos opcionales | `TestSignupRequiresExpressConsentAndRecordsIt` |
| P3.1–P3.2 Recolección | Solo lo necesario (nombre, correo, empresa); consentimiento explícito | [data-inventory.md](data-inventory.md) |
| P4.1–P4.3 Uso, retención y eliminación | Finalidades declaradas; retención automática; eliminación | `AUDIT_RETENTION_DAYS`, `deleteTenant`, `deleteUser` |
| P5.1–P5.2 Acceso y corrección | Exportar mis datos; corrección por el administrador o por correo | `TestPersonalDataExportHasNoSecrets` |
| P6.1–P6.7 Divulgación y notificación | Encargados declarados; aviso de incidentes a titulares y SIC | Política de privacidad, plan de incidentes |
| P7.1 Calidad | El titular corrige sus datos con el administrador o por correo | Política de privacidad, sección 7 |
| P8.1 Monitoreo y quejas | Consultas en 10 días hábiles, reclamos en 15 | Política de privacidad, sección 7 |
