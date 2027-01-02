# Running in Production

## Files

Tablar's CSS, JavaScript and icons are inside your app's binary. There is nothing to build or to publish, and pages load nothing from other websites. The app serves the files below `/vendor/tablar/`. Their addresses change when their contents do, so browsers and proxies may keep them.

Laravel Go doesn't compress files. Let the server in front of your app do it: `tablar.css` is 850 KB, and 130 KB with gzip.

To replace a file, put your own in `public/vendor/tablar/`, for example `public/vendor/tablar/tablar.css`. To add your own CSS and JavaScript, set `ViteEntries`, see [Customization](customization.md#options), or use the [blocks](usage.md#css-and-javascript-of-a-page) `styles` and `scripts`.

Don't load Bootstrap or Tabler a second time. Dropdowns would open and close at once.

## Settings

Set `APP_ENV=production`, `APP_DEBUG=false` and `APP_URL`. With the sign-in pages you also need a mailer and a queue worker, see [Email](login.md#email).

## Below a path

To run an app at `https://example.com/shop`, give all its routes that prefix:

```go
Web: func(route *routing.Router, cfg *config.Config) {
	route.Prefix("/shop").Group(func(route *routing.Router) {
		routes.Web(route, cfg)
	})
},
```

and lead the brand to it:

```go
c.Brand.URL = "/shop"
```

In the menu, items with a `Route` get the prefix by themselves. Write it in every `URL`.

The proxy in front must send two paths to the app, without changing them: `/shop` and `/vendor/tablar/`. A proxy that removes `/shop` can't work, because Laravel Go then makes links without it. For the same reason two apps on one host share `/vendor/tablar/`, so give them the same version of Tablar.

## Content Security Policy

Every script that Tablar prints has the nonce of the page. [Laravel's guide](https://laravel.com/go/docs/vite#content-security-policy) shows the middleware that makes one. Give your own scripts the nonce too:

```html
<script nonce="{{cspNonce}}">…</script>
```
