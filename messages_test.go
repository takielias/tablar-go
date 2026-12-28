package tablar_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/pagination"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	tablar "github.com/takielias/tablar-go"
	"github.com/takielias/tablar-go/internal/testapp"
)

func TestAlerts(t *testing.T) {
	client := start(t, testapp.Options{
		Views: map[string]string{"alerts.html": `{{template "tablar::alerts" .}}`},
		Web: func(route *routing.Router) {
			route.Post("/form", func(*web.Request) *web.Response {
				var fields validation.Errors
				fields.Add("name", "No name.")
				fields.Add("name", "Too <short>.")
				fields.Add("email", "No email.")

				return web.InvalidErrors(fields)
			})
			route.Post("/save", func(*web.Request) *web.Response {
				return web.Redirect("/alerts").With("success", "The user is saved.")
			})
		},
	})

	if html := strings.TrimSpace(client.Get("/alerts").AssertOK().Body); html != "" {
		t.Errorf("without messages the view prints %q", html)
	}

	html := client.WithSession(map[string]any{
		"error": "It <broke>", "warning": "Nearly full", "success": "Saved", "message": "Hello",
	}).Get("/alerts").AssertOK().Body
	has(t, html, "alert-info", "Hello", "alert-success", "Saved", "alert-warning", "Nearly full", "alert-danger", "It &lt;broke&gt;")
	if count := strings.Count(html, `<button type="button" class="btn-close" data-bs-dismiss="alert" aria-label="Close">`); count != 3 {
		t.Errorf("%d alerts can be closed, want 3", count)
	}
	hasNot(t, client.WithSession(map[string]any{"success": ""}).Get("/alerts").Body, "alert")
	has(t, client.WithSession(map[string]any{"message": 5}).Get("/alerts").Body, ">5<")

	browser := client.NewBrowser()
	has(t, browser.Post("/save", nil).Body, "alert-success", "The user is saved.")
	hasNot(t, browser.Get("/alerts").Body, "alert")
	has(t, browser.From("/alerts").Post("/form", nil).Body, "No name.", "Too &lt;short&gt;.", "No email.")
	hasNot(t, browser.Get("/alerts").Body, "alert")
}

func paginatorPage(t *testing.T, target string, paginator func(r *web.Request) any) string {
	t.Helper()
	client := start(t, testapp.Options{
		Views: map[string]string{"list.html": `{{template "tablar::pagination" .List}}`},
		Web: func(route *routing.Router) {
			route.Get("/items/list", func(r *web.Request) *web.Response {
				return web.View("list", map[string]any{"List": paginator(r)})
			})
		},
	})

	return client.Get("/items/list" + target).AssertOK().Body
}

func TestPagination(t *testing.T) {
	const (
		noPrevious = `<li class="page-item disabled" aria-disabled="true"><span class="page-link text-nowrap"><svg`
		gap        = `<span class="page-link">...</span>`
	)
	link := func(page int) string {
		return fmt.Sprintf(`href="http://example.com/items/list?page=%d"`, page)
	}
	current := func(page int) string {
		return fmt.Sprintf(`<li class="page-item active" aria-current="page"><span class="page-link">%d</span>`, page)
	}
	counted := func(total int) func(*web.Request) any {
		return func(r *web.Request) any {
			page := r.Page(10)

			return pagination.New(make([]int, max(0, min(10, total-page.Offset()))), total, page)
		}
	}
	for name, test := range map[string]struct {
		target string
		total  int
		has    []string
		hasNot []string
	}{
		"first":  {"", 95, []string{"<span>1</span> to <span>10</span> of <span>95</span>", noPrevious, current(1), link(2), link(10), link(2) + ` rel="next"`}, []string{`rel="prev"`}},
		"middle": {"?page=5", 200, []string{"<span>41</span> to <span>50</span> of <span>200</span>", link(4) + ` rel="prev"`, link(1), current(5), gap, link(20), link(6) + ` rel="next"`}, nil},
		"last":   {"?page=10", 95, []string{"<span>91</span> to <span>95</span> of <span>95</span>", link(9) + ` rel="prev"`, current(10), `aria-disabled="true"><span class="page-link text-nowrap">Next`}, []string{`rel="next"`}},
	} {
		t.Run(name, func(t *testing.T) {
			html := paginatorPage(t, test.target, counted(test.total))
			has(t, html, test.has...)
			hasNot(t, html, append(test.hasNot, `href="#"`)...)
		})
	}
	for name, total := range map[string]int{"single page": 10, "no items": 0} {
		t.Run(name, func(t *testing.T) {
			if html := strings.TrimSpace(paginatorPage(t, "", counted(total))); html != "" {
				t.Errorf("got %s", html)
			}
		})
	}
	t.Run("without a total", func(t *testing.T) {
		html := paginatorPage(t, "?page=2", func(r *web.Request) any {
			return pagination.NewSimple(make([]int, 11), r.Page(10))
		})
		has(t, html, link(1)+` rel="prev"`, link(3)+` rel="next"`)
		hasNot(t, html, "Showing", "active")
	})
}

