// Package parity compares the HTML of this package with that of the PHP one.
//
// The PHP side is in php/. It saves its HTML in golden/, which is committed, so
// these tests need no PHP.
package parity

import (
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/pagination"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	tablar "github.com/takielias/tablar-go"
	"github.com/takielias/tablar-go/internal/htmlcmp"
	"github.com/takielias/tablar-go/internal/testapp"
)

func TestSameHTMLAsPHP(t *testing.T) {
	accepted := acceptedDifferences(t)
	unused := maps.Clone(accepted)

	cases := names(t, "cases/*.json")
	if len(cases) != len(pages) {
		t.Errorf("there are %d cases, but pages_test.go has %d pages", len(cases), len(pages))
	}
	for _, name := range cases {
		t.Run(name, func(t *testing.T) {
			page, ok := pages[name]
			if !ok {
				t.Fatal("pages_test.go has no page for this case")
			}
			render := page.render
			if page.menu {
				render = func(t *testing.T) string { return page.renderVisits(t, name) }
			}
			diffs, err := htmlcmp.Diff(read(t, "golden/"+name+".html"), render(t))
			if err != nil {
				t.Fatal(err)
			}
			for _, diff := range diffs {
				diff = page.nameVisit(t, name, diff)
				if _, ok := accepted[anyPlace(diff)]; ok {
					diff = anyPlace(diff)
				}
				if _, ok := accepted[diff]; !ok {
					t.Errorf("not the same as PHP:\n%s", diff)
				}
				delete(unused, diff)
			}
		})
	}
	for diff, reason := range unused {
		t.Errorf("differences.json lists this under %q, but no case has it:\n%s", reason, diff)
	}
}

// anyPlace replaces the numbers in the place of a difference by a star. An entry
// with stars in differences.json is for every element there, whichever its
// number, and for every visitor.
func anyPlace(diff string) string {
	place, rest, _ := strings.Cut(diff, ": ")

	return numbers.ReplaceAllString(visitTitle.ReplaceAllString(place, "*"), "[*]") + ": " + rest
}

var (
	numbers    = regexp.MustCompile(`\[\d+\]`)
	visitTitle = regexp.MustCompile(`^\w+ at [^>]*\)`)
)

// nameVisit replaces the number of a section by the title of the visit.
func (p goPage) nameVisit(t *testing.T, name, diff string) string {
	number, rest, ok := strings.Cut(strings.TrimPrefix(diff, "section["), "]")
	index, err := strconv.Atoi(number)
	if !p.menu || !ok || err != nil {
		return diff
	}

	return visitTitles(t, name)[index-1] + rest
}

// acceptedDifferences returns the reason for each difference in
// differences.json. differences.md must explain every reason.
func acceptedDifferences(t *testing.T) map[string]string {
	t.Helper()
	var byReason map[string][]string
	if err := json.Unmarshal([]byte(read(t, "differences.json")), &byReason); err != nil {
		t.Fatal(err)
	}
	explained := read(t, "differences.md")
	accepted := map[string]string{}
	for reason, diffs := range byReason {
		if !strings.Contains(explained, "\n| `"+reason+"` |") {
			t.Errorf("differences.md has no row %q", reason)
		}
		for _, diff := range diffs {
			accepted[diff] = reason
		}
	}

	return accepted
}

// visit is a request of a case with several.
type visit struct {
	Path string
	User struct{ Role string }
}

func visitsOf(t *testing.T, name string) map[string]visit {
	t.Helper()
	var menu struct{ Visits map[string]visit }
	if err := json.Unmarshal([]byte(read(t, "cases/"+name+".json")), &menu); err != nil {
		t.Fatal(err)
	}

	return menu.Visits
}

// visitTitles returns the titles in the order of the saved page.
func visitTitles(t *testing.T, name string) []string {
	return slices.Sorted(maps.Keys(visitsOf(t, name)))
}

