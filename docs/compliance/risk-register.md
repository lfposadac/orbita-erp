# Registro de riesgos

Metodología (ISO/IEC 27005, simplificada): **probabilidad** (1 rara – 5 casi segura) × **impacto** (1 menor – 5 crítico) = riesgo inherente. El **residual** es el riesgo después de los controles. Criterio de aceptación propuesto: residual ≤ 6 se acepta; 8–12 requiere plan con fecha; ≥ 15 no se acepta.

| # | Riesgo | P | I | Inherente | Controles (ISO 27002) | Residual | Tratamiento y dueño |
| --- | --- | --- | --- | --- | --- | --- | --- |
| R1 | Una empresa ve o modifica datos de otra (falla de aislamiento o IDOR) | 3 | 5 | 15 | 8.3, 5.15: `tenant_id` del token, `EnsureOwned`, pruebas de aislamiento en cada módulo | 5 | Mitigar. Mantener la regla 1 y 2 de `AGENTS.md`; prueba de aislamiento obligatoria por funcionalidad |
| R2 | Robo de cuenta por contraseña adivinada o filtrada | 4 | 4 | 16 | 5.17, 8.5: lista de contraseñas comunes, límites por IP y cuenta, MFA, política MFA para admins | 6 | Mitigar. Activar `require_mfa_admins` en producción |
| R3 | Robo de sesión (token filtrado en el navegador) | 3 | 4 | 12 | 8.5, 8.1: access de 15 min en memoria, refresh rotativo con detección de reutilización, CSP, sin cookies | 4 | Aceptar |
| R4 | Fuga de la base de datos | 2 | 5 | 10 | 8.24, 8.11: hashes bcrypt y SHA-256, secretos TOTP cifrados con clave aparte, base sin puertos públicos | 5 | Mitigar. Cifrado en reposo del proveedor (Org.) |
| R5 | Dependencia vulnerable o comprometida | 4 | 4 | 16 | 5.21, 8.8: govulncheck, npm audit, Dependabot, CodeQL, SBOM, revisión de dependencias en PR, sin Actions de terceros con etiquetas mutables | 8 | Mitigar. Corregir según los plazos de la política de vulnerabilidades |
| R6 | Secreto subido al repositorio | 3 | 4 | 12 | 8.4, 8.12: `.env` ignorado, gitleaks en CI, validación de secretos de ejemplo en producción | 4 | Aceptar. Activar push protection de GitHub (Org.) |
| R7 | Pérdida de datos (borrado, corrupción, caída del proveedor) | 3 | 5 | 15 | 8.13, 5.30: respaldo cifrado diario, prueba de restauración, retención 30 días | 6 | Mitigar. Programar respaldo y simulacro trimestral (Org.) |
| R8 | Inyección de prompt que use el asistente para filtrar datos | 3 | 3 | 9 | 8.26, 8.28: herramientas de solo lectura, empresa fijada por cierre, límites de parámetros, Markdown sin imágenes externas | 3 | Aceptar |
| R9 | Denegación de servicio o costos de IA desbordados | 3 | 3 | 9 | 8.6: límites por IP, 30 preguntas cada 10 min por usuario, semáforo de concurrencia hacia el proveedor | 4 | Aceptar |
| R10 | Incumplimiento de la Ley 1581 (sin autorización, sin atender derechos) | 3 | 4 | 12 | 5.34, 5.31: consentimiento expreso versionado con prueba, exportar y eliminar datos, política publicada | 6 | Mitigar. Publicar teléfono y dirección del responsable (pendiente) |
| R11 | Manipulación o borrado de la bitácora para ocultar un acceso | 2 | 4 | 8 | 5.28, 8.15: trigger que impide UPDATE, DELETE y TRUNCATE salvo purga controlada | 3 | Aceptar. Enviar logs a un sistema externo (Org.) |
| R12 | Configuración insegura en producción (secretos débiles, CORS abierto, modo demo) | 3 | 4 | 12 | 8.9: `APP_ENV=production` se niega a arrancar; compose endurecido | 3 | Aceptar |
| R13 | Error humano de un administrador (borrar la empresa o un usuario) | 2 | 4 | 8 | 8.10: confirmación con nombre y contraseña, solo el dueño, respaldos | 4 | Aceptar |
| R14 | Indisponibilidad de la demo gratuita | 4 | 1 | 4 | Aviso al despertar; datos ficticios | 4 | Aceptar (sin SLA, declarado en los términos) |
| R15 | Datos sensibles escritos en campos libres (notas) | 3 | 3 | 9 | 5.34: aviso en la política; bitácora sin contenido de notas | 6 | Aceptar. Formar a las empresas usuarias |
| R16 | Barreras de accesibilidad que excluyan usuarios | 3 | 2 | 6 | Contraste AA, teclado, alternativas al arrastre, etiquetas | 2 | Aceptar. Revisión con lector de pantalla real (pendiente) |
| R17 | Facturas electrónicas con número repetido, CUFE errado o anuladas después de emitidas | 2 | 4 | 8 | 5.31, 8.28: numeración bajo bloqueo y en transacción (prueba concurrente), CUFE probado contra el ejemplo del anexo, factura electrónica no anulable, emisión idempotente | 2 | Aceptar. Validación final la hace la DIAN a través del proveedor |
| R18 | Pérdida o cambio de `DATA_ENCRYPTION_KEY` | 2 | 4 | 8 | 8.24, 8.13: la clave se respalda aparte de la base; sin ella no se leen secretos MFA ni claves técnicas DIAN (la emisión responde 409 y pide registrar de nuevo la resolución) | 4 | Mitigar. Guardar la clave en el gestor de secretos con su respaldo (Org.) |

Revisión: cada vez que cambie un control o aparezca una amenaza nueva, y al menos una vez al año.
