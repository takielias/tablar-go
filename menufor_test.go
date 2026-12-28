package tablar_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/laraveltest"

	tablar "github.com/takielias/tablar-go"
	"github.com/takielias/tablar-go/internal/testapp"
)

// extension is a package that changes the menu.
type extension func(app *laravel.Registrar) error

func (e extension) Register(app *laravel.Registrar) error { return e(app) }

func changing(change func(m *tablar.Menu)) laravel.Package {
	return extension(func(app *laravel.Registrar) error {
		change(tablar.MenuFor(app))

		return nil
	})
}

func startChanged(t *testing.T, items []tablar.Item, change func(m *tablar.Menu)) *laraveltest.Client {
	t.Helper()

	// start appends Tablar, so the extension comes first.
	return startMenu(t, items, testapp.Options{Packages: []laravel.Package{changing(change)}})
}

// These are the cases of BuilderTest in the PHP package about changes.
func TestChangesToTheMenu(t *testing.T) {
	link := func(text string) tablar.Item {
		return tablar.Item{Key: strings.ToLower(text), Text: text, URL: strings.ToLower(text)}
	}
	home, about, profile, demos := link("Home"), link("About"), link("Profile"), link("Demos")
	in := func(parent tablar.Item, children ...tablar.Item) tablar.Item {
		parent.Children = children

		return parent
	}
	type items = []tablar.Item

	for name, test := range map[string]struct {
		items  items
		change func(m *tablar.Menu)
		want   string
	}{
		"add one":                    {nil, func(m *tablar.Menu) { m.Add(home) }, "Home"},
		"add several":                {nil, func(m *tablar.Menu) { m.Add(home).Add(about) }, "Home About"},
		"add several at once":        {nil, func(m *tablar.Menu) { m.Add(home, about) }, "Home About"},
		"add after the configured":   {items{home}, func(m *tablar.Menu) { m.Add(about) }, "Home About"},
		"after":                      {items{home}, func(m *tablar.Menu) { m.AddAfter("home", profile) }, "Home Profile"},
		"after, between":             {items{home, about}, func(m *tablar.Menu) { m.AddAfter("home", profile) }, "Home Profile About"},
		"after, unknown key":         {items{home}, func(m *tablar.Menu) { m.AddAfter("foo", profile) }, "Home"},
		"after, several":             {items{home}, func(m *tablar.Menu) { m.AddAfter("home", about).AddAfter("home", profile) }, "Home Profile About"},
		"after, several at once":     {items{home}, func(m *tablar.Menu) { m.AddAfter("home", profile, about) }, "Home Profile About"},
		"after a child":              {items{in(home, about)}, func(m *tablar.Menu) { m.AddAfter("about", profile) }, "Home[About Profile]"},
		"before":                     {items{profile}, func(m *tablar.Menu) { m.AddBefore("profile", home) }, "Home Profile"},
		"before, unknown key":        {items{home}, func(m *tablar.Menu) { m.AddBefore("foo", profile) }, "Home"},
		"before a child":             {items{in(home, about)}, func(m *tablar.Menu) { m.AddBefore("about", profile) }, "Home[Profile About]"},
		"before, several":            {items{profile}, func(m *tablar.Menu) { m.AddBefore("profile", home).AddBefore("profile", about) }, "Home About Profile"},
		"before, several at once":    {items{profile}, func(m *tablar.Menu) { m.AddBefore("profile", home, about) }, "Home About Profile"},
		"in":                         {items{home}, func(m *tablar.Menu) { m.AddIn("home", profile) }, "Home[Profile]"},
		"in, unknown key":            {items{home}, func(m *tablar.Menu) { m.AddIn("foo", profile) }, "Home"},
		"in, several":                {items{home}, func(m *tablar.Menu) { m.AddIn("home", profile).AddIn("home", about) }, "Home[Profile About]"},
		"in, several at once":        {items{home}, func(m *tablar.Menu) { m.AddIn("home", profile, about) }, "Home[Profile About]"},
		"in an item just added":      {items{home}, func(m *tablar.Menu) { m.AddIn("home", about).AddIn("about", profile) }, "Home[About[Profile]]"},
		"in an item without address": {items{{Key: "x", Text: "X"}}, func(m *tablar.Menu) { m.AddIn("x", about) }, "X[About]"},
		"remove":                     {items{home, profile}, func(m *tablar.Menu) { m.Remove("home") }, "Profile"},
		"remove, unknown key":        {items{home}, func(m *tablar.Menu) { m.Remove("foo") }, "Home"},
		"remove, no key":             {items{{Text: "A", URL: "/a"}}, func(m *tablar.Menu) { m.Remove("") }, "A"},
		"remove several":             {items{home, about, profile}, func(m *tablar.Menu) { m.Remove("home").Remove("about") }, "Profile"},
		"remove a child":             {items{in(home, about, profile)}, func(m *tablar.Menu) { m.Remove("about") }, "Home[Profile]"},
		"remove several children":    {items{in(home, about, profile, demos)}, func(m *tablar.Menu) { m.Remove("about").Remove("demos") }, "Home[Profile]"},
		"remove a parent":            {items{in(home, about), demos}, func(m *tablar.Menu) { m.Remove("home") }, "Demos"},
		"replace":                    {items{home, about}, func(m *tablar.Menu) { m.AddAfter("home", demos).Remove("home") }, "Demos About"},
	} {
		t.Run(name, func(t *testing.T) {
			got := treeAt(startChanged(t, test.items, test.change), "/users")
			for _, text := range []string{"=/home", "=/about", "=/profile", "=/demos", "=/a", "="} {
				got = strings.ReplaceAll(got, text, "")
			}
			if got = strings.NewReplacer("[ ", "[", " ]", "]").Replace(got); got != test.want {
				t.Errorf("got %s, want %s", got, test.want)
			}
		})
	}
}

