package parser

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gomarkdown/markdown/ast"
)

// Adversarial inputs for the inline callbacks that fire once per byte of a
// run. Each used to rescan from the cursor on every firing.

func BenchmarkInlineBareURLs(b *testing.B) {
	input := []byte(strings.Repeat("http://x ", 10000) + "\n")
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		p := NewWithExtensions(Autolink)
		p.Parse(input)
	}
}

func BenchmarkAutoLinkUnclosedAnchor(b *testing.B) {
	for _, n := range []int{1024, 2048, 4096} {
		input := []byte(`<a href="/a" title="` + strings.Repeat("ftp:// ", n))
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				New().Parse(input)
			}
		})
	}
}

func BenchmarkInlineUnclosedComments(b *testing.B) {
	input := []byte("a" + strings.Repeat("<!--", 20000) + "\n")
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		p := New()
		p.Parse(input)
	}
}

func BenchmarkInlineUnclosedCommentsWithGt(b *testing.B) {
	// a '>' exists but never forms "-->", so only the comment watermark
	// can stop the rescans
	input := []byte("a" + strings.Repeat("<!-- ", 20000) + ">\n")
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		p := New()
		p.Parse(input)
	}
}

func BenchmarkInlineUnclosedTags(b *testing.B) {
	input := []byte(strings.Repeat("<a", 40000) + "\n")
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		p := New()
		p.Parse(input)
	}
}

func BenchmarkInlineSpaceRun(b *testing.B) {
	input := []byte("a" + strings.Repeat(" ", 50000) + "b\n")
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		p := New()
		p.Parse(input)
	}
}

// TestInlineCachesResetPerBuffer calls Inline twice on one Parser, with the
// buffer rewritten in place in between. The memo tables key on the buffer's
// address, so without a reset the second call would see the first buffer's
// code span.
func TestInlineCachesResetPerBuffer(t *testing.T) {
	p := New()
	buf := []byte("`a` b")

	hasCode := func(n ast.Node) bool {
		for _, c := range n.GetChildren() {
			if _, ok := c.(*ast.Code); ok {
				return true
			}
		}
		return false
	}

	first := &ast.Paragraph{}
	p.Inline(first, buf)
	if !hasCode(first) {
		t.Fatalf("first parse: want a code span")
	}

	copy(buf, "` a b")
	second := &ast.Paragraph{}
	p.Inline(second, buf)
	if hasCode(second) {
		t.Fatalf("second parse: stale code span from the first buffer")
	}
	var got bytes.Buffer
	for _, c := range second.Children {
		got.Write(c.AsLeaf().Literal)
	}
	if got.String() != "` a b" {
		t.Fatalf("second parse: got %q, want %q", got.String(), "` a b")
	}
}

// linksAndSpans returns the destinations of the links and the literals of the
// HTML spans in doc.
func linksAndSpans(doc ast.Node) (links, spans []string) {
	ast.WalkFunc(doc, func(node ast.Node, entering bool) ast.WalkStatus {
		if entering {
			switch n := node.(type) {
			case *ast.Link:
				links = append(links, string(n.Destination))
			case *ast.HTMLSpan:
				spans = append(spans, string(n.Literal))
			}
		}
		return ast.GoToNext
	})
	return links, spans
}

// GHSA-hj4h-m62g-vxx7: autoLink ran anchorRe from the last '<' for every URL
// prefix, and after an unclosed <a ... title=" each run scanned to the end of
// the buffer, which is quadratic.
func TestAutoLinkUnclosedAnchorLinear(t *testing.T) {
	const n = 4096
	for _, tc := range []struct {
		token     string
		wantLinks int
	}{
		{"ftp:// ", 0},
		{"http:// ", 0},
		{"https:// ", 0},
		{"mailto:a ", n},
	} {
		input := []byte(`<a href="/a" title="` + strings.Repeat(tc.token, n))
		start := time.Now()
		doc := New().Parse(input)
		if elapsed := time.Since(start); elapsed > 2*time.Second {
			t.Errorf("%q: parse took %v", tc.token, elapsed)
		}
		links, spans := linksAndSpans(doc)
		if len(links) != tc.wantLinks || len(spans) != 0 {
			t.Errorf("%q: got %d links and %d spans, want %d and 0", tc.token, len(links), len(spans), tc.wantLinks)
		}
	}
}

func TestAutoLinkInsideAnchor(t *testing.T) {
	for _, tc := range []struct {
		input        string
		links, spans []string
	}{
		{
			`<a href="http://a.example">http://a.example</a> http://b.example`,
			[]string{"http://b.example"},
			[]string{`<a href="http://a.example">`, "http://a.example</a>"},
		},
		{
			`<a href="http://a.example">http://a.example</a> <a href="https://b.example" title="b">https://b.example</a> http://c.example`,
			[]string{"http://c.example"},
			[]string{`<a href="http://a.example">`, "http://a.example</a>", `<a href="https://b.example" title="b">`, "https://b.example</a>"},
		},
		{
			`<a href="/a" title="http://b.example`,
			[]string{"http://b.example"},
			nil,
		},
	} {
		links, spans := linksAndSpans(New().Parse([]byte(tc.input)))
		if !slices.Equal(links, tc.links) || !slices.Equal(spans, tc.spans) {
			t.Errorf("%q: got links %q spans %q, want %q %q", tc.input, links, spans, tc.links, tc.spans)
		}
	}
}

// The anchor match is remembered per buffer: a buffer reused with other
// content must not get the match of the old content.
func TestAutoLinkAnchorCacheResetPerBuffer(t *testing.T) {
	const (
		anchor   = `<a href="/a" title="t">http://a.example</a>`
		unclosed = `<a href="/a" title="x  http://a.example    `
	)
	for _, order := range [][2]string{{anchor, unclosed}, {unclosed, anchor}} {
		p := New()
		buf := []byte(order[0])
		p.Inline(&ast.Paragraph{}, buf)
		copy(buf, order[1])
		got := &ast.Paragraph{}
		p.Inline(got, buf)
		links, _ := linksAndSpans(got)
		if want := order[1] == unclosed; (len(links) > 0) != want {
			t.Errorf("after %q, %q: got links %q", order[0], order[1], links)
		}
	}
}

// The closing span of an anchor must not share its backing array with the
// text after it, so appending to it doesn't overwrite that text.
func TestAutoLinkAnchorHTMLSpanSliceCap(t *testing.T) {
	doc := New().Parse([]byte(`<a href="/a">http://a.example</a> next`))
	var found bool
	ast.WalkFunc(doc, func(node ast.Node, entering bool) ast.WalkStatus {
		if span, ok := node.(*ast.HTMLSpan); ok && entering && string(span.Literal) == "http://a.example</a>" {
			found = true
			if cap(span.Literal) != len(span.Literal) {
				t.Errorf("cap %d, want %d", cap(span.Literal), len(span.Literal))
			}
		}
		return ast.GoToNext
	})
	if !found {
		t.Fatal("no closing span")
	}
}
