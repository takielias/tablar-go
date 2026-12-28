#!/usr/bin/env bash
# Runs the tests with another version of Laravel Go than the one in go.mod,
# which stays as it is.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

version=${1:?Give a version, such as latest or 0.x}
export GOWORK=off
folder=$(mktemp -d)
trap 'rm -r "$folder"' EXIT
cp go.mod go.sum "$folder"

go get -modfile="$folder/go.mod" "go.laravel.com@$version"
go mod tidy -modfile="$folder/go.mod"
echo "Testing with $(go list -modfile="$folder/go.mod" -m go.laravel.com)"
go vet -modfile="$folder/go.mod" ./...
go test -modfile="$folder/go.mod" ./...
