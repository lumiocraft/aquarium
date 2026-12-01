#!/usr/bin/env sh
# Build the Windows release zip from Linux, macOS or Git Bash. Needs Go 1.22+.
set -eu
VERSION="${1:-1.0.1}"
mkdir -p dist
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w -H=windowsgui -X main.version=$VERSION" -o dist/lumio-aquarium.exe .
cp LICENSE NOTICE.md README.md dist/
(cd dist && zip -q "LumioAquarium-$VERSION-windows-amd64.zip" lumio-aquarium.exe LICENSE NOTICE.md README.md)
echo "built dist/LumioAquarium-$VERSION-windows-amd64.zip"
