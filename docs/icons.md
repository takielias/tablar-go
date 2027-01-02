# Icons

The web font of [Tabler Icons](https://tabler.io/icons) 3.63.0 comes with Tablar. There is nothing to install.

## Usage

Look for an icon on [tabler.io/icons](https://tabler.io/icons), and put `ti-` before its name:

```html
<i class="ti ti-home" aria-hidden="true"></i>
```

With `aria-hidden` a screen reader skips the icon. An icon that stands alone in a button needs a name for it:

```html
<button class="btn btn-icon" aria-label="Edit"><i class="ti ti-pencil" aria-hidden="true"></i></button>
```

You may also copy an icon as SVG from that website.

## In the menu

Give the classes of the icon, and a [Tabler color](https://docs.tabler.io/ui/base/colors) if you like:

```go
{Text: "Admin", Icon: "ti ti-shield-lock", IconColor: "red", URL: "/admin"},
```

At the first level, an item without an icon gets a default one.

## On header buttons

```go
c.HeaderButtons = []tablar.Button{
	{Text: "Help", URL: "https://example.com/help", Icon: "ti ti-help"},
}
```
