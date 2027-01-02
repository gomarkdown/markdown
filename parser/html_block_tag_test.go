package parser

import (
	"testing"

	"github.com/gomarkdown/markdown/ast"
)

func TestHTMLFindTag(t *testing.T) {
	cases := []struct {
		name  string
		exts  Extensions
		input string
		tag   string
		ok    bool
	}{
		{"close bracket", CommonExtensions, "p>text</p>", "p", true},
		{"space", CommonExtensions, `div class="x">`, "div", true},
		{"tab", CommonExtensions, "div\tclass=\"x\">", "div", true},
		{"newline", CommonExtensions, "div\nclass=\"x\">", "div", true},
		{"self-closing", CommonExtensions, "div/>", "div", true},
		{"self-closing newline", CommonExtensions, "div/>\n", "div", true},
		{"email autolink", CommonExtensions, "p@example.com>", "", false},
		{"custom element hyphen", CommonExtensions, "nav-bar>", "", false},
		{"slash not self-closing", CommonExtensions, "div/foo>", "", false},
		{"trailing slash", CommonExtensions, "div/", "", false},
		{"truncated tag", CommonExtensions, "div", "", false},
		{"empty", CommonExtensions, "", "", false},
		{"non-block tag", CommonExtensions, "span>", "", false},
		{"markdown in html self-closing", CommonExtensions | MarkdownInHTML, "td/>", "td", true},
		{"markdown in html hyphen", CommonExtensions | MarkdownInHTML, "td-x>", "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := NewWithExtensions(c.exts)
			tag, ok := p.htmlFindTag([]byte(c.input))
			if tag != c.tag || ok != c.ok {
				t.Errorf("htmlFindTag(%q) = (%q, %v), want (%q, %v)", c.input, tag, ok, c.tag, c.ok)
			}
		})
	}
}

func TestHTMLBlockTagBoundary(t *testing.T) {
	cases := []struct {
		name          string
		input         string
		wantHTMLBlock bool
	}{
		{"email autolink before closing p", "<p@example.com>\n\nhello\n\n</p>\n", false},
		{"custom element before closing nav", "<nav-bar>\nhello\n</nav>\n", false},
		{"slash not self-closing", "<div/foo>\nhello\n</div>\n", false},
		{"valid opening tag", "<div>\nhello\n</div>\n", true},
		{"valid tag with attribute", "<div class=\"x\">\nhello\n</div>\n", true},
		{"self-closing div raw block", "<div/></div>\n", true},
		{"self-closing div markdown block", "<div/>\n\nhello\n\n</div>\n", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := NewWithExtensions(CommonExtensions)
			doc := p.Parse([]byte(c.input))
			var gotHTMLBlock bool
			ast.WalkFunc(doc, func(n ast.Node, entering bool) ast.WalkStatus {
				if _, ok := n.(*ast.HTMLBlock); ok {
					gotHTMLBlock = true
				}
				return ast.GoToNext
			})
			if gotHTMLBlock != c.wantHTMLBlock {
				t.Errorf("Parse(%q): has HTMLBlock = %v, want %v", c.input, gotHTMLBlock, c.wantHTMLBlock)
			}
		})
	}
}
