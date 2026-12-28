# tablar-go

[Tabler](https://tabler.io) admin layouts for [Laravel Go](https://laravel.com/go): a Go version of [takielias/tablar](https://github.com/takielias/tablar).

**Early work, nothing is released yet.** The repository holds the foundation only. Layouts, the menu and the docs come next.

## Use

The import path ends in `tablar-go` and the package is called `tablar`, so name it in the import:

```go
import (
	laravel "go.laravel.com"

	tablar "github.com/takielias/tablar-go"
)

// bootstrap/app.go
Packages: []laravel.Package{tablar.New()},
```

Until the layouts arrive, a page can load the files itself:

```html
<link rel="stylesheet" href="{{vendorAsset "tablar" "tablar.css"}}">
<script type="module" src="{{vendorAsset "tablar" "tablar.js"}}"></script>
```

They hold Tabler, Bootstrap and the Tabler icons. Your app needs no Node and must not load Bootstrap again.

Form inputs, cards and dialogs will be a separate package, [tablar-kit-go](https://github.com/takielias/tablar-kit-go).

## Work on it

You need Go 1.27 or later.

```shell
scripts/check.sh        # everything CI checks for the Go code
go test -race ./...     # tests only
```

The files in `dist/` and `THIRD_PARTY_NOTICES.md` are built from `assets/`. To change them you also need Node 24:

```shell
cd assets
npm ci --ignore-scripts
npm run build           # then commit the result
```

### Compare with PHP

The HTML should match the PHP package. `parity/cases` lists what is compared, and `parity/golden` holds the HTML that PHP gave. The Go tests read the saved files, so you need PHP 8.3 and Composer only to add a case or to follow a new PHP release:

```shell
cd parity/php
composer install --no-scripts
php render.php          # then commit the result
```

Differences we chose are explained in [parity/differences.md](parity/differences.md).

## Licence

MIT, see [LICENSE](LICENSE). The licences of the bundled libraries are in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
