#!/usr/bin/env bash
# Renders the PHP pages again and fails when the saved ones differ.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/../parity/php"

composer validate --no-check-publish --no-check-version
if grep -q '"email":' composer.lock; then
    echo "composer.lock holds email addresses. Run php strip-authors.php."
    exit 1
fi
composer install --no-interaction --no-progress --no-scripts
php render.php

cd ../..
if [[ -n $(git status --porcelain -- parity/golden) ]]; then
    git status --short -- parity/golden
    echo "These files are out of date. Run php render.php in parity/php and commit the result."
    exit 1
fi
echo "The saved pages match what PHP renders."
