#!/usr/bin/env bash
# Cross-compile PerfPilot for Windows x64 and ARM64 from Linux or macOS.
set -euo pipefail
cd "$(dirname "$0")/.."
mkdir -p dist
FLAGS=(-trimpath -ldflags "-s -w -H windowsgui")

GOOS=windows GOARCH=amd64 go build "${FLAGS[@]}" -o dist/PerfPilot.exe .
GOOS=windows GOARCH=arm64 go build "${FLAGS[@]}" -o dist/PerfPilot-ARM64.exe .

cd dist
if command -v sha256sum >/dev/null; then
  sha256sum PerfPilot.exe PerfPilot-ARM64.exe > SHA256SUMS.txt
else
  shasum -a 256 PerfPilot.exe PerfPilot-ARM64.exe > SHA256SUMS.txt
fi
cat SHA256SUMS.txt
echo "Built into ./dist"
