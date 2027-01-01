package markdown

import (
	"bytes"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/gomarkdown/markdown/ast"
	"github.com/gomarkdown/markdown/html"
	"github.com/gomarkdown/markdown/parser"
)

func renderHookEmpty(w io.Writer, node ast.Node, entering bool) (ast.WalkStatus, bool) {
	return ast.GoToNext, true
}

func TestRenderNodeHookEmpty(t *testing.T) {
	tests := []string{
		"[foo](gopher://foo.bar)",
		"",

		"[foo](mailto://bar/)\n",
		"",
	}

	htmlParams := html.RendererOptions{
		RenderNodeHook: renderHookEmpty,
	}
	params := TestParams{
		RendererOptions: htmlParams,
	}
	doTestsParam(t, tests, params)
}

func renderHookCodeBlock(w io.Writer, node ast.Node, entering bool) (ast.WalkStatus, bool) {
	_, ok := node.(*ast.CodeBlock)
	if !ok {
		return ast.GoToNext, false
	}
	io.WriteString(w, "code_replacement")
	return ast.GoToNext, true
}

func TestRenderNodeHookCode(t *testing.T) {
	tests := []string{
		"a\n```go\ncode\n```\nb",
		"<p>a</p>\ncode_replacement\n<p>b</p>\n",
	}
	opts := html.RendererOptions{
		RenderNodeHook: renderHookCodeBlock,
	}
	params := TestParams{
		RendererOptions: opts,
		extensions:      parser.CommonExtensions,
	}
	doTestsParam(t, tests, params)
}

func TestTagParagraphCode(t *testing.T) {
	tests := []string{
		"test",
		"<div>test</div>\n",
	}
	opts := html.RendererOptions{
		ParagraphTag: "div",
	}
	params := TestParams{
		RendererOptions: opts,
		extensions:      parser.CommonExtensions,
	}
	doTestsParam(t, tests, params)
}

// GHSA-gc99-qr5c-98ff: heading IDs and fenced-code info must be HTML-escaped
// when emitted into attributes so untrusted markdown cannot inject attributes.
func TestAttributeEscapeHeadingIDAndFencedInfo(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		want    string
		wantNot string
	}{
		{
			name:    "heading-id-quote-breakout",
			input:   `# Heading {#x" onclick="alert(1)}` + "\n",
			want:    `id="x&quot; onclick=&quot;alert(1)"`,
			wantNot: `onclick="alert(1)"`,
		},
		{
			name:    "fenced-info-quote-breakout",
			input:   "```x\"onclick=\"alert(1)\ncode\n```\n",
			want:    `class="language-x&quot;onclick=&quot;alert(1)"`,
			wantNot: `onclick="alert(1)"`,
		},
		{
			name:    "fenced-info-entity-bypass",
			input:   "```x&#x22;onclick=&#x22;alert(1)\ncode\n```\n",
			want:    `class="language-x&quot;onclick=&quot;alert(1)"`,
			wantNot: `onclick="alert(1)"`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Default ToHTML path (CommonExtensions + CommonFlags).
			got := string(ToHTML([]byte(tc.input), nil, nil))
			if tc.want != "" && !bytes.Contains([]byte(got), []byte(tc.want)) {
				t.Errorf("expected output to contain %q\ngot:\n%s", tc.want, got)
			}
			if tc.wantNot != "" && bytes.Contains([]byte(got), []byte(tc.wantNot)) {
				t.Errorf("expected output not to contain raw %q\ngot:\n%s", tc.wantNot, got)
			}
		})
	}
}

// GHSA-g6w5-3rhc-c379: the same unrestricted values reach the table of
// contents, figure IDs, citation links and kramdown block attributes, and
// must be escaped there too.
func TestAttributeEscapeTOCFigureCitationAttrs(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		exts    parser.Extensions
		flags   html.Flags
		want    string
		wantNot string
	}{
		{
			name:    "toc-heading-id-tag-breakout",
			input:   "# T {#x\"><script>alert(1)</script>}\n\nbody\n",
			exts:    parser.CommonExtensions,
			flags:   html.CommonFlags | html.TOC,
			want:    `<a href="#x&quot;&gt;&lt;script&gt;alert(1)&lt;/script&gt;">T</a>`,
			wantNot: `<script>`,
		},
		{
			name:    "toc-heading-id-attr-injection",
			input:   "# T {#\" onmouseover=\"alert(1)}\n",
			exts:    parser.CommonExtensions,
			flags:   html.CommonFlags | html.TOC,
			want:    `<a href="#&quot; onmouseover=&quot;alert(1)">T</a>`,
			wantNot: `onmouseover="alert(1)"`,
		},
		{
			name:    "toc-skiphtml-safelink",
			input:   "# T {#x\"><script>alert(1)</script>}\n",
			exts:    parser.CommonExtensions,
			flags:   html.SkipHTML | html.Safelink | html.TOC,
			want:    `<a href="#x&quot;&gt;&lt;script&gt;alert(1)&lt;/script&gt;">T</a>`,
			wantNot: `<script>`,
		},
		{
			name:    "figure-fenced-caption-id",
			input:   "```\ncode\n```\nFigure: cap {#x\"><script>alert(1)</script>}\n",
			exts:    parser.CommonExtensions | parser.Mmark,
			flags:   html.CommonFlags,
			want:    `<figure id="x&quot;&gt;&lt;script&gt;alert(1)&lt;/script&gt;">`,
			wantNot: `<script>`,
		},
		{
			name:    "figure-block-id",
			input:   "!---\ntext\n!---\nFigure: cap {#x\" onclick=\"alert(1)}\n",
			exts:    parser.CommonExtensions | parser.Mmark,
			flags:   html.CommonFlags,
			want:    `<figure id="x&quot; onclick=&quot;alert(1)">`,
			wantNot: `onclick="alert(1)"`,
		},
		{
			name:    "citation-destination",
			input:   "see [@a\"><svg onload=alert(1) x=\"]\n",
			exts:    parser.CommonExtensions | parser.Mmark,
			flags:   html.CommonFlags,
			want:    `<a href="#a&quot;&gt;&lt;svg onload=alert(1) x=&quot;">`,
			wantNot: `<svg`,
		},
		{
			name:  "block-attrs-id-class",
			input: "para\n{: #x\"><script>alert(1)</script> .c\"><b>}\n",
			exts:  parser.CommonExtensions | parser.Attributes,
			flags: html.CommonFlags,
			// The unbalanced quote makes the parser swallow the rest of the
			// list into the id; what matters is that it is escaped.
			want:    `<p id="x&quot;&gt;&lt;script&gt;alert(1)&lt;/script&gt; .c&quot;&gt;&lt;b&gt;">para</p>`,
			wantNot: `<script>`,
		},
		{
			name:    "block-attrs-class-breakout",
			input:   "para\n{: .c<b>x .d}\n",
			exts:    parser.CommonExtensions | parser.Attributes,
			flags:   html.CommonFlags,
			want:    `<p class="c&lt;b&gt;x d">para</p>`,
			wantNot: `<b>`,
		},
		{
			name:    "block-attrs-value-breakout",
			input:   "para\n{: title=\"x\\\" onclick=\\\"alert(1)\"}\n",
			exts:    parser.CommonExtensions | parser.Attributes,
			flags:   html.CommonFlags,
			wantNot: `onclick="alert(1)"`,
		},
		{
			name:    "block-attrs-unsafe-key-dropped",
			input:   "para\n{: a/b=\"1\" data-x=\"2\"}\n",
			exts:    parser.CommonExtensions | parser.Attributes,
			flags:   html.CommonFlags,
			want:    `<p data-x="2">para</p>`,
			wantNot: `a/b`,
		},
		{
			name:  "ordinary-ids-unchanged",
			input: "# T {#intro}\n\n```\ncode\n```\nFigure: cap {#fig:1}\n\nsee [@rfc1]\n\npara\n{: #p1 .cls data-x=\"1\"}\n",
			exts:  parser.CommonExtensions | parser.Mmark | parser.Attributes,
			flags: html.CommonFlags | html.TOC,
			want:  `<a href="#intro">T</a>`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := parser.NewWithExtensions(tc.exts)
			r := html.NewRenderer(html.RendererOptions{Flags: tc.flags})
			got := string(ToHTML([]byte(tc.input), p, r))
			if tc.want != "" && !bytes.Contains([]byte(got), []byte(tc.want)) {
				t.Errorf("expected output to contain %q\ngot:\n%s", tc.want, got)
			}
			if tc.wantNot != "" && bytes.Contains([]byte(got), []byte(tc.wantNot)) {
				t.Errorf("expected output not to contain raw %q\ngot:\n%s", tc.wantNot, got)
			}
		})
	}
}

