// Package htmlcmp compares two pieces of HTML by what they mean to a browser.
package htmlcmp

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Diff lists the differences between two pieces of HTML, or returns nil when
// they mean the same. It ignores comments, whitespace around and between
// words, and the order of attributes and of classes.
//
// Each difference starts with the place where it was found:
//
//	footer > div > a: attribute href is "/b", want "/a"
func Diff(want, got string) ([]string, error) {
	wantTree, err := parse(want)
	if err != nil {
		return nil, fmt.Errorf("wanted HTML: %w", err)
	}
	gotTree, err := parse(got)
	if err != nil {
		return nil, fmt.Errorf("actual HTML: %w", err)
	}

	return diffChildren("", wantTree, gotTree), nil
}

// node is an element, or a text when tag is empty.
type node struct {
	tag      string
	attrs    map[string]string
	text     string
	children []*node
}

func parse(source string) (*node, error) {
	start := strings.ToLower(source)
	if strings.Contains(start, "<html") || strings.Contains(start, "<!doctype") {
		document, err := html.Parse(strings.NewReader(source))
		if err != nil {
			return nil, err
		}

		return &node{children: convert(slices.Collect(document.ChildNodes()))}, nil
	}

	// A template element accepts every tag, also <li> or <tr> on their own.
	parts, err := html.ParseFragment(strings.NewReader(source), &html.Node{
		Type: html.ElementNode, Data: "template", DataAtom: atom.Template,
	})
	if err != nil {
		return nil, err
	}

	return &node{children: convert(parts)}, nil
}

func convert(nodes []*html.Node) []*node {
	var result []*node
	for _, n := range nodes {
		switch n.Type {
		case html.TextNode:
			text := strings.Join(strings.Fields(n.Data), " ")
			if text == "" {
				continue
			}
			// A comment between two texts splits them, which no reader sees.
			if last := len(result) - 1; last >= 0 && result[last].tag == "" {
				result[last].text += " " + text

				continue
			}
			result = append(result, &node{text: text})
		case html.ElementNode:
			attrs := map[string]string{}
			for _, a := range n.Attr {
				attrs[a.Key] = a.Val
			}
			if class, ok := attrs["class"]; ok {
				names := strings.Fields(class)
				slices.Sort(names)
				attrs["class"] = strings.Join(slices.Compact(names), " ")
			}
			result = append(result, &node{
				tag: n.Data, attrs: attrs, children: convert(slices.Collect(n.ChildNodes())),
			})
		}
	}

	return result
}

// diffChildren pairs up the children so that the fewest are different, missing
// or extra. One missing element is then reported once, and doesn't hide or
// cause differences in the elements after it.
func diffChildren(place string, want, got *node) []string {
	w, g := want.children, got.children
	cost := make([][]int, len(w)+1)
	for i := range cost {
		cost[i] = make([]int, len(g)+1)
	}
	for i := len(w); i >= 0; i-- {
		for j := len(g); j >= 0; j-- {
			switch {
			case i == len(w):
				cost[i][j] = alone * (len(g) - j)
			case j == len(g):
				cost[i][j] = alone * (len(w) - i)
			default:
				cost[i][j] = alone + min(cost[i+1][j], cost[i][j+1])
				if w[i].tag == g[j].tag {
					cost[i][j] = min(cost[i][j], pairCost(w[i], g[j])+cost[i+1][j+1])
				}
			}
		}
	}

	var diffs []string
	report := func(format string, args ...any) {
		diffs = append(diffs, strings.TrimPrefix(place+": ", ": ")+fmt.Sprintf(format, args...))
	}
	for i, j := 0, 0; i < len(w) || j < len(g); {
		switch {
		case i < len(w) && j < len(g) && w[i].tag == g[j].tag && cost[i][j] == pairCost(w[i], g[j])+cost[i+1][j+1]:
			if w[i].tag == "" {
				if w[i].text != g[j].text {
					report("text is %q, want %q", g[j].text, w[i].text)
				}
			} else {
				inside := strings.TrimPrefix(place+" > "+position(w, i), " > ")
				diffs = append(diffs, diffAttrs(inside, w[i].attrs, g[j].attrs)...)
				diffs = append(diffs, diffChildren(inside, w[i], g[j])...)
			}
			i++
			j++
		case i < len(w) && (j == len(g) || cost[i][j] == alone+cost[i+1][j]):
			report("missing %s", w[i])
			i++
		default:
			report("extra %s", g[j])
			j++
		}
	}

	return diffs
}

// alone is the cost of a child that is missing or extra. A pair costs less than
// two of those, and least when its text is the same.
const alone = 2

func pairCost(want, got *node) int {
	switch {
	case equal(want, got):
		return 0
	case want.allText() == got.allText():
		return 1
	default:
		return 3
	}
}

func equal(a, b *node) bool {
	return a.tag == b.tag && a.text == b.text && maps.Equal(a.attrs, b.attrs) &&
		slices.EqualFunc(a.children, b.children, equal)
}

func diffAttrs(place string, want, got map[string]string) []string {
	names := map[string]bool{}
	for name := range want {
		names[name] = true
	}
	for name := range got {
		names[name] = true
	}

	var diffs []string
	for _, name := range slices.Sorted(maps.Keys(names)) {
		w, inWant := want[name]
		g, inGot := got[name]
		switch {
		case !inGot:
			diffs = append(diffs, fmt.Sprintf("%s: attribute %s is missing, want %q", place, name, w))
		case !inWant:
			diffs = append(diffs, fmt.Sprintf("%s: extra attribute %s with %q", place, name, g))
		case w != g:
			diffs = append(diffs, fmt.Sprintf("%s: attribute %s is %q, want %q", place, name, g, w))
		}
	}

	return diffs
}

// position names a child, and counts it when its parent has more of its kind.
func position(siblings []*node, index int) string {
	total, number := 0, 0
	for i, sibling := range siblings {
		if sibling.tag == siblings[index].tag {
			total++
			if i <= index {
				number++
			}
		}
	}
	if total == 1 {
		return siblings[index].tag
	}

	return fmt.Sprintf("%s[%d]", siblings[index].tag, number)
}

// String describes a node in one short line.
func (n *node) String() string {
	if n.tag == "" {
		return fmt.Sprintf("text %q", n.text)
	}
	if text := n.allText(); text != "" {
		return fmt.Sprintf("<%s> with text %q", n.tag, text)
	}

	return "<" + n.tag + ">"
}

func (n *node) allText() string {
	words := []string{n.text}
	for _, child := range n.children {
		words = append(words, child.allText())
	}

	return strings.TrimSpace(strings.Join(words, " "))
}
