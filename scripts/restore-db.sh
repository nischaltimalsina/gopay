#!/usr/bin/env bash
# Database restore script for Go Payment System
# Usage: ./restore-db.sh /path/to/backup.sql.gz [target_database]
#
# WARNING: This will DROP and recreate the target database.

set -euo pipefail

BACKUP_FILE="${1:?Usage: restore-db.sh <backup_file> [target_database]}"
DB_NAME="${2:-gopay}"
DB_HOST="${DB_HOST:-localhost}"
DB_PORT="${DB_PORT:-5432}"
DB_USER="${DB_USER:-gopay}"

if [ ! -f "${BACKUP_FILE}" ]; then
  echo "ERROR: Backup file not found: ${BACKUP_FILE}"
  exit 1
fi

echo "=== Go Payment Database Restore ==="
echo "Backup: ${BACKUP_FILE}"
echo "Target: ${DB_NAME}@${DB_HOST}:${DB_PORT}"
echo ""
echo "WARNING: This will DROP database '${DB_NAME}' and recreate it."
read -p "Continue? (yes/no): " CONFIRM
if [ "${CONFIRM}" != "yes" ]; then
  echo "Aborted."
  exit 0
fi

echo "Verifying backup integrity..."
pg_restore --list "${BACKUP_FILE}" > /dev/null
echo "Backup integrity: OK"

echo "Dropping existing database..."
PGPASSWORD="${DB_PASSWORD:?DB_PASSWORD is required}" dropdb \
  -h "${DB_HOST}" -p "${DB_PORT}" -U "${DB_USER}" \
  --if-exists "${DB_NAME}"

echo "Creating database..."
PGPASSWORD="${DB_PASSWORD}" createdb \
  -h "${DB_HOST}" -p "${DB_PORT}" -U "${DB_USER}" \
  "${DB_NAME}"

echo "Restoring from backup..."
PGPASSWORD="${DB_PASSWORD}" pg_restore \
  -h "${DB_HOST}" -p "${DB_PORT}" -U "${DB_USER}" \
  -d "${DB_NAME}" \
  --no-owner \
  --no-privileges \
  --clean \
  --if-exists \
  "${BACKUP_FILE}"

echo "=== Restore complete ==="
echo "Run 'SELECT COUNT(*) FROM float_accounts;' to verify data."
