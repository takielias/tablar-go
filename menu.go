package tablar

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"html/template"
	"maps"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/lang"
	"go.laravel.com/urls"
)

// Item is a link in the menu, or, when it has Children, a heading that opens
// them. There may be any number of levels.
type Item struct {
	// Key names the item for code that changes the menu. An item with a key
	// but no address and no children is hidden, until something is added in it.
	Key string

	// Text is what the visitor reads. It is translated like {{__ "Text"}}.
	Text string

	// Icon holds the classes of a Tabler icon, such as "ti ti-users", and
	// IconColor the name of a Tabler color, such as "red".
	Icon, IconColor string

	// Route is the name of a route, and Params are its parameters as the route
	// template function takes them.
	Route  string
	Params []any

	// URL is a path such as "/users" or a full address, for an item without a
	// Route.
	URL string

	// An item is active on its own address, and when one of its children is. Of
	// several items for the same path, the one with the most matching values in
	// its query is. Active lists other paths, such as "users/*", and ActiveRoutes
	// names of routes, such as "users.*". A * stands for any text. A path that
	// starts with "regex:" is a regular expression.
	Active, ActiveRoutes []string

	// Can lists who may see the item: anyone that at least one of these allows.
	// Everyone sees an item without Can. It hides the link and nothing else, so
	// the route needs a check of its own.
	Can []Ability

	// Label is a short text beside the item, such as "New", and LabelColor the
	// name of a Tabler color. The default is "primary".
	Label, LabelColor string

	// Target, ID and Class are attributes of the link. Attrs holds others, such
	// as {"data-help": "users"}. A true value gives an attribute without a value,
	// and false leaves it out.
	Target, ID, Class string
	Attrs             map[string]any

	// Children are shown when the visitor opens the item. The item's own address
	// can't be clicked then, and it is hidden when the visitor may see no child.
	Children []Item
}

// Ability decides whether the visitor may see an item. Every auth.Ability and
// auth.GuestAbility is one.
type Ability interface {
	Allowed(ctx context.Context) (bool, error)
}

// menuLink is an item as one visitor sees it on one page. The menu views read
// it.
type menuLink struct {
	Item
	Children []menuLink
	Href     string
	Active   bool
	Current  bool // the page is that of the link itself

	fit     int  // see fitOf
	matched bool // Item.Active or Item.ActiveRoutes has this page
}

// insert returns siblings with items added at i. It keeps copies, so that later
// changes to a slice or map of the caller don't reach the menu.
func (m *Menu) insert(siblings []Item, i int, items []Item) []Item {
	for _, item := range items {
		m.check(item, "")
	}

	return slices.Insert(siblings, i, cloneItems(items)...)
}

func cloneItems(items []Item) []Item {
	items = slices.Clone(items)
	for i, item := range items {
		items[i].Params = slices.Clone(item.Params)
		items[i].Active = slices.Clone(item.Active)
		items[i].ActiveRoutes = slices.Clone(item.ActiveRoutes)
		items[i].Can = slices.Clone(item.Can)
		items[i].Attrs = maps.Clone(item.Attrs)
		items[i].Children = cloneItems(item.Children)
	}

	return items
}

// check collects what is wrong with an item, as far as that is known without
// the routes of the app.
func (m *Menu) check(item Item, parents string) {
	name := parents + cmp.Or(item.Text, item.Key, "without a text")
	wrong := func(format string, args ...any) {
		m.errs = append(m.errs, fmt.Errorf("the menu item %q "+format, append([]any{name}, args...)...))
	}

	if item.Text == "" {
		wrong("needs a Text")
	}
	switch {
	case item.Route != "" && item.URL != "":
		wrong("has both a Route and a URL, choose one")
	case item.Route == "" && len(item.Params) > 0:
		wrong("has Params but no Route")
	case item.Route == "" && item.URL == "" && len(item.Children) == 0 && item.Key == "":
		wrong("leads nowhere: give it a Route, a URL, Children, or a Key to add children later")
	}
	if err := checkURL(item.URL); err != nil {
		wrong("%w", err)
	}
	if slices.Contains(item.Can, nil) {
		wrong("has a nil in Can")
	}
	for _, attr := range slices.Sorted(maps.Keys(item.Attrs)) {
		if reason := refusedAttr(attr); reason != "" {
			wrong("can't have the attribute %q: %s", attr, reason)
		}
	}
	for _, pattern := range item.Active {
		if err := m.checkPattern(pattern); err != nil {
			wrong("%w", err)
		}
	}
	for _, child := range item.Children {
		m.check(child, name+" > ")
	}
}

