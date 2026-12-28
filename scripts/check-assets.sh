#!/usr/bin/env bash
# Builds the assets again and fails when the committed files differ.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/../assets"

npm ci --ignore-scripts --no-fund
npm audit
npm run build

cd ..
if [[ -n $(git status --porcelain -- dist THIRD_PARTY_NOTICES.md) ]]; then
    git status --short -- dist THIRD_PARTY_NOTICES.md
    echo "These files are out of date. Run npm run build in assets/ and commit the result."
    exit 1
fi
echo "The committed files match a fresh build."
