# Registro de decisiones de arquitectura (ADR)

Cada ADR documenta una decisión importante: el contexto, lo que se decidió, las alternativas y sus consecuencias. Formato basado en [Michael Nygard](https://cognitect.com/blog/2011/11/15/documenting-architecture-decisions).

| # | Decisión | Estado |
| --- | --- | --- |
| [0001](0001-monolito-modular.md) | Monolito modular en Go | Aceptada |
| [0002](0002-multitenancy-esquema-compartido.md) | Multiempresa con esquema compartido y `tenant_id` | Aceptada |
| [0003](0003-dinero-en-postgres.md) | Importes calculados con `numeric` en PostgreSQL | Aceptada |
| [0004](0004-ia-agnostica-de-proveedor.md) | IA a través del protocolo compatible con OpenAI | Aceptada |
| [0005](0005-inventario-con-bloqueos.md) | Inventario como libro de movimientos con bloqueos de fila | Aceptada |
| [0006](0006-spa-y-jwt.md) | SPA en React con JWT Bearer | Aceptada; sesión reemplazada por 0008 |
| [0007](0007-app-movil-expo.md) | App móvil con React Native y Expo | Aceptada; tipos compartidos desde 0012 |
| [0008](0008-access-y-refresh-tokens.md) | Access token corto + refresh token rotativo | Aceptada |
| [0009](0009-i18n-msgid.md) | Internacionalización con el texto español como clave | Aceptada |
| [0010](0010-mfa-totp.md) | Verificación en dos pasos con TOTP y secretos cifrados | Aceptada |
| [0011](0011-privacidad-y-documentos-legales.md) | Privacidad por diseño y documentos legales versionados | Aceptada |
| [0012](0012-contrato-openapi.md) | Contrato OpenAPI y cliente compartido para la web y la app | Aceptada |
| [0013](0013-compras-y-costo-promedio.md) | Compras: proveedor como contacto y costo promedio ponderado | Aceptada |
| [0014](0014-facturacion-electronica-dian.md) | Facturación electrónica: Órbita genera, un proveedor autorizado firma y transmite | Aceptada |

Para una decisión nueva, copia la estructura de cualquier ADR con el siguiente número. Un ADR aceptado no se edita: si la decisión cambia, se escribe otro que lo reemplace.
