package feature_test

import (
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

const (
	password       = "correct horse battery"
	sessionCookie  = "laravel_session"
	rememberCookie = "remember_web"
)

var (
	token  = regexp.MustCompile(`name="_token" value="([^"]+)"`)
	nonce  = regexp.MustCompile(`nonce="[^"]*"`)
	script = regexp.MustCompile(`(?s)<(script|title|style)\b.*?</(script|title|style)>`)
)

// withoutSecrets removes what differs in every session.
func withoutSecrets(html string) string {
	html = nonce.ReplaceAllString(html, "")
	if found := token.FindStringSubmatch(html); found != nil {
		html = strings.ReplaceAll(html, found[1], "TOKEN")
	}

	return html
}

// text removes what a visitor doesn't read.
func text(html string) string { return script.ReplaceAllString(html, "") }

// start returns a visitor of the app, and Ada, whose account exists.
func start(t *testing.T, env ...string) (*laraveltest.Client, models.User) {
	t.Helper()
	values := map[string]string{"APP_URL": "http://example.com", "APP_DEBUG": "false", "DATABASE_URL": "sqlite::memory:"}
	for i := 0; i < len(env); i += 2 {
		values[env[i]] = env[i+1]
	}
	client := tests.New(t, laraveltest.Env(values))
	hashed, err := hash.Make(client.Context(), password)
	if err != nil {
		t.Fatal(err)
	}

	return client, client.Create(factories.User, func(user *models.User) {
		user.Name, user.Email, user.Password = "Ada Lovelace", "ada@example.com", hashed
	})
}

func credentials(email, password string) url.Values {
	return url.Values{"email": {email}, "password": {password}}
}

func signIn(client *laraveltest.Client, more ...string) *webtest.Response {
	form := credentials("ada@example.com", password)
	for _, name := range more {
		form.Set(name, "1")
	}

	return client.From("/login").Post("/login", form)
}

func has(t *testing.T, html string, texts ...string) {
	t.Helper()
	for _, text := range texts {
		if !strings.Contains(html, text) {
			t.Errorf("missing: %s\nin:\n%s", text, html)
		}
	}
}

// replay returns a new browser that has only the named cookies of another.
func replay(t *testing.T, client *laraveltest.Client, names ...string) *laraveltest.Client {
	t.Helper()
	thief := client.NewBrowser()
	for _, name := range names {
		value, ok := client.Cookie(name)
		if !ok {
			t.Fatalf("there is no cookie %s", name)
		}
		thief.SetCookie(name, value)
	}

	return thief
}

func isSignedIn(client *laraveltest.Client) bool {
	return client.WithoutRedirects().Get("/dashboard").Status == 200
}

func TestSignIn(t *testing.T) {
	client, ada := start(t)
	if isSignedIn(client) {
		t.Fatal("a guest sees the dashboard")
	}
	client.Get("/dashboard?from=mail").AssertRedirect("/login")
	signIn(client).AssertRedirect("/dashboard?from=mail").AssertOK().AssertAuthenticatedAs(&ada)
	client.Get("/login").AssertRedirect("/dashboard")
}

func TestMistakesInTheForm(t *testing.T) {
	client, _ := start(t)
	page := client.From("/login").Post("/login", url.Values{"email": {"ada"}, "password": {""}, "remember": {"1"}}).
		AssertRedirectBackWithErrors("email", "password")
	has(t, page.Body, `value="ada"`, `name="remember" value="1" checked`,
		`aria-invalid="true" aria-describedby="email-error" autofocus`, `id="email-error">The email field must be a valid email address.<`,
		`aria-invalid="true" aria-describedby="password-error"`, `id="password-error">The password field is required.<`)
}

func TestTheSameAnswerForAnUnknownAccount(t *testing.T) {
	client, _ := start(t)
	answer := func(email string) (int, string) {
		page := client.NewBrowser().From("/login").Post("/login", credentials(email, "wrong password")).AssertRedirectBackWithErrors("email")

		return page.Status, strings.ReplaceAll(withoutSecrets(page.Body), email, "EMAIL")
	}
	status, body := answer("ada@example.com")
	if otherStatus, other := answer("bob@example.com"); other != body || otherStatus != status {
		t.Errorf("the pages differ:\n%s\n%s", body, other)
	}
	has(t, body, "These credentials do not match our records.")
}

func TestTooManyAttempts(t *testing.T) {
	client, _ := start(t)
	for _, email := range []string{"ada@example.com", "bob@example.com"} {
		for range 5 {
			client.From("/login").Post("/login", credentials(email, "wrong password"))
		}
		// The right password doesn't help any more, whichever way the address is written.
		page := client.From("/login").Post("/login", credentials(strings.ToUpper(email), password)).AssertRedirectBackWithErrors("email")
		has(t, page.Body, "Too many login attempts.")
		page.AssertGuest()
	}
	signIn(client.NewBrowser().WithIP("203.0.113.9")).AssertAuthenticated()
	client.Travel(time.Minute)
	signIn(client).AssertAuthenticated()
}

func TestANewSessionAfterSigningIn(t *testing.T) {
	client, _ := start(t)
	client.Get("/login")
	planted := replay(t, client, sessionCookie)
	signIn(client).AssertAuthenticated()
	if isSignedIn(planted) {
		t.Error("whoever knew the session before signing in is signed in too")
	}
	if !isSignedIn(client) {
		t.Error("the user is not signed in")
	}
}

func TestRememberMe(t *testing.T) {
	client, _ := start(t)
	signIn(client).AssertCookieMissing(rememberCookie)
	signIn(client.NewBrowser(), "remember").AssertCookiePresent(rememberCookie)

	device := client.NewBrowser()
	signIn(device, "remember")
	if !isSignedIn(replay(t, device, rememberCookie)) {
		t.Error("the device doesn't remember the user")
	}
}

func TestSignOut(t *testing.T) {
	client, _ := start(t)
	device, other := client.NewBrowser(), client.NewBrowser()
	signIn(device, "remember")
	signIn(other, "remember")
	stolen := map[string]*laraveltest.Client{
		"the session":                        replay(t, device, sessionCookie),
		"the cookie":                         replay(t, device, rememberCookie),
		"the remember-me cookie of a tablet": replay(t, other, rememberCookie),
	}

	for name, thief := range stolen {
		if !isSignedIn(thief.NewBrowser()) && !isSignedIn(thief) {
			t.Errorf("%s doesn't work before signing out either", name)
		}
	}

	stolen = map[string]*laraveltest.Client{
		"the session":                        replay(t, device, sessionCookie),
		"the cookie":                         replay(t, device, rememberCookie),
		"the remember-me cookie of a tablet": replay(t, other, rememberCookie),
	}
	device.Post("/logout", nil).AssertRedirect("/login").AssertGuest().AssertCookieExpired(rememberCookie)
	for name, thief := range stolen {
		if isSignedIn(thief) {
			t.Errorf("%s still works after signing out", name)
		}
	}
	client.WithoutRedirects().Get("/logout").AssertStatus(405)
}

func TestRedirectsStayInTheApp(t *testing.T) {
	client, _ := start(t)
	const evil = "https://evil.example/login"
	inside := func(what string, page *webtest.Response) {
		t.Helper()
		if location := page.Header.Get("Location"); page.Status != 302 || !strings.HasPrefix(location, "http://example.com/") && !regexp.MustCompile(`^/[^/\\\\]`).MatchString(location) {
			t.Errorf("%s: status %d to %q", what, page.Status, location)
		}
	}
	visitor := client.WithoutRedirects()
	inside("a mistake on a form elsewhere", visitor.From(evil).Post("/login", nil))
	for _, query := range []string{"?redirect=" + evil, "?intended=" + evil, "?next=//evil.example"} {
		browser := client.NewBrowser().WithoutRedirects()
		browser.From(evil).Get("/dashboard" + query)
		inside(query, browser.Post("/login"+query, credentials("ada@example.com", password)))
	}
	inside("signing out", visitor.From(evil).Post("/logout", nil))
}

// forms are the forms of the pages, by address.
var forms = []string{"/login", "/logout", "/register", "/forgot-password", "/reset-password", "/email/verify"}

func TestEveryFormNeedsItsToken(t *testing.T) {
	client, _ := start(t)
	for _, path := range forms {
		for name, site := range map[string]string{"another site": "cross-site", "an old browser": ""} {
			client.NewBrowser().WithHeader("Sec-Fetch-Site", site).WithoutRedirects().Post(path, credentials("ada@example.com", password)).AssertForbidden()
			if t.Failed() {
				t.Fatalf("%s: %s can send the form", path, name)
			}
		}
	}

	browser := client.NewBrowser().WithHeader("Sec-Fetch-Site", "")
	form := credentials("ada@example.com", password)
	form.Set("_token", token.FindStringSubmatch(browser.Get("/login").Body)[1])
	browser.Post("/login", form).AssertAuthenticated()
}

// scripts/check-signin.sh looks for passwords in the log of a real server.
func TestThePasswordIsNotShownAgain(t *testing.T) {
	client, _ := start(t)
	const typed = "typed-by-mistake"
	sendPasswords(client, typed, func(path string, page *webtest.Response) {
		if page.Status != 200 || strings.Contains(page.Body, typed) {
			t.Errorf("%s: status %d, or it shows the password again", path, page.Status)
		}
	})
}

func sendPasswords(client *laraveltest.Client, typed string, check func(string, *webtest.Response)) {
	check("/login", client.From("/login").Post("/login", credentials("ada@example.com", typed)))
	check("/register", client.From("/register").Post("/register", withPassword(typed, "name", "", "email", "bob@example.com")))
	link := resetLink(client, mailtest.New(client), "ada@example.com")
	check(link, client.From(link).Post("/reset-password", withPassword(typed, "token", "", "email", "ada@example.com")))
}

func TestBengaliSignIn(t *testing.T) {
	client, _ := start(t, "APP_LOCALE", "bn", "APP_NAME", "অ্যাপ")
	page := client.Get("/login").AssertOK()
	has(t, page.Body, `<html lang="bn">`, "আপনার অ্যাকাউন্টে সাইন ইন করুন")
	page = client.From("/login").Post("/login", url.Values{"email": {"ada"}})
	has(t, page.Body, "ইমেইল একটি সঠিক ইমেইল ঠিকানা হতে হবে।", "পাসওয়ার্ড দেওয়া আবশ্যক।")
	for range 5 {
		page = client.From("/login").Post("/login", credentials("ada@example.com", "wrong"))
		has(t, page.Body, "এই ইমেইল ও পাসওয়ার্ড আমাদের তথ্যের সাথে মেলে না।")
	}
	page = client.From("/login").Post("/login", credentials("ada@example.com", "wrong"))
	has(t, page.Body, "অনেকবার চেষ্টা করা হয়েছে।")
	hasNoEnglish(t, page.Body)
}

func hasNoEnglish(t *testing.T, html string) {
	t.Helper()
	if english := regexp.MustCompile(`>[^<]*[a-z]{3}[^<]*<`).FindAllString(text(html), -1); english != nil {
		t.Errorf("there is English on the page: %q", english)
	}
}
