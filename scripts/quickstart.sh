#!/usr/bin/env bash
set -euo pipefail

ROOT=${1:-.}
BIN=evault

echo "==> Building CLI"
go build -o "$BIN" ./src

echo "==> Scan"
./$BIN scan --root "$ROOT" --output json >/tmp/evault-scan.json
cat /tmp/evault-scan.json | head -n 5

echo "==> Apply (dry-run)"
./$BIN apply --root "$ROOT" --dry-run --output-json >/tmp/evault-apply.json
cat /tmp/evault-apply.json | head -n 5

echo "==> Vaults"
./$BIN vaults

echo "==> Map"
./$BIN map --vault example-vault --query API_KEY --threshold 0.5 --output-json >/tmp/evault-map.json
cat /tmp/evault-map.json | head -n 5

echo "==> Sync"
./$BIN sync --vault example-vault --secret API_KEY --output-json

echo "Done"
