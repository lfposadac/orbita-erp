# Política de respaldo y recuperación

> Plantilla. Versión [1.0].

| Parámetro | Valor propuesto |
| --- | --- |
| RPO (pérdida máxima de datos) | 24 horas |
| RTO (tiempo máximo de recuperación) | 4 horas |
| Frecuencia | Diaria (03:00 hora de Colombia) |
| Retención | 30 días |
| Cifrado | AES-256 con clave fuera del servidor de base de datos |
| Ubicación | Almacenamiento de otro proveedor o región que la base |
| Prueba de restauración | Mensual automática; simulacro completo trimestral |

## Procedimiento

```bash
# Respaldo (cron diario)
BACKUP_DIR=/srv/orbita/backups BACKUP_KEY_FILE=/etc/orbita/backup.key \
  DATABASE_URL=postgres://... scripts/backup/backup.sh

# Prueba de restauración (en una base temporal, no toca producción)
BACKUP_KEY_FILE=/etc/orbita/backup.key ADMIN_URL=postgres://...@host/postgres \
  scripts/backup/restore-test.sh /srv/orbita/backups/orbita-<fecha>.dump.enc
```

- La clave de respaldos se guarda en el gestor de secretos y en un segundo lugar. Sin ella, los respaldos no sirven.
- Cada prueba de restauración deja registro: fecha, archivo, conteos obtenidos y quién la hizo.
- Si se elimina una empresa, sus datos desaparecen de los respaldos al cumplirse la retención (30 días), como lo dice la política de privacidad.
- La demo pública no tiene respaldos: sus datos son ficticios y se recrean al arrancar.
