#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

GO_BIN="$(command -v go || true)"
if [[ -z "$GO_BIN" && -x "/usr/local/go/bin/go" ]]; then
  GO_BIN="/usr/local/go/bin/go"
fi
if [[ -z "$GO_BIN" ]]; then
  echo "Erro: compilador 'go' não encontrado no PATH nem em /usr/local/go/bin/go." >&2
  exit 1
fi

DIST_DIR="dist"
APP_NAME="magicword"
MINGW_CC="x86_64-w64-mingw32-gcc"

usage() {
  cat <<EOF
Uso: ./scripts/build.sh <comando>

Comandos:
  linux      Compila binário único para Linux (dist/${APP_NAME}-linux-amd64)
  windows    Cross-compila .exe único para Windows (dist/${APP_NAME}-windows-amd64.exe)
  all        Compila para Linux e Windows
  run        Executa a aplicação diretamente (go run .)
  vet        Executa go vet
  slice      Reprocessa spritesheet.jpg mantendo frame_01..03.png
  clean      Remove a pasta dist/
EOF
}

build_linux() {
  mkdir -p "$DIST_DIR"
  echo "==> Compilando Linux (amd64)..."
  GOOS=linux GOARCH=amd64 CGO_ENABLED=1 "$GO_BIN" build -ldflags="-s -w" -o "${DIST_DIR}/${APP_NAME}-linux-amd64" .
  ls -lh "${DIST_DIR}/${APP_NAME}-linux-amd64"
}

build_windows() {
  if ! command -v "$MINGW_CC" >/dev/null 2>&1; then
    echo "Erro: '$MINGW_CC' não encontrado para cross-compilation Windows." >&2
    echo "Instale no Debian/Ubuntu com: sudo apt install gcc-mingw-w64-x86-64" >&2
    exit 1
  fi
  mkdir -p "$DIST_DIR"
  if command -v x86_64-w64-mingw32-windres >/dev/null 2>&1 && [[ -f assets/icon.ico ]]; then
    x86_64-w64-mingw32-windres scripts/windows_icon.rc -O coff -o rsrc_windows_amd64.syso
  fi
  echo "==> Compilando Windows (amd64, sem console)..."
  GOOS=windows GOARCH=amd64 CGO_ENABLED=1 CC="$MINGW_CC" "$GO_BIN" build -ldflags="-s -w -H=windowsgui" -o "${DIST_DIR}/${APP_NAME}-windows-amd64.exe" .
  rm -f rsrc_windows_amd64.syso
  ls -lh "${DIST_DIR}/${APP_NAME}-windows-amd64.exe"
}

CMD="${1:-linux}"
case "$CMD" in
  linux)
    build_linux
    ;;
  windows)
    build_windows
    ;;
  all)
    build_linux
    build_windows
    ;;
  run)
    "$GO_BIN" run .
    ;;
  vet)
    "$GO_BIN" vet .
    ;;
  slice)
    "$GO_BIN" run scripts/slice_spritesheet.go
    rm -f assets/frame_04.png assets/frame_05.png
    ls -lh assets/frame_*.png
    ;;
  clean)
    rm -rf "$DIST_DIR"
    echo "Pasta ${DIST_DIR}/ removida."
    ;;
  -h|--help|help)
    usage
    ;;
  *)
    echo "Comando desconhecido: $CMD" >&2
    usage
    exit 1
    ;;
esac
