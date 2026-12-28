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

Form inputs, cards and dialogs will be a separate package, [tablar-kit-go](https://github.com/takielias/tablar-kit-go).

## Work on it

You need Go 1.27 or later.

```shell
scripts/check.sh        # everything CI checks for the Go code
go test -race ./...     # tests only
```

## Licence

MIT, see [LICENSE](LICENSE).
