package html

import (
	"bytes"
	"io"
	"testing"

	"github.com/gomarkdown/markdown/ast"
)

func TestEscLinkQuery(t *testing.T) {
	tests := []struct{ in, want string }{
		{"/a;b?x=1&copy=2", "/a;b?x=1&amp;copy=2"},
		{"/a?x=1&copy=2&amp;y=3", "/a?x=1&amp;copy=2&amp;y=3"},
	}
	for _, tc := range tests {
		var b bytes.Buffer
		EscLink(&b, []byte(tc.in))
		if got := b.String(); got != tc.want {
			t.Errorf("EscLink(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func BenchmarkEscLink(b *testing.B) {
	for _, tc := range []struct{ name, url string }{
		{"plain", "https://example.org/search?q=markdown"},
		{"query", "https://example.org/search?q=markdown&page=2&sort=date"},
		{"entity", "https://example.org/search?q=markdown&amp;page=2"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			url := []byte(tc.url)
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				EscLink(io.Discard, url)
			}
		})
	}
}

func TestRemoveBackslashEscapes(t *testing.T) {
	tests := []struct{ in, want string }{
		{`plain`, `plain`},
		{`\*a\*`, `*a*`},
		{`a\*b\*c`, `a*b*c`},
		{`a\~b\~c`, `a~b~c`},
		// an escaped backslash stays literal
		{`\\`, `\`},
		{`\\*a*`, `\*a*`},
		{`\\\*`, `\*`},
		{`a\\b`, `a\b`},
		// only ASCII punctuation can be escaped
		{`C:\dir\file`, `C:\dir\file`},
		{`\a\*`, `\a*`},
		{`a\`, `a\`},
		{`\é`, `\é`},
	}
	for _, tc := range tests {
		var b bytes.Buffer
		Escape(&b, []byte(tc.in))
		if got := b.String(); got != tc.want {
			t.Errorf("Escape(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// A superscript keeps the backslashes of escaped delimiters in its literal.
// Rendering must remove every one of them, not just the first.
func TestSuperscriptBackslashEscapes(t *testing.T) {
	r := NewRenderer(RendererOptions{})
	var b bytes.Buffer
	node := &ast.Superscript{Leaf: ast.Leaf{Literal: []byte(`a\^b\^c`)}}
	r.RenderNode(&b, node, true)
	if got, want := b.String(), "<sup>a^b^c</sup>"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
