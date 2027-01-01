package tablar_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	tablar "github.com/takielias/tablar-go"
	"github.com/takielias/tablar-go/internal/testapp"
)

// tree prints the menu that a view gets as Text=address, with a * after an
// active item and its children in brackets.
const tree = `{{define "items"}}{{range .}} {{.Text}}={{.Href}}{{if .Active}}*{{end}}{{if .Children}}[{{template "items" .Children}} ]{{end}}{{end}}{{end -}}
{{template "items" tablarMenu}}`

var (
	adminOnly = auth.Ability[testapp.User](func(_ context.Context, user *testapp.User) error { return auth.Allow(user.Admin) })
	anyUser   = auth.Ability[testapp.User](func(context.Context, *testapp.User) error { return nil })
	guestOnly = auth.GuestAbility[testapp.User](func(_ context.Context, user *testapp.User) error { return auth.Allow(user == nil) })
	broken    = auth.Ability[testapp.User](func(context.Context, *testapp.User) error { return errors.New("the database is down") })
)

// startMenu starts an app that shows the tree of its menu at every address. A
// page below /none has no route, and one below /forbidden is a 403.
func startMenu(t *testing.T, items []tablar.Item, options testapp.Options) *laraveltest.Client {
	t.Helper()
	show := func(*web.Request) *web.Response { return web.View("tree", nil) }
	routes := options.Web
	options.Web = func(route *routing.Router) {
		route.Get("/users", show).Name("users.index")
		route.Get("/users/{user}", show).Name("users.show")
		route.Get("/forbidden/{page}", func(*web.Request) *web.Response { return web.Abort(403) }).Name("forbidden")
		route.Get("/show/{path...}", show)
		route.Get("/", show).Name("home")
		if routes != nil {
			routes(route)
		}
	}
	options.Views = map[string]string{"errors/403.html": tree, "errors/404.html": tree, "tree.html": tree}
	for _, name := range []string{"home", "about", "menu", "admin"} {
		options.Views[name+".html"] = tree
	}

	return start(t, options, func(c *tablar.Config) { c.Menu = items })
}

func treeAt(client *laraveltest.Client, address string) string {
	return strings.TrimSpace(strings.ReplaceAll(client.Get(address).Body, "http://example.com", ""))
}

func isActive(t *testing.T, address string, item tablar.Item) bool {
	t.Helper()
	item.Text = "Item"

	return strings.HasSuffix(strings.Split(treeAt(startMenu(t, []tablar.Item{item}, testapp.Options{}), address)+"[", "[")[0], "*")
}

