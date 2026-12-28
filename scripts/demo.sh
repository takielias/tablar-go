#!/usr/bin/env bash
# Starts the example app at http://localhost:8000, or at another port:
#
#	scripts/demo.sh 9000
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/../example"

export GOWORK=off
echo "Open http://localhost:${1:-8000} and press Ctrl+C here to stop."
exec go run . serve --port="${1:-8000}"
