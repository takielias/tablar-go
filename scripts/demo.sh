#!/usr/bin/env bash
# Starts the example app with new data at http://localhost:8000, or at another port:
#
#	scripts/demo.sh 9000
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/../example"

export GOWORK=off
port=${1:-8000}
export DATABASE_URL="${DATABASE_URL:-sqlite:database-$port.sqlite}"
go run . migrate:fresh --seed
echo "Open http://localhost:$port and press Ctrl+C here to stop."
exec go run . serve --port="$port"