// TestCodeBlockClassCoalescing verifies that when a code block has both
// a language annotation and a custom class attribute, they are merged into
// a single class attribute. See https://github.com/gomarkdown/markdown/issues/209.
func TestCodeBlockClassCoalescing(t *testing.T) {
	input := "``` yml\ntext: something\n```\n"

	p := parser.NewWithExtensions(parser.FencedCode)
	doc := p.Parse([]byte(input))

	// Walk the AST and add a custom class to the CodeBlock node.
	ast.WalkFunc(doc, func(node ast.Node, entering bool) ast.WalkStatus {
		if cb, ok := node.(*ast.CodeBlock); ok {
			cb.Attribute = &ast.Attribute{
				Classes: [][]byte{[]byte("my-class")},
			}
		}
		return ast.GoToNext
	})

	renderer := html.NewRenderer(html.RendererOptions{})
	got := string(Render(doc, renderer))

	// Before the fix, this produced two separate class= attributes:
	//   <code class="language-yml" class="my-class">
	// After the fix, they should be coalesced:
	//   <code class="language-yml my-class">
	expected := `<pre><code class="language-yml my-class">text: something
</code></pre>
`
	if got != expected {
		t.Errorf("CodeBlock class coalescing failed.\nExpected:\n%s\nGot:\n%s", expected, got)
	}
}

// The dot of {.go} marks a class and isn't part of the language, except in
// CommonMark, where the braces have no meaning.
func TestCodeBlockLanguageDot(t *testing.T) {
	doTestsInlineParam(t, []string{
		"~~~{.go}\nx\n~~~\n",
		"<pre><code class=\"language-go\">x\n</code></pre>\n",

		"``` { .c++ }\nx\n```\n",
		"<pre><code class=\"language-c++\">x\n</code></pre>\n",
	}, TestParams{extensions: parser.FencedCode})

	got := string(ToHTML([]byte("~~~.go\nx\n~~~\n"), parser.NewCommonMark(), nil))
	want := "<pre><code class=\"language-.go\">x\n</code></pre>\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRenderNodeHookLinkAttrs(t *testing.T) {
	tests := []string{
		`[Click Me](gopher://foo.bar "Click Me")`,
		`<p><a class="button" href="gopher://foo.bar" target="_blank" title="Click Me">Click Me</a></p>` + "\n",
	}
	opts := html.RendererOptions{
		RenderNodeHook: func(w io.Writer, node ast.Node, entering bool) (ast.WalkStatus, bool) {
			link, isLink := node.(*ast.Link)
			if isLink {
				link.AdditionalAttributes = append(link.AdditionalAttributes, `class="button"`)
			}

			return ast.GoToNext, false
		},
	}
	params := TestParams{
		Flags:           html.HrefTargetBlank,
		RendererOptions: opts,
		extensions:      parser.CommonExtensions,
	}
	doTestsParam(t, tests, params)
}

func TestAbsolutePrefixRelativeImagePath(t *testing.T) {
	tests := []string{
		`![](image.png)`,
		`<p><img src="/public/image.png" alt=""></p>` + "\n",
	}
	opts := html.RendererOptions{
		AbsolutePrefix: "/public",
	}
	params := TestParams{
		RendererOptions: opts,
		extensions:      parser.CommonExtensions,
	}
	doTestsParam(t, tests, params)
}

func TestAbsolutePrefixTrailingSlash(t *testing.T) {
	tests := []string{
		"[a](/guide) [b](#top) ![](/logo.png) ![](image.png)",
		`<p><a href="/public/guide">a</a> <a href="/public/#top">b</a> <img src="/public/logo.png" alt=""> <img src="/public/image.png" alt=""></p>` + "\n",
	}
	for _, prefix := range []string{"/public", "/public/"} {
		doTestsParam(t, tests, TestParams{
			RendererOptions: html.RendererOptions{AbsolutePrefix: prefix},
			extensions:      parser.CommonExtensions,
		})
	}

	tests = []string{
		"![](/logo.png)",
		`<p><img src="file:///logo.png" alt=""></p>` + "\n",
	}
	doTestsParam(t, tests, TestParams{
		RendererOptions: html.RendererOptions{AbsolutePrefix: "file://"},
		extensions:      parser.CommonExtensions,
	})
}

func TestBlockquoteAfterListWithInsufficientIndent(t *testing.T) {
	tests := []string{
		"1. list\n  > blockquote\n",
		"<ol>\n<li>list</li>\n</ol>\n\n<blockquote>\n<p>blockquote</p>\n</blockquote>\n",
	}
	params := TestParams{
		extensions: parser.CommonExtensions,
	}
	doTestsParam(t, tests, params)
}