// repeatedKeys returns an error for each key that more than one item has.
func repeatedKeys(items []Item, seen map[string]bool) []error {
	var errs []error
	for _, item := range items {
		if item.Key != "" && seen[item.Key] {
			errs = append(errs, fmt.Errorf("two menu items have the key %q", item.Key))
		}
		seen[item.Key] = true
		errs = append(errs, repeatedKeys(item.Children, seen)...)
	}

	return errs
}

// checkURL refuses links that run code, such as javascript: ones. html/template
// would replace them with a harmless link, without a word to the developer.
func checkURL(link string) error {
	parsed, err := url.Parse(link)
	if err != nil {
		return fmt.Errorf("has a bad URL: %w", err)
	}
	if !slices.Contains([]string{"", "http", "https", "mailto"}, parsed.Scheme) {
		return fmt.Errorf("has a URL that starts with %q, want a path or a link for http, https or mailto", parsed.Scheme+":")
	}

	return nil
}

var attrName = regexp.MustCompile(`^[a-z][a-z0-9_.:-]*$`)

func refusedAttr(name string) string {
	switch lower := strings.ToLower(name); {
	case !attrName.MatchString(lower):
		return "that isn't a name of an attribute"
	case slices.Contains([]string{"class", "id", "target"}, lower):
		return "the item has a field for it"
	case lower == "href":
		return "use Route or URL"
	case lower == "aria-current":
		return "the menu sets it"
	case lower == "style" || strings.HasPrefix(lower, "on"):
		return "a strict Content Security Policy blocks it, use Class or a script"
	}

	return ""
}

// links returns what the visitor of ctx sees of items. Which of them are active
// is left to mark, because that depends on the whole menu.
func (m *Menu) links(ctx context.Context, items []Item) ([]menuLink, error) {
	var links []menuLink
	for _, item := range items {
		if ok, err := allowed(ctx, item.Can); err != nil {
			return nil, fmt.Errorf("tablar: the menu item %q: %w", item.Text, err)
		} else if !ok {
			continue
		}
		children, err := m.links(ctx, item.Children)
		if err != nil {
			return nil, err
		}
		if len(children) == 0 && (len(item.Children) > 0 || item.Route == "" && item.URL == "") {
			continue
		}
		href, err := item.href(ctx)
		if err != nil {
			return nil, err
		}
		link := menuLink{Item: item, Children: children, Href: href}
		link.Text = lang.Get(ctx, item.Text)
		if item.Label != "" {
			link.Label = lang.Get(ctx, item.Label)
		}
		link.fit, link.matched = fitOf(ctx, href), m.matches(ctx, item)
		if len(children) > 0 {
			link.Attrs = withoutToggleAttrs(item.Attrs)
		}
		links = append(links, link)
	}

	return links, nil
}

// withoutToggleAttrs leaves out the attributes that open and close the
// children, which the view sets.
func withoutToggleAttrs(attrs map[string]any) map[string]any {
	attrs = maps.Clone(attrs)
	maps.DeleteFunc(attrs, func(name string, _ any) bool {
		return slices.Contains([]string{"type", "role", "aria-expanded", "data-bs-toggle", "data-bs-auto-close"}, strings.ToLower(name))
	})

	return attrs
}

func (i Item) href(ctx context.Context) (string, error) {
	if i.Route == "" {
		if i.URL == "" {
			return "", nil
		}

		return urls.To(ctx, i.URL), nil
	}
	link, err := urls.Route(ctx, i.Route, i.Params...)
	if err != nil {
		return "", fmt.Errorf("tablar: the menu item %q: %w", i.Text, err)
	}

	return link, nil
}

// allowed reports whether the visitor may see an item with these abilities.
func allowed(ctx context.Context, can []Ability) (bool, error) {
	if len(can) == 0 {
		return true, nil
	}
	if !hasAuth(ctx) {
		return false, nil
	}
	for _, ability := range can {
		if ok, err := ability.Allowed(ctx); err != nil || ok {
			return ok && err == nil, err
		}
	}

	return false, nil
}

// hasAuth reports whether ctx knows who the visitor is. The page for a URL
// without a route doesn't, because the app's web middleware never ran. Every
// ability panics there, and the framework has no other way to ask.
func hasAuth(ctx context.Context) (ok bool) {
	defer func() { ok = recover() == nil }()
	auth.Check(ctx)

	return true
}

// err returns everything that is wrong with the menu.
func (m *Menu) err() error {
	return errors.Join(slices.Concat(m.errs, repeatedKeys(m.items, map[string]bool{}))...)
}

// funcs returns the template function that the menu views call.
func (m *Menu) funcs(ctx context.Context) template.FuncMap {
	return template.FuncMap{
		"tablarMenu": func() ([]menuLink, error) {
			own, err := m.forRequest(ctx)
			if err != nil {
				return nil, err
			}

			links, err := own.links(ctx, own.items)
			mark(links, bestFit(links))

			return links, err
		},
	}
}