func TestHas(t *testing.T) {
	items := []tablar.Item{{Key: "home", Text: "Home", Children: []tablar.Item{
		{Key: "about", Text: "About", Children: []tablar.Item{{Key: "profile", Text: "Profile", URL: "/"}}}, {Text: "No key", URL: "/"},
	}}}
	after := changing(func(m *tablar.Menu) {
		for key, want := range map[string]bool{"home": true, "about": true, "profile": true, "demos": false, "": false} {
			if got := m.Has(key); got != want {
				t.Errorf("Has(%q) is %v", key, got)
			}
		}
	})
	_, err := laravel.New(testapp.Build(testapp.Options{Packages: []laravel.Package{
		tablar.New(func(c *tablar.Config) { c.Menu = items }), after,
	}}))
	if err != nil {
		t.Fatal(err)
	}
}

func TestAMistakeInAnAddedItemStopsTheApp(t *testing.T) {
	bad := changing(func(m *tablar.Menu) { m.Add(tablar.Item{Text: "Bad", URL: "javascript:alert(1)"}) })
	double := changing(func(m *tablar.Menu) { m.Add(tablar.Item{Key: "home", Text: "Home again", URL: "/"}) })
	main := tablar.New(func(c *tablar.Config) { c.Menu = []tablar.Item{{Key: "home", Text: "Home", URL: "/"}} })

	for name, test := range map[string]struct {
		packages []laravel.Package
		want     string
	}{
		"before Tablar":           {[]laravel.Package{bad, main}, `"Bad" has a URL that starts with "javascript:"`},
		"after Tablar":            {[]laravel.Package{main, bad}, `"Bad" has a URL that starts with "javascript:"`},
		"same key, before Tablar": {[]laravel.Package{double, main}, `two menu items have the key "home"`},
		"same key, after Tablar":  {[]laravel.Package{main, double}, `two menu items have the key "home"`},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := func() (_ any, err error) {
				defer func() {
					if problem := recover(); problem != nil {
						err = fmt.Errorf("%v", problem)
					}
				}()

				return laravel.New(testapp.Build(testapp.Options{Packages: test.packages}))
			}()
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Errorf("got %v", err)
			}
		})
	}
}

func TestTheMenuCannotChangeAfterStartup(t *testing.T) {
	var menu *tablar.Menu
	startChanged(t, nil, func(m *tablar.Menu) { menu = m })
	for name, change := range map[string]func(){
		"Add":        func() { menu.Add(tablar.Item{Text: "A", URL: "/"}) },
		"Remove":     func() { menu.Remove("a") },
		"PerRequest": func() { menu.PerRequest(nil) },
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("it changed")
				}
			}()
			change()
		})
	}
}

func TestPerRequest(t *testing.T) {
	broken := errors.New("the database is down")
	client := startChanged(t, []tablar.Item{{Key: "home", Text: "Home", URL: "/"}}, func(m *tablar.Menu) {
		m.PerRequest(func(ctx context.Context, m *tablar.Menu) error {
			id := auth.ID(ctx)
			switch id {
			case "":
				return nil
			case testapp.Grace.Email:
				m.Remove("home")
			}
			m.Add(tablar.Item{Key: "mine", Text: "Mine", Route: "users.show", Params: []any{id}, Active: []string{"regex:^users/a"}})

			return nil
		}).PerRequest(func(_ context.Context, m *tablar.Menu) error {
			if m.Has("mine") {
				m.AddIn("mine", tablar.Item{Text: "Child", URL: "/child"})
			}

			return nil
		})
	})
	for name, test := range map[string]struct {
		visitor *laraveltest.Client
		want    string
	}{
		"guest":  {client.NewBrowser(), "Home=/"},
		"member": {client.NewBrowser().ActingAs(testapp.Ada), "Home=/ Mine=/users/ada@example.com*[ Child=/child ]"},
		"admin":  {client.NewBrowser().ActingAs(testapp.Grace), "Mine=/users/grace@example.com*[ Child=/child ]"},
	} {
		if got := treeAt(test.visitor, "/users/ada@example.com"); got != test.want {
			t.Errorf("%s: got %s, want %s", name, got, test.want)
		}
	}

	for name, change := range map[string]func(ctx context.Context, m *tablar.Menu) error{
		"error": func(context.Context, *tablar.Menu) error { return broken },
		"bad item": func(_ context.Context, m *tablar.Menu) error {
			m.Add(tablar.Item{Text: "Secret", URL: "javascript:x"})
			return nil
		},
		"PerRequest": func(_ context.Context, m *tablar.Menu) error { m.PerRequest(nil); return nil },
	} {
		t.Run(name, func(t *testing.T) {
			response := startChanged(t, nil, func(m *tablar.Menu) { m.PerRequest(change) }).Get("/users")
			if response.Status != 500 || strings.Contains(response.Body, "Secret") {
				t.Errorf("status %d: %s", response.Status, response.Body)
			}
		})
	}
}

