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

## Licence

MIT, see [LICENSE](LICENSE). The licences of the bundled libraries are in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
