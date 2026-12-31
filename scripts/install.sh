#!/usr/bin/env sh
set -eu

REPO="helvinho/clearpath"
INSTALL_DIR="${CLEARPATH_INSTALL_DIR:-$HOME/.local/bin}"
BIN_PATH="$INSTALL_DIR/clearpath"

# Bilingual messages: Portuguese for pt* locales, English otherwise.
case "${LC_ALL:-${LC_MESSAGES:-${LANG:-}}}" in
  pt*|PT*) PT=1 ;;
  *) PT=0 ;;
esac

if [ "$PT" -eq 1 ]; then
  MSG_UNSUPPORTED_OS="Sistema operacional não suportado por este script: %s"
  MSG_UNSUPPORTED_ARCH="Arquitetura não suportada: %s"
  MSG_PATH_ADDED="Adicionado %s ao PATH em %s"
  MSG_INSTALLING="▸ Instalando Clear Path (%s/%s)..."
  MSG_DOWNLOADED="✓ Binário baixado de GitHub Releases."
  MSG_CHECKSUM_OK="✓ Checksum SHA-256 verificado."
  MSG_CHECKSUMS_MISSING="Não foi possível obter checksums.txt da release; abortando por segurança."
  MSG_CHECKSUM_ENTRY="Checksum SHA-256 não encontrado para %s em checksums.txt; abortando."
  MSG_NO_SHA_TOOL="Nenhuma ferramenta de SHA-256 encontrada (sha256sum, shasum ou openssl); abortando."
  MSG_CHECKSUM_MISMATCH="Checksum SHA-256 inválido para %s (esperado %s, obtido %s); abortando."
  MSG_BUILDING="Nenhuma release encontrada ainda — compilando localmente com Go..."
  MSG_BUILT="✓ Binário compilado localmente com sucesso."
  MSG_BUILD_FAILED_1="Não foi possível baixar uma release e o Go não está instalado."
  MSG_BUILD_FAILED_2="Aguarde a publicação da primeira release ou instale o Go (https://go.dev/dl/) e tente novamente."
else
  MSG_UNSUPPORTED_OS="Operating system not supported by this script: %s"
  MSG_UNSUPPORTED_ARCH="Unsupported architecture: %s"
  MSG_PATH_ADDED="Added %s to PATH in %s"
  MSG_INSTALLING="▸ Installing Clear Path (%s/%s)..."
  MSG_DOWNLOADED="✓ Binary downloaded from GitHub Releases."
  MSG_CHECKSUM_OK="✓ SHA-256 checksum verified."
  MSG_CHECKSUMS_MISSING="Could not fetch checksums.txt from the release; aborting for safety."
  MSG_CHECKSUM_ENTRY="SHA-256 checksum for %s not found in checksums.txt; aborting."
  MSG_NO_SHA_TOOL="No SHA-256 tool found (sha256sum, shasum or openssl); aborting."
  MSG_CHECKSUM_MISMATCH="SHA-256 checksum mismatch for %s (expected %s, got %s); aborting."
  MSG_BUILDING="No release found yet — building locally with Go..."
  MSG_BUILT="✓ Binary built locally successfully."
  MSG_BUILD_FAILED_1="Could not download a release and Go is not installed."
  MSG_BUILD_FAILED_2="Wait for the first release to be published or install Go (https://go.dev/dl/) and try again."
fi

say() {
  # shellcheck disable=SC2059 # messages are our own printf templates
  printf '%s\n' "$1"
}

detect_os() {
  case "$(uname -s)" in
    Darwin) echo "darwin" ;;
    Linux) echo "linux" ;;
    *)
      # shellcheck disable=SC2059
      printf "$MSG_UNSUPPORTED_OS\n" "$(uname -s)" >&2
      exit 1
      ;;
  esac
}

detect_arch() {
  case "$(uname -m)" in
    x86_64|amd64) echo "amd64" ;;
    arm64|aarch64) echo "arm64" ;;
    *)
      # shellcheck disable=SC2059
      printf "$MSG_UNSUPPORTED_ARCH\n" "$(uname -m)" >&2
      exit 1
      ;;
  esac
}

