#!/usr/bin/env bash
set -euo pipefail

REPO="${LAZYVBOX_REPO:-Eduardo-Aguilar-21/lazyvbox}"
BINARY="lazyvbox"

if [[ $# -gt 0 ]]; then
  VERSION="${VERSION:-$1}"
else
  VERSION="${VERSION:-}"
fi

os="$(uname -s | tr '[:upper:]' '[:lower:]')"
case "$os" in
  linux) ;;
  *)
    echo "LazyVBox currently supports Linux installers only. Detected: $os" >&2
    exit 1
    ;;
esac

arch="$(uname -m)"
case "$arch" in
  x86_64|amd64) arch="amd64" ;;
  aarch64|arm64) arch="arm64" ;;
  *)
    echo "Unsupported architecture: $arch" >&2
    echo "Supported architectures: amd64, arm64" >&2
    exit 1
    ;;
esac

if [[ -n "${INSTALL_DIR:-}" ]]; then
  install_dir="$INSTALL_DIR"
elif [[ "$(id -u)" -eq 0 ]]; then
  install_dir="/usr/local/bin"
else
  install_dir="$HOME/.local/bin"
fi

asset="lazyvbox-linux-${arch}"
tmpdir="$(mktemp -d)"
trap 'rm -rf "$tmpdir"' EXIT

if [[ -n "${LAZYVBOX_BASE_URL:-}" ]]; then
  base_url="${LAZYVBOX_BASE_URL}"
elif [[ -n "$VERSION" ]]; then
  base_url="https://github.com/${REPO}/releases/download/${VERSION}"
else
  base_url="https://github.com/${REPO}/releases/latest/download"
fi

echo "Installing LazyVBox from ${REPO}"
if [[ -n "$VERSION" ]]; then
  echo "Version: $VERSION"
else
  echo "Version: latest release"
fi
echo "Platform: linux/${arch}"

curl -fsSL "${base_url}/${asset}" -o "${tmpdir}/${asset}"
curl -fsSL "${base_url}/checksums.txt" -o "${tmpdir}/checksums.txt"

(
  cd "$tmpdir"
  if ! grep -E "(^|[[:space:]])${asset}$" checksums.txt >/dev/null; then
    echo "checksums.txt does not contain ${asset}" >&2
    exit 1
  fi
  grep -E "(^|[[:space:]])${asset}$" checksums.txt | sha256sum -c -
)

mkdir -p "$install_dir"
install -m 0755 "${tmpdir}/${asset}" "${install_dir}/${BINARY}"

case ":$PATH:" in
  *":${install_dir}:"*) ;;
  *)
    echo "Warning: ${install_dir} is not in PATH." >&2
    echo "Add it to PATH or run LazyVBox with: ${install_dir}/${BINARY}" >&2
    ;;
esac

echo "LazyVBox installed successfully."
echo "Run:"
echo "  lazyvbox"
