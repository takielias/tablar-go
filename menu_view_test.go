package tablar_test

import (
	"strings"
	"testing"

	tablar "github.com/takielias/tablar-go"
	"github.com/takielias/tablar-go/internal/testapp"
)

func menuPage(t *testing.T, layout tablar.Layout, path string, items ...tablar.Item) string {
	t.Helper()

	return start(t, testapp.Options{Views: map[string]string{"sales.html": simplePage}}, func(c *tablar.Config) {
		c.Layout, c.Menu = layout, items
	}).Get(path).AssertOK().Body
}

func TestTheMenuOpensWithButtonsThatHaveNames(t *testing.T) {
	items := []tablar.Item{{Text: "Reports", Children: []tablar.Item{{Text: "Money", Children: []tablar.Item{{Text: "Sales", URL: "/sales"}}}}}}
	for layout, test := range map[tablar.Layout]struct{ open, class string }{
		tablar.LayoutVertical:   {"true", "dropdown-menu show"},
		tablar.LayoutHorizontal: {"false", "dropdown-menu"},
	} {
		t.Run(string(layout), func(t *testing.T) {
			html := menuPage(t, layout, "/page", items...)
			has(t, html, "<nav class=", `aria-label="Main menu"`,
				"<button", `aria-expanded="false"`, "Reports", `<div class="dropdown-menu" role="group" aria-label="Reports">`,
				"<button", `aria-expanded="false"`, "Money", `<div class="dropdown-menu" role="group" aria-label="Money">`,
				`<a class="dropdown-item" href="http://example.com/sales"`)
			hasNot(t, html, "aria-current")

			// The sidebar opens the way to the page that is shown.
			has(t, menuPage(t, layout, "/sales", items...),
				`<li class="nav-item dropdown active">`, `aria-expanded="`+test.open+`"`, `<div class="`+test.class+`" role="group" aria-label="Reports">`,
				`aria-expanded="`+test.open+`"`, `<div class="`+test.class+`" role="group" aria-label="Money">`,
				`<a class="dropdown-item active" href="http://example.com/sales" aria-current="page"`)
		})
	}
}

func TestOneLinkIsCurrentWhenAnotherOneHasAQuery(t *testing.T) {
	items := []tablar.Item{{Text: "Catalog", Children: []tablar.Item{
		{Text: "Products", URL: "/sales", Active: []string{"sales*"}},
		{Text: "By category", Children: []tablar.Item{{Text: "Office", URL: "/sales?category=office"}}},
	}}}
	const products, office = `<a class="dropdown-item active" href="http://example.com/sales" aria-current="page"`, `<a class="dropdown-item active" href="http://example.com/sales?category=office" aria-current="page"`
	for _, layout := range []tablar.Layout{tablar.LayoutVertical, tablar.LayoutHorizontal} {
		for query, want := range map[string]string{
			"": products, "?sort=name": products, "?category=office": office, "?category=office&page=2": office,
		} {
			t.Run(string(layout)+query, func(t *testing.T) {
				html := menuPage(t, layout, "/sales"+query, items...)
				has(t, html, `<li class="nav-item dropdown active">`, want)
				if got := strings.Count(html, "aria-current"); got != 1 {
					t.Errorf("%d links are current, want 1", got)
				}
			})
		}
	}
}

func TestMenuValuesAreEscaped(t *testing.T) {
	const evil = `"><script>alert(1)</script>`
	item := tablar.Item{
		Text: evil, Icon: evil, IconColor: evil, URL: "/x?a=" + evil, Label: evil, LabelColor: evil, Target: evil, ID: evil, Class: evil,
		Attrs: map[string]any{"data-help": evil, "title": `it's "quoted"`, "hidden": true, "download": false, "data-count": 3},
	}
	parent := item
	parent.Children = []tablar.Item{item, {Text: evil, ID: evil, Class: evil, Attrs: item.Attrs, Children: []tablar.Item{item}}}
	for _, layout := range []tablar.Layout{tablar.LayoutHorizontal, tablar.LayoutVertical} {
		html := menuPage(t, layout, "/page", item, parent)
		hasNot(t, html, "<script>alert")
		has(t, html, `data-count="3"`, "hidden", `title="it&#39;s &#34;quoted&#34;"`)
		if strings.Contains(html, "download") {
			t.Error("a false attribute is there")
		}
	}
}

func TestAttributesCannotBreakTheButtonOfAParent(t *testing.T) {
	html := menuPage(t, tablar.LayoutVertical, "/page", tablar.Item{
		Text:     "Parent",
		Attrs:    map[string]any{"data-bs-toggle": "modal", "Type": "submit", "data-help": "x"},
		Children: []tablar.Item{{Text: "Child", URL: "/child", Attrs: map[string]any{"data-bs-toggle": "modal"}}},
	})
	has(t, html, `data-bs-toggle="dropdown"`, `data-help="x"`, "Parent", `data-bs-toggle="modal"`, "Child")
	hasNot(t, html, "submit")
}
