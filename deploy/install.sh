#!/usr/bin/env bash
# install.sh <version> <binary-path>
#
# Installs <binary-path> into /opt/texd/releases/<version>/texd, atomically
# repoints the /opt/texd/current symlink, restarts the service, and rolls back
# to the previous release if the health check fails.
#
# Overridable via environment:
#   TEXD_BASE        base directory            (default /opt/texd)
#   TEXD_SERVICE     systemd unit name         (default texd)
#   TEXD_HEALTH_URL  health check URL          (default http://127.0.0.1:8080/healthz)
set -euo pipefail

VERSION="${1:?usage: install.sh <version> <binary-path>}"
BINARY="${2:?usage: install.sh <version> <binary-path>}"

BASE="${TEXD_BASE:-/opt/texd}"
SERVICE="${TEXD_SERVICE:-texd}"
HEALTH_URL="${TEXD_HEALTH_URL:-http://127.0.0.1:8080/healthz}"
RELEASE_DIR="$BASE/releases/$VERSION"
CURRENT="$BASE/current"

mkdir -p "$RELEASE_DIR"
install -m 0755 "$BINARY" "$RELEASE_DIR/texd"

PREVIOUS=""
if [ -L "$CURRENT" ]; then
  PREVIOUS="$(readlink -f "$CURRENT")"
fi

rollback() {
  echo "install.sh: rolling back to ${PREVIOUS:-<none>}" >&2
  if [ -n "$PREVIOUS" ]; then
    ln -sfn "$PREVIOUS" "$CURRENT"
  fi
  systemctl restart "$SERVICE" || true
}

ln -sfn "$RELEASE_DIR" "$CURRENT"

if ! systemctl restart "$SERVICE"; then
  rollback
  exit 1
fi

for _ in $(seq 1 20); do
  if curl -fsS "$HEALTH_URL" >/dev/null 2>&1; then
    echo "install.sh: deployed $VERSION"
    exit 0
  fi
  sleep 1
done

rollback
exit 1
