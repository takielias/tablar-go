package tablar_test

import (
	"io/fs"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"

	tablar "github.com/takielias/tablar-go"
	"github.com/takielias/tablar-go/internal/testapp"
)

func TestEveryFileIsServed(t *testing.T) {
	files, err := fs.Glob(os.DirFS("dist"), "*")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"tablar.css", "tablar.js"} {
		if !slices.Contains(files, name) {
			t.Errorf("dist has no %s", name)
		}
	}

	types := map[string]string{
		".css":   "text/css; charset=utf-8",
		".js":    "text/javascript; charset=utf-8",
		".woff2": "font/woff2",
	}
	client := testapp.New(t, nil, tablar.New())
	for _, name := range files {
		want, ok := types[path.Ext(name)]
		if !ok {
			t.Errorf("%s: this kind of file should not ship", name)

			continue
		}
		client.Get("/vendor/tablar/"+name).AssertOK().AssertHeader("Content-Type", want)
	}
}

func TestPagesLinkFilesByTheirContent(t *testing.T) {
	client := testapp.New(t, map[string]string{"home.html": `{{vendorAsset "tablar" "tablar.css"}}`}, tablar.New())

	if body := client.Get("/home").AssertOK().Body; !strings.HasPrefix(body, "http://example.com/vendor/tablar/tablar.css?id=") {
		t.Errorf("got %q", body)
	}
}

// Fonts and images must come from the package, never from another website.
func TestTheStylesheetLoadsOnlyOurFiles(t *testing.T) {
	css, err := os.ReadFile("dist/tablar.css")
	if err != nil {
		t.Fatal(err)
	}
	fonts := 0
	for _, match := range regexp.MustCompile(`url\(["']?([^"')]+)`).FindAllSubmatch(css, -1) {
		url := string(match[1])
		if strings.HasPrefix(url, "data:") {
			continue
		}
		file, ok := strings.CutPrefix(url, "/vendor/tablar/")
		file, _, _ = strings.Cut(file, "?")
		if _, err := os.Stat("dist/" + file); !ok || err != nil {
			t.Errorf("tablar.css loads %s, which is not in dist", url)
		}
		fonts++
	}
	if fonts == 0 {
		t.Error("tablar.css loads no icon font")
	}
	if strings.Contains(string(css), "@import") {
		t.Error("tablar.css imports another stylesheet")
	}
}

func TestDownloadStaysSmall(t *testing.T) {
	const limit = 2 << 20

	size := int64(0)
	entries, err := os.ReadDir("dist")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			t.Fatal(err)
		}
		size += info.Size()
	}
	t.Logf("dist is %d kB", size/1000)
	if size > limit {
		t.Errorf("dist is %d bytes, more than the limit of %d", size, limit)
	}
}
