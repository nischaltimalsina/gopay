#!/usr/bin/env bash
# Database backup script for Go Payment System
# Run via cron: 0 2 * * * /opt/gopay/scripts/backup-db.sh >> /var/log/gopay/backup.log 2>&1
#
# Prerequisites:
#   - pg_dump available (postgresql-client package)
#   - AWS CLI or s3cmd configured (optional, for off-site backup)
#   - Environment variables from .env

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BACKUP_DIR="${BACKUP_DIR:-/var/backups/gopay}"
RETENTION_DAYS="${RETENTION_DAYS:-30}"
TIMESTAMP=$(date +%Y%m%d_%H%M%S)

# Database connection (from environment or defaults)
DB_HOST="${DB_HOST:-localhost}"
DB_PORT="${DB_PORT:-5432}"
DB_USER="${DB_USER:-gopay}"
DB_NAME="${DB_NAME:-gopay}"

# S3 off-site backup (optional)
S3_BUCKET="${BACKUP_S3_BUCKET:-}"
S3_ENDPOINT="${BACKUP_S3_ENDPOINT:-}"

echo "=== Go Payment Database Backup ==="
echo "Timestamp: ${TIMESTAMP}"
echo "Database: ${DB_NAME}@${DB_HOST}:${DB_PORT}"

# Create backup directory
mkdir -p "${BACKUP_DIR}"

BACKUP_FILE="${BACKUP_DIR}/gopay_${TIMESTAMP}.sql.gz"

# Dump database (compressed)
echo "Creating backup: ${BACKUP_FILE}"
PGPASSWORD="${DB_PASSWORD:?DB_PASSWORD is required}" pg_dump \
  -h "${DB_HOST}" \
  -p "${DB_PORT}" \
  -U "${DB_USER}" \
  -d "${DB_NAME}" \
  --format=custom \
  --compress=9 \
  --no-owner \
  --no-privileges \
  -f "${BACKUP_FILE}"

BACKUP_SIZE=$(du -h "${BACKUP_FILE}" | cut -f1)
echo "Backup created: ${BACKUP_SIZE}"

# Verify backup integrity
echo "Verifying backup integrity..."
pg_restore --list "${BACKUP_FILE}" > /dev/null
echo "Backup integrity: OK"

# Upload to S3 (if configured)
if [ -n "${S3_BUCKET}" ]; then
  echo "Uploading to S3: s3://${S3_BUCKET}/backups/"
  S3_ARGS=""
  if [ -n "${S3_ENDPOINT}" ]; then
    S3_ARGS="--endpoint-url ${S3_ENDPOINT}"
  fi
  aws s3 cp ${S3_ARGS} "${BACKUP_FILE}" "s3://${S3_BUCKET}/backups/$(basename "${BACKUP_FILE}")"
  echo "S3 upload: OK"
else
  echo "S3 backup: SKIPPED (BACKUP_S3_BUCKET not set)"
fi

# Clean up old local backups
echo "Cleaning backups older than ${RETENTION_DAYS} days..."
DELETED=$(find "${BACKUP_DIR}" -name "gopay_*.sql.gz" -mtime "+${RETENTION_DAYS}" -delete -print | wc -l)
echo "Deleted ${DELETED} old backup(s)"

echo "=== Backup complete ==="
echo ""
