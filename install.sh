#!/bin/sh
# isitup CLI installer — macOS & Linux
#
#   curl -fsSL https://isitup.now/install.sh | sh
#
# Detects OS/arch, downloads the matching release archive from
# GitHub Releases, verifies its checksum, and installs the binary to
# INSTALL_DIR (defaults to /usr/local/bin, falls back to ~/.local/bin
# if that's not writable without sudo and sudo isn't available).
#
# Override the version with:
#   curl -fsSL https://isitup.now/install.sh | ISITUP_VERSION=v1.2.0 sh

set -eu

REPO="isitup-now/isitup-cli"
BINARY="isitup"

log() { printf '%s\n' "$*" >&2; }
die() { log "error: $*"; exit 1; }

detect_os() {
  case "$(uname -s)" in
    Linux)  echo "linux" ;;
    Darwin) echo "darwin" ;;
    *) die "unsupported OS: $(uname -s). See https://isitup.now/cli for manual install." ;;
  esac
}

detect_arch() {
  case "$(uname -m)" in
    x86_64|amd64) echo "amd64" ;;
    arm64|aarch64) echo "arm64" ;;
    *) die "unsupported architecture: $(uname -m)" ;;
  esac
}

OS="$(detect_os)"
ARCH="$(detect_arch)"

VERSION="${ISITUP_VERSION:-}"
if [ -z "$VERSION" ]; then
  VERSION="$(curl -fsSL "https://api.github.com/repos/${REPO}/releases/latest" \
    | grep '"tag_name":' | sed -E 's/.*"([^"]+)".*/\1/')"
fi
[ -n "$VERSION" ] || die "could not determine the latest version — pass ISITUP_VERSION=vX.Y.Z explicitly"

ARCHIVE="${BINARY}_${OS}_${ARCH}.tar.gz"
BASE_URL="https://github.com/${REPO}/releases/download/${VERSION}"

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

log "Downloading isitup ${VERSION} for ${OS}/${ARCH}..."
curl -fsSL "${BASE_URL}/${ARCHIVE}" -o "${TMP_DIR}/${ARCHIVE}" \
  || die "download failed — check that ${VERSION} exists at https://github.com/${REPO}/releases"

curl -fsSL "${BASE_URL}/checksums.txt" -o "${TMP_DIR}/checksums.txt" 2>/dev/null || true
if [ -f "${TMP_DIR}/checksums.txt" ]; then
  log "Verifying checksum..."
  EXPECTED="$(grep " ${ARCHIVE}\$" "${TMP_DIR}/checksums.txt" | awk '{print $1}')"
  if [ -n "$EXPECTED" ]; then
    if command -v sha256sum >/dev/null 2>&1; then
      ACTUAL="$(sha256sum "${TMP_DIR}/${ARCHIVE}" | awk '{print $1}')"
    elif command -v shasum >/dev/null 2>&1; then
      ACTUAL="$(shasum -a 256 "${TMP_DIR}/${ARCHIVE}" | awk '{print $1}')"
    else
      log "warning: no sha256sum/shasum found, skipping checksum verification"
      ACTUAL="$EXPECTED"
    fi
    [ "$EXPECTED" = "$ACTUAL" ] || die "checksum mismatch — the download may be corrupted or tampered with"
  fi
fi

tar -xzf "${TMP_DIR}/${ARCHIVE}" -C "$TMP_DIR" "$BINARY"

# Prefer /usr/local/bin; fall back to ~/.local/bin if we can't write
# there and don't have sudo (e.g. no admin rights on a shared box).
INSTALL_DIR="/usr/local/bin"
if [ ! -w "$INSTALL_DIR" ]; then
  if command -v sudo >/dev/null 2>&1; then
    log "Installing to ${INSTALL_DIR} (requires sudo)..."
    sudo mv "${TMP_DIR}/${BINARY}" "${INSTALL_DIR}/${BINARY}"
    sudo chmod +x "${INSTALL_DIR}/${BINARY}"
  else
    INSTALL_DIR="${HOME}/.local/bin"
    mkdir -p "$INSTALL_DIR"
    mv "${TMP_DIR}/${BINARY}" "${INSTALL_DIR}/${BINARY}"
    chmod +x "${INSTALL_DIR}/${BINARY}"
    log ""
    log "Installed to ${INSTALL_DIR}, which may not be on your PATH."
    log "Add this to your shell profile if 'isitup' isn't found:"
    log "  export PATH=\"\$HOME/.local/bin:\$PATH\""
  fi
else
  mv "${TMP_DIR}/${BINARY}" "${INSTALL_DIR}/${BINARY}"
  chmod +x "${INSTALL_DIR}/${BINARY}"
fi

log ""
log "isitup ${VERSION} installed to ${INSTALL_DIR}/${BINARY}"
log "Try it: isitup check example.com"