download() {
  url="$1"
  dest="$2"
  if command -v curl >/dev/null 2>&1; then
    curl -fsSL "$url" -o "$dest" 2>/dev/null
  elif command -v wget >/dev/null 2>&1; then
    wget -qO "$dest" "$url" 2>/dev/null
  else
    return 1
  fi
}

sha256_of() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | awk '{print $1}'
  elif command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$1" | awk '{print $1}'
  elif command -v openssl >/dev/null 2>&1; then
    openssl dgst -sha256 "$1" | awk '{print $NF}'
  else
    return 1
  fi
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
    # shellcheck disable=SC2059
    printf "$MSG_PATH_ADDED\n" "$INSTALL_DIR" "$PROFILE"
  fi
}

OS="$(detect_os)"
ARCH="$(detect_arch)"
ARCHIVE="clearpath_${OS}_${ARCH}.tar.gz"
RELEASE_BASE="https://github.com/${REPO}/releases/latest/download"
URL="${RELEASE_BASE}/${ARCHIVE}"
CHECKSUMS_URL="${RELEASE_BASE}/checksums.txt"
TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

mkdir -p "$INSTALL_DIR"

# shellcheck disable=SC2059
printf "$MSG_INSTALLING\n" "$OS" "$ARCH"
DOWNLOADED=0
if download "$URL" "$TMP_DIR/$ARCHIVE"; then
  DOWNLOADED=1
fi

if [ "$DOWNLOADED" -eq 1 ]; then
  # Integrity check: never extract a release archive that does not match the
  # published SHA-256 in checksums.txt.
  if ! download "$CHECKSUMS_URL" "$TMP_DIR/checksums.txt"; then
    say "$MSG_CHECKSUMS_MISSING" >&2
    exit 1
  fi
  EXPECTED="$(awk -v f="$ARCHIVE" '{name=$2; sub(/^\*/, "", name); if (name == f) {print $1; exit}}' "$TMP_DIR/checksums.txt")"
  if [ -z "$EXPECTED" ]; then
    # shellcheck disable=SC2059
    printf "$MSG_CHECKSUM_ENTRY\n" "$ARCHIVE" >&2
    exit 1
  fi
  if ! ACTUAL="$(sha256_of "$TMP_DIR/$ARCHIVE")" || [ -z "$ACTUAL" ]; then
    say "$MSG_NO_SHA_TOOL" >&2
    exit 1
  fi
  EXPECTED_LC="$(printf '%s' "$EXPECTED" | tr 'A-F' 'a-f')"
  ACTUAL_LC="$(printf '%s' "$ACTUAL" | tr 'A-F' 'a-f')"
  if [ "$EXPECTED_LC" != "$ACTUAL_LC" ]; then
    # shellcheck disable=SC2059
    printf "$MSG_CHECKSUM_MISMATCH\n" "$ARCHIVE" "$EXPECTED_LC" "$ACTUAL_LC" >&2
    exit 1
  fi
  say "$MSG_CHECKSUM_OK"

  tar -xzf "$TMP_DIR/$ARCHIVE" -C "$TMP_DIR"
  mv "$TMP_DIR/clearpath" "$BIN_PATH"
  chmod +x "$BIN_PATH"
  say "$MSG_DOWNLOADED"
elif command -v go >/dev/null 2>&1; then
  say "$MSG_BUILDING"
  if [ -f "./go.mod" ] && grep -q "github.com/helvinho/clearpath" "./go.mod"; then
    go build -o "$BIN_PATH" ./cmd/clearpath
  else
    git clone --depth=1 "https://github.com/${REPO}.git" "$TMP_DIR/src"
    (cd "$TMP_DIR/src" && go build -o "$BIN_PATH" ./cmd/clearpath)
  fi
  chmod +x "$BIN_PATH"
  say "$MSG_BUILT"
else
  say "$MSG_BUILD_FAILED_1" >&2
  say "$MSG_BUILD_FAILED_2" >&2
  exit 1
fi

ensure_path
"$BIN_PATH" setup
