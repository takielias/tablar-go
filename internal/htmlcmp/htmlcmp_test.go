package htmlcmp_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/takielias/tablar-go/internal/htmlcmp"
)

func TestDiff(t *testing.T) {
	tests := map[string]struct {
		want, got string
		diffs     []string
	}{
		"same": {`<p class="a">x</p>`, `<p class="a">x</p>`, nil},
		"whitespace, comments and order do not matter": {
			"<div id='x' class='b a'>\n  one <!-- note -->\n  two\n</div>",
			`<div class="a  b a" id="x">one two</div>`,
			nil,
		},
		"a boolean attribute can be written in two ways": {`<input disabled>`, `<input disabled="">`, nil},
		"character references are read":                  {`<a href="?a=1&amp;b=2">&#39;</a>`, `<a href="?a=1&b=2">'</a>`, nil},
		"a missing class": {
			`<ul><li class="active item">x</li></ul>`, `<ul><li class="item">x</li></ul>`,
			[]string{`ul > li: attribute class is "item", want "active item"`},
		},
		"a missing and an extra attribute": {
			`<a rel="noopener">x</a>`, `<a target="_blank">x</a>`,
			[]string{`a: attribute rel is missing, want "noopener"`, `a: extra attribute target with "_blank"`},
		},
		"another text": {`<p>Log Out</p>`, `<p>Log out</p>`, []string{`p: text is "Log out", want "Log Out"`}},
		"another element": {
			`<b>x</b>`, `<i>x</i>`,
			[]string{`missing <b> with text "x"`, `extra <i> with text "x"`},
		},
		"a missing element does not hide later differences": {
			`<ul><li>one</li><li>two</li><li id="3">three</li></ul>`, `<ul><li>two</li><li id="4">three</li></ul>`,
			[]string{`ul: missing <li> with text "one"`, `ul > li[3]: attribute id is "4", want "3"`},
		},
		"elements are paired by their text": {
			`<ul><li>one</li><li><a>two</a></li></ul>`, `<ul><li>two</li></ul>`,
			[]string{`ul: missing <li> with text "one"`, `ul > li[2]: missing <a> with text "two"`, `ul > li[2]: extra text "two"`},
		},
		"elements are paired by their classes": {
			`<div class="a b">1</div><div class="c"></div>`, `<div class="c">2</div>`,
			[]string{`missing <div> with text "1"`, `div[2]: extra text "2"`},
		},
		"a long text is shortened": {
			`<p>` + strings.Repeat("a", 61) + `</p>`, `<p></p>`,
			[]string{`p: missing text "` + strings.Repeat("a", 60) + `…"`},
		},
		"an extra element": {`<br>`, `<br><hr>`, []string{`extra <hr>`}},
		"table parts and list items on their own": {
			`<tr><td>1</td></tr>`, `<tr><td>2</td></tr>`, []string{`tr > td: text is "2", want "1"`},
		},
		"attributes of the page itself": {
			`<!doctype html><html lang="en"><body class="a"></body></html>`,
			`<!doctype html><html lang="bn"><body></body></html>`,
			[]string{`html: attribute lang is "bn", want "en"`, `html > body: attribute class is missing, want "a"`},
		},
		"nothing at all": {`<p></p>`, ``, []string{`missing <p>`}},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			diffs, err := htmlcmp.Diff(test.want, test.got)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(diffs, test.diffs) {
				t.Errorf("got  %q\nwant %q", diffs, test.diffs)
			}
		})
	}
}
