#!/usr/bin/env bash
set -euo pipefail

PREFIX="${PREFIX:-/usr/local}"
ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"

if ! command -v go >/dev/null 2>&1; then
  echo "Go is required to install LazyVBox from source." >&2
  exit 1
fi

cd "$ROOT"
echo "Building LazyVBox from source..."
make build

target="${PREFIX}/bin"
echo "Installing to ${target}/lazyvbox"
mkdir -p "$target"
install -m 0755 bin/lazyvbox "${target}/lazyvbox"

echo "LazyVBox installed successfully."
echo "Run:"
echo "  ${target}/lazyvbox"
