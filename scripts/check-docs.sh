#!/usr/bin/env bash
# Follows the guides in docs/ in a new Laravel app, and tests the result in browsers.
# It needs the Laravel CLI and Node. With a folder, the app stays there.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

# The published version that the guides describe. "." takes the code of this folder,
# for a pull request that changes both before a release.
version=v0.1.0

package=$PWD
export GOWORK=off
node testdata/docs/links.js "$package/docs"
if (($#)); then
    folder=$(realpath -m "$1")
    mkdir "$folder"
else
    folder=$(mktemp -d)
    trap 'rm -rf "$folder"' EXIT
fi
(cd "$folder" && node "$package/testdata/docs/follow.js" "$package/docs" "$version")

cd "$folder/shop"
go vet ./...
go test ./tests/...

go build -o server .
cd "$package/browser"
npm ci --ignore-scripts --no-fund
npx playwright install ${CI:+--with-deps --only-shell} chromium firefox webkit
DOCS_APP="$folder/shop" npx playwright test --config=docs.config.js
