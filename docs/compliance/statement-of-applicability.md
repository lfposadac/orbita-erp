# Declaración de aplicabilidad (ISO/IEC 27002:2022)

Versión 2026-12-19. Alcance: el producto Órbita (API Go, base PostgreSQL, web React, app Expo), su código y su despliegue de referencia (Docker Compose, Render + GitHub Pages).

**Estados**

- **Implementado**: control técnico en el código o la configuración, con evidencia verificable (prueba, archivo, flujo de CI).
- **Parcial**: hay una parte técnica; falta completar algo, indicado en la columna de evidencia.
- **Plantilla**: control organizacional. El repositorio trae la política o el procedimiento listo para adaptar; la organización debe aprobarlo y operarlo.
- **Heredado**: lo cumple el proveedor de nube o de hosting; la organización debe conservar su certificación o informe como evidencia.
- **No aplica**: con la justificación.

Las rutas de pruebas son relativas a `backend/internal/server/` salvo que se indique otra.

## 5. Controles organizacionales

| Control | Estado | Evidencia o justificación |
| --- | --- | --- |
| 5.1 Políticas de seguridad de la información | Plantilla | [policies/information-security.md](policies/information-security.md) |
| 5.2 Roles y responsabilidades | Plantilla | Matriz de roles en la política de seguridad. Roles de la aplicación: dueño, admin, ventas, solo lectura (`platform/auth`) |
| 5.3 Segregación de funciones | Parcial | Roles separados en la aplicación; un vendedor no administra usuarios (`TestDeleteUserRemovesPersonalDataButKeepsAnonymousAudit`). Cambios al código por PR revisado (política de cambios) |
| 5.4 Responsabilidades de la dirección | Plantilla | Política de seguridad, sección de compromiso de la dirección |
| 5.5 Contacto con autoridades | Plantilla | Plan de incidentes: SIC (datos personales), colCERT y CSIRT |
| 5.6 Contacto con grupos de interés | Plantilla | Plan de vulnerabilidades: avisos de Go, npm, GitHub Security Advisories |
| 5.7 Inteligencia de amenazas | Parcial | govulncheck, npm audit, Dependabot y CodeQL en CI. Ejemplo aplicado: el compromiso de `trivy-action` (marzo de 2026) llevó a no usar Actions de terceros con etiquetas mutables |
| 5.8 Seguridad en la gestión de proyectos | Implementado | Skill `orbita-pre-merge` con lista de seguridad; ADR por decisión relevante (`docs/adr/`) |
| 5.9 Inventario de activos | Parcial | SBOM CycloneDX en CI (job `sbom`); [inventario de datos](data-inventory.md). Falta el inventario de equipos y cuentas de la organización |
| 5.10 Uso aceptable | Implementado | Términos y condiciones, sección 4 (`frontend/src/legal/*/terminos.md`) |
| 5.11 Devolución de activos | Plantilla | Política de control de acceso: retiro de personal |
| 5.12 Clasificación de la información | Plantilla | [policies/data-classification-retention.md](policies/data-classification-retention.md) |
| 5.13 Etiquetado de la información | Parcial | Exportaciones con nombre y `Content-Disposition`; respuestas de la API con `Cache-Control: no-store`. Etiquetado documental: plantilla de clasificación |
| 5.14 Transferencia de información | Implementado | TLS en tránsito (Render, proxy con TLS); exportaciones solo autenticadas; sin cookies ni terceros en el navegador |
| 5.15 Control de acceso | Implementado | Mínimo privilegio por rol; aislamiento por empresa en cada consulta; `httpx.EnsureOwned` contra IDOR (`TestTenantIsolation`, `TestTenantExportIsOwnerOnlyAndIsolated`) |
| 5.16 Gestión de identidades | Implementado | Alta, cambio de rol, desactivación con revocación de sesiones y eliminación de usuarios (`handler.go`, `privacy.go`) |
| 5.17 Información de autenticación | Implementado | bcrypt (costo 12); política NIST SP 800-63B: 10–72 caracteres, lista de 9.151 contraseñas comunes, sin datos personales (`platform/auth/password.go`, `TestSignupRejectsCommonAndPersonalPasswords`) |
| 5.18 Derechos de acceso | Implementado | Cambios de rol y bajas auditados; la baja revoca sesiones (`updateUser`). Revisión periódica de accesos: plantilla de control de acceso |
| 5.19 Seguridad con proveedores | Plantilla | [policies/suppliers.md](policies/suppliers.md) con la lista de proveedores actuales |
| 5.20 Seguridad en acuerdos con proveedores | Plantilla | Política de proveedores: cláusulas mínimas y acuerdos de tratamiento de datos |
| 5.21 Cadena de suministro TIC | Implementado | Dependabot, govulncheck, npm audit, revisión de dependencias en PR, SBOM, imágenes base fijadas por versión, herramientas de CI compiladas desde el proxy de Go con verificación de sumas |
| 5.22 Monitoreo de servicios de proveedores | Plantilla | Política de proveedores: revisión anual |
| 5.23 Seguridad en servicios en la nube | Parcial | Render y GitHub Pages documentados; región y datos en [inventario](data-inventory.md). Falta archivar sus informes SOC 2 |
| 5.24 Planificación de la gestión de incidentes | Plantilla | [policies/incident-response.md](policies/incident-response.md) |
| 5.25 Evaluación de eventos | Implementado | Eventos de seguridad clasificados (`category=security`, nivel `warn` en fallos y reutilización de tokens) en logs y en la bitácora |
| 5.26 Respuesta a incidentes | Parcial | Herramientas: revocar sesiones de un usuario, desactivar, rotar secretos. Procedimiento: plan de incidentes |
| 5.27 Aprendizaje de incidentes | Plantilla | Plan de incidentes: análisis posterior sin culpables |
| 5.28 Recolección de evidencias | Implementado | Bitácora de solo inserción con IP y navegador (trigger `audit_log_guard`, `TestSecurityEventsAreLoggedAndAuditIsAppendOnly`) |
| 5.29 Seguridad durante interrupciones | Plantilla | [policies/backup-recovery.md](policies/backup-recovery.md) |
| 5.30 Preparación TIC para la continuidad | Parcial | Respaldo cifrado y prueba de restauración (`scripts/backup/`, probados). RPO y RTO definidos en la política; faltan simulacros periódicos |
| 5.31 Requisitos legales y contractuales | Implementado | Ley 1581 de 2012, Decreto 1074 de 2015, Ley 1480 de 2011, RGPD: [auditoría legal](legal-privacy-audit.md). Facturación electrónica según el anexo técnico 1.9 de la DIAN (Resolución 000165 de 2023): CUFE y CUDE de la nota crédito probados contra los ejemplos oficiales del anexo; firma y transmisión pendientes de proveedor ([guía](../einvoicing.md)) |
| 5.32 Propiedad intelectual | Implementado | Términos, sección 9; licencias de dependencias en el SBOM; revisión de dependencias en PR |
| 5.33 Protección de registros | Implementado | Bitácora inmutable; retención configurable (`AUDIT_RETENTION_DAYS`); purga solo por la vía controlada (`TestAuditRetentionPurgesOnlyOldEvents`) |
| 5.34 Privacidad y protección de datos personales | Implementado | Consentimiento expreso versionado, exportar datos, eliminar usuario y empresa, minimización en la bitácora (`privacy_test.go`) |
| 5.35 Revisión independiente | Plantilla | Política de seguridad: auditoría interna anual y prueba de penetración externa |
| 5.36 Cumplimiento de políticas y normas | Parcial | CI obliga formato, vet, pruebas, gosec, govulncheck, CodeQL, gitleaks y traducciones. Revisión de políticas: plantilla |
| 5.37 Procedimientos operativos documentados | Implementado | `docs/deployment.md`, `docs/development.md`, `scripts/backup/`, [endurecimiento](deployment-hardening.md) |

