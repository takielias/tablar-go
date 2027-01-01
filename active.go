package tablar

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"go.laravel.com/urls"
	"go.laravel.com/web"
)

const regexPrefix = "regex:"

// checkPattern checks a pattern of Item.Active, and compiles it when it is a
// regular expression.
func (m *Menu) checkPattern(pattern string) error {
	expression, isRegexp := strings.CutPrefix(pattern, regexPrefix)
	if !isRegexp {
		if strings.Contains(pattern, "://") {
			return fmt.Errorf("has %q in Active, want a path such as \"users/*\"", pattern)
		}

		return nil
	}
	compiled, err := regexp.Compile(expression)
	if err != nil {
		return fmt.Errorf("has a bad pattern in Active: %w", err)
	}
	if m.regexps == nil {
		m.regexps = map[string]*regexp.Regexp{}
	}
	m.regexps[pattern] = compiled

	return nil
}

// requestOf returns the request that ctx belongs to, or nil when there is none.
func requestOf(ctx context.Context) *web.Request {
	if p, ok := ctx.Value(pageKey{}).(*page); ok {
		return p.request
	}

	return nil
}

// matches reports whether the request is for a path or route that makes item
// active.
func (m *Menu) matches(ctx context.Context, item Item) bool {
	r := requestOf(ctx)
	if r == nil {
		return false
	}

	return r.RouteIs(item.ActiveRoutes...) || slices.ContainsFunc(item.Active, func(pattern string) bool {
		if compiled := m.regexps[pattern]; compiled != nil {
			path := strings.Trim(r.URL.Path, "/")
			if path == "" {
				path = "/"
			}

			return compiled.MatchString(path)
		}
		path, query, hasQuery := strings.Cut(pattern, "?")

		return r.Is(path) && (!hasQuery || matchesText(query, r.URL.RawQuery))
	})
}

// noFit is the fit of a link to another page.
const noFit = -1

// fitOf returns how well href fits the address of the request: the number of
// values in its query, which the page must have too, or noFit. The page may have
// more in its query, such as page=2.
func fitOf(ctx context.Context, href string) int {
	r := requestOf(ctx)
	if r == nil || href == "" {
		return noFit
	}
	link, err := url.Parse(href)
	if err != nil || link.Fragment != "" || strings.HasPrefix(href, "#") {
		return noFit
	}
	here, err := url.Parse(urls.To(ctx, "/"))
	if err != nil || !strings.EqualFold(link.Host, here.Host) || cleanPath(link) != cleanPath(r.URL) {
		return noFit
	}
	fit, query := 0, r.URL.Query()
	for name, values := range link.Query() {
		if !slices.Equal(values, query[name]) {
			return noFit
		}
		fit += len(values)
	}

	return fit
}

// bestFit returns the highest fit in links and below them.
func bestFit(links []menuLink) int {
	best := noFit
	for _, link := range links {
		best = max(best, link.fit, bestFit(link.Children))
	}

	return best
}

// mark sets which links are current and active. Of the links to this page only
// those with the best fit are, so that "/users?role=admin" wins from "/users".
// It reports whether one of links is active.
func mark(links []menuLink, best int) bool {
	active := false
	for i := range links {
		link := &links[i]
		link.Current = link.fit != noFit && link.fit == best
		link.Active = mark(link.Children, best) || link.Current || link.fit == noFit && link.matched
		active = active || link.Active
	}

	return active
}

// cleanPath returns the path of u, in which %2F stays apart from a slash.
func cleanPath(u *url.URL) string {
	segments := strings.Split(strings.Trim(u.EscapedPath(), "/"), "/")
	for i, segment := range segments {
		if plain, err := url.PathUnescape(segment); err == nil {
			segments[i] = url.PathEscape(plain)
		}
	}

	return strings.Join(segments, "/")
}

// matchesText reports whether text matches pattern, in which each * stands for
// any text.
func matchesText(pattern, text string) bool {
	parts := strings.Split(pattern, "*")
	for i, part := range parts {
		parts[i] = regexp.QuoteMeta(part)
	}

	return regexp.MustCompile("^" + strings.Join(parts, ".*") + "$").MatchString(text)
}
