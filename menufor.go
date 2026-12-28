package tablar

import (
	"regexp"
	"slices"

	laravel "go.laravel.com"
)

// Menu is the menu of an app. Get it with [MenuFor].
//
// A key that no item has is no error: the change then does nothing. The item may
// belong to a package that isn't installed.
type Menu struct {
	items   []Item
	regexps map[string]*regexp.Regexp
	errs    []error

	state   menuState
	changes []func() // made at startup, in order
}

type menuState int

const (
	starting menuState = iota
	shared             // by all requests, so it can't change any more
)

// MenuFor returns the menu of the app that is starting, so that the app or
// another package can change it. Call it in Options.Register, or in the Register
// method of a package:
//
//	tablar.MenuFor(app).AddIn("admin", tablar.Item{Text: "Backups", Route: "backups"})
//
// The changes come after the items of [Config], in the order in which they were
// made. A mistake in an item stops the app from starting.
func MenuFor(app *laravel.Registrar) *Menu {
	return laravel.Builder[Menu](app)
}

// Add adds items at the end.
func (m *Menu) Add(items ...Item) *Menu {
	return m.change(func() { m.items = m.insert(m.items, len(m.items), items) })
}

// AddBefore adds items before the one with the key, at the same level.
func (m *Menu) AddBefore(key string, items ...Item) *Menu {
	return m.changeAt(key, func(siblings []Item, i int) []Item { return m.insert(siblings, i, items) })
}

// AddAfter adds items after the one with the key, at the same level.
func (m *Menu) AddAfter(key string, items ...Item) *Menu {
	return m.changeAt(key, func(siblings []Item, i int) []Item { return m.insert(siblings, i+1, items) })
}

// AddIn adds items at the end of the children of the one with the key.
func (m *Menu) AddIn(key string, items ...Item) *Menu {
	return m.changeAt(key, func(siblings []Item, i int) []Item {
		siblings[i].Children = m.insert(siblings[i].Children, len(siblings[i].Children), items)

		return siblings
	})
}

// Remove removes the item with the key, and its children.
func (m *Menu) Remove(key string) *Menu {
	return m.changeAt(key, func(siblings []Item, i int) []Item { return slices.Delete(siblings, i, i+1) })
}

// Has reports whether an item has the key. At startup it knows the items of
// [Config] once Tablar is registered, so list Tablar before packages that ask.
func (m *Menu) Has(key string) bool {
	return key != "" && hasKey(m.items, key)
}

func hasKey(items []Item, key string) bool {
	return slices.ContainsFunc(items, func(item Item) bool { return item.Key == key || hasKey(item.Children, key) })
}

func (m *Menu) change(change func()) *Menu {
	if m.state == shared {
		panic("tablar: the menu can't change after startup, because all requests share it")
	}
	m.changes = append(m.changes, change)
	change()

	return m
}

func (m *Menu) changeAt(key string, change func(siblings []Item, i int) []Item) *Menu {
	return m.change(func() { m.items, _ = changeItem(m.items, key, change) })
}

// changeItem calls change with the item that has the key and its siblings, and
// reports whether there is one.
func changeItem(items []Item, key string, change func(siblings []Item, i int) []Item) ([]Item, bool) {
	if key == "" {
		return items, false
	}
	for i := range items {
		if items[i].Key == key {
			return change(items, i), true
		}
		children, ok := changeItem(items[i].Children, key, change)
		if ok {
			items[i].Children = children

			return items, true
		}
	}

	return items, false
}

// start puts the items of the configuration before the changes that were made
// already, by packages listed before Tablar.
func (m *Menu) start(items []Item) error {
	m.items, m.errs = nil, nil
	m.items = m.insert(nil, 0, items)
	for _, change := range m.changes {
		change()
	}

	return m.err()
}

// share ends the changes at startup. Nothing can return an error there any more,
// so a mistake made since start stops the app with a panic.
func (m *Menu) share() {
	if err := m.err(); err != nil {
		panic("tablar: " + err.Error())
	}
	m.state, m.changes = shared, nil
}