func TestErrorPages(t *testing.T) {
	client := start(t, testapp.Options{
		Views: map[string]string{
			"errors/4xx.html": `{{template "tablar::page" .}}{{define "head"}}{{head .Title}}{{end}}{{define "content"}}{{template "tablar::error" .}}{{end}}`,
			"errors/5xx.html": `{{template "tablar::errors.minimal" .}}`,
		},
		Web: func(route *routing.Router) {
			route.Get("/error/{status}", func(r *web.Request) *web.Response {
				return web.Abort(map[string]int{"403": 403, "404": 404, "503": 503}[r.PathValue("status")])
			})
			route.Get("/error/secret", func(*web.Request) *web.Response {
				return web.Fail(errors.New("the password is hunter2"))
			})
		},
	}, func(c *tablar.Config) { c.Brand.URL = "/admin" })

	for path, want := range map[string]struct {
		status int
		shell  bool
		title  string
	}{
		"/error/403":    {403, true, "Forbidden"},
		"/error/404":    {404, true, "Not Found"},
		"/no/such/page": {404, true, "Not Found"},
		"/error/503":    {503, false, "Service Unavailable"},
		"/error/secret": {500, false, "Server Error"},
	} {
		t.Run(path, func(t *testing.T) {
			response := client.ActingAs(testapp.Ada).Get(path)
			if response.Status != want.status {
				t.Errorf("status is %d", response.Status)
			}
			has(t, response.Body, "tablar.theme", "<title>"+want.title, "tablar.css",
				fmt.Sprintf(`<div class="empty-header">%d</div>`, want.status),
				`<p class="empty-subtitle text-secondary">`+want.title,
				`<a href="http://example.com/admin" class="btn btn-primary">`)
			hasNot(t, response.Body, "hunter2")
			if shell := strings.Contains(response.Body, "page-wrapper"); shell != want.shell {
				t.Errorf("layout shown: %v", shell)
			}
		})
	}
}

func TestAFallbackRouteKeepsTheUser(t *testing.T) {
	notFound := func(fallback bool) string {
		browser := start(t, testapp.Options{
			Views: map[string]string{
				"errors/4xx.html": `{{template "tablar::page" .}}{{define "content"}}{{template "tablar::error" .}}{{end}}`,
			},
			Web: func(route *routing.Router) {
				accountRoutes(route)
				if fallback {
					route.Fallback(func(*web.Request) *web.Response { return web.Abort(404) })
				}
			},
		}).NewBrowser()
		browser.Post("/login", nil)

		return browser.Get("/no/such/page").Body
	}
	hasNot(t, notFound(false), "Open user menu")
	has(t, notFound(true), "Open user menu", `<div class="empty-header">404</div>`)
}
