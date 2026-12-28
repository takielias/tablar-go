package tablar_test

import (
	"testing"

	tablar "github.com/takielias/tablar-go"
	"github.com/takielias/tablar-go/internal/testapp"
)

func TestAnAppCanInstallThePackage(t *testing.T) {
	client := testapp.New(t, map[string]string{
		"home.html": `<p>Hello</p>{{range tablarStyles}}{{.}}{{end}}`,
	}, tablar.New())

	if body := client.Get("/home").AssertOK().Body; body != "<p>Hello</p>" {
		t.Errorf("got %q", body)
	}
}
