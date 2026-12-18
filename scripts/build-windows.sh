#!/bin/bash
# Builds dist/karnize-windows-amd64.exe and -arm64.exe with the icon and a DPI-aware manifest.
# No cgo on Windows, so this cross-compiles from macOS or Linux.
set -euo pipefail
cd "$(dirname "$0")/.."

VERSION="${VERSION:-$(git describe --tags --always 2>/dev/null || echo dev)}"
VERSION="${VERSION#v}"
mkdir -p dist/regional
cp regional/launcher.mjs regional/package.json regional/package-lock.json dist/regional/
npm ci --prefix dist/regional --omit=dev --ignore-scripts
go run ./tools/mkicons build/icons

# go-winres writes rsrc_windows_*.syso next to main.go; the Go linker picks them up.
WINVER="$(echo "$VERSION" | grep -Eo '^[0-9]+(\.[0-9]+){0,3}' || echo 0.0.0)"
(cd cmd/karnize && go run github.com/tc-hib/go-winres@v0.3.3 simply \
  --icon ../../build/icons/karnize.ico --manifest gui \
  --product-name Karnize --file-description "Karnize - kill switch for apps" \
  --copyright "© 2026 Efimov Dev (Kordon), CriptoRochy (Karnize). GPL-3.0" --original-filename karnize.exe \
  --product-version "$WINVER" --file-version "$WINVER" --arch amd64,arm64)

for arch in amd64 arm64; do
  CGO_ENABLED=0 GOOS=windows GOARCH=$arch \
    go build -trimpath -ldflags "-s -w -H windowsgui -X main.version=$VERSION" \
    -o dist/karnize-windows-$arch.exe ./cmd/karnize
  CGO_ENABLED=0 GOOS=windows GOARCH=$arch \
    go build -trimpath -ldflags "-s -w" \
    -o "dist/Karnize-Regional-Probe-$arch.exe" ./tools/regional-probe
done
rm -f cmd/karnize/rsrc_windows_*.syso
echo "built dist/karnize-windows-{amd64,arm64}.exe ($VERSION)"
