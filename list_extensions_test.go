package markdown

import (
	"testing"

	"github.com/gomarkdown/markdown/parser"
)

func TestDefinitionListSyntaxRequiresExtensionInLists(t *testing.T) {
	configs := []struct {
		name       string
		extensions parser.Extensions
	}{
		{"none", parser.NoExtensions},
		{"fenced code", parser.FencedCode},
		{"common without definitions", parser.CommonExtensions &^ parser.DefinitionLists},
	}
	cases := []struct {
		name, input, want string
	}{
		{"unordered continuation", "* item\n: literal\n* next\n", "<ul>\n<li>item\n: literal</li>\n<li>next</li>\n</ul>\n"},
		{"unordered nested", "* item\n  term\n  : literal\n* next\n", "<ul>\n<li>item\nterm\n: literal</li>\n<li>next</li>\n</ul>\n"},
		{"ordered continuation", "1. item\n: literal\n2. next\n", "<ol>\n<li>item\n: literal</li>\n<li>next</li>\n</ol>\n"},
		{"ordered nested", "1. item\n  term\n  : literal\n2. next\n", "<ol>\n<li>item\nterm\n: literal</li>\n<li>next</li>\n</ol>\n"},
	}
	for _, config := range configs {
		t.Run(config.name, func(t *testing.T) {
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					got := runMarkdown(tc.input, TestParams{extensions: config.extensions})
					if got != tc.want {
						t.Errorf("input %q: got %q, want %q", tc.input, got, tc.want)
					}
				})
			}
		})
	}
}

// Editors strip the space after the marker of an empty item.
func TestListItemMarkerWithoutSpace(t *testing.T) {
	doTests(t, []string{
		"- a\n-\n- b\n",
		"<ul>\n<li>a</li>\n<li></li>\n<li>b</li>\n</ul>\n",

		"* a\n*",
		"<ul>\n<li>a</li>\n<li></li>\n</ul>\n",

		"- a\n\n-\n\n- b\n",
		"<ul>\n<li><p>a</p></li>\n\n<li></li>\n\n<li><p>b</p></li>\n</ul>\n",

		"1. a\n   - b\n   -\n   - c\n",
		"<ol>\n<li>a\n\n<ul>\n<li>b</li>\n<li></li>\n<li>c</li>\n</ul></li>\n</ol>\n",

		"+ a\n+\n",
		"<ul>\n<li>a</li>\n<li></li>\n</ul>\n",

		"   - a\n   -\n   - b\n",
		"<ul>\n<li>a</li>\n<li></li>\n<li>b</li>\n</ul>\n",

		"- a\n\n-\n",
		"<ul>\n<li><p>a</p></li>\n\n<li></li>\n</ul>\n",

		// indented under the item, or in an ordered list, it stays text
		"- a\n  -\n- b\n",
		"<ul>\n<li>a\n-</li>\n<li>b</li>\n</ul>\n",

		"1. a\n-\n2. b\n",
		"<ol>\n<li>a\n-</li>\n<li>b</li>\n</ol>\n",

		// not in a list, a marker alone is text or an underline
		"-\n",
		"<p>-</p>\n",

		"a\n-\n",
		"<h2>a</h2>\n",

		// a term of a definition list
		"a\n: b\n\n-\n: c\n",
		"<dl>\n<dt>a</dt>\n<dd>b</dd>\n<dt>-</dt>\n<dd>c</dd>\n</dl>\n",

		// a line of text in an ordered list
		"1. in\n1984.\n",
		"<ol>\n<li>in\n1984.</li>\n</ol>\n",
	})
}
