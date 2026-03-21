#!/bin/bash
# Gera o instalador .pkg para macOS.
# Executado pelo GitHub Actions após compilar o binário.
# Requer: pkgbuild e productbuild (incluídos no Xcode Command Line Tools)
set -e

VERSION=${1:-"0.1.0"}
ARCH=${2:-"amd64"}  # amd64 ou arm64
BINARY="dist/humancli-darwin-${ARCH}"
PKG_OUT="dist/humancli-${VERSION}-darwin-${ARCH}.pkg"
INSTALL_LOCATION="/usr/local/bin"

# cria estrutura de payload
PAYLOAD=$(mktemp -d)
mkdir -p "$PAYLOAD${INSTALL_LOCATION}"
cp "$BINARY" "$PAYLOAD${INSTALL_LOCATION}/humancli"
chmod +x "$PAYLOAD${INSTALL_LOCATION}/humancli"

# scripts de pós-instalação
SCRIPTS=$(mktemp -d)
cat > "$SCRIPTS/postinstall" << 'SCRIPT'
#!/bin/sh
echo ""
echo "humancli instalado com sucesso!"
echo "Execute no terminal: humancli init"
echo ""
SCRIPT
chmod +x "$SCRIPTS/postinstall"

# gera o .pkg
pkgbuild \
    --root "$PAYLOAD" \
    --scripts "$SCRIPTS" \
    --identifier "dev.weliton.humancli" \
    --version "$VERSION" \
    --install-location "/" \
    "$PKG_OUT"

rm -rf "$PAYLOAD" "$SCRIPTS"
echo "Gerado: $PKG_OUT"
