# Upgrading

Until v1.0.0 a minor version, such as v0.2.0, may break something. A patch version, such as v0.1.1, may not. Read the [changelog](https://github.com/takielias/tablar-go/blob/main/CHANGELOG.md) first.

## Update

```shell
go get github.com/takielias/tablar-go@latest
go mod tidy
```

Then run your tests. [`tablar.CheckMenu`](menu.md#items) finds menu items whose route is gone. There are no files to publish again, as with `tablar:update`.

## Copied views

A view that you copied into `resources/views/vendor/tablar` stays as it is, and misses later corrections. This shows how your copies differ from the version you have now:

```shell
package=$(go list -m -f '{{.Dir}}' github.com/takielias/tablar-go)
diff -r "$package/views" resources/views/vendor/tablar | grep -v '^Only in'
```

Delete a copy that you no longer need. The app then shows the view of the package again.

## Files from tablar:auth

The handlers and routes that `laravel tablar:auth` wrote belong to your app, and an update doesn't touch them. The changelog says when a correction there matters to you.

## Versions

### v0.1.0

The first version, made for Laravel Go v0.7.0. There is nothing to upgrade from. To move an app from Laravel for PHP, see [Coming from PHP](from-php.md).