// Each visitor sees their own menu, also when many ask at the same time. The race
// detector would report a menu that two requests share and change.
func TestRequestsAtTheSameTimeDoNotShareAMenu(t *testing.T) {
	shared := tablar.Item{Key: "shared", Text: "Shared", Attrs: map[string]any{"data-a": "b"}, Children: make([]tablar.Item, 0, 8)}
	client := startMenu(t, []tablar.Item{
		{Key: "home", Text: "Home", URL: "/", Children: []tablar.Item{{Key: "child", Text: "Child", URL: "/child"}}},
		{Text: "Admin", URL: "/admin", Active: []string{"regex:^admin"}, Can: []tablar.Ability{adminOnly}},
	}, testapp.Options{Packages: []laravel.Package{changing(func(m *tablar.Menu) {
		m.PerRequest(func(ctx context.Context, m *tablar.Menu) error {
			path := auth.ID(ctx)
			if path == testapp.Ada.Email {
				m.Remove("child")
			}
			// Add comes last: it makes a new list, which would hide that these share one.
			m.AddIn("home", tablar.Item{Text: "In " + path, URL: "/" + path}).AddBefore("home", tablar.Item{Text: "First " + path, URL: "/" + path})
			m.Add(shared).AddIn("shared", tablar.Item{Text: "For " + path, URL: "/" + path, Active: []string{"regex:" + path}})

			return nil
		})
	})}})

	var group sync.WaitGroup
	for i := range 60 {
		user, other := testapp.Ada, testapp.Grace
		if i%2 == 1 {
			user, other = other, user
		}
		visitor := client.NewBrowser().ActingAs(user)
		group.Go(func() {
			got := treeAt(visitor, fmt.Sprintf("/show/%d", i))
			for _, want := range []string{"For " + user.Email, "In " + user.Email, "First " + user.Email} {
				if strings.Count(got, want) != 1 {
					t.Errorf("want one %q in %s", want, got)
				}
			}
			if strings.Contains(got, other.Email) || strings.Contains(got, "Admin") != user.Admin || strings.Contains(got, "Child") != user.Admin {
				t.Errorf("%s sees the menu of somebody else: %s", user.Name, got)
			}
		})
	}
	group.Wait()
}

func TestTheMenuKeepsCopies(t *testing.T) {
	items := []tablar.Item{{Text: "Home", URL: "/", Children: []tablar.Item{{Text: "Child", URL: "/child", Can: []tablar.Ability{adminOnly}}}}}
	client := startMenu(t, items, testapp.Options{})
	items[0].Children[0].Can[0], items[0].Children[0].Text = anyUser, "Changed"
	if got := treeAt(client.ActingAs(testapp.Ada), "/users"); got != "" {
		t.Errorf("a later change of the app reached the menu: %s", got)
	}
}

func TestCheckMenu(t *testing.T) {
	items := []tablar.Item{
		{Text: "Home", Route: "home"},
		{Text: "Hidden", Can: []tablar.Ability{adminOnly}, Children: []tablar.Item{{Text: "Bad", Route: "nope"}, {Text: "Users", Route: "users.show"}}},
	}
	client := startChanged(t, items, func(m *tablar.Menu) {
		m.PerRequest(func(ctx context.Context, m *tablar.Menu) error {
			m.Add(tablar.Item{Text: "Mine", Route: auth.User[testapp.User](ctx).Name})

			return nil
		})
	})
	err := tablar.CheckMenu(client.Context())
	if err == nil {
		t.Fatal("no error")
	}
	has(t, err.Error(), `the menu item "Bad"`, `"nope"`, `the menu item "Users"`)
	hasNot(t, err.Error(), "Home", "Mine")

	err = tablar.CheckMenu(auth.WithUser(client.Context(), testapp.Ada))
	has(t, err.Error(), `the menu item "Bad"`, `the menu item "Mine"`)

	good := startMenu(t, items[:1], testapp.Options{})
	if err := tablar.CheckMenu(good.Context()); err != nil {
		t.Error(err)
	}
}