func TestMarkdownInHTMLTableCell(t *testing.T) {
	tests := []string{
		"<table>\n<tr>\n<td>\n\n**bold**\n\n</td>\n</tr>\n</table>\n",
		"<table>\n\n<tr>\n\n<td>\n\n<p><strong>bold</strong></p>\n\n</td>\n\n</tr>\n\n</table>\n",

		"<table>\n<tr>\n<td>\n\n```\ncode\n```\n\n</td>\n</tr>\n</table>\n",
		"<table>\n\n<tr>\n\n<td>\n\n<pre><code>code\n</code></pre>\n\n</td>\n\n</tr>\n\n</table>\n",

		"<table>\n<tr>\n<td>\n\n| a | b |\n| - | - |\n| 1 | 2 |\n\n</td>\n</tr>\n</table>\n",
		"<table>\n\n<tr>\n\n<td>\n\n<table>\n<thead>\n<tr>\n<th>a</th>\n<th>b</th>\n</tr>\n</thead>\n\n<tbody>\n<tr>\n<td>1</td>\n<td>2</td>\n</tr>\n</tbody>\n</table>\n\n</td>\n\n</tr>\n\n</table>\n",

		"<table>\n<thead>\n<tr>\n<td>Input</td>\n</tr>\n</thead>\n<tbody>\n<tr>\n<td>\n\n*em*\n\n</td>\n</tr>\n</tbody>\n</table>\n",
		"<table>\n\n<thead>\n\n<tr>\n\n<td>Input</td>\n\n</tr>\n\n</thead>\n\n<tbody>\n\n<tr>\n\n<td>\n\n<p><em>em</em></p>\n\n</td>\n\n</tr>\n\n</tbody>\n\n</table>\n",
	}
	params := TestParams{
		extensions: parser.CommonExtensions | parser.MarkdownInHTML,
	}
	doTestsParam(t, tests, params)
}

func TestMarkdownInHTMLOffLeavesTableRaw(t *testing.T) {
	tests := []string{
		"<table>\n<tr>\n<td>\n\n**bold**\n\n</td>\n</tr>\n</table>\n",
		"<table>\n<tr>\n<td>\n\n**bold**\n\n</td>\n</tr>\n</table>\n",
	}
	params := TestParams{
		extensions: parser.CommonExtensions,
	}
	doTestsParam(t, tests, params)
}

func TestAfterBlockAttributes(t *testing.T) {
	tests := []string{
		"## foo\n{: data-line=\"1\"}\n",
		"<h2 data-line=\"1\">foo</h2>\n",

		"hello\n{: .cls}\n",
		"<p class=\"cls\">hello</p>\n",

		"{#myid}\n## foo\n",
		"<h2 id=\"myid\">foo</h2>\n",

		"## foo\n{#next}\n## bar\n",
		"<h2>foo</h2>\n\n<h2 id=\"next\">bar</h2>\n",

		"{#id}\n## foo\n{: data-line=\"1\"}\n",
		"<h2 id=\"id\" data-line=\"1\">foo</h2>\n",

		"{: data-line=\"1\"}\n## foo\n",
		"<h2 data-line=\"1\">foo</h2>\n",

		// an IAL after a table belongs to the table, as a prefix
		// attribute list does, not to its last cell
		"|a|\n|-|\n|1|\n{: .tbl #tid}\n",
		"<table id=\"tid\" class=\"tbl\">\n<thead>\n<tr>\n<th>a</th>\n</tr>\n</thead>\n\n<tbody>\n<tr>\n<td>1</td>\n</tr>\n</tbody>\n</table>\n",

		"{: .wide}\n|a|\n|-|\n|1|\n\n{: .tbl}\n",
		"<table class=\"wide tbl\">\n<thead>\n<tr>\n<th>a</th>\n</tr>\n</thead>\n\n<tbody>\n<tr>\n<td>1</td>\n</tr>\n</tbody>\n</table>\n",

		// an IAL directly after a list belongs to the list, as a prefix
		// attribute list does, not to its last item
		"- a\n- b\n{: #lst .cls}\n",
		"<ul id=\"lst\" class=\"cls\">\n<li>a</li>\n<li>b</li>\n</ul>\n",

		"1. a\n2. b\n{: #lst}\n",
		"<ol id=\"lst\">\n<li>a</li>\n<li>b</li>\n</ol>\n",

		"Term\n: def\n{: #dl .cls}\n",
		"<dl id=\"dl\" class=\"cls\">\n<dt>Term</dt>\n<dd>def</dd>\n</dl>\n",

		"{#lst}\n- a\n{: .cls}\n\npara\n",
		"<ul id=\"lst\" class=\"cls\">\n<li>a</li>\n</ul>\n\n<p>para</p>\n",

		// an IAL indented to a nested list belongs to the nested list
		"- a\n  - b\n  {: #inner}\n",
		"<ul>\n<li>a\n\n<ul id=\"inner\">\n<li>b</li>\n</ul></li>\n</ul>\n",

		// an IAL directly after a block quote belongs to the quote, as a
		// prefix attribute list does, not to the paragraph inside it
		"> quoted\n{: #bq .cls}\n",
		"<blockquote id=\"bq\" class=\"cls\">\n<p>quoted</p>\n</blockquote>\n",

		"> one\n>\n> two\n{: #bq}\n",
		"<blockquote id=\"bq\">\n<p>one</p>\n\n<p>two</p>\n</blockquote>\n",
	}
	params := TestParams{
		extensions: parser.CommonExtensions | parser.Attributes,
	}
	doTestsParam(t, tests, params)
}

func TestFigureAndMathBlockAttributes(t *testing.T) {
	const figure = "!---\nx\n!---\n"
	const code = "```\nx\n```\nFigure: c {#cap}\n"
	tests := []string{
		"{#fig .wide k=\"v\"}\n" + figure,
		"<figure id=\"fig\" class=\"wide\" k=\"v\"><p>x</p>\n\n</figure>\n",

		// the id of the caption is kept
		"{#fig .wide}\n" + figure + "Figure: c {#cap}\n",
		"<figure id=\"cap\" class=\"wide\"><p>x</p>\n<figcaption>c</figcaption>\n</figure>\n",

		// a captioned block has the attributes itself, they aren't repeated
		"{#code .wide}\n" + code,
		"<figure id=\"cap\">\n<pre><code id=\"code\" class=\"wide\">x\n</code></pre>\n<figcaption>c</figcaption>\n</figure>\n",

		code + "\n{: .wide}\n",
		"<figure id=\"cap\" class=\"wide\">\n<pre><code>x\n</code></pre>\n<figcaption>c</figcaption>\n</figure>\n",

		"{#eq .wide}\n$$x$$\n",
		"<p id=\"eq\" class=\"wide\"><span class=\"math display\">\\[x\\]</span></p>",
	}
	doTestsParam(t, tests, TestParams{
		extensions: parser.CommonExtensions | parser.Attributes | parser.Mmark,
	})
}

