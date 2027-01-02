# Installation

## What you need

- Go 1.27 or later
- The [Laravel CLI](https://laravel.com/go/docs/installation)

Tablar needs no Node, no Vite and no published files.

## Make an app

In an app you already have, skip this step.

```shell
laravel new shop --go
cd shop
```

A new app expects a PostgreSQL database. To use SQLite instead, follow [Laravel's installation guide](https://laravel.com/go/docs/installation). Then create the tables:

```shell
laravel migrate
```

There is no starter kit with Tablar inside, as there is for PHP.

## Add the package

```shell
go get github.com/takielias/tablar-go
```

In `bootstrap/app.go`, import it by the name `tablar`:

```go
tablar "github.com/takielias/tablar-go"
```

Then add it to the options:

```go
func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{
			tablar.New(),
		},

		// … what was there already
	}
}
```

## Check that it works

```shell
laravel list
```

The list has the command `tablar:auth`. A wrong option stops the app at startup and says what is wrong, so there is no command like `tablar:doctor`.

The [Quick Start](quick-start.md) goes on from here.

## Remove it

Take the import and the lines above out of `bootstrap/app.go`, and delete the views that start with `{{template "tablar::…" .}}`. Then:

```shell
go mod tidy
```
