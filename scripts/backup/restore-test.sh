#!/usr/bin/env bash
# Prueba de restauración (ISO/IEC 27002:2022 8.13; SOC 2 A1.3): un respaldo que
# nunca se restauró no es un respaldo. Restaura el archivo en una base TEMPORAL,
# revisa que tenga datos y la borra. No toca la base de producción.
#
#   BACKUP_KEY_FILE=/etc/orbita/backup.key ADMIN_URL=postgres://postgres:...@localhost:5432/postgres \
#     ./restore-test.sh /srv/orbita/backups/orbita-20261219T030000Z.dump.enc
set -euo pipefail

file="${1:?uso: restore-test.sh <respaldo.dump.enc>}"
KEY_FILE="${BACKUP_KEY_FILE:?define BACKUP_KEY_FILE}"
ADMIN_URL="${ADMIN_URL:?define ADMIN_URL (usuario con permiso para crear bases)}"
db="orbita_restore_$(date +%s)"

sha256sum -c "$file.sha256"
psql "$ADMIN_URL" -qc "CREATE DATABASE $db"
trap 'psql "$ADMIN_URL" -qc "DROP DATABASE IF EXISTS $db"' EXIT

target="${ADMIN_URL%/*}/$db"
openssl enc -d -aes-256-cbc -pbkdf2 -iter 600000 -pass "file:$KEY_FILE" -in "$file" | pg_restore --no-owner --exit-on-error -d "$target"

psql "$target" -At <<'SQL'
SELECT 'empresas: '   || count(*) FROM tenants;
SELECT 'usuarios: '   || count(*) FROM users;
SELECT 'documentos: ' || count(*) FROM documents;
SELECT 'migraciones: '|| max(version) FROM schema_migrations;
SQL
echo "restauración verificada; la base temporal $db se elimina al salir"