## 6. Controles de personas

| Control | Estado | Evidencia o justificación |
| --- | --- | --- |
| 6.1 Verificación de antecedentes | Plantilla | Política de seguridad, sección de personas |
| 6.2 Términos y condiciones de empleo | Plantilla | Cláusula de confidencialidad y seguridad en la política |
| 6.3 Concienciación y formación | Plantilla | Plan anual en la política de seguridad |
| 6.4 Proceso disciplinario | Plantilla | Política de seguridad |
| 6.5 Responsabilidades tras el retiro | Plantilla | Control de acceso: baja el mismo día; la desactivación revoca sesiones al instante |
| 6.6 Acuerdos de confidencialidad | Plantilla | Política de seguridad y de proveedores |
| 6.7 Trabajo remoto | Plantilla | Política de seguridad: equipos cifrados, MFA, sin datos de producción en equipos personales |
| 6.8 Reporte de eventos de seguridad | Implementado | `SECURITY.md` (reporte responsable); canal en la política de incidentes |

## 7. Controles físicos

Órbita no opera centros de datos ni oficinas propias: la infraestructura es de proveedores de nube.

| Control | Estado | Evidencia o justificación |
| --- | --- | --- |
| 7.1 Perímetros de seguridad física | Heredado | Centros de datos de Render (AWS/GCP) y GitHub |
| 7.2 Controles de entrada física | Heredado | Ídem |
| 7.3 Seguridad de oficinas e instalaciones | No aplica | Sin oficinas con información del servicio; si existen, aplicar la política de seguridad |
| 7.4 Monitoreo de seguridad física | Heredado | Proveedores de nube |
| 7.5 Amenazas físicas y ambientales | Heredado | Proveedores de nube |
| 7.6 Trabajo en áreas seguras | Heredado | Proveedores de nube |
| 7.7 Escritorio y pantalla limpios | Implementado | Cierre de sesión por inactividad (aviso a los 25 min, cierre a los 30) y borrado de la caché al cerrar sesión (`frontend/src/lib/auth.tsx`) |
| 7.8 Ubicación y protección de equipos | Heredado | Proveedores de nube |
| 7.9 Activos fuera de las instalaciones | Plantilla | Trabajo remoto en la política de seguridad |
| 7.10 Medios de almacenamiento | Parcial | Respaldos cifrados con AES-256; secretos MFA cifrados. Medios físicos: plantilla de clasificación |
| 7.11 Servicios de suministro | Heredado | Proveedores de nube |
| 7.12 Seguridad del cableado | Heredado | Proveedores de nube |
| 7.13 Mantenimiento de equipos | Heredado | Proveedores de nube |
| 7.14 Eliminación o reutilización segura de equipos | Heredado | Proveedores de nube; equipos propios: política de clasificación |

