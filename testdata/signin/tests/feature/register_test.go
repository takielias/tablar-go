package feature_test

import (
	"net/url"
	"strings"
	"sync"
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
)

// withPassword returns a form with the password typed twice, and the other fields.
func withPassword(password string, fields ...string) url.Values {
	form := url.Values{"password": {password}, "password_confirmation": {password}}
	for i := 0; i < len(fields); i += 2 {
		form.Set(fields[i], fields[i+1])
	}

	return form
}

func TestRegister(t *testing.T) {
	client, _ := start(t)
	has(t, client.Get("/login").Body, `href="http://example.com/register">Sign up</a>`)
	planted := replay(t, client, sessionCookie)
	client.From("/register").Post("/register", withPassword(password, "name", "Bob", "email", "Bob@Example.com", "id", "99", "email_verified_at", "2026-01-01")).
		AssertRedirect("/dashboard").AssertAuthenticated()

	bob, err := model.Query[models.User]().WhereEq("email", "bob@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if bob.Name != "Bob" || bob.ID == 99 || bob.EmailVerifiedAt != nil || !hash.Check(password, bob.Password) {
		t.Errorf("the account is wrong: %+v", bob)
	}
	if isSignedIn(planted) {
		t.Error("whoever knew the session before is signed in too")
	}
	client.Get("/register").AssertRedirect("/dashboard")
}

func TestMistakesWhileRegistering(t *testing.T) {
	client, _ := start(t)
	for name, test := range map[string]struct {
		form        url.Values
		field, says string
	}{
		"no name":              {withPassword(password, "email", "bob@example.com"), "name", "The name field is required."},
		"a taken address":      {withPassword(password, "name", "Bob", "email", "ADA@example.com"), "email", "The email has already been taken."},
		"a short password":     {withPassword("1234567", "name", "Bob", "email", "bob@example.com"), "password", "at least 8 characters"},
		"a very long password": {withPassword(strings.Repeat("x", 73), "name", "Bob", "email", "bob@example.com"), "password", "72 bytes"},
		"two passwords":        {url.Values{"name": {"Bob"}, "email": {"bob@example.com"}, "password": {password}, "password_confirmation": {"another one"}}, "password", "confirmation does not match"},
	} {
		t.Run(name, func(t *testing.T) {
			page := client.From("/register").Post("/register", test.form).AssertRedirectBackWithErrors(test.field)
			has(t, page.Body, `id="`+test.field+`-error">`, test.says)
		})
	}
	client.AssertDatabaseCount("users", 1)
}

// Two requests at once can both find the address free.
func TestTwoRequestsForOneAddress(t *testing.T) {
	client, _ := start(t)
	browsers := []*laraveltest.Client{client.NewBrowser(), client.NewBrowser(), client.NewBrowser(), client.NewBrowser()}
	var all sync.WaitGroup
	for _, browser := range browsers {
		all.Go(func() {
			browser.From("/register").Post("/register", withPassword(password, "name", "Bob", "email", "bob@example.com")).AssertOK()
		})
	}
	all.Wait()
	client.AssertDatabaseCount("users", 2)
}

func TestTooManyRegistrations(t *testing.T) {
	client, _ := start(t)
	visitor := client.WithoutRedirects()
	for range 10 {
		visitor.Post("/register", nil).AssertStatus(302)
	}
	visitor.Post("/register", nil).AssertStatus(429)
	visitor.Post("/forgot-password", nil).AssertStatus(302)
	visitor.WithIP("203.0.113.9").Post("/register", nil).AssertStatus(302)
}