func TestAfterBlockAttributesAutoHeadingID(t *testing.T) {
	tests := []string{
		"## foo\n{: data-line=\"1\"}\n",
		"<h2 id=\"foo\" data-line=\"1\">foo</h2>\n",

		"{#myid}\n## foo\n",
		"<h2 id=\"myid\">foo</h2>\n",

		"{#myid}\n## foo\n{: data-line=\"1\"}\n",
		"<h2 id=\"myid\" data-line=\"1\">foo</h2>\n",

		"{#myid .bar}\n## foo\n",
		"<h2 id=\"myid\" class=\"bar\">foo</h2>\n",

		"{#myid}\n## foo\n\n## foo\n",
		"<h2 id=\"myid\">foo</h2>\n\n<h2 id=\"foo\">foo</h2>\n",

		// An empty # is not an id. Keep the generated one, and do not emit id="".
		"{#}\n## foo\n",
		"<h2 id=\"foo\">foo</h2>\n",

		"{# .c}\n## foo\n",
		"<h2 id=\"foo\" class=\"c\">foo</h2>\n",

		"{#myid #}\n## foo\n",
		"<h2 id=\"foo\">foo</h2>\n",

		// The attribute id occupies the auto-id slot, so a later slug is suffixed.
		"{#foo}\n## Introduction\n\n## Foo\n",
		"<h2 id=\"foo\">Introduction</h2>\n\n<h2 id=\"foo-1\">Foo</h2>\n",

		"## Foo\n\n{#foo}\n## Introduction\n",
		"<h2 id=\"foo\">Foo</h2>\n\n<h2 id=\"foo-1\">Introduction</h2>\n",

		"{#foo}\n## One\n\n{#foo}\n## Two\n",
		"<h2 id=\"foo\">One</h2>\n\n<h2 id=\"foo-1\">Two</h2>\n",

		"{#a}\n## foo {#b}\n",
		"<h2 id=\"a\">foo</h2>\n",
	}
	params := TestParams{
		extensions: parser.CommonExtensions | parser.Attributes | parser.AutoHeadingIDs,
	}
	doTestsParam(t, tests, params)
}

func TestBlockAttributeHeadingIDMatchesTOC(t *testing.T) {
	tests := []string{
		"{#foo}\n## Introduction\n\n## Foo\n",
		"<nav>\n\n<ul>\n<li>\n<ul>\n<li><a href=\"#foo\">Introduction</a></li>\n\n<li><a href=\"#foo-1\">Foo</a></li>\n</ul></li>\n</ul>\n\n</nav>\n\n<h2 id=\"foo\">Introduction</h2>\n\n<h2 id=\"foo-1\">Foo</h2>\n",

		"## Foo\n\n{#foo}\n## Introduction\n",
		"<nav>\n\n<ul>\n<li>\n<ul>\n<li><a href=\"#foo\">Foo</a></li>\n\n<li><a href=\"#foo-1\">Introduction</a></li>\n</ul></li>\n</ul>\n\n</nav>\n\n<h2 id=\"foo\">Foo</h2>\n\n<h2 id=\"foo-1\">Introduction</h2>\n",
	}
	params := TestParams{
		extensions: parser.CommonExtensions | parser.Attributes | parser.AutoHeadingIDs,
		Flags:      html.TOC,
	}
	doTestsParam(t, tests, params)
}

// A TOC entry is a link, so the links in a heading can't be links in its entry.
func TestTOCEntryHasNoNestedLinks(t *testing.T) {
	doTestsParam(t, []string{
		"# See [the *docs*](/d) now\n",
		"<nav>\n\n<ul>\n<li><a href=\"#toc_0\">See the <em>docs</em> now</a></li>\n</ul>\n\n</nav>\n\n<h1 id=\"toc_0\">See <a href=\"/d\">the <em>docs</em></a> now</h1>\n",

		"# http://a.com\n",
		"<nav>\n\n<ul>\n<li><a href=\"#toc_0\">http://a.com</a></li>\n</ul>\n\n</nav>\n\n<h1 id=\"toc_0\"><a href=\"http://a.com\">http://a.com</a></h1>\n",
	}, TestParams{extensions: parser.CommonExtensions, Flags: html.TOC})

	// A raw anchor stays in the heading only, where links to it should go.
	doTestsParam(t, []string{
		"# <a name=\"x\"></a>The <b>docs</b>\n",
		"<nav>\n\n<ul>\n<li><a href=\"#toc_0\">The <b>docs</b></a></li>\n</ul>\n\n</nav>\n\n<h1 id=\"toc_0\"><a name=\"x\"></a>The <b>docs</b></h1>\n",

		"# <a href=\"http://a.com\">http://a.com</a> x\n",
		"<nav>\n\n<ul>\n<li><a href=\"#toc_0\">http://a.com x</a></li>\n</ul>\n\n</nav>\n\n<h1 id=\"toc_0\"><a href=\"http://a.com\">http://a.com</a> x</h1>\n",

		"# <A HREF=\"/d\">docs</A> <abbr>x</abbr>\n",
		"<nav>\n\n<ul>\n<li><a href=\"#toc_0\">docs <abbr>x</abbr></a></li>\n</ul>\n\n</nav>\n\n<h1 id=\"toc_0\"><A HREF=\"/d\">docs</A> <abbr>x</abbr></h1>\n",
	}, TestParams{extensions: parser.CommonExtensions, Flags: html.TOC})

	// The reference in the heading keeps the id that the return link points at.
	doTestsParam(t, []string{
		"# A[^1]\n\n[^1]: note\n",
		"<nav>\n\n<ul>\n<li><a href=\"#toc_0\">A</a></li>\n</ul>\n\n</nav>\n\n<h1 id=\"toc_0\">A<sup class=\"footnote-ref\" id=\"fnref:1\"><a href=\"#fn:1\">1</a></sup></h1>\n\n<div class=\"footnotes\">\n\n<hr>\n\n<ol>\n<li id=\"fn:1\">note <a class=\"footnote-return\" href=\"#fnref:1\"><sup>[return]</sup></a></li>\n</ol>\n\n</div>\n",
	}, TestParams{extensions: parser.Footnotes, Flags: html.TOC | html.FootnoteReturnLinks})

	doTestsParam(t, []string{
		"# A [@RFC1] (#x) (!b)\n",
		"<nav>\n\n<ul>\n<li><a href=\"#toc_0\">A   </a></li>\n</ul>\n\n</nav>\n\n<h1 id=\"toc_0\">A <cite class=\"informative\"><a href=\"#RFC1\"><sup>[RFC1]</sup></a></cite> <a href=\"#x\"></a> <span class=\"index\" id=\"idxref:0\"></span></h1>\n",
	}, TestParams{extensions: parser.Mmark, Flags: html.TOC})
}

