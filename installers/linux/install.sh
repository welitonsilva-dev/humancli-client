#!/bin/sh
set -e

REPO="weliton/humancli-client"
BINARY="humancli"
INSTALL_DIR="/usr/local/bin"

# cores
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

info()    { printf "${GREEN}[humancli]${NC} %s\n" "$1"; }
warn()    { printf "${YELLOW}[humancli]${NC} %s\n" "$1"; }
error()   { printf "${RED}[humancli]${NC} %s\n" "$1" >&2; exit 1; }

# detecta arquitetura
detect_arch() {
    ARCH=$(uname -m)
    case $ARCH in
        x86_64)  echo "amd64" ;;
        aarch64) echo "arm64" ;;
        armv7l)  echo "arm"   ;;
        *) error "Arquitetura não suportada: $ARCH" ;;
    esac
}

# detecta versão mais recente no GitHub
latest_version() {
    curl -sf "https://api.github.com/repos/${REPO}/releases/latest" \
        | grep '"tag_name"' \
        | sed 's/.*"tag_name": *"\(.*\)".*/\1/'
}

main() {
    info "Instalando humancli..."

    # verifica dependências
    command -v curl  >/dev/null 2>&1 || error "curl não encontrado. Instale curl e tente novamente."
    command -v tar   >/dev/null 2>&1 || error "tar não encontrado."

    ARCH=$(detect_arch)
    VERSION=$(latest_version)

    if [ -z "$VERSION" ]; then
        error "Não foi possível detectar a versão mais recente. Verifique sua conexão."
    fi

    info "Versão: $VERSION | Arch: $ARCH"

    # URL do release
    URL="https://github.com/${REPO}/releases/download/${VERSION}/humancli-linux-${ARCH}.tar.gz"
    TMP=$(mktemp -d)

    info "Baixando..."
    curl -fsSL "$URL" -o "$TMP/humancli.tar.gz" || error "Falha ao baixar. URL: $URL"

    tar -xzf "$TMP/humancli.tar.gz" -C "$TMP"

    # instala (tenta sem sudo primeiro)
    if [ -w "$INSTALL_DIR" ]; then
        mv "$TMP/$BINARY" "$INSTALL_DIR/$BINARY"
    else
        warn "Permissão necessária para instalar em $INSTALL_DIR"
        sudo mv "$TMP/$BINARY" "$INSTALL_DIR/$BINARY"
    fi

    chmod +x "$INSTALL_DIR/$BINARY"
    rm -rf "$TMP"

    info "Instalado em $INSTALL_DIR/$BINARY"
    info "Execute 'humancli init' para configurar."
    echo ""
    echo "  humancli init"
    echo ""
}

main
