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
	"strings"
	"testing"

	laravel "go.laravel.com"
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
			diffs, err := htmlcmp.Diff(read(t, "golden/"+name+".html"), page.render(t))
			if err != nil {
				t.Fatal(err)
			}
			for _, diff := range diffs {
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
			route.Get("/page", func(r *web.Request) *web.Response {
				if p.notFound {
					return web.Abort(404)
				}
				var form validation.Errors
				for _, message := range p.errors {
					form.Add("field", message)
				}
				page := r.Page(10)
				items := make([]int, min(page.Size, max(0, p.total-page.Offset())))

				return web.View("page", map[string]any{"Paginator": pagination.New(items, p.total, page)}).WithErrors(&web.InputError{Fields: form})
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
