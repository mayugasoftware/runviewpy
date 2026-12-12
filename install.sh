#!/usr/bin/env bash
set -euo pipefail

REPO="https://github.com/mayugasoftware/runviewpy"
LATEST_URL="$(curl -fsSL -o /dev/null -w '%{url_effective}' "${REPO}/releases/latest")"
TAG="${LATEST_URL##*/}"
VERSION="${TAG#v}"

OS_RAW="$(uname -s)"
ARCH_RAW="$(uname -m)"

case "$OS_RAW" in
    Linux)  GOOS="linux" ;;
    Darwin) GOOS="darwin" ;;
    *)
        echo "Unsupported OS for install.sh: $OS_RAW" >&2
        exit 1
        ;;
esac

case "$ARCH_RAW" in
    x86_64|amd64) GOARCH="amd64" ;;
    arm64|aarch64) GOARCH="arm64" ;;
    *)
        echo "Unsupported architecture: $ARCH_RAW" >&2
        exit 1
        ;;
esac

ARCHIVE="runview_${VERSION}_${GOOS}_${GOARCH}.tar.gz"
BASE_URL="${REPO}/releases/download/${TAG}"
TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

curl -fsSL "${BASE_URL}/${ARCHIVE}" -o "${TMP_DIR}/${ARCHIVE}"
tar -xzf "${TMP_DIR}/${ARCHIVE}" -C "$TMP_DIR"

if [ -w "/usr/local/bin" ]; then
    INSTALL_DIR="/usr/local/bin"
else
    INSTALL_DIR="${HOME}/.local/bin"
    mkdir -p "$INSTALL_DIR"
fi

install -m 0755 "${TMP_DIR}/runview" "${INSTALL_DIR}/runview"
echo "Installed runview ${VERSION} to ${INSTALL_DIR}/runview"