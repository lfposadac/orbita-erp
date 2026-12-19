# Cumplimiento: SOC 2, ISO/IEC 27001 e ISO/IEC 27002

Esta carpeta documenta el endurecimiento de Órbita frente a tres marcos:

- **ISO/IEC 27001:2022**: requisitos de un sistema de gestión de seguridad de la información (SGSI), cláusulas 4 a 10 y el Anexo A.
- **ISO/IEC 27002:2022**: guía de los 93 controles del Anexo A, en cuatro temas: organizacionales (5.x), de personas (6.x), físicos (7.x) y tecnológicos (8.x).
- **SOC 2** (AICPA, Trust Services Criteria 2017, revisados en 2022): criterios comunes CC1–CC9 y los adicionales de disponibilidad (A), confidencialidad (C), integridad del procesamiento (PI) y privacidad (P).

## Lo que esto es y lo que no es

**Órbita no está certificada en ISO 27001 ni tiene un informe SOC 2.** Ninguna base de código puede estarlo por sí sola:

- La certificación ISO 27001 la otorga un organismo acreditado después de auditar un SGSI **en operación**: alcance, análisis de riesgos, políticas aprobadas, controles funcionando durante meses, auditoría interna y revisión por la dirección.
- Un informe SOC 2 lo emite una firma de contadores públicos (CPA). El Tipo I evalúa el diseño de los controles en una fecha; el Tipo II, su funcionamiento durante un periodo, normalmente de 3 a 12 meses.

Lo que sí hay aquí es lo que un auditor pide **del producto** y lo que una organización necesita para arrancar su SGSI:

1. **Controles técnicos implementados y probados** en el código (sección «Tecnológicos» de la declaración de aplicabilidad), con pruebas de integración como evidencia.
2. **Declaración de aplicabilidad** de los 93 controles, con estado y evidencia de cada uno.
3. **Mapeo SOC 2** de cada criterio común a controles y evidencias.
4. **Registro de riesgos** con tratamiento y riesgo residual.
5. **Plantillas de políticas** listas para adaptar y aprobar.
6. **Lista de endurecimiento del despliegue**, con lo que depende de quien opere Órbita.
7. **Auditoría legal, de privacidad y de accesibilidad**, con el inventario de datos personales.

## Documentos

| Documento | Para qué |
| --- | --- |
| [Declaración de aplicabilidad](statement-of-applicability.md) | Los 93 controles de ISO/IEC 27002:2022: aplica o no, estado y evidencia |
| [Mapeo SOC 2](soc2-mapping.md) | Criterios CC1–CC9, A1, C1, PI1 y P frente a controles y evidencias |
| [Registro de riesgos](risk-register.md) | Amenazas, probabilidad, impacto, tratamiento y riesgo residual |
| [Endurecimiento del despliegue](deployment-hardening.md) | Lista de verificación para producción |
| [Inventario de datos personales](data-inventory.md) | Qué datos, para qué, dónde, cuánto tiempo y con quién (registro de actividades de tratamiento) |
| [Auditoría legal, privacidad y accesibilidad](legal-privacy-audit.md) | Hallazgos, qué se agregó, qué se quitó, SDK de terceros y pendientes |
| [Accesibilidad](accessibility.md) | Revisión WCAG 2.2 AA de la web y la app |
| [Políticas](policies/) | Plantillas: seguridad, acceso, incidentes, cambios, respaldos, vulnerabilidades, proveedores, datos |

## Cláusulas 4–10 de ISO 27001 (el SGSI)

Son organizacionales: las debe cumplir quien opere Órbita. Esta tabla dice qué aporta el repositorio y qué falta.

| Cláusula | Qué pide | Aporte del repositorio | Pendiente de la organización |
| --- | --- | --- | --- |
| 4. Contexto | Alcance del SGSI, partes interesadas | Alcance técnico propuesto en [política de seguridad](policies/information-security.md) | Definir el alcance real (servicio, sedes, personas) |
| 5. Liderazgo | Política aprobada por la dirección, roles | Plantilla de política y matriz de roles | Aprobar y comunicar la política; nombrar responsables |
| 6. Planificación | Evaluación y tratamiento de riesgos, objetivos | [Registro de riesgos](risk-register.md), metodología y declaración de aplicabilidad | Validar riesgos con el negocio y aprobar el riesgo residual |
| 7. Soporte | Recursos, competencia, concienciación, documentación | Documentación versionada en git | Formación del personal y control documental |
| 8. Operación | Ejecutar el tratamiento de riesgos | Controles técnicos, CI, respaldos, retención | Operar los procedimientos y guardar evidencias |
| 9. Evaluación | Monitoreo, auditoría interna, revisión por la dirección | Bitácora, eventos de seguridad, pruebas automáticas | Auditoría interna anual y revisión por la dirección |
| 10. Mejora | No conformidades y mejora continua | Proceso de cambios con PR y CI | Registro de no conformidades y acciones correctivas |

## Cómo mantenerlo

- Cada cambio que toque seguridad actualiza la declaración de aplicabilidad y, si cambia un riesgo, el registro.
- La skill `orbita-pre-merge` incluye revisar estos documentos.
- Revisión completa: una vez al año o tras un incidente o cambio mayor.
