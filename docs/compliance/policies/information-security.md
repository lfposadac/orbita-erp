# Política de seguridad de la información

> Plantilla. Complete los campos entre corchetes, apruébela y comuníquela. Versión [1.0] · Aprobada por [nombre, cargo] el [fecha] · Próxima revisión [fecha + 1 año].

## 1. Objetivo y alcance

Proteger la confidencialidad, integridad y disponibilidad de la información de [organización] y de sus clientes en el servicio Órbita: la API, la base de datos, las aplicaciones web y móvil, el código fuente, los respaldos y los proveedores que intervienen.

## 2. Principios

1. **Mínimo privilegio**: cada persona y sistema tiene solo el acceso que su función requiere.
2. **Defensa en profundidad**: ningún control es el único.
3. **Seguro por defecto**: la configuración de producción rechaza valores inseguros.
4. **Privacidad desde el diseño**: se recolecta lo mínimo y se borra cuando deja de ser necesario.
5. **Trazabilidad**: las acciones relevantes quedan en una bitácora que no se puede alterar.

## 3. Roles

| Rol | Responsabilidad | Persona |
| --- | --- | --- |
| Dirección | Aprueba esta política, asigna recursos, acepta riesgos residuales | [ ] |
| Responsable de seguridad | Mantiene el SGSI, el registro de riesgos y la declaración de aplicabilidad; coordina incidentes | [ ] |
| Responsable de datos personales | Atiende consultas y reclamos de titulares; reporta incidentes a la SIC | [ ] |
| Desarrollo | Sigue `AGENTS.md`, corrige vulnerabilidades en plazo, revisa cambios ajenos | [ ] |
| Operación | Despliegue, respaldos, monitoreo, rotación de secretos | [ ] |

En equipos de una persona, los roles pueden coincidir; en ese caso, los cambios críticos se revisan al día siguiente con la lista de `orbita-pre-merge`.

## 4. Personas

- Antes de dar acceso: verificación de antecedentes proporcional al rol y acuerdo de confidencialidad firmado.
- Formación en seguridad y protección de datos al ingresar y una vez al año.
- El incumplimiento de esta política se trata con el proceso disciplinario de [organización].
- Trabajo remoto: equipo con disco cifrado, bloqueo de pantalla, sistema actualizado, MFA en todas las cuentas de trabajo y sin datos de producción en equipos personales.

## 5. Políticas específicas

- [Control de acceso](access-control.md)
- [Respuesta a incidentes](incident-response.md)
- [Gestión de cambios](change-management.md)
- [Respaldo y recuperación](backup-recovery.md)
- [Gestión de vulnerabilidades](vulnerability-management.md)
- [Proveedores](suppliers.md)
- [Clasificación y retención de datos](data-classification-retention.md)

## 6. Evaluación

- Auditoría interna del SGSI: una vez al año.
- Prueba de penetración externa: una vez al año y tras cambios mayores, en un entorno aislado, con autorización escrita y alcance definido.
- Revisión por la dirección: una vez al año, con indicadores (incidentes, vulnerabilidades abiertas, resultados de simulacros de restauración, accesos revisados).

## 7. Excepciones

Toda excepción se documenta con motivo, riesgo, compensación, dueño y fecha de vencimiento, y la aprueba la dirección.
