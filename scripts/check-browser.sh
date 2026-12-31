#!/usr/bin/env bash
# Tests the example app in Chromium, Firefox and WebKit.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/../browser"

npm ci --ignore-scripts --no-fund
npm audit
npx playwright install ${CI:+--with-deps --only-shell} chromium firefox webkit
npx playwright test "$@"
