# Usage

A page is a Go template that starts with `tablar::page` and fills its blocks. In `resources/views/empty.html`:

```html
{{template "tablar::page" .}}

{{define "head"}}{{head "Empty page"}}{{end}}

{{define "content"}}
<!-- Page header -->
<div class="page-header">
    <div class="container-xl">
        <h1 class="page-title">Empty page</h1>
    </div>
</div>
<!-- Page body -->
<div class="page-body">
    <div class="container-xl">
        {{template "tablar::alerts" .}}

        <!-- Page content goes here -->
    </div>
</div>
{{end}}
```

Show it from a handler with `web.View("empty", nil)`.

## Blocks

| Block | Holds | When a page leaves it out |
| --- | --- | --- |
| `head` | The title and other tags, usually `{{head "Users"}}` | The app's name is the title |
| `layout` | The name of a [layout](layouts.md) for this page | The layout of the handler or the app |
| `styles` | The page's own CSS | Nothing |
| `header` | The navigation | The navigation of the layout |
| `content` | The page itself. The layout puts it in a `<main>` | Nothing |
| `footer` | The end of the page | The [footer](customization.md#header-and-footer) of the app |
| `scripts` | The page's own JavaScript | Nothing |

Don't give a view the name of a block that it fills, such as `scripts.html` with the block `scripts`. Laravel can't read it then.

## CSS and JavaScript of a page

These are the sections `css` and `js` in Tablar for PHP:

```html
{{define "styles"}}
<style nonce="{{cspNonce}}">
    .btn-test { letter-spacing: 0.1em; }
</style>
{{end}}

{{define "scripts"}}
<script nonce="{{cspNonce}}">
    document.querySelector('.btn-test').addEventListener('click', () => {
        document.querySelector('.btn-test').textContent = 'The button was clicked'
    })
</script>
{{end}}
```

The `nonce` is only needed with a [Content Security Policy](running.md#content-security-policy). jQuery is not included.

For CSS and JavaScript on every page, set [`ViteEntries`](customization.md#options). Don't load Bootstrap or Tabler a second time.

## A page without navigation

Define `header` with an empty text. Go ignores a block that is completely empty:

```html
{{define "header"}}{{""}}{{end}}
```

## Alerts and pagination

Both are views that you put where you want them. See [Alerts, Page Links & Errors](messages.md). There is no option like `display_alert`.
