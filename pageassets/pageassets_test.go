package pageassets_test

import (
	"context"
	"fmt"
	"html/template"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/vite"

	"github.com/takielias/tablar-go/internal/testapp"
	"github.com/takielias/tablar-go/pageassets"
)

// component stands in for a package, such as tablar-kit-go, that has a view
// and files of its own.
type component string

func (c component) Register(app *laravel.Registrar) error {
	name := string(c)
	app.Views(name, fstest.MapFS{"box.html": {Data: fmt.Appendf(nil, `{{tablarUse "%[1]s/box.css" "%[1]s/box.js"}}<b>%[1]s</b>`, name)}})
	app.Assets(name, fstest.MapFS{"box.css": {Data: []byte("b{}")}, "box.js": {Data: []byte("1")}})
	app.ViewFuncs(pageassets.Funcs)

	return nil
}

const layout = `{{- $content := render "content" . -}}
<head>{{range tablarStyles}}<link href="{{.}}">{{end}}</head>
<body>{{$content}}{{range tablarScripts}}<script src="{{.}}" nonce="{{tablarNonce}}"></script>{{end}}</body>
{{define "content"}}{{end}}`

// page returns the views of a page that shows the given markup in the layout.
func page(name, content string) map[string]string {
	return map[string]string{
		"layout.html":  layout,
		name + ".html": `{{template "layout" .}}{{define "content"}}` + content + `{{end}}`,
	}
}

func parts(t *testing.T, html string) (head, body string) {
	t.Helper()
	head, body, ok := strings.Cut(html, "</head>")
	if !ok {
		t.Fatalf("no </head> in:\n%s", html)
	}

	return head, body
}

func TestFilesAreLinkedOnceAndOnlyWhenAskedFor(t *testing.T) {
	views := page("two", `{{template "one::box"}}{{template "one::box"}}{{render "slot" .}}`)
	views["two.html"] += `{{define "slot"}}{{template "two::box"}}{{end}}`
	views["none.html"] = page("none", `nothing`)["none.html"]
	client := testapp.New(t, views, component("one"), component("two"))

	head, body := parts(t, client.Get("/two").AssertOK().Body)
	for _, name := range []string{"one", "two"} {
		if n := strings.Count(head, "/vendor/"+name+"/box.css?id="); n != 1 {
			t.Errorf("%s: stylesheet is in the head %d times", name, n)
		}
		if n := strings.Count(body, "/vendor/"+name+"/box.js?id="); n != 1 {
			t.Errorf("%s: script is in the body %d times", name, n)
		}
	}
	if strings.Index(head, "/one/") > strings.Index(head, "/two/") {
		t.Error("files are not in the order they were asked for")
	}
	if html := client.Get("/none").AssertOK().Body; strings.Contains(html, "/vendor/") {
		t.Errorf("a page without components links files:\n%s", html)
	}
}

func TestThePackageOrderDoesNotMatter(t *testing.T) {
	views := page("both", `{{template "one::box"}}{{template "two::box"}}`)
	first := testapp.New(t, views, component("one"), component("two")).Get("/both").AssertOK().Body
	last := testapp.New(t, views, component("two"), component("one")).Get("/both").AssertOK().Body

	if first != last {
		t.Errorf("the order changes the page:\n%s\n---\n%s", first, last)
	}
	if !strings.Contains(first, "/vendor/one/box.css") || !strings.Contains(first, "/vendor/two/box.css") {
		t.Errorf("files are missing:\n%s", first)
	}
}

func TestAWrongNameIsAnError(t *testing.T) {
	for name, want := range map[string]string{
		"box.css":      "has no namespace",
		"/box.css":     "has no namespace",
		"one/box.scss": "is not a .css or .js file",
		"one/box":      "is not a .css or .js file",
	} {
		use := pageassets.Funcs(t.Context())["tablarUse"].(func(...string) (string, error))
		if _, err := use(name); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: got error %v, want %q", name, err, want)
		}
	}
}

func TestNonceComesFromTheRequest(t *testing.T) {
	nonce := func(ctx context.Context) string {
		return pageassets.Funcs(ctx)["tablarNonce"].(func() string)()
	}
	if got := nonce(vite.WithCSPNonce(t.Context(), "abc")); got != "abc" {
		t.Errorf("got %q, want abc", got)
	}
	if got := nonce(t.Context()); got != "" {
		t.Errorf("got %q without a policy", got)
	}
}

// Released component packages call these functions from views, which the
// compiler doesn't check. Add to this list, but don't change what is in it.
func TestPublishedFunctionsStay(t *testing.T) {
	published := map[string]any{
		"tablarUse":     (func(...string) (string, error))(nil),
		"tablarStyles":  (func() []string)(nil),
		"tablarScripts": (func() []string)(nil),
		"tablarNonce":   (func() string)(nil),
	}
	funcs := pageassets.Funcs(t.Context())
	for name, want := range published {
		if got := reflect.TypeOf(funcs[name]); got != reflect.TypeOf(want) {
			t.Errorf("%s is %v, but released packages call it as %T", name, got, want)
		}
	}
	for name := range funcs {
		if _, ok := published[name]; !ok {
			t.Errorf("%s is new: add it to this test, as it can't be removed later", name)
		}
	}
}

// Many visitors load different pages at the same moment. Run with -race.
func TestNothingLeaksBetweenPages(t *testing.T) {
	const visitors, rounds, atLeast = 32, 20, 8

	var open, peak atomic.Int64
	pause := func(context.Context) template.FuncMap {
		return template.FuncMap{"pause": func() string {
			now := open.Add(1)
			defer open.Add(-1)
			for old := peak.Load(); now > old && !peak.CompareAndSwap(old, now); old = peak.Load() {
			}
			time.Sleep(time.Millisecond)

			return ""
		}}
	}
	views := page("one", `{{template "one::box"}}{{pause}}`)
	views["two.html"] = page("two", `{{template "two::box"}}{{pause}}`)["two.html"]
	views["none.html"] = page("none", `{{pause}}`)["none.html"]
	client := testapp.New(t, views, component("one"), component("two"), viewFuncs(pause))

	var group sync.WaitGroup
	for visitor := range visitors {
		group.Go(func() {
			browser := client.NewBrowser()
			for round := range rounds {
				name := []string{"one", "two", "none"}[(visitor+round)%3]
				html := browser.Get("/" + name).Body
				for _, other := range []string{"one", "two"} {
					want := 0
					if other == name {
						want = 2 // one stylesheet and one script
					}
					if n := strings.Count(html, "/vendor/"+other+"/"); n != want {
						t.Errorf("page %q links %d files of %q, want %d", name, n, other, want)
					}
				}
			}
		})
	}
	group.Wait()

	if peak.Load() < atLeast {
		t.Errorf("only %d pages rendered at the same moment, so this proves little", peak.Load())
	}
}

type viewFuncs func(context.Context) template.FuncMap

func (f viewFuncs) Register(app *laravel.Registrar) error {
	app.ViewFuncs(f)

	return nil
}
