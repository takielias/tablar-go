# Layouts

Tablar for Go has eleven layouts. They all use the same page view, `tablar::page`, so a page works in each of them.

| Layout | Constant | Navigation |
| --- | --- | --- |
| [`horizontal`](#horizontal) | `LayoutHorizontal` | In a bar at the top. This is the default |
| [`boxed`](#boxed) | `LayoutBoxed` | At the top, and the whole page stands in a box on large screens |
| [`fluid`](#fluid) | `LayoutFluid` | At the top, and the page takes the whole width |
| [`navbar-sticky`](#navbar-sticky) | `LayoutNavbarSticky` | At the top, and it stays in view while the page scrolls |
| [`condensed`](#condensed) | `LayoutCondensed` | In one bar at the top, together with the brand and the user |
| [`navbar-overlap`](#navbar-overlap) | `LayoutNavbarOverlap` | Like `condensed`, in a dark bar that reaches behind the start of the page |
| [`vertical`](#vertical) | `LayoutVertical` | In a sidebar, which folds into a bar on small screens |
| [`fluid-vertical`](#fluid-vertical) | `LayoutFluidVertical` | In a sidebar, and the page takes the whole width |
| [`vertical-right`](#vertical-right) | `LayoutVerticalRight` | In a sidebar on the right |
| [`vertical-transparent`](#vertical-transparent) | `LayoutVerticalTransparent` | In a sidebar with the background of the page |
| [`combo`](#combo) | `LayoutCombo` | In a sidebar, and there is always a bar above the page too |

> [!NOTE]
> The layout `rtl` of Tablar for PHP, for pages that read from right to left, is not there yet. It is planned for v0.2.0, as an option for every layout.

## Choose a layout

For the whole app, in `bootstrap/app.go`:

```go
tablar.New(func(c *tablar.Config) {
	c.Layout = tablar.LayoutVertical
})
```

or in `.env`, which the code above overrides:

```ini
TABLAR_LAYOUT=vertical
```

For one page, in its handler:

```go
func Report(r *web.Request) *web.Response {
	tablar.UseLayout(r, tablar.LayoutHorizontal)

	return web.View("report", nil)
}
```

Or in its view, with the block `layout`:

```html
{{template "tablar::page" .}}
{{define "layout"}}fluid{{end}}
```

The view wins over the handler, and the handler over the configuration.

The app doesn't start with a layout that doesn't exist. The error lists the ones that do.

To let visitors choose, see [Customization](customization.md#let-the-visitor-choose).

## Horizontal

The brand and the user at the top, and the menu in a bar below.

![The layout horizontal](https://docs.ebuz.xyz/tablar-go/layout-horizontal.png)

## Boxed

The same, and on large screens the whole page stands in a box.

![The layout boxed](https://docs.ebuz.xyz/tablar-go/layout-boxed.png)

## Fluid

The same, and the page takes the whole width of the screen.

![The layout fluid](https://docs.ebuz.xyz/tablar-go/layout-fluid.png)

## Navbar Sticky

The menu stays in view while the page scrolls. On a screen that is wide but low, such as a large phone on its side, it scrolls with the page. Otherwise the end of a long menu could not be reached there.

![The layout navbar-sticky](https://docs.ebuz.xyz/tablar-go/layout-navbar-sticky.png)

## Condensed

The brand, the menu and the user share one bar. It has room for about seven short menu items, and more go to a second line. Below 1200 pixels the menu is behind a button, and up to 1400 pixels its first level has no icons. With a long menu, a layout with a sidebar works better.

![The layout condensed](https://docs.ebuz.xyz/tablar-go/layout-condensed.png)

## Navbar Overlap

Like `condensed`, in a dark bar that reaches behind the start of the page. Begin each page with a `.page-header`, as in [Usage](usage.md), or with a card. Other text at the start of the page would be dark on the dark bar.

![The layout navbar-overlap](https://docs.ebuz.xyz/tablar-go/layout-navbar-overlap.png)

## Vertical

The menu stands in a sidebar, which folds into a bar on small screens.

![The layout vertical](https://docs.ebuz.xyz/tablar-go/layout-vertical.png)

## Fluid Vertical

The same, and the page takes the whole width.

![The layout fluid-vertical](https://docs.ebuz.xyz/tablar-go/layout-fluid-vertical.png)

## Vertical Right

The sidebar stands on the right.

![The layout vertical-right](https://docs.ebuz.xyz/tablar-go/layout-vertical-right.png)

## Vertical Transparent

The sidebar has the background of the page.

![The layout vertical-transparent](https://docs.ebuz.xyz/tablar-go/layout-vertical-transparent.png)

## Combo

A sidebar, and always a bar above the page too. It looks like `vertical` as long as [`SidebarHeader`](customization.md#options) is on, which is the default.

![The layout combo](https://docs.ebuz.xyz/tablar-go/layout-combo.png)

## Dark top bar

`TopbarTheme` keeps the bar at the top dark, whatever the page is. In PHP this is `layout_light_topbar`:

```go
c.TopbarTheme = tablar.ThemeDark
```

![The layout horizontal with a dark bar at the top](https://docs.ebuz.xyz/tablar-go/topbar-dark.png)

## Dark sidebar

`SidebarTheme` does the same for the sidebar. In PHP this is `layout_light_sidebar`:

```go
c.SidebarTheme = tablar.ThemeDark
```

![The layout vertical with a dark sidebar](https://docs.ebuz.xyz/tablar-go/sidebar-dark.png)

## Keep the top in view

In the layouts with the menu at the top, `StickyTop` keeps the bar with the brand in view while the page scrolls. On a phone the menu opens from that bar:

```go
c.StickyTop = true
```

[Customization](customization.md#options) lists these options and the others.
