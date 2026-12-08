#!/usr/bin/env bash
# pull-deploy.sh [version]
#
# Downloads the linux/amd64 release binary from GitHub Releases and installs
# it via install.sh. This is the pull-based deploy: the server initiates the
# download, so GitHub never holds credentials for the server.
#
#   ./pull-deploy.sh            # latest release
#   ./pull-deploy.sh v1.2.3     # a specific tag
#
# Environment:
#   TEXD_REPO             GitHub repo (default nkrasnov/texd)
#   TEXD_GITHUB_TOKEN     token for private repos (public repos need none)
#   TEXD_HEALTH_URL       forwarded to install.sh
set -euo pipefail

REPO="${TEXD_REPO:-nkrasnov/texd}"
VERSION="${1:-latest}"

AUTH=()
if [ -n "${TEXD_GITHUB_TOKEN:-}" ]; then
  AUTH=(-H "Authorization: Bearer $TEXD_GITHUB_TOKEN")
fi

if [ "$VERSION" = "latest" ]; then
  VERSION="$(curl -fsS "${AUTH[@]}" "https://api.github.com/repos/$REPO/releases/latest" \
    | sed -n 's/.*"tag_name": *"\([^"]*\)".*/\1/p')"
fi

URL="https://github.com/$REPO/releases/download/$VERSION/texd-linux-amd64"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

echo "pull-deploy.sh: downloading $URL"
curl -fL "${AUTH[@]}" -o "$TMP/texd" "$URL"
chmod +x "$TMP/texd"

sudo /opt/texd/install.sh "$VERSION" "$TMP/texd"
