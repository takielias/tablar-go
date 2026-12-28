#!/usr/bin/env bash
# Checks the Go code, as CI does. Every check runs, even after one fails.
set -uo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

export GOWORK=off
failed=()

check() {
    local name=$1
    shift
    echo "== $name"
    "$@" || failed+=("$name")
}

formatted() {
    local files
    files=$(gofmt -l .) || return 1
    [[ -z $files ]] || {
        echo "Run gofmt -w on:"
        echo "$files"
        return 1
    }
}

no_replace() {
    ! grep -n '^replace\|^	*[^ ]* => ' go.mod || {
        echo "go.mod must not replace a module: apps that install this one would ignore it"
        return 1
    }
}

example() {
    (cd example && go mod tidy -diff && go vet ./... && go test ./...)
}

check format formatted
check go.mod no_replace
check tidy go mod tidy -diff
check vet go vet ./...
check staticcheck go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...
check tests go test -race -shuffle=on ./...
check example example
check vulnerabilities go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...

if ((${#failed[@]})); then
    echo "FAILED: ${failed[*]}"
    exit 1
fi
echo "All checks passed."