func TestHardLineBreakDoesNotApplyInsideHTMLBlock(t *testing.T) {
	tests := []string{
		"<div>\n  <a href=\"#\">\n    <img src=\"logo.png\" alt=\"Logo\">\n  </a>\n</div>\n\nHello\nWorld",
		"<div>\n  <a href=\"#\">\n    <img src=\"logo.png\" alt=\"Logo\">\n  </a>\n</div>\n\n<p>Hello<br>\nWorld</p>\n",
	}
	params := TestParams{
		extensions: parser.CommonExtensions | parser.HardLineBreak,
	}
	doTestsParam(t, tests, params)
}

func renderAttrs(t *testing.T, input string, flags html.Flags) string {
	t.Helper()
	exts := parser.CommonExtensions | parser.Attributes | parser.InlineAttributes | parser.OrderedListStart
	r := html.NewRenderer(html.RendererOptions{Flags: flags})
	return string(ToHTML([]byte(input), parser.NewWithExtensions(exts), r))
}

// With SkipHTML or Safelink, attributes from the Attributes and
// InlineAttributes extensions could still run script or replace a destination
// that Safelink had checked.
func TestDocumentAttributesUntrusted(t *testing.T) {
	for _, flags := range []html.Flags{html.SkipHTML, html.Safelink} {
		for input, want := range map[string]string{
			"{onmouseover=\"alert(1)\"}\npara\n":        "<p>para</p>\n",
			"[x](/u){onclick=\"alert(1)\"}\n":           "<p><a href=\"/u\">x</a></p>\n",
			"{style=\"color:red\"}\n# h\n":              "<h1>h</h1>\n",
			"![x](/u.png){src=\"javascript:alert(1)\"}": "<p><img src=\"/u.png\" alt=\"x\"></p>\n",
			"[x](/u){href=\"javascript:alert(1)\"}\n":   "<p><a href=\"/u\">x</a></p>\n",
			// attributes that can't run script or load anything stay
			"{#i .c lang=\"en\" data-x=\"1\" aria-label=\"a\" width=\"5\"}\npara\n": "<p id=\"i\" class=\"c\" aria-label=\"a\" data-x=\"1\" lang=\"en\" width=\"5\">para</p>\n",
			"[x](/u){title=\"t\" data-x=\"1\"}\n":                                   "<p><a href=\"/u\" data-x=\"1\" title=\"t\">x</a></p>\n",
		} {
			if got := renderAttrs(t, input, flags); got != want {
				t.Errorf("flags %d, %q:\ngot  %q\nwant %q", flags, input, got, want)
			}
		}
	}
}

