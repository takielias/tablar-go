package feature_test

import (
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/webtest"
)

const newPassword = "another good password"

// resetLink asks for a link and returns the path in the email.
func resetLink(client *laraveltest.Client, emails *mailtest.Fake, email string) string {
	client.NewBrowser().From("/forgot-password").Post("/forgot-password", url.Values{"email": {email}}).AssertOK()
	queued := emails.Queued[auth.ResetPasswordEmail]()

	return strings.TrimPrefix(queued[len(queued)-1].Mailable.URL, "http://example.com")
}

// formOf returns the form on the page of a link, with a new password.
func formOf(t *testing.T, link string) url.Values {
	t.Helper()
	address, err := url.Parse(link)
	if err != nil {
		t.Fatal(err)
	}

	return withPassword(newPassword, "token", strings.TrimPrefix(address.Path, "/reset-password/"), "email", address.Query().Get("email"))
}

func TestResetPassword(t *testing.T) {
	client, _ := start(t)
	emails := mailtest.New(client)
	device, tablet := client.NewBrowser(), client.NewBrowser()
	signIn(device, "remember")
	signIn(tablet, "remember")
	cookieOnly := replay(t, tablet, rememberCookie)

	has(t, client.Get("/login").Body, `<a href="http://example.com/forgot-password">Forgot password?</a>`)
	link := resetLink(client, emails, "ADA@example.com")
	if to := emails.QueuedEmails()[0].To; len(to) != 1 || to[0].Email != "ada@example.com" {
		t.Errorf("the email goes to %v", to)
	}
	page := client.Get(link).AssertOK()
	has(t, page.Body, `value="ada@example.com" autocomplete="username" readonly`, `autocomplete="new-password"`)
	page = client.From(link).Post("/reset-password", formOf(t, link)).AssertRedirect("/login").AssertGuest()
	has(t, page.Body, `role="status">Your password has been reset. You can sign in now.</div>`)

	for name, browser := range map[string]*laraveltest.Client{"a computer": device, "a tablet": tablet, "a remember-me cookie": cookieOnly} {
		if isSignedIn(browser) {
			t.Errorf("%s is still signed in", name)
		}
	}
	signIn(client).AssertGuest()
	client.From("/login").Post("/login", credentials("ada@example.com", newPassword)).AssertAuthenticated()
}

func TestAUserWhoIsSignedInCanUseALink(t *testing.T) {
	client, _ := start(t)
	link := resetLink(client, mailtest.New(client), "ada@example.com")
	signIn(client)
	client.Get(link).AssertOK()
	client.From(link).Post("/reset-password", formOf(t, link)).AssertRedirect("/login").AssertOK()
	if isSignedIn(client) {
		t.Error("the user is still signed in")
	}
}

func TestAResetLinkWorksOnce(t *testing.T) {
	client, _ := start(t)
	link := resetLink(client, mailtest.New(client), "ada@example.com")
	form := formOf(t, link)
	client.From(link).Post("/reset-password", form).AssertRedirect("/login")

	form.Set("password", password)
	form.Set("password_confirmation", password)
	page := client.From(link).Post("/reset-password", form)
	has(t, page.Body, "This reset link has expired or was already used.")
	signIn(client).AssertGuest()
}

func TestResetLinksThatDoNotWork(t *testing.T) {
	client, _ := start(t)
	emails := mailtest.New(client)
	first := resetLink(client, emails, "ada@example.com")
	works := func(link string, form url.Values) bool {
		if client.WithoutRedirects().Get(link).Status == 200 {
			return true
		}
		client.From(link).Post("/reset-password", form)

		browser := client.NewBrowser()
		browser.From("/login").Post("/login", credentials("ada@example.com", newPassword))

		return isSignedIn(browser)
	}

	client.Travel(2 * time.Minute)
	second := resetLink(client, emails, "ada@example.com")
	if first == second || works(first, formOf(t, first)) {
		t.Error("the first of two links works")
	}
	if works(strings.Replace(second, "ada", "bob", 1), formOf(t, strings.Replace(second, "ada", "bob", 1))) {
		t.Error("the link works for another address")
	}
	if works("/reset-password/x?email=ada%40example.com", withPassword(newPassword, "token", "x", "email", "ada@example.com")) {
		t.Error("any token works")
	}
	client.Get(second).AssertOK()
	client.Travel(61 * time.Minute)
	if works(second, formOf(t, second)) {
		t.Error("the link works after an hour")
	}
}

func TestForgotPasswordGivesTheSameAnswer(t *testing.T) {
	client, _ := start(t)
	emails := mailtest.New(client)
	answer := func(email string) string {
		page := client.NewBrowser().From("/forgot-password").Post("/forgot-password", url.Values{"email": {email}}).AssertRedirect("/forgot-password")

		return strings.ReplaceAll(withoutSecrets(page.Body), email, "EMAIL")
	}
	known := answer("ada@example.com")
	if unknown := answer("bob@example.com"); unknown != known {
		t.Errorf("the pages differ:\n%s\n%s", known, unknown)
	}
	if again := answer("ada@example.com"); again != known {
		t.Errorf("the page differs when a link was just sent:\n%s", again)
	}
	has(t, known, `role="status">If there is an account with this email address, we sent it a reset link.</div>`)
	emails.AssertQueuedTimes[auth.ResetPasswordEmail](1)
}

func TestTooManyResets(t *testing.T) {
	client, _ := start(t)
	visitor := client.WithoutRedirects()
	for path, limit := range map[string]int{"/forgot-password": 6, "/reset-password": 10} {
		for range limit {
			visitor.Post(path, nil).AssertStatus(302)
		}
		visitor.Post(path, nil).AssertStatus(429)
	}
}

// A stranger can ask for a link with any Host. In production it must not end up in
// the email.
func TestTheLinkLeadsToTheApp(t *testing.T) {
	client, _ := start(t, "APP_ENV", "production")
	emails := mailtest.New(client)
	request := httptest.NewRequest("POST", "http://evil.example/forgot-password", strings.NewReader("email=ada@example.com"))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	client.Do(request).AssertClientError()
	emails.AssertNothingSent()
	if queued := emails.QueuedEmails(); len(queued) > 0 {
		t.Errorf("there is an email: %+v", queued)
	}
}

func TestBengaliPasswordPages(t *testing.T) {
	client, _ := start(t, "APP_LOCALE", "bn", "APP_NAME", "অ্যাপ")
	emails := mailtest.New(client)
	link := resetLink(client, emails, "ada@example.com")
	for _, page := range []*webtest.Response{
		client.Get("/register"),
		client.From("/register").Post("/register", url.Values{"email": {"ada@example.com"}, "password": {"x"}}),
		client.From("/register").Post("/register", withPassword(strings.Repeat("x", 73), "name", strings.Repeat("x", 256))),
		client.From("/register").Post("/register", url.Values{"password": {password}, "password_confirmation": {"x"}}),
		client.Get("/forgot-password"),
		client.From("/forgot-password").Post("/forgot-password", url.Values{"email": {"bob@example.com"}}),
		client.Get("/reset-password/old"),
		client.Get(link),
		client.From(link).Post("/reset-password", formOf(t, link)),
	} {
		hasNoEnglish(t, page.AssertOK().Body)
	}
	email := emails.Queued[auth.ResetPasswordEmail]()[0]
	hasNoEnglish(t, strings.NewReplacer("&nbsp;", "", email.Mailable.URL, "").Replace(email.HTML))
}
