#!/usr/bin/env bash
# Makes a new Laravel app, adds the sign-in pages with tablar:auth and tests them.
# It needs the Laravel CLI and Node. With a folder, the app stays there.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

package=$PWD
export GOWORK=off
if (($#)); then
    folder=$(realpath -m "$1")
    mkdir "$folder"
else
    folder=$(mktemp -d)
    trap 'rm -rf "$folder"' EXIT
fi
cd "$folder"
laravel new app --go < /dev/null
cd app

go mod edit -replace "github.com/takielias/tablar-go=$package"
go get github.com/takielias/tablar-go
sed -i 's/postgres\.Driver/sqlite.Driver/
    s#go.laravel.com/db/postgres#go.laravel.com/db/sqlite#
    s#^import (#&\n\ttablar "github.com/takielias/tablar-go"#
    s#^\treturn laravel.Options{#&\n\t\tPackages: []laravel.Package{tablar.New()},#
    s#m.Web.Append(auth.Session.*{})#&\n\t\t\tm.Web.Append(web.MiddlewareFunc(strictCSP))#
    /ErrorPage:/d' bootstrap/app.go
sed -i 's#^DATABASE_URL=.*#DATABASE_URL=sqlite:storage/database.sqlite#' .env
cp -r "$package/testdata/signin/." .
go mod tidy

laravel tablar:auth 2>&1 | tee ../first.txt
grep -qx '[^[:alnum:]]*Auth(route)' ../first.txt
sed -i 's#^\troute.Fallback(#\tAuth(route)\n\tpages(route)\n\n&#' routes/web.go
laravel tablar:auth 2>&1 | tee ../second.txt
grep -q 'Nothing was written' ../second.txt
if grep -q 'Auth(route)' ../second.txt; then
    echo "The command asks for a line that is there."
    exit 1
fi

unformatted=$(gofmt -l handlers models routes/auth.go)
[[ -z $unformatted ]] || {
    echo "Not formatted: $unformatted"
    exit 1
}
go vet ./...
go test ./tests/...

go build -o server .
cd "$package/browser"
npm ci --ignore-scripts --no-fund
npx playwright install ${CI:+--with-deps --only-shell} chromium firefox webkit
SIGNIN_APP="$folder/app" npx playwright test --config=signin.config.js

if grep 'typed-by-mistake' "$folder"/app/storage/logs/*.log; then
    echo "The log has a password that somebody typed."
    exit 1
fi
