#!/usr/bin/env bash
# Respaldo cifrado de PostgreSQL (ISO/IEC 27002:2022 8.13; SOC 2 A1.2).
#
#   BACKUP_DIR=/srv/orbita/backups BACKUP_KEY_FILE=/etc/orbita/backup.key ./backup.sh
#
# - pg_dump en formato custom (restaurable por tablas), comprimido.
# - Cifrado con AES-256 (openssl, PBKDF2) y una clave que vive FUERA del servidor
#   de base de datos y del repositorio. Sin la clave el respaldo no sirve: guárdala
#   en un gestor de secretos y en un segundo lugar físico.
# - Suma SHA-256 junto a cada archivo para detectar corrupción.
# - Retención: borra respaldos con más de RETENTION_DAYS días (30 por defecto).
#
# Con Docker Compose:  PGHOST no aplica; usa DUMP_CMD="docker compose exec -T db pg_dump -U orbita orbita"
set -euo pipefail

BACKUP_DIR="${BACKUP_DIR:?define BACKUP_DIR}"
KEY_FILE="${BACKUP_KEY_FILE:?define BACKUP_KEY_FILE (genera una con: openssl rand -base64 48 > backup.key; chmod 400 backup.key)}"
RETENTION_DAYS="${RETENTION_DAYS:-30}"
DUMP_CMD="${DUMP_CMD:-pg_dump --format=custom --no-owner ${DATABASE_URL:?define DATABASE_URL o DUMP_CMD}}"

[ -r "$KEY_FILE" ] || { echo "no se puede leer la clave $KEY_FILE" >&2; exit 1; }
umask 077
mkdir -p "$BACKUP_DIR"
stamp="$(date -u +%Y%m%dT%H%M%SZ)"
out="$BACKUP_DIR/orbita-$stamp.dump.enc"

# shellcheck disable=SC2086 # DUMP_CMD se expande a propósito en palabras
$DUMP_CMD | openssl enc -aes-256-cbc -salt -pbkdf2 -iter 600000 -pass "file:$KEY_FILE" -out "$out.partial"
mv "$out.partial" "$out"
sha256sum "$out" > "$out.sha256"

find "$BACKUP_DIR" -name 'orbita-*.dump.enc*' -type f -mtime +"$RETENTION_DAYS" -delete
echo "respaldo listo: $out ($(du -h "$out" | cut -f1))"
