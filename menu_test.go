package tablar_test

import (
	"strings"
	"testing"

	laravel "go.laravel.com"

	tablar "github.com/takielias/tablar-go"
	"github.com/takielias/tablar-go/internal/testapp"
)

func TestAMenuWithMistakesStopsTheApp(t *testing.T) {
	for want, item := range map[string]tablar.Item{
		`"without a text" needs a Text`:                      {URL: "/"},
		`"A" has both a Route and a URL`:                     {Text: "A", Route: "home", URL: "/"},
		`"A" has Params but no Route`:                        {Text: "A", URL: "/", Params: []any{1}},
		`"A" leads nowhere`:                                  {Text: "A"},
		`"A > B" leads nowhere`:                              {Text: "A", Children: []tablar.Item{{Text: "B"}}},
		`"A" has a URL that starts with "javascript:"`:       {Text: "A", URL: "JavaScript:alert(1)"},
		`"A" has a URL that starts with "data:"`:             {Text: "A", URL: "data:text/html,x"},
		`"A" has a bad URL`:                                  {Text: "A", URL: " javascript:alert(1)"},
		`"C" has a URL that starts with "vbscript:"`:         {Text: "C", URL: "vbscript:x"},
		"\"B\" has a bad URL":                                {Text: "B", URL: "java\nscript:alert(1)"},
		`"A" can't have the attribute "onclick"`:             {Text: "A", URL: "/", Attrs: map[string]any{"onclick": "x()"}},
		`"A" can't have the attribute "HREF": use Route`:     {Text: "A", URL: "/", Attrs: map[string]any{"HREF": "javascript:x"}},
		`"A" can't have the attribute "style"`:               {Text: "A", URL: "/", Attrs: map[string]any{"style": "x"}},
		`"A" can't have the attribute "class": the item has`: {Text: "A", URL: "/", Attrs: map[string]any{"class": "x"}},
		`"A" can't have the attribute "a b": that isn't`:     {Text: "A", URL: "/", Attrs: map[string]any{"a b": "x"}},
		`two menu items have the key "x"`:                    {Text: "A", URL: "/", Key: "x", Children: []tablar.Item{{Text: "B", URL: "/", Key: "x"}}},
	} {
		t.Run(want, func(t *testing.T) {
			_, err := laravel.New(testapp.Build(testapp.Options{Packages: []laravel.Package{
				tablar.New(func(c *tablar.Config) { c.Menu = []tablar.Item{item} }),
			}}))
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("got %v", err)
			}
		})
	}
}
