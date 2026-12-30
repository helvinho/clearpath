#!/usr/bin/env sh
set -eu

REPO="helvinho/clearpath"
INSTALL_DIR="${CLEARPATH_INSTALL_DIR:-$HOME/.local/bin}"
BIN_PATH="$INSTALL_DIR/clearpath"

detect_os() {
  case "$(uname -s)" in
    Darwin) echo "darwin" ;;
    Linux) echo "linux" ;;
    *)
      echo "Sistema operacional não suportado por este script: $(uname -s)" >&2
      exit 1
      ;;
  esac
}

detect_arch() {
  case "$(uname -m)" in
    x86_64|amd64) echo "amd64" ;;
    arm64|aarch64) echo "arm64" ;;
    *)
      echo "Arquitetura não suportada: $(uname -m)" >&2
      exit 1
      ;;
  esac
}

ensure_path() {
  case ":$PATH:" in
    *":$INSTALL_DIR:"*) return 0 ;;
  esac
  PROFILE=""
  if [ -f "$HOME/.zshrc" ] || [ "$(basename "${SHELL:-}")" = "zsh" ]; then
    PROFILE="$HOME/.zshrc"
  elif [ -f "$HOME/.bashrc" ]; then
    PROFILE="$HOME/.bashrc"
  else
    PROFILE="$HOME/.profile"
  fi
  LINE="export PATH=\"$INSTALL_DIR:\$PATH\""
  if [ ! -f "$PROFILE" ] || ! grep -Fq "$INSTALL_DIR" "$PROFILE"; then
    printf '\n# Clear Path\n%s\n' "$LINE" >> "$PROFILE"
    echo "Adicionado $INSTALL_DIR ao PATH em $PROFILE"
  fi
}

OS="$(detect_os)"
ARCH="$(detect_arch)"
ARCHIVE="clearpath_${OS}_${ARCH}.tar.gz"
URL="https://github.com/${REPO}/releases/latest/download/${ARCHIVE}"
TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

mkdir -p "$INSTALL_DIR"

echo "▸ Instalando Clear Path (${OS}/${ARCH})..."
DOWNLOADED=0
if command -v curl >/dev/null 2>&1; then
  if curl -fsSL "$URL" -o "$TMP_DIR/$ARCHIVE" 2>/dev/null; then
    DOWNLOADED=1
  fi
elif command -v wget >/dev/null 2>&1; then
  if wget -qO "$TMP_DIR/$ARCHIVE" "$URL" 2>/dev/null; then
    DOWNLOADED=1
  fi
fi

if [ "$DOWNLOADED" -eq 1 ]; then
  tar -xzf "$TMP_DIR/$ARCHIVE" -C "$TMP_DIR"
  mv "$TMP_DIR/clearpath" "$BIN_PATH"
  chmod +x "$BIN_PATH"
  echo "✓ Binário baixado de GitHub Releases."
elif command -v go >/dev/null 2>&1; then
  echo "Nenhuma release encontrada ainda — compilando localmente com Go..."
  if [ -f "./go.mod" ] && grep -q "github.com/helvinho/clearpath" "./go.mod"; then
    go build -o "$BIN_PATH" ./cmd/clearpath
  else
    git clone --depth=1 "https://github.com/${REPO}.git" "$TMP_DIR/src"
    (cd "$TMP_DIR/src" && go build -o "$BIN_PATH" ./cmd/clearpath)
  fi
  chmod +x "$BIN_PATH"
  echo "✓ Binário compilado localmente com sucesso."
else
  echo "Não foi possível baixar uma release e o Go não está instalado." >&2
  echo "Aguarde a publicação da primeira release ou instale o Go (https://go.dev/dl/) e tente novamente." >&2
  exit 1
fi

ensure_path
"$BIN_PATH" setup
