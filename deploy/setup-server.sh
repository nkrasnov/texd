#!/usr/bin/env bash
# setup-server.sh — idempotent provisioning for a texd server (AlmaLinux).
#
# Run as root from within this deploy/ directory:
#   sudo ./setup-server.sh
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

echo "== installing packages =="
dnf install -y sqlite policycoreutils-python-utils

echo "== creating user and directories =="
id -u texd >/dev/null 2>&1 || useradd --system --home-dir /opt/texd --shell /usr/sbin/nologin texd
install -d -o texd -g texd /opt/texd/releases /var/lib/texd /var/backups/texd

echo "== installing deploy scripts =="
install -m 0755 "$SCRIPT_DIR/install.sh" /opt/texd/install.sh
install -m 0755 "$SCRIPT_DIR/pull-deploy.sh" /opt/texd/pull-deploy.sh
install -m 0755 "$SCRIPT_DIR/backup.sh" /opt/texd/backup.sh

echo "== installing systemd unit + env file =="
install -m 0644 "$SCRIPT_DIR/texd.service" /etc/systemd/system/texd.service
install -m 0644 "$SCRIPT_DIR/texd.env" /etc/texd/texd.env

echo "== installing backup cron =="
install -m 0644 "$SCRIPT_DIR/texd-backup.cron" /etc/cron.d/texd-backup

echo "== configuring firewall =="
firewall-cmd --permanent --add-service=http
firewall-cmd --permanent --add-service=https
firewall-cmd --reload

systemctl daemon-reload

cat <<'EOF'

Done. Next steps:
  1. Edit /etc/texd/texd.env and set TEXD_DOMAIN (required for autocert).
  2. Deploy the first binary:
       push:  run the "Deploy (push)" workflow, or
       pull:  sudo /opt/texd/pull-deploy.sh latest
  3. Enable the service:  systemctl enable --now texd
  4. Check it:            systemctl status texd
  5. Health:              curl -k https://127.0.0.1:443/healthz

See DEPLOY.md for the full runbook and SELinux notes.
EOF
