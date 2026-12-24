#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
export TARGET="linux_${GOARCH:-$(go env GOARCH)}"
exec python3 script/release/build.py "$@"