// These are the cases of ActiveCheckerTest in the PHP package, and more.
func TestActiveItems(t *testing.T) {
	children := func(items ...tablar.Item) tablar.Item { return tablar.Item{Children: items} }
	link := func(url string) tablar.Item { return tablar.Item{Text: "Link", URL: url} }
	pattern := func(patterns ...string) tablar.Item { return tablar.Item{URL: "/elsewhere", Active: patterns} }

	for name, test := range map[string]struct {
		address string
		item    tablar.Item
		want    bool
	}{
		"exact":                        {"/about", link("about"), true},
		"exact, other page":            {"/home", link("about"), false},
		"root":                         {"/", link("/"), true},
		"root, other page":             {"/about", link("/"), false},
		"another page":                 {"/about", link("home"), false},
		"text in front":                {"/about", link("bout"), false},
		"sub page":                     {"/show/about/sub", link("show/about/sub"), true},
		"parent page":                  {"/show/about/sub", link("show/about"), false},
		"child":                        {"/home", children(link("foo"), link("home")), true},
		"no child":                     {"/home", children(link("foo"), link("bar")), false},
		"grandchild":                   {"/home", children(tablar.Item{Text: "Level 1", Children: []tablar.Item{link("foo"), link("home")}}), true},
		"parent with a hash":           {"/home", tablar.Item{URL: "#", Children: []tablar.Item{link("home")}}, true},
		"only a hash":                  {"/home", link("#"), false},
		"path with a hash":             {"/home", link("/home#top"), false},
		"pattern":                      {"/home", pattern("home"), true},
		"pattern, other page":          {"/home", pattern("about"), false},
		"wildcard":                     {"/show/home/sub", pattern("show/home/*"), true},
		"wildcard in a word":           {"/show/home/sub", pattern("show/home/su*"), true},
		"wildcard over a slash":        {"/show/home/sub", pattern("show/hom*"), true},
		"wildcard, other page":         {"/show/home/sub", pattern("show/home/t*"), false},
		"wildcard for everything":      {"/", pattern("*"), true},
		"pattern isn't a prefix":       {"/show/users", pattern("show"), false},
		"pattern for root":             {"/", pattern("/"), true},
		"full address":                 {"/about", link("http://example.com/about"), true},
		"full address of a sub page":   {"/show/about/sub", link("http://example.com/show/about/sub"), true},
		"full address with https":      {"/about", link("https://example.com/about"), true},
		"another site":                 {"/about", link("https://example.org/about"), false},
		"root of another site":         {"/", link("https://example.org"), false},
		"query, link without":          {"/menu?param=option", link("menu"), true},
		"query, pattern without":       {"/menu?param=option", pattern("menu"), true},
		"query, pattern with":          {"/menu?param=option", pattern("menu?param=option"), true},
		"query, pattern with another":  {"/menu?param=option", pattern("menu?param=foo"), false},
		"query, pattern with wildcard": {"/menu?param=option", pattern("menu?param=*"), true},
		"query, link with":             {"/menu?param=option", link("menu?param=option"), true},
		"query, link with another":     {"/menu?param=option", link("menu?param=foo"), false},
		"query, page with more":        {"/menu?param=option&page=2", link("menu?param=option"), true},
		"query, page with less":        {"/menu?a=1", link("menu?a=1&b=2"), false},
		"query with a list":            {"/menu?a=1&a=2", link("menu?a=1&a=2"), true},
		"query with a longer list":     {"/menu?a=1&a=2", link("menu?a=1"), false},
		"query in another order":       {"/menu?b=2&a=1", link("menu?a=1&b=2"), true},
		"query missing":                {"/menu", link("menu?param=option"), false},
		"query on a sub page":          {"/show/item1?param=option", link("show/item1"), true},
		"query, wildcard for the page": {"/show/item1?param=option", pattern("show/*"), true},
		"expression":                   {"/show/1", pattern("regex:^show/[0-9]+$"), true},
		"expression, other page":       {"/show/1", pattern("regex:^shows/[0-9]+$"), false},
		"expression for root":          {"/", pattern("regex:^/$"), true},
		"own address after patterns":   {"/home", tablar.Item{URL: "home", Active: []string{"about", "no-home"}}, true},
		"slash at the end":             {"/about", link("/about/"), true},
		"slash in a segment":           {"/show/a%2Fb", link("/show/a/b"), false},
		"the same slash in a segment":  {"/show/a%2Fb", link("/show/a%2fb"), true},
		"Bengali address":              {"/show/%E0%A6%95", link("/show/ক"), true},
		"route":                        {"/users", tablar.Item{Route: "users.index"}, true},
		"route with parameter":         {"/users/7", tablar.Item{Route: "users.show", Params: []any{7}}, true},
		"route with another parameter": {"/users/7", tablar.Item{Route: "users.show", Params: []any{8}}, false},
		"route pattern":                {"/users/7", tablar.Item{Route: "home", ActiveRoutes: []string{"users.*"}}, true},
		"route pattern, other page":    {"/about", tablar.Item{Route: "home", ActiveRoutes: []string{"users.*"}}, false},
		"no route":                     {"/none/users", tablar.Item{URL: "/x", ActiveRoutes: []string{"*"}}, false},
	} {
		t.Run(name, func(t *testing.T) {
			if got := isActive(t, test.address, test.item); got != test.want {
				t.Errorf("active is %v at %s, want %v", got, test.address, test.want)
			}
		})
	}
}

func TestTheItemWithTheBestQueryIsActive(t *testing.T) {
	items := []tablar.Item{
		{Text: "All", URL: "/menu", Active: []string{"menu*", "about"}},
		{Text: "Group", Children: []tablar.Item{
			{Text: "Office", URL: "/menu?category=office"},
			{Text: "Sale", URL: "/menu?category=office&sale=1"},
			{Text: "Secret", URL: "/menu?category=secret", Can: []tablar.Ability{adminOnly}},
		}},
	}
	for address, want := range map[string]string{
		"/menu":                              "All",
		"/menu?other=1":                      "All",
		"/menu?page=2":                       "All",
		"/menu?category=garden":              "All",
		"/menu?category=secret":              "All", // the visitor can't see the better one
		"/menu?category=office":              "Group Office",
		"/menu?page=2&category=office":       "Group Office",
		"/menu?sale=1&category=office&b=2":   "Group Sale",
		"/menu?category=office&category=two": "All",
		"/about":                             "All",
		"/home":                              "",
	} {
		t.Run(address, func(t *testing.T) {
			var active []string
			for _, item := range strings.Fields(treeAt(startMenu(t, items, testapp.Options{}), address)) {
				if name, _, _ := strings.Cut(item, "="); strings.Contains(item, "*") {
					active = append(active, name)
				}
			}
			if got := strings.Join(active, " "); got != want {
				t.Errorf("active: %q, want %q", got, want)
			}
		})
	}
}

