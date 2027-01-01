package tablar_test

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"

	"go.laravel.com/pagination"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/takielias/tablar-go/internal/testapp"
)

func bengali(t *testing.T) map[string]string {
	t.Helper()
	content, err := os.ReadFile("lang/bn.json")
	if err != nil {
		t.Fatal(err)
	}
	var texts map[string]string
	if err := json.Unmarshal(content, &texts); err != nil {
		t.Fatal(err)
	}

	return texts
}

func TestEveryTextHasATranslation(t *testing.T) {
	texts := bengali(t)
	used := map[string]bool{
		// Laravel passes these to error views.
		"Content Too Large": true, "Server Error": true,
		"CSRF token mismatch.": true, "This link has expired.": true, "Invalid signature.": true,

		// The handlers of tablar:auth and Laravel itself show these. testdata/signin checks them.
		"All rights reserved.": true,
		"If the button doesn't work, paste this URL into your browser:":            true,
		"If there is an account with this email address, we sent it a reset link.": true,
		"Reset your password":                                                                                         true,
		"The :attribute field confirmation does not match.":                                                           true,
		"The :attribute field is required.":                                                                           true,
		"The :attribute field must be a valid email address.":                                                         true,
		"The :attribute field must be at least :min characters.":                                                      true,
		"The :attribute field must not be greater than :max bytes.":                                                   true,
		"The :attribute field must not be greater than :max characters.":                                              true,
		"The :attribute has already been taken.":                                                                      true,
		"These credentials do not match our records.":                                                                 true,
		"This link expires in :minutes minutes. If you didn't ask to reset your password, you can ignore this email.": true,
		"This link expires in :minutes minutes. If you didn't create an account, you can ignore this email.":          true,
		"This link has expired or belongs to another account. Send a new one.":                                        true,
		"This password reset token is invalid.":                                                                       true,
		"This reset link has expired or was already used. Ask for a new one.":                                         true,
		"Too many login attempts. Please try again in :seconds seconds.":                                              true,
		"Use the button below to verify the email address for your :app account.":                                     true,
		"Verify email address": true,
		"We received a request to reset the password for your :app account. Use the button below to choose a new password.": true,
		"We sent a new link to your email address.":          true,
		"Your email address is verified.":                    true,
		"Your password has been reset. You can sign in now.": true,
		"email":    true,
		"name":     true,
		"password": true,
	}
	for status := 400; status < 600; status++ {
		used[http.StatusText(status)] = true
	}
	call := regexp.MustCompile(`__ "([^"]+)"`)
	err := fs.WalkDir(os.DirFS("views"), ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := os.ReadFile("views/" + name)
		for _, match := range call.FindAllStringSubmatch(string(content), -1) {
			used[match[1]] = true
			if texts[match[1]] == "" {
				t.Errorf("%s has %q, which bn.json does not translate", name, match[1])
			}
		}

		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	review, err := os.ReadFile("lang/REVIEW.md")
	if err != nil {
		t.Fatal(err)
	}
	placeholder := regexp.MustCompile(`:[a-z]+`)
	for english, translated := range texts {
		if !used[english] {
			t.Errorf("bn.json translates %q, which no view shows", english)
		}
		if !strings.Contains(string(review), "\n| "+english+" | "+translated+" |") {
			t.Errorf("REVIEW.md has no row for %q with the text of bn.json", english)
		}
		for _, name := range placeholder.FindAllString(english, -1) {
			if !strings.Contains(translated+" ", name+" ") {
				t.Errorf("the translation of %q needs %s with a space after it", english, name)
			}
		}
	}
	if rows := strings.Count(string(review), "\n| ") - 2; rows != len(texts) {
		t.Errorf("REVIEW.md has %d rows for %d texts", rows, len(texts))
	}
}

func TestBengaliPages(t *testing.T) {
	options := testapp.Options{
		Env: map[string]string{"APP_LOCALE": "bn"},
		Views: map[string]string{
			"list.html":       `{{template "tablar::page" .}}{{define "content"}}{{template "tablar::alerts" .}}{{template "tablar::pagination" .List}}{{end}}`,
			"errors/404.html": `{{template "tablar::errors.minimal" .}}`,
		},
		Web: func(route *routing.Router) {
			accountRoutes(route)
			route.Get("/items/list", func(r *web.Request) *web.Response {
				return web.View("list", map[string]any{"List": pagination.New(make([]int, 10), 95, r.Page(10))})
			})
		},
	}
	texts := bengali(t)
	client := start(t, options).ActingAs(testapp.Ada).WithSession(map[string]any{"success": "ok"})

	html := client.Get("/items/list?page=2").AssertOK().Body
	has(t, html, `<html lang="bn">`, texts["Toggle navigation"], texts["Enable dark mode"], texts["Open user menu"],
		texts["Profile"], texts["Settings"], texts["Log Out"], texts["Close"],
		"মোট 95 টি এন্ট্রির মধ্যে 11 থেকে 20 পর্যন্ত", texts["Previous"], texts["Next"])
	hasNot(t, html, "Log Out", "Previous", "Next", "Showing", "Toggle", "Enable")

	has(t, client.Get("/no/such/page").Body, texts["Oops… You just found an error page"], texts["Not Found"], texts["Take me home"])
}

func TestAnAppReplacesTexts(t *testing.T) {
	client := start(t, testapp.Options{
		Env:   map[string]string{"APP_LOCALE": "bn"},
		Texts: map[string]string{"Log Out": "বিদায়"},
		Web:   accountRoutes,
	})
	has(t, client.ActingAs(testapp.Ada).Get("/page").AssertOK().Body, bengali(t)["Profile"], "বিদায়")
}
