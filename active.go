package tablar

import (
	"context"
	"fmt"
	"maps"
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

// isCurrent reports whether href is the address of the request. The query only
// counts when href has one.
func isCurrent(ctx context.Context, href string) bool {
	r := requestOf(ctx)
	if r == nil || href == "" {
		return false
	}
	link, err := url.Parse(href)
	if err != nil || link.Fragment != "" || strings.HasPrefix(href, "#") {
		return false
	}
	here, err := url.Parse(urls.To(ctx, "/"))
	if err != nil || !strings.EqualFold(link.Host, here.Host) || cleanPath(link) != cleanPath(r.URL) {
		return false
	}

	return link.RawQuery == "" || maps.EqualFunc(link.Query(), r.URL.Query(), slices.Equal[[]string])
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