func TestAPageOverHTTPSHasActiveItems(t *testing.T) {
	client := startMenu(t, []tablar.Item{{Text: "About", URL: "about"}}, testapp.Options{Env: map[string]string{"APP_URL": "http://other.test"}})
	if got := treeAt(client, "https://example.com/about"); got != "About=https://example.com/about*" {
		t.Error(got)
	}
}

// These are the cases of BuilderTest in the PHP package about addresses.
func TestMenuAddresses(t *testing.T) {
	client := startMenu(t, []tablar.Item{
		{Text: "Home", URL: "/"},
		{Text: "About", URL: "/about", Children: []tablar.Item{{Text: "Test", URL: "/test"}}},
		{Text: "Users", Route: "users.index"},
		{Text: "User", Route: "users.show", Params: []any{"user", 7, "tab", "log"}},
		{Text: "Tabler", URL: "https://tabler.io/icons"},
		{Text: "Mail", URL: "mailto:ada@example.com"},
	}, testapp.Options{})
	want := "Home=/* About=/about[ Test=/test ] Users=/users User=/users/7?tab=log Tabler=https://tabler.io/icons Mail=mailto:ada@example.com"
	if got := treeAt(client, "/"); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestWhoSeesAnItem(t *testing.T) {
	item := func(text string, can ...tablar.Ability) tablar.Item {
		return tablar.Item{Text: text, URL: "/" + text, Can: can}
	}
	client := startMenu(t, []tablar.Item{
		item("all"),
		item("empty", []tablar.Ability{}...),
		item("guest", guestOnly),
		item("user", anyUser),
		item("admin", adminOnly),
		item("either", adminOnly, guestOnly),
		{Text: "parent", Children: []tablar.Item{item("secret", adminOnly), {Text: "deep", Children: []tablar.Item{item("deeper", adminOnly)}}}},
		{Text: "closed", Can: []tablar.Ability{adminOnly}, Children: []tablar.Item{item("open")}},
	}, testapp.Options{})

	const (
		guest  = "all=/all empty=/empty guest=/guest either=/either"
		member = "all=/all empty=/empty user=/user"
		admin  = "all=/all empty=/empty user=/user admin=/admin either=/either parent=[ secret=/secret deep=[ deeper=/deeper ] ] closed=[ open=/open ]"
		noAuth = "all=/all empty=/empty"
	)
	for name, test := range map[string]struct {
		visitor *laraveltest.Client
		want    string
		none    string // on a page for a URL without a route
	}{
		"guest":  {client.NewBrowser(), guest, noAuth},
		"member": {client.NewBrowser().ActingAs(testapp.Ada), member, member},
		"admin":  {client.NewBrowser().ActingAs(testapp.Grace), admin, admin},
	} {
		t.Run(name, func(t *testing.T) {
			for address, want := range map[string]string{"/": test.want, "/forbidden/x": test.want, "/missing": test.want, "/none/x": test.none} {
				if got := treeAt(test.visitor, address); got != want {
					t.Errorf("at %s:\ngot  %s\nwant %s", address, got, want)
				}
			}
		})
	}
}

// ActingAs also signs in on a URL without a route. A session can't.
func TestASessionUserIsAGuestWhereNoRouteIs(t *testing.T) {
	items := []tablar.Item{{Text: "Home", URL: "/"}, {Text: "Mine", URL: "/mine", Can: []tablar.Ability{anyUser}}}
	for name, test := range map[string]struct {
		web  func(route *routing.Router)
		want string
	}{
		"without a fallback route": {accountRoutes, "Home=/"},
		"with a fallback route": {func(route *routing.Router) {
			accountRoutes(route)
			route.Fallback(func(*web.Request) *web.Response { return web.Abort(404) })
		}, "Home=/ Mine=/mine"},
	} {
		t.Run(name, func(t *testing.T) {
			client := startMenu(t, items, testapp.Options{Web: test.web})
			client.Post("/login", nil)
			if got := treeAt(client, "/users"); got != "Home=/ Mine=/mine" {
				t.Fatalf("not signed in: %s", got)
			}
			if got := treeAt(client, "/none/x"); got != test.want {
				t.Errorf("got %s, want %s", got, test.want)
			}
		})
	}
}

func TestAnErrorInAPermissionStopsThePage(t *testing.T) {
	for name, can := range map[string][]tablar.Ability{"alone": {broken}, "before one that allows": {broken, anyUser}} {
		t.Run(name, func(t *testing.T) {
			client := startMenu(t, []tablar.Item{{Text: "Secret", URL: "/secret", Can: can}}, testapp.Options{}).ActingAs(testapp.Ada)
			response := client.Get("/users")
			if response.Status != 500 || strings.Contains(response.Body, "Secret") {
				t.Errorf("status %d: %s", response.Status, response.Body)
			}
		})
	}
}

// A parent isn't active because of a child that the visitor can't see: that
// would tell them that the page exists.
func TestAHiddenChildDoesNotShowInItsParent(t *testing.T) {
	client := startMenu(t, []tablar.Item{{Text: "Parent", Children: []tablar.Item{
		{Text: "Open", URL: "/open"}, {Text: "Secret", URL: "/about", Can: []tablar.Ability{adminOnly}},
	}}}, testapp.Options{})
	if got := treeAt(client.ActingAs(testapp.Ada), "/about"); got != "Parent=[ Open=/open ]" {
		t.Error(got)
	}
	if got := treeAt(client.ActingAs(testapp.Grace), "/about"); got != "Parent=*[ Open=/open Secret=/about* ]" {
		t.Error(got)
	}
}

func TestMenuTextsAreTranslated(t *testing.T) {
	client := startMenu(t, []tablar.Item{{Text: "Users", URL: "/a"}, {Text: "Other", URL: "/b"}}, testapp.Options{
		Env: map[string]string{"APP_LOCALE": "bn"}, Texts: map[string]string{"Users": "ব্যবহারকারী"},
	})
	if got := treeAt(client, "/"); got != "ব্যবহারকারী=/a Other=/b" {
		t.Error(got)
	}
}

func TestAMenuWithMistakesStopsTheApp(t *testing.T) {
	for want, item := range map[string]tablar.Item{
		`"without a text" needs a Text`:                      {URL: "/"},
		`"A" has both a Route and a URL`:                     {Text: "A", Route: "home", URL: "/"},
		`"A" has Params but no Route`:                        {Text: "A", URL: "/", Params: []any{1}},
		`"A" leads nowhere`:                                  {Text: "A"},
		`"A > B" leads nowhere`:                              {Text: "A", Children: []tablar.Item{{Text: "B"}}},
		`"A" has a URL that starts with "javascript:"`:       {Text: "A", URL: "JavaScript:alert(1)"},
		`"A" has a URL that starts with "data:"`:             {Text: "A", URL: "data:text/html,x"},
		`"A" has a bad URL`:                                  {Text: "A", URL: " javascript:alert(1)"},
		`"C" has a URL that starts with "vbscript:"`:         {Text: "C", URL: "vbscript:x"},
		"\"B\" has a bad URL":                                {Text: "B", URL: "java\nscript:alert(1)"},
		`"A" has a nil in Can`:                               {Text: "A", URL: "/", Can: []tablar.Ability{nil}},
		`"A" can't have the attribute "onclick"`:             {Text: "A", URL: "/", Attrs: map[string]any{"onclick": "x()"}},
		`"A" can't have the attribute "HREF": use Route`:     {Text: "A", URL: "/", Attrs: map[string]any{"HREF": "javascript:x"}},
		`"A" can't have the attribute "style"`:               {Text: "A", URL: "/", Attrs: map[string]any{"style": "x"}},
		`"A" can't have the attribute "class": the item has`: {Text: "A", URL: "/", Attrs: map[string]any{"class": "x"}},
		`"A" can't have the attribute "a b": that isn't`:     {Text: "A", URL: "/", Attrs: map[string]any{"a b": "x"}},
		`"A" has a bad pattern in Active`:                    {Text: "A", URL: "/", Active: []string{"regex:("}},
		`"A" has "https://example.com/x" in Active`:          {Text: "A", URL: "/", Active: []string{"https://example.com/x"}},
		`two menu items have the key "x"`:                    {Text: "A", URL: "/", Key: "x", Children: []tablar.Item{{Text: "B", URL: "/", Key: "x"}}},
	} {
		t.Run(want, func(t *testing.T) {
			_, err := laravel.New(testapp.Build(testapp.Options{Packages: []laravel.Package{
				tablar.New(func(c *tablar.Config) { c.Menu = []tablar.Item{item} }),
			}}))
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("got %v", err)
			}
		})
	}
}

func TestAnItemWithoutChildrenIsHidden(t *testing.T) {
	client := startMenu(t, []tablar.Item{{Text: "Reports", Key: "reports"}, {Text: "Home", URL: "/"}}, testapp.Options{})
	if got := treeAt(client, "/users"); got != "Home=/" {
		t.Error(got)
	}
}

func TestAnUnknownRouteStopsThePage(t *testing.T) {
	client := startMenu(t, []tablar.Item{{Text: "A", Route: "nope"}}, testapp.Options{})
	if got := client.Get("/users").Status; got != 500 {
		t.Errorf("status %d", got)
	}
}
