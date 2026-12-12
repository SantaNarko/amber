#!/bin/sh
# Cross-compiles Amber.exe for 64-bit Windows from Linux or macOS. Needs Go 1.24+.
set -e
cd "$(dirname "$0")"
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 GOFLAGS=-mod=mod GOPROXY=off go build -trimpath -ldflags "-H windowsgui -s -w" -o Amber.exe .
echo "Built Amber.exe"
