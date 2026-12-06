package markdown

import (
	"testing"

	"github.com/gomarkdown/markdown/parser"
)

// A link destination on the line after the label keeps that line's own block
// meaning: a setext underline or a block that can interrupt a paragraph is
// not a destination.
func TestCommonMarkReferenceDestinationOnNextLine(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"[a]:\n-\n", "<h2>[a]:</h2>\n"},
		{"[a]:\n=\n", "<h1>[a]:</h1>\n"},
		{"[a]:\n---\n", "<h2>[a]:</h2>\n"},
		{"[a]:\n - \n", "<h2>[a]:</h2>\n"},
		{"[a]:\n***\n", "<p>[a]:</p>\n<hr />\n"},
		{"[a]:\n```\n", "<p>[a]:</p>\n<pre><code></code></pre>\n"},
		{"[a]:\n> q\n", "<p>[a]:</p>\n<blockquote>\n<p>q</p>\n</blockquote>\n"},
		{"[a]:\n1. x\n", "<p>[a]:</p>\n<ol>\n<li>x</li>\n</ol>\n"},
		{"[a]:\n<div>\n", "<p>[a]:</p>\n<div>\n"},
		// No phantom link is created from a setext underline.
		{"[a]:\n-\n\n[a]\n", "<h2>[a]:</h2>\n<p>[a]</p>\n"},
		// A plain next line is still a destination.
		{"[a]:\n/x\n\n[a]\n", "<p><a href=\"/x\">a</a></p>\n"},
		{"[a]:\n   /x\n\n[a]\n", "<p><a href=\"/x\">a</a></p>\n"},
	} {
		if got := string(ToHTML([]byte(tc.input), parser.NewCommonMark(), nil)); got != tc.want {
			t.Errorf("input %q: want %q, got %q", tc.input, tc.want, got)
		}
	}
}
