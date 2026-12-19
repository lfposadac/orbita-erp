# Política de gestión de cambios

> Plantilla. Versión [1.0].

1. Todo cambio al código o a la infraestructura como código entra por **pull request**.
2. El PR no se fusiona sin CI en verde: formato, vet, pruebas de integración con `-race`, gosec, govulncheck, CodeQL, gitleaks, lint, tipos, traducciones, build y `npm audit`.
3. Se sigue la lista de la skill `orbita-pre-merge`. Los cambios de seguridad actualizan la [declaración de aplicabilidad](../statement-of-applicability.md).
4. **Migraciones**: archivo nuevo numerado; nunca se edita uno aplicado. Las destructivas llevan respaldo previo verificado.
5. **Cambios de emergencia**: se permiten sin revisión previa para contener un incidente; se revisan y documentan en 24 horas.
6. **Reversión**: cada despliegue identifica la imagen anterior para volver a ella.
7. Los documentos legales con cambios sustanciales suben su versión en `backend/internal/platform/legal` y `frontend/src/legal/version.ts`; la app vuelve a pedir la aceptación.