## 8. Controles tecnológicos

| Control | Estado | Evidencia o justificación |
| --- | --- | --- |
| 8.1 Dispositivos de usuario final | Implementado | Web: refresh token en `sessionStorage` (no `localStorage`), access token solo en memoria, sin cookies. App: refresh token en Keychain o Keystore (`mobile/src/lib/storage.ts`) |
| 8.2 Derechos de acceso privilegiado | Implementado | Solo el dueño exporta o elimina la empresa y borra administradores; MFA exigible a dueños y admins (`require_mfa_admins`, `TestMFAPolicyBlocksAdminsUntilEnrolled`) |
| 8.3 Restricción de acceso a la información | Implementado | `tenant_id` del token en cada consulta, nunca del cliente; pruebas de aislamiento por módulo |
| 8.4 Acceso al código fuente | Parcial | Cambios por PR con CI; gitleaks en CI. Falta activar protección de rama y firma de commits en GitHub (ver [endurecimiento](deployment-hardening.md)) |
| 8.5 Autenticación segura | Implementado | TOTP RFC 6238 con ventana ±1, anti-repetición y 5 intentos por 15 min; códigos de recuperación de un solo uso; access token de 15 min con audiencia; refresh rotativo con detección de reutilización; límite por IP y por cuenta (`security_test.go`, `platform/mfa`) |
| 8.6 Gestión de la capacidad | Implementado | Prueba de carga y plan para 10 a 1.000 personas (`docs/scaling.md`); límites de memoria y procesos en contenedores |
| 8.7 Protección contra malware | Parcial | Imagen distroless sin shell; contenedores de solo lectura; sin cargas de archivos. Antimalware de estaciones: política |
| 8.8 Gestión de vulnerabilidades técnicas | Implementado | govulncheck, gosec, CodeQL, npm audit y Dependabot; tiempos de corrección en [policies/vulnerability-management.md](policies/vulnerability-management.md) |
| 8.9 Gestión de la configuración | Implementado | `APP_ENV=production` valida la configuración al arrancar y se niega a iniciar con secretos de ejemplo, CORS abierto o modo demo (`config.Validate`, `config_test.go`); compose endurecido |
| 8.10 Eliminación de información | Implementado | Eliminar usuario y empresa; purga de sesiones y de bitácora por retención (`TestDeleteTenantIsIrreversibleAndGuarded`) |
| 8.11 Enmascaramiento de datos | Parcial | Contraseñas, refresh tokens y códigos de recuperación solo como hash; secretos TOTP cifrados; la bitácora no guarda nombres ni correos. La IP se muestra completa a administradores |
| 8.12 Prevención de fuga de datos | Implementado | Exportaciones sin hashes ni secretos (`TestPersonalDataExportHasNoSecrets`); el Markdown del asistente no carga imágenes externas; `Referrer-Policy: no-referrer`; errores internos sin detalles |
| 8.13 Respaldo de la información | Implementado | `scripts/backup/backup.sh` (pg_dump cifrado, suma SHA-256, retención) y `restore-test.sh` (restauración verificada en base temporal) |
| 8.14 Redundancia | Parcial | Arquitectura sin estado lista para varias réplicas (`docs/scaling.md`). La demo usa una réplica gratuita |
| 8.15 Registro de eventos | Implementado | Eventos de seguridad con IP real del visitante (`CLIENT_IP_HEADER` detrás de CDN, `TestClientIPHeaderFromPlatformIsUsed`) y navegador; bitácora de solo inserción; logs JSON estructurados; cada llamada al asistente de IA registra herramientas, duración, tokens y resultado sin el contenido de la conversación |
| 8.16 Actividades de monitoreo | Parcial | Eventos con nivel `warn` listos para alertas; métricas de Prometheus de HTTP, pool de PostgreSQL y asistente con alertas sugeridas ([observabilidad](../observability.md)). Falta conectar un sistema de alertas en el despliegue (ver endurecimiento) |
| 8.17 Sincronización de relojes | Heredado | NTP de los proveedores; marcas de tiempo en UTC (`timestamptz`) |
| 8.18 Programas utilitarios privilegiados | Implementado | Imagen distroless sin shell ni utilidades; `cap_drop: ALL`, `no-new-privileges` |
| 8.19 Instalación de software en sistemas operativos | Implementado | Imágenes inmutables construidas en CI; contenedores de solo lectura |
| 8.20 Seguridad de redes | Implementado | La base no publica puertos; la API solo detrás del proxy; CORS con lista cerrada |
| 8.21 Seguridad de los servicios de red | Implementado | TLS en Render y GitHub Pages; HSTS cuando la petición llega por TLS; SCRAM-SHA-256 en PostgreSQL |
| 8.22 Segregación de redes | Implementado | Red interna de Docker: web → api → db; aislamiento lógico por empresa |
| 8.23 Filtrado web | No aplica | Servicio sin navegación de usuarios hacia internet. El asistente solo llama al proveedor configurado (`AI_BASE_URL`, validado en producción) |
| 8.24 Uso de criptografía | Implementado | AES-256-GCM con datos asociados para secretos (`platform/secretbox`): secretos MFA, claves técnicas de las resoluciones DIAN y PIN del software de facturación electrónica, que nunca salen por la API ni en la exportación; bcrypt; SHA-256 para tokens; JWT HS256 con secreto de 32+ bytes; claves separadas para JWT y datos |
| 8.25 Ciclo de vida de desarrollo seguro | Implementado | CI con pruebas, SAST, SCA, secretos y SBOM; ADR; skills de seguridad |
| 8.26 Requisitos de seguridad de aplicaciones | Implementado | Reglas fijas en `AGENTS.md` (multiempresa, IDOR, dinero, errores, asistente) |
| 8.27 Arquitectura e ingeniería seguras | Implementado | Monolito modular, defensa en profundidad, mínimo privilegio, fallo cerrado (`docs/architecture.md`, `docs/security.md`) |
| 8.28 Codificación segura | Implementado | Consultas parametrizadas, validación en el borde, límites de cuerpo y parámetros, errores sin detalles internos, gosec |
| 8.29 Pruebas de seguridad | Implementado | Pruebas de integración de aislamiento, IDOR, MFA, repetición de códigos, sesiones, bitácora y privacidad, con PostgreSQL real y `-race`; fuzzing de validadores y del streaming de IA; DAST con OWASP ZAP (pasivo en la web, activo y con sesión en la API) en cada cambio |
| 8.30 Desarrollo externalizado | Plantilla | Política de proveedores: mismos controles de CI para terceros |
| 8.31 Separación de entornos | Implementado | `APP_ENV`, bases separadas para desarrollo, pruebas y demo; la producción rechaza el modo demo |
| 8.32 Gestión de cambios | Implementado | PR + CI obligatorios; migraciones numeradas e inmutables; [policies/change-management.md](policies/change-management.md) |
| 8.33 Información de prueba | Implementado | Datos de demo ficticios con dominios reservados (`ejemplo.com`, `.test`); sin datos reales en pruebas |
| 8.34 Protección durante auditorías | Plantilla | Política de seguridad: pruebas de penetración en un entorno aislado con autorización escrita |

## Resumen

| Tema | Total | Implementado | Parcial | Plantilla | Heredado | No aplica |
| --- | --- | --- | --- | --- | --- | --- |
| 5. Organizacionales | 37 | 15 | 8 | 14 | 0 | 0 |
| 6. Personas | 8 | 1 | 0 | 7 | 0 | 0 |
| 7. Físicos | 14 | 1 | 1 | 1 | 10 | 1 |
| 8. Tecnológicos | 34 | 25 | 5 | 2 | 1 | 1 |
| **Total** | **93** | **42** | **14** | **24** | **11** | **2** |
