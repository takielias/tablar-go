package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
)

// startUnverified returns a browser of Bob, whose address is not verified.
func startUnverified(t *testing.T, env ...string) (*laraveltest.Client, *mailtest.Fake, models.User) {
	t.Helper()
	client, _ := start(t, env...)
	hashed, err := hash.Make(client.Context(), password)
	if err != nil {
		t.Fatal(err)
	}
	bob := client.Create(factories.User, func(user *models.User) {
		user.Name, user.Email, user.Password, user.EmailVerifiedAt = "Bob", "bob@example.com", hashed, nil
	})
	browser := client.NewBrowser()
	browser.From("/login").Post("/login", credentials("bob@example.com", password)).AssertAuthenticated()

	return browser, mailtest.New(client), bob
}

func isVerified(client *laraveltest.Client) bool {
	return client.WithoutRedirects().Get("/verified").Status == 200
}

// sendLink presses the button and returns the path in the email.
func sendLink(client *laraveltest.Client, emails *mailtest.Fake) string {
	client.From("/email/verify").Post("/email/verify", nil)
	queued := emails.Queued[auth.VerificationEmail]()

	return strings.TrimPrefix(queued[len(queued)-1].Mailable.URL, "http://example.com")
}

func TestVerifyEmail(t *testing.T) {
	bob, emails, _ := startUnverified(t)
	page := bob.Get("/verified").AssertRedirect("/email/verify")
	has(t, page.Body, "our email to bob@example.com.")
	link := sendLink(bob, emails)
	if to := emails.QueuedEmails()[0].To; len(to) != 1 || to[0].Email != "bob@example.com" {
		t.Errorf("the email goes to %v", to)
	}
	has(t, bob.Get("/email/verify").Body, "Send again")
	has(t, bob.Get(link).AssertRedirect("/verified").AssertOK().Body, "Your email address is verified.")
	if !isVerified(bob) {
		t.Error("the address is not verified")
	}

	bob.Get(link).AssertRedirect("/dashboard")
	bob.Get("/email/verify").AssertRedirect("/dashboard")
	bob.Post("/email/verify", nil).AssertRedirect("/dashboard")
	emails.AssertQueuedTimes[auth.VerificationEmail](1)
}

func TestRegisteringSendsALink(t *testing.T) {
	client, _ := start(t)
	emails := mailtest.New(client)
	client.From("/register").Post("/register", withPassword(password, "name", "Eve", "email", "eve@example.com")).AssertAuthenticated()
	link := strings.TrimPrefix(emails.Queued[auth.VerificationEmail]()[0].Mailable.URL, "http://example.com")
	if isVerified(client) {
		t.Error("a new account is verified at once")
	}
	client.Get(link)
	if !isVerified(client) {
		t.Error("the link doesn't work")
	}
}

func TestAGuestSignsInToUseTheLink(t *testing.T) {
	bob, emails, _ := startUnverified(t)
	link := sendLink(bob, emails)
	guest := bob.NewBrowser()
	guest.Get(link).AssertRedirect("/login")
	guest.From("/login").Post("/login", credentials("bob@example.com", password))
	if !isVerified(guest) {
		t.Error("signing in doesn't lead back to the link")
	}
}

func TestVerificationLinksThatDoNotWork(t *testing.T) {
	bob, emails, user := startUnverified(t)
	link := sendLink(bob, emails)
	refused := func(name string, client *laraveltest.Client, link string) {
		t.Helper()
		page := client.Get(link).AssertRedirect("/email/verify")
		has(t, page.Body, `role="alert">This link has expired or belongs to another account. Send a new one.</div>`)
		if isVerified(client) {
			t.Errorf("%s verifies the address", name)
		}
	}

	path, query, _ := strings.Cut(link, "?")
	refused("a link without a signature", bob, path)
	refused("a changed signature", bob, strings.Replace(link, "signature=", "signature=0", 1))
	values, err := url.ParseQuery(query)
	if err != nil || values.Get("expires") == "" {
		t.Fatal(link, err)
	}
	values.Set("expires", "9999999999")
	refused("a later end", bob, path+"?"+values.Encode())
	refused("the number of another user", bob, strings.Replace(link, "/verify/", "/verify/9", 1))

	eve := bob.NewBrowser()
	eve.From("/register").Post("/register", withPassword(password, "name", "Eve", "email", "eve@example.com"))
	refused("the link of somebody else", eve, link)

	bob.Travel(61 * time.Minute)
	bob.From("/login").Post("/login", credentials("bob@example.com", password))
	refused("an old link", bob, link)
	link = sendLink(bob, emails)
	if _, err := db.Table("users").Where("id", "=", user.ID).Update(bob.Context(), db.Values{"email": "bob@new.example"}); err != nil {
		t.Fatal(err)
	}
	refused("a link for the address before", bob, link)
}

func TestTooManyVerificationEmails(t *testing.T) {
	bob, emails, _ := startUnverified(t)
	visitor := bob.WithoutRedirects()
	for range 6 {
		visitor.Post("/email/verify", nil).AssertStatus(302)
		visitor.Get("/email/verify/1/x").AssertStatus(302)
	}
	visitor.Post("/email/verify", nil).AssertStatus(429)
	visitor.Get("/email/verify/1/x").AssertStatus(429)
	emails.AssertQueuedTimes[auth.VerificationEmail](6)
	bob.NewBrowser().WithoutRedirects().Post("/email/verify", nil).AssertRedirect("/login")
}

func TestBengaliVerifyPage(t *testing.T) {
	bob, emails, _ := startUnverified(t, "APP_LOCALE", "bn", "APP_NAME", "অ্যাপ")
	link := sendLink(bob, emails)
	for _, page := range []*webtest.Response{
		bob.Get("/email/verify"),
		bob.From("/email/verify").Post("/email/verify", nil),
		bob.Get("/email/verify/1/x"),
	} {
		hasNoEnglish(t, strings.ReplaceAll(page.AssertOK().Body, "bob@example.com", ""))
	}
	has(t, bob.Get(link).Body, "আপনার ইমেইল ঠিকানা নিশ্চিত করা হয়েছে।")
	email := emails.Queued[auth.VerificationEmail]()[0]
	hasNoEnglish(t, strings.NewReplacer("&nbsp;", "", strings.ReplaceAll(email.Mailable.URL, "&", "&amp;"), "").Replace(email.HTML))
}
