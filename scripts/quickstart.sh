#!/usr/bin/env bash
set -euo pipefail

ROOT=${1:-./tests/fixtures}

echo "==> make smoke"
make smoke FIXTURES_ROOT="$ROOT"
