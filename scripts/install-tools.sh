#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(git rev-parse --show-toplevel)"
BIN_DIR="$ROOT_DIR/.bin"
mkdir -p "$BIN_DIR"

TOOLS=("$@")
if [ ${#TOOLS[@]} -eq 0 ]; then
  TOOLS=(lefthook wails nfpm)
fi

for tool in "${TOOLS[@]}"; do
  case "$tool" in
  lefthook)
    echo "==> Installing lefthook..."
    GOBIN="$BIN_DIR" go install github.com/evilmartians/lefthook/v2@latest
    ;;
  wails)
    echo "==> Installing wails CLI..."
    WAILS_VER="$(go list -m -f '{{.Version}}' github.com/wailsapp/wails/v2 2>/dev/null | head -n1 || echo "")"
    echo "    Using wails CLI version: ${WAILS_VER}"
    GOBIN="$BIN_DIR" go install "github.com/wailsapp/wails/v2/cmd/wails@${WAILS_VER}"
    ;;
  nfpm)
    echo "==> Installing nfpm..."
    # v2.49.0+ requires Go 1.27.4, while go.mod targets Go 1.27.3.
    NFPM_VERSION="${NFPM_VERSION:-v2.48.0}"
    GOBIN="$BIN_DIR" go install "github.com/goreleaser/nfpm/v2/cmd/nfpm@${NFPM_VERSION}"
    ;;
  *)
    echo "==> Error: Unknown tool '$tool'" >&2
    echo "Supported: lefthook wails nfpm" >&2
    exit 1
    ;;
  esac
done