// Without those flags a document can set any attribute, but not one that
// the renderer writes on the element.
func TestDocumentAttributesTrusted(t *testing.T) {
	for input, want := range map[string]string{
		"[x](http://a.b){onclick=\"f()\" target=\"_blank\"}\n": "<p><a href=\"http://a.b\" onclick=\"f()\" target=\"_blank\">x</a></p>\n",
		"[x](/u){href=\"/other\" data-x=\"1\"}\n":              "<p><a href=\"/u\" data-x=\"1\">x</a></p>\n",
		"![x](/u.png){src=\"/other.png\" width=\"10\"}\n":      "<p><img width=\"10\" src=\"/u.png\" alt=\"x\"></p>\n",
		"{start=\"9\"}\n3. a\n":                                "<ol start=\"3\">\n<li>a</li>\n</ol>\n",
		"{style=\"color:red\"}\n# h\n":                         "<h1 style=\"color:red\">h</h1>\n",
	} {
		if got := renderAttrs(t, input, 0); got != want {
			t.Errorf("%q:\ngot  %q\nwant %q", input, got, want)
		}
	}
	// the renderer's own target takes the place of the document's
	got := renderAttrs(t, "[x](http://a.b){target=\"_self\"}\n", html.HrefTargetBlank)
	if want := "<p><a href=\"http://a.b\" target=\"_blank\">x</a></p>\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// An escaped delimiter ended a super- or subscript anyway.
func TestSuperSubscriptEscapedDelimiter(t *testing.T) {
	for input, want := range map[string]string{
		`H~2\~x~O`: "<p>H<sub>2~x</sub>O</p>\n",
		`a^b\^c^d`: "<p>a<sup>b^c</sup>d</p>\n",
		`~a\~`:     "<p>~a~</p>\n",
		`x^\^^`:    "<p>x<sup>^</sup></p>\n",
		`a^b\\^c`:  "<p>a<sup>b\\</sup>c</p>\n",
		`H~2~O`:    "<p>H<sub>2</sub>O</p>\n",
		// every escape is removed, and only escapes of punctuation
		`x^a\^b\^c^`:     "<p>x<sup>a^b^c</sup></p>\n",
		`x^C:\dir\file^`: "<p>x<sup>C:\\dir\\file</sup></p>\n",
		`H~a\b\~~`:       "<p>H<sub>a\\b~</sub></p>\n",
	} {
		p := parser.NewWithExtensions(parser.CommonExtensions | parser.SuperSubscript)
		if got := string(ToHTML([]byte(input+"\n"), p, nil)); got != want {
			t.Errorf("%q: got %q, want %q", input, got, want)
		}
	}
}

// A super- or subscript can only include a space escaped, as in P~a\ cat~,
// and the backslash of that escape was written out.
func TestSuperSubscriptEscapedSpace(t *testing.T) {
	for input, want := range map[string]string{
		`P~a\ cat~`:      "<p>P<sub>a cat</sub></p>\n",
		`2^a\ b\ c^`:     "<p>2<sup>a b c</sup></p>\n",
		`x^a\\\ b^`:      "<p>x<sup>a\\ b</sup></p>\n",
		`x^C:\dir\file^`: "<p>x<sup>C:\\dir\\file</sup></p>\n",
		"x^a\\\tb^":      "<p>x<sup>a\tb</sup></p>\n",
	} {
		p := parser.NewWithExtensions(parser.CommonExtensions | parser.SuperSubscript)
		if got := string(ToHTML([]byte(input+"\n"), p, nil)); got != want {
			t.Errorf("%q: got %q, want %q", input, got, want)
		}
	}
}

// Super- and subscripts were written without escaping HTML, so they could
// add markup even with SkipHTML.
func TestSuperSubscriptEscapeHTML(t *testing.T) {
	exts := parser.CommonExtensions | parser.SuperSubscript
	r := html.NewRenderer(html.RendererOptions{Flags: html.SkipHTML})
	got := string(ToHTML([]byte("a^<img/src/onerror=alert(1)>^ b~<b>~ c^\\*^\n"), parser.NewWithExtensions(exts), r))
	want := "<p>a<sup>&lt;img/src/onerror=alert(1)&gt;</sup> b<sub>&lt;b&gt;</sub> c<sup>*</sup></p>\n"
	if got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

// An automatic heading id is made from the text of the heading, not from its
// markup: a link target, a reference label or an HTML tag isn't part of it.
// Headings without those keep their ids.
func TestAutoHeadingIDIgnoresLinkAndHTMLMarkup(t *testing.T) {
	tests := []struct {
		input string
		ids   []string
	}{
		{"## [Setup](http://x.example/)\n", []string{"setup"}},
		{"## Go <b>bold</b> now\n", []string{"go-bold-now"}},
		// "<5 m>" is not a tag, so the heading has no markup and keeps its id
		{"## Range <5 m>\n", []string{"range-5-m"}},
		{"## Setup <<1>>\n", []string{"setup-1"}},
		{"## Using `make` and [docs](https://d.example/)\n", []string{"using-make-and-docs"}},
		{"## See [docs][ref]\n\n[ref]: http://r.example/\n", []string{"see-docs"}},
		{"## ![logo](x.png) Setup\n", []string{"logo-setup"}},
		// the second heading gets the suffix, as the first one now has the same id
		{"## [Setup](/u)\n\n## Setup\n", []string{"setup", "setup-1"}},
		// no text in the link: the id is the one from the markup, as before
		{"## [](/x)\n", []string{"x"}},
		{"## [&copy;](/c)\n", []string{"copy-c"}},
		// no markup: the ids are the same as before
		{"## Q&amp;A\n", []string{"q-amp-a"}},
	}
	for _, test := range tests {
		for _, p := range []*parser.Parser{
			parser.NewWithExtensions(parser.CommonExtensions | parser.AutoHeadingIDs),
			parser.NewCommonMarkWithExtensions(parser.CommonExtensions | parser.AutoHeadingIDs),
		} {
			if got := headingIDs(ToHTML([]byte(test.input), p, nil)); !reflect.DeepEqual(got, test.ids) {
				t.Errorf("%q: want ids %q, got %q", test.input, test.ids, got)
			}
		}
	}
	// a footnote reference counts as its number
	fn := parser.NewWithExtensions(parser.CommonExtensions | parser.AutoHeadingIDs | parser.Footnotes)
	if got := headingIDs(ToHTML([]byte("## Intro[^1] [link](/u)\n\n[^1]: note\n"), fn, nil)); !reflect.DeepEqual(got, []string{"intro-1-link"}) {
		t.Errorf("footnote: got %q", got)
	}
	// the visible text of Mmark nodes counts
	for input, want := range map[string]string{
		"## [Setup](/u) [@!RFC1035]\n": "setup-rfc1035",
		"## [Setup](/u) (#ref)\n":      "setup-ref",
		"## [Setup](/u) <<1>>\n":       "setup-1",
		"## [Setup](/u)<<1>>\n":        "setup-1",
	} {
		mm := parser.NewWithExtensions(parser.CommonExtensions | parser.AutoHeadingIDs | parser.Mmark)
		if got := headingIDs(ToHTML([]byte(input), mm, nil)); !reflect.DeepEqual(got, []string{want}) {
			t.Errorf("%q: want id %q, got %q", input, want, got)
		}
	}
	// an explicit {#id} is still the id
	p := parser.NewWithExtensions(parser.CommonExtensions | parser.AutoHeadingIDs)
	if got := headingIDs(ToHTML([]byte("## [Setup](/u) {#custom}\n"), p, nil)); !reflect.DeepEqual(got, []string{"custom"}) {
		t.Errorf("explicit id: got %q", got)
	}
	// a hard break in a multi-line CommonMark setext heading separates words
	cm := parser.NewCommonMarkWithExtensions(parser.CommonExtensions | parser.AutoHeadingIDs)
	if got := headingIDs(ToHTML([]byte("[Setup](/u)  \nGuide\n-----\n"), cm, nil)); !reflect.DeepEqual(got, []string{"setup-guide"}) {
		t.Errorf("setext hard break: got %q", got)
	}
}

// headingIDs returns the ids of the h2 headings in the HTML, in order.
func headingIDs(out []byte) []string {
	var ids []string
	for _, part := range strings.Split(string(out), `<h2 id="`)[1:] {
		ids = append(ids, part[:strings.IndexByte(part, '"')])
	}
	return ids
}

func TestHeadingIDPrefixMatchesTOCAndSurvivesRerender(t *testing.T) {
	p := parser.NewWithExtensions(parser.CommonExtensions | parser.AutoHeadingIDs)
	doc := p.Parse([]byte("# Title\n\n## Sub\n"))
	r := html.NewRenderer(html.RendererOptions{
		Flags:           html.TOC,
		HeadingIDPrefix: "PRE:",
		HeadingIDSuffix: ":POST",
	})
	first := Render(doc, r)
	second := Render(doc, r)
	if !bytes.Equal(first, second) {
		t.Errorf("second render changed the output\nfirst:\n%s\nsecond:\n%s", first, second)
	}
	for _, id := range []string{"PRE:title:POST", "PRE:sub:POST"} {
		if !bytes.Contains(first, []byte(`href="#`+id+`"`)) || !bytes.Contains(first, []byte(`id="`+id+`"`)) {
			t.Errorf("output missing href and id for %s\n%s", id, first)
		}
	}
	if bytes.Contains(first, []byte("PRE:PRE:")) {
		t.Errorf("heading id prefix was applied twice\n%s", first)
	}
}

func TestDuplicateHeadingIDsMatchInTOC(t *testing.T) {
	p := parser.NewWithExtensions(parser.CommonExtensions | parser.HeadingIDs)
	r := html.NewRenderer(html.RendererOptions{Flags: html.TOC})
	got := Render(p.Parse([]byte("# One {#x}\n\n# Two {#x}\n")), r)
	for _, fragment := range []string{`href="#x"`, `id="x"`, `href="#x-1"`, `id="x-1"`} {
		if !bytes.Contains(got, []byte(fragment)) {
			t.Errorf("missing %s\n%s", fragment, got)
		}
	}
}

func TestCompletePageTitleIsEscapedWhenSmartypantsIsOn(t *testing.T) {
	r := html.NewRenderer(html.RendererOptions{
		Flags: html.CompletePage | html.Smartypants,
		Title: `A <b> "quote"`,
	})
	got := Render(&ast.Document{}, r)
	if !bytes.Contains(got, []byte("&lt;b&gt;")) {
		t.Errorf("title was not escaped\n%s", got)
	}
	if bytes.Contains(got, []byte("<b>")) {
		t.Errorf("title contains a raw tag\n%s", got)
	}
}

func TestSmartQuotesDoNotCarryFromTitleOrTOC(t *testing.T) {
	const keys = `The " key and the ' key`
	const want = "The &ldquo; key and the &lsquo; key"
	for _, flags := range []html.Flags{html.TOC, html.CompletePage, html.CompletePage | html.TOC} {
		r := html.NewRenderer(html.RendererOptions{Flags: flags | html.Smartypants, Title: keys})
		got := ToHTML([]byte("# "+keys+"\n"), parser.New(), r)
		if !bytes.Contains(got, []byte(">"+want+"</h1>")) {
			t.Errorf("flags %v: heading inherited quote state\n%s", flags, got)
		}
		if flags&html.TOC != 0 && !bytes.Contains(got, []byte(">"+want+"</a>")) {
			t.Errorf("flags %v: TOC inherited title quote state\n%s", flags, got)
		}
	}
}

func TestHeadingIDsDoNotCarryAcrossDocuments(t *testing.T) {
	ext := parser.CommonExtensions | parser.AutoHeadingIDs
	r := html.NewRenderer(html.RendererOptions{})
	for i := 0; i < 2; i++ {
		p := parser.NewWithExtensions(ext)
		got := ToHTML([]byte("# Intro\n"), p, r)
		if !bytes.Contains(got, []byte(`id="intro"`)) || bytes.Contains(got, []byte(`intro-1`)) {
			t.Fatalf("render %d: %s", i, got)
		}
	}
	got := ToHTML([]byte("# Intro\n\n# Intro\n"), parser.NewWithExtensions(ext), r)
	if !bytes.Contains(got, []byte(`id="intro"`)) || !bytes.Contains(got, []byte(`id="intro-1"`)) {
		t.Fatalf("duplicates in one document: %s", got)
	}
}

// A renderer that already rendered a document gives the same output for the
// next one as a new renderer.
func TestRendererStateDoesNotCarryAcrossDocuments(t *testing.T) {
	render := func(r *html.Renderer, input string) string {
		p := parser.NewWithExtensions(parser.CommonExtensions | parser.Mmark)
		return string(ToHTML([]byte(input), p, r))
	}
	for _, tc := range []struct{ name, first, second string }{
		{"matter", "{mainmatter}\n\none\n", "two\n"},
		{"matter twice", "{mainmatter}\n\none\n", "{mainmatter}\n\ntwo\n"},
		{"double quotes", "\"one\n", "edit (\".profile\") first\n"},
		{"single quotes", "'one\n", "edit ('.profile') first\n"},
		{"newline at the start", "one\n", "# two\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts := html.RendererOptions{Flags: html.CommonFlags}
			want := render(html.NewRenderer(opts), tc.second)
			r := html.NewRenderer(opts)
			render(r, tc.first)
			if got := render(r, tc.second); got != want {
				t.Errorf("after %q:\n got: %q\nwant: %q", tc.first, got, want)
			}
		})
	}
}

// Nodes rendered one by one with the same renderer still follow each other.
func TestRenderNodesOneByOne(t *testing.T) {
	doc := parser.New().Parse([]byte("\"*a*\"\n"))
	r := html.NewRenderer(html.RendererOptions{Flags: html.CommonFlags})
	var got []byte
	for _, node := range doc.GetChildren()[0].GetChildren() {
		got = append(got, Render(node, r)...)
	}
	if want := "&ldquo;<em>a</em>&rdquo;"; string(got) != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// Heading text with combining marks (Mn/Mc): Devanagari matras and virama,
// Thai vowel signs, Arabic shadda and fatha, decomposed Latin.
func TestAutoHeadingIDKeepsCombiningMarks(t *testing.T) {
	tests := []struct{ heading, id string }{
		{"\u0939\u093f\u0928\u094d\u0926\u0940 \u092d\u093e\u0937\u093e", "\u0939\u093f\u0928\u094d\u0926\u0940-\u092d\u093e\u0937\u093e"},
		{"\u0e2a\u0e27\u0e31\u0e2a\u0e14\u0e35 \u0e04\u0e23\u0e31\u0e1a", "\u0e2a\u0e27\u0e31\u0e2a\u0e14\u0e35-\u0e04\u0e23\u0e31\u0e1a"},
		{"\u0627\u0644\u0633\u0651\u064e\u0644\u0627\u0645 \u0639\u0644\u064a\u0643\u0645", "\u0627\u0644\u0633\u0651\u064e\u0644\u0627\u0645-\u0639\u0644\u064a\u0643\u0645"},
		{"cafe\u0301 au lait", "cafe\u0301-au-lait"},
	}
	ext := parser.CommonExtensions | parser.AutoHeadingIDs
	for _, tt := range tests {
		got := string(ToHTML([]byte("# "+tt.heading+"\n"), parser.NewWithExtensions(ext), nil))
		want := `<h1 id="` + tt.id + `">` + tt.heading + "</h1>\n"
		if got != want {
			t.Errorf("heading %q:\n got: %q\nwant: %q", tt.heading, got, want)
		}
	}
}

func TestRendererIDTagIsNotGlobal(t *testing.T) {
	prev := html.IDTag
	html.IDTag = "name"
	t.Cleanup(func() { html.IDTag = prev })

	ext := parser.CommonExtensions | parser.Attributes
	got := ToHTML([]byte("{#foo}\npara\n"), parser.NewWithExtensions(ext), nil)
	if !bytes.Contains(got, []byte(`id="foo"`)) || bytes.Contains(got, []byte(`name="foo"`)) {
		t.Fatalf("package IDTag affected rendering: %s", got)
	}
	r := html.NewRenderer(html.RendererOptions{IDTag: "name"})
	got = ToHTML([]byte("{#foo}\npara\n"), parser.NewWithExtensions(ext), r)
	if !bytes.Contains(got, []byte(`name="foo"`)) {
		t.Fatalf("RendererOptions.IDTag: %s", got)
	}
}

// mmark's xml2rfc renderer sets IDTag to "anchor" and calls BlockAttrs (#389).
func TestBlockAttrsIDTag(t *testing.T) {
	doc := parser.NewWithExtensions(parser.CommonExtensions | parser.Attributes).
		Parse([]byte("{#foo .c}\npara\n"))
	para := doc.GetChildren()[0]

	if got := html.BlockAttrs(para); !reflect.DeepEqual(got, []string{`id="foo"`, `class="c"`}) {
		t.Fatalf("BlockAttrs: %q", got)
	}
	if got := html.BlockAttrsWithIDTag(para, "anchor"); !reflect.DeepEqual(got, []string{`anchor="foo"`, `class="c"`}) {
		t.Fatalf("BlockAttrsWithIDTag: %q", got)
	}

	prev := html.IDTag
	html.IDTag = "anchor"
	t.Cleanup(func() { html.IDTag = prev })
	if got := html.BlockAttrs(para); !reflect.DeepEqual(got, []string{`anchor="foo"`, `class="c"`}) {
		t.Fatalf("BlockAttrs with IDTag set: %q", got)
	}
}

func TestGeneratorIsAFinishedTag(t *testing.T) {
	for _, tc := range []struct {
		flags html.Flags
		want  string
	}{
		{html.CompletePage, "  <meta name=\"GENERATOR\" content=\"github.com/gomarkdown/markdown markdown processor for Go\">\n"},
		{html.CompletePage | html.UseXHTML, "  <meta name=\"GENERATOR\" content=\"github.com/gomarkdown/markdown markdown processor for Go\" />\n"},
	} {
		got := Render(&ast.Document{}, html.NewRenderer(html.RendererOptions{Flags: tc.flags}))
		if !bytes.Contains(got, []byte(tc.want)) {
			t.Errorf("flags %d missing %q\n%s", tc.flags, tc.want, got)
		}
	}
	custom := `  <meta name="generator" content="x">`
	got := Render(&ast.Document{}, html.NewRenderer(html.RendererOptions{Flags: html.CompletePage, Generator: custom}))
	if !bytes.Contains(got, []byte(custom+"\n")) || bytes.Contains(got, []byte(custom+`"`)) {
		t.Errorf("custom generator was rewritten\n%s", got)
	}
}

func TestImageCloseFollowsUseXHTML(t *testing.T) {
	input := []byte("![a](/b.png)\n")
	htmlOut := string(ToHTML(input, parser.New(), html.NewRenderer(html.RendererOptions{})))
	xhtml := string(ToHTML(input, parser.New(), html.NewRenderer(html.RendererOptions{Flags: html.UseXHTML})))
	if htmlOut != "<p><img src=\"/b.png\" alt=\"a\"></p>\n" {
		t.Errorf("html: %q", htmlOut)
	}
	if xhtml != "<p><img src=\"/b.png\" alt=\"a\" /></p>\n" {
		t.Errorf("xhtml: %q", xhtml)
	}
}

func TestUseXHTMLKeepsHorizontalRuleAttributes(t *testing.T) {
	input := "---\n{: .rule}\n"
	p := parser.NewWithExtensions(parser.CommonExtensions | parser.Attributes)
	r := html.NewRenderer(html.RendererOptions{Flags: html.UseXHTML})
	got := string(ToHTML([]byte(input), p, r))
	if want := `<hr class="rule" />`; !bytes.Contains([]byte(got), []byte(want)) {
		t.Errorf("got %q, want it to contain %q", got, want)
	}
}

func TestCommonMarkImageAltHardBreakIsNotATag(t *testing.T) {
	p := parser.NewCommonMark()
	got := string(ToHTML([]byte("![foo\\\nbar](/url)\n"), p, nil))
	if bytes.Contains([]byte(got), []byte("<br")) {
		t.Errorf("alt text contains a break tag\n%s", got)
	}
	if !bytes.Contains([]byte(got), []byte("foo\nbar")) && !bytes.Contains([]byte(got), []byte("foo bar")) {
		t.Errorf("got %s", got)
	}
}

func TestSmartFractionInAltTextAndTitleIsNotMarkup(t *testing.T) {
	// Alt text is an attribute value and a title cannot hold markup, so a
	// smart fraction there must not write <sup> and <sub> tags. In body
	// text it still does.
	r := html.NewRenderer(html.RendererOptions{Flags: html.CommonFlags})
	got := string(ToHTML([]byte("![1/2 cup](/i) and 1/2 cup\n"), parser.New(), r))
	want := `<p><img src="/i" alt="1&frasl;2 cup"> and <sup>1</sup>&frasl;<sub>2</sub> cup</p>` + "\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}

	r = html.NewRenderer(html.RendererOptions{
		Flags: html.CompletePage | html.CommonFlags,
		Title: "1/2 cup",
	})
	got = string(Render(&ast.Document{}, r))
	if !bytes.Contains([]byte(got), []byte("<title>1&frasl;2 cup</title>")) {
		t.Errorf("title contains fraction markup\n%s", got)
	}
}

func TestSafelinkAllowsRelativeLinks(t *testing.T) {
	for _, input := range []string{"[x](#a)", "[x](foo.md)", "[x](/?q=1)", "[x](./a)"} {
		got := string(ToHTML([]byte(input+"\n"), parser.New(), html.NewRenderer(html.RendererOptions{Flags: html.Safelink})))
		if bytes.Contains([]byte(got), []byte("<tt>")) {
			t.Errorf("%s was treated as unsafe\n%s", input, got)
		}
	}
	got := string(ToHTML([]byte("[x](javascript:alert(1))\n"), parser.New(), html.NewRenderer(html.RendererOptions{Flags: html.Safelink})))
	if !bytes.Contains([]byte(got), []byte("<tt>")) {
		t.Errorf("javascript link was kept\n%s", got)
	}
}

func TestIndexAndCalloutIDsAreEscaped(t *testing.T) {
	doc := &ast.Document{}
	ast.AppendChild(doc, &ast.Index{ID: `a" onload="x`})
	ast.AppendChild(doc, &ast.Callout{ID: []byte(`1"><script>`)})
	got := Render(doc, html.NewRenderer(html.RendererOptions{}))
	if bytes.Contains(got, []byte(`onload="x`)) || bytes.Contains(got, []byte("<script>")) {
		t.Errorf("id was not escaped\n%s", got)
	}
	if !bytes.Contains(got, []byte(`id="a&quot; onload=&quot;x"`)) || !bytes.Contains(got, []byte(`1&quot;&gt;&lt;script&gt;`)) {
		t.Errorf("got %s", got)
	}
}
