// Package parity compares the HTML of this package with that of the PHP one.
//
// The PHP side is in php/. It saves its HTML in golden/, which is committed, so
// these tests need no PHP.
package parity

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tablar "github.com/takielias/tablar-go"
	"github.com/takielias/tablar-go/internal/htmlcmp"
	"github.com/takielias/tablar-go/internal/testapp"
)

func TestSameHTMLAsPHP(t *testing.T) {
	// The Go view for each case.
	views := map[string]string{
		"footer": read(t, "testdata/footer.html"),
	}

	cases := names(t, "cases/*.json")
	if len(cases) == 0 {
		t.Fatal("there are no cases")
	}
	for _, name := range cases {
		t.Run(name, func(t *testing.T) {
			view, ok := views[name]
			if !ok {
				t.Fatal("no Go view is set for this case")
			}
			client := testapp.New(t, map[string]string{"view.html": view}, tablar.New())
			got := client.Get("/view").AssertOK().Body

			diffs, err := htmlcmp.Diff(read(t, "golden/"+name+".html"), got)
			if err != nil {
				t.Fatal(err)
			}
			expected := expectedDifferences(t, name)
			for _, diff := range diffs {
				if _, ok := expected[diff]; !ok {
					t.Errorf("not the same as PHP:\n%s", diff)
				}
				delete(expected, diff)
			}
			for diff := range expected {
				t.Errorf("the case expects this difference, but it is gone:\n%s", diff)
			}
		})
	}
}

func TestEverySavedPageHasACase(t *testing.T) {
	for _, name := range names(t, "golden/*.html") {
		if _, err := os.Stat("cases/" + name + ".json"); err != nil {
			t.Errorf("golden/%s.html belongs to no case", name)
		}
	}
}

// expectedDifferences returns the differences a case accepts. Each one must
// name a row of differences.md, which gives the reason.
func expectedDifferences(t *testing.T, name string) map[string]string {
	t.Helper()
	var c struct {
		Differences map[string]string `json:"differences"`
	}
	if err := json.Unmarshal([]byte(read(t, "cases/"+name+".json")), &c); err != nil {
		t.Fatal(err)
	}
	reasons := read(t, "differences.md")
	for diff, reason := range c.Differences {
		if reason == "" || !strings.Contains(reasons, "\n| `"+reason+"` |") {
			t.Errorf("differences.md has no row %q for:\n%s", reason, diff)
		}
	}

	return c.Differences
}

func names(t *testing.T, pattern string) []string {
	t.Helper()
	files, err := filepath.Glob(pattern)
	if err != nil {
		t.Fatal(err)
	}
	for i, file := range files {
		files[i] = strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
	}

	return files
}

func read(t *testing.T, file string) string {
	t.Helper()
	content, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}

	return string(content)
}