// renderVisits shows the menu to each visitor of the case: on a page, a 403, a
// 404 that has a route and a 404 that has none.
func (p goPage) renderVisits(t *testing.T, name string) string {
	t.Helper()
	visits := visitsOf(t, name)
	client := testapp.Start(t, testapp.Options{
		Views: map[string]string{"menu.html": p.view, "errors/403.html": p.view, "errors/404.html": p.view},
		Web: func(route *routing.Router) {
			show := func(*web.Request) *web.Response { return web.View("menu", nil) }
			route.Get("/", show).Name("home")
			route.Get("/about", show)
			route.Get("/reports/sales/month", show)
			route.Get("/users/{user}", func(r *web.Request) *web.Response {
				if r.PathValue("user") != "7" {
					return web.Abort(404)
				}

				return show(r)
			}).Name("users.show")
			route.Get("/admin/team", func(r *web.Request) *web.Response {
				if err := auth.Authorize(r, admins); err != nil {
					return web.Fail(err)
				}

				return show(r)
			})
		},
		Packages: []laravel.Package{tablar.New(p.configure)},
	})
	users := map[string]*testapp.User{"member": testapp.Ada, "admin": testapp.Grace}

	var html strings.Builder
	for _, title := range visitTitles(t, name) {
		visit := visits[title]
		visitor, status := client.NewBrowser(), 200
		if user := users[visit.User.Role]; user != nil {
			visitor = visitor.ActingAs(user)
		}
		switch {
		case visit.Path == "/users/missing" || visit.Path == "/nothing/here":
			status = 404
		case visit.Path == "/admin/team" && visit.User.Role != "admin":
			status = 403
		}
		response := visitor.Get(visit.Path)
		if response.Status != status {
			t.Errorf("%s: status is %d, want %d", title, response.Status, status)
		}
		fmt.Fprintf(&html, "<section title=%q>%s</section>\n", title, response.Body)
	}

	return html.String()
}

func (p goPage) render(t *testing.T) string {
	t.Helper()
	file, status := "page.html", 200
	if p.notFound {
		file, status = "errors/404.html", 404
	}
	options := testapp.Options{
		Env:   map[string]string{"APP_LOCALE": cmp.Or(p.locale, "en")},
		Views: map[string]string{file: p.view},
		Web: func(route *routing.Router) {
			for _, name := range p.routes {
				route.Get("/"+strings.ReplaceAll(name, ".", "/"), func(*web.Request) *web.Response { return nil }).Name(name)
			}
			route.Get("/page", func(r *web.Request) *web.Response {
				if p.notFound {
					return web.Abort(404)
				}
				var form validation.Errors
				for _, message := range p.errors {
					form.Add("field", message)
				}
				for field, message := range p.invalid {
					form.Add(field, message)
				}
				data := map[string]any{}
				maps.Copy(data, p.data)
				page := r.Page(10)
				items := make([]int, min(page.Size, max(0, p.total-page.Offset())))

				data["Paginator"] = pagination.New(items, p.total, page)

				return web.View("page", data).WithErrors(&web.InputError{Fields: form})
			})
		},
		Packages: []laravel.Package{tablar.New(likePHP, func(c *tablar.Config) {
			if p.configure != nil {
				p.configure(c)
			}
		})},
	}
	client := testapp.Start(t, options).WithSession(p.session)
	if p.user {
		client = client.ActingAs(testapp.Ada)
	}
	response := client.Get(fmt.Sprintf("/page?page=%d", max(1, p.page)))
	if response.Status != status {
		t.Fatalf("status is %d:\n%s", response.Status, response.Body)
	}

	return randomToken.ReplaceAllString(contentHash.ReplaceAllString(response.Body, "?id=hash"), "${1}token${2}")
}

var (
	contentHash = regexp.MustCompile(`\?id=[0-9a-f]+`)
	randomToken = regexp.MustCompile(`(name="(?:csrf-token|_token)" (?:content|value)=")[^"]+(")`)
)

func TestEverySavedPageHasACase(t *testing.T) {
	for _, name := range names(t, "golden/*.html") {
		if _, err := os.Stat("cases/" + name + ".json"); err != nil {
			t.Errorf("golden/%s.html belongs to no case", name)
		}
	}
}

func names(t *testing.T, pattern string) []string {
	t.Helper()
	files, err := filepath.Glob(pattern)
	if err != nil {
		t.Fatal(err)
	}
	for i, file := range files {
		files[i] = strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
	}

	return files
}

func read(t *testing.T, file string) string {
	t.Helper()
	content, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}

	return string(content)
}
