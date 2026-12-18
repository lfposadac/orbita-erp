# Política de seguridad

## Reportar una vulnerabilidad

Por favor **no abras un issue público**. Usa [GitHub Security Advisories](https://github.com/lfposadac/orbita-erp/security/advisories/new) para reportarla de forma privada.

Incluye, si puedes: descripción, pasos para reproducir, impacto estimado y versión o commit afectado. Recibirás respuesta en un máximo de 5 días hábiles.

## Alcance

Especialmente interesan: acceso a datos de otra empresa (aislamiento multi-tenant), elevación de privilegios entre roles, inyección (SQL o de prompts al asistente), y fallos de autenticación.

El modelo de amenazas, los controles y las limitaciones conocidas están en [docs/security.md](docs/security.md). Las limitaciones listadas ahí ya son conocidas; aun así, ideas para resolverlas son bienvenidas.
