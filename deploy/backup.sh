#!/usr/bin/env bash
# backup.sh — nightly SQLite + assets backup with retention.
#
# Requires the sqlite3 CLI (dnf install -y sqlite).
#
# Environment:
#   TEXD_DATA_DIR              (default /var/lib/texd)
#   TEXD_BACKUP_DIR            (default /var/backups/texd)
#   TEXD_BACKUP_RETENTION_DAYS (default 14)
set -euo pipefail

DATA_DIR="${TEXD_DATA_DIR:-/var/lib/texd}"
BACKUP_DIR="${TEXD_BACKUP_DIR:-/var/backups/texd}"
RETENTION_DAYS="${TEXD_BACKUP_RETENTION_DAYS:-14}"
DATE="$(date +%F)"

mkdir -p "$BACKUP_DIR"

# ".backup" is the safe online backup method for a live SQLite database.
sqlite3 "$DATA_DIR/texd.db" ".backup '$BACKUP_DIR/texd-$DATE.db'"

if [ -d "$DATA_DIR/assets" ]; then
  tar -C "$DATA_DIR" -czf "$BACKUP_DIR/assets-$DATE.tar.gz" assets
fi

find "$BACKUP_DIR" -name 'texd-*.db' -mtime "+$RETENTION_DAYS" -delete
find "$BACKUP_DIR" -name 'assets-*.tar.gz' -mtime "+$RETENTION_DAYS" -delete

echo "backup.sh: wrote $BACKUP_DIR/texd-$DATE.db"
