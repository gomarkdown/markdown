package html

import (
	"bytes"
	"testing"

	"github.com/gomarkdown/markdown/ast"
)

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
