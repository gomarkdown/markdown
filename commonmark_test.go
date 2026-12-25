package markdown

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/gomarkdown/markdown/ast"
	"github.com/gomarkdown/markdown/html"
	"github.com/gomarkdown/markdown/parser"
)

type commonMarkExample struct {
	Markdown string
	HTML     string
	Example  int
	Section  string
}

func commonMarkExamples(t testing.TB) []commonMarkExample {
	t.Helper()
	data, err := os.ReadFile("testdata/commonmark-0.31.2.json")
	if err != nil {
		t.Fatal(err)
	}
	var examples []commonMarkExample
	if err := json.Unmarshal(data, &examples); err != nil {
		t.Fatal(err)
	}
	if len(examples) != 652 {
		t.Fatalf("expected the complete 652-example suite, got %d", len(examples))
	}
	return examples
}

func TestCommonMark(t *testing.T) {
	examples := commonMarkExamples(t)
	for _, extensions := range []parser.Extensions{parser.NoExtensions, parser.CommonExtensions} {
		t.Run(fmt.Sprintf("extensions_%d", extensions), func(t *testing.T) {
			for _, example := range examples {
				t.Run(fmt.Sprintf("%s/%03d", example.Section, example.Example), func(t *testing.T) {
					p := parser.NewWithExtensions(extensions)
					p.Opts.Flags = parser.CommonMark
					r := html.NewRenderer(html.RendererOptions{Flags: html.UseXHTML})
					got := string(ToHTML([]byte(example.Markdown), p, r))
					if got != example.HTML {
						t.Errorf("markdown: %q\nwant: %q\n got: %q", example.Markdown, example.HTML, got)
					}
					p = parser.NewWithExtensions(extensions)
					p.Opts.Flags = parser.CommonMark
					if got := string(ToHTML([]byte(example.Markdown), p, nil)); got != example.HTML {
						t.Errorf("default renderer, markdown: %q\nwant: %q\n got: %q", example.Markdown, example.HTML, got)
					}
				})
			}
		})
	}
}

func TestNewCommonMark(t *testing.T) {
	p := parser.NewCommonMark()
	if p.Opts.Flags&parser.CommonMark == 0 {
		t.Fatal("NewCommonMark didn't set the CommonMark flag")
	}
	for _, example := range commonMarkExamples(t) {
		got := string(ToHTML([]byte(example.Markdown), parser.NewCommonMark(), nil))
		if got != example.HTML {
			t.Errorf("example %d, markdown: %q\nwant: %q\n got: %q", example.Example, example.Markdown, example.HTML, got)
		}
	}
}

func TestCommonMarkEmptyTitles(t *testing.T) {
	for _, input := range []string{"[link](/url \"\")", "[link][ref]\n\n[ref]: /url \"\""} {
		p := parser.New()
		p.Opts.Flags = parser.CommonMark
		want := "<p><a href=\"/url\" title=\"\">link</a></p>\n"
		if got := string(ToHTML([]byte(input), p, nil)); got != want {
			t.Errorf("input %q: want %q, got %q", input, want, got)
		}
	}
}

// The legacy parser gives reference images an empty title. Like links, they
// only get title="" in CommonMark, where an empty title can be written.
func TestLegacyReferenceImageHasNoEmptyTitle(t *testing.T) {
	input := "![i][r]\n\n[r]: /u\n"
	want := "<p><img src=\"/u\" alt=\"i\"></p>\n"
	if got := string(ToHTML([]byte(input), parser.New(), nil)); got != want {
		t.Errorf("want %q, got %q", want, got)
	}
}

func TestCommonMarkUnicodeReferences(t *testing.T) {
	for _, pair := range [][2]string{{"ß", "SS"}, {"ẞ", "ss"}, {"ς", "Σ"}, {"ſ", "S"}, {"ﬃ", "FFI"}, {"İ", "i\u0307"}, {"ǰ", "j\u030c"}} {
		p := parser.New()
		p.Opts.Flags = parser.CommonMark
		input := "[" + pair[0] + "]\n\n[" + pair[1] + "]: /url"
		want := "<p><a href=\"/url\">" + pair[0] + "</a></p>\n"
		if got := string(ToHTML([]byte(input), p, nil)); got != want {
			t.Errorf("input %q: want %q, got %q", input, want, got)
		}
	}
	for _, label := range []string{"ı", "i", "a\u00a0b"} {
		p := parser.New()
		p.Opts.Flags = parser.CommonMark
		definition := "I"
		if label == "i" {
			definition = "İ"
		}
		if label == "a\u00a0b" {
			definition = "a b"
		}
		input := "[" + label + "]\n\n[" + definition + "]: /url"
		want := "<p>[" + label + "]</p>\n"
		if got := string(ToHTML([]byte(input), p, nil)); got != want {
			t.Errorf("distinct labels matched: input %q, got %q", input, got)
		}
	}
}

func TestCommonMarkEdgeCases(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"\v", "<p>\v</p>\n"},
		{"&notit; &semi;", "<p>&amp;notit; ;</p>\n"},
		{"[outer <https://example.com>](/url)", "<p>[outer <a href=\"https://example.com\">https://example.com</a>](/url)</p>\n"},
		{"[ref]\n\n[ref]: /url\n\n\"title\"", "<p><a href=\"/url\">ref</a></p>\n<p>&quot;title&quot;</p>\n"},
	} {
		p := parser.New()
		p.Opts.Flags = parser.CommonMark
		if got := string(ToHTML([]byte(tc.input), p, nil)); got != tc.want {
			t.Errorf("input %q: want %q, got %q", tc.input, tc.want, got)
		}
	}
}

// Link reference definitions are part of a paragraph, so the line after them
// is paragraph continuation text: only blocks that can interrupt a paragraph
// may start there.
func TestCommonMarkReferenceDefinitionContinuation(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"[x]: /u\n    code", "<p>code</p>\n"},
		{"[x]: /u \"t\"\n    code", "<p>code</p>\n"},
		{"[x]: /u\n[y]: /v\n    code\n\n[x] [y]", "<p>code</p>\n<p><a href=\"/u\">x</a> <a href=\"/v\">y</a></p>\n"},
		{"[x]: /u\n2) a", "<p>2) a</p>\n"},
		{"[x]: /u\n- ", "<p>-</p>\n"},
		{"[x]: /u\n<a>", "<p><a></p>\n"},
		{"> [x]: /u\n    code", "<blockquote>\n<p>code</p>\n</blockquote>\n"},
		// Continuation lines lose their indentation, so this is a definition.
		{"[x]: /u\n    [y]: /v\n\n[y]", "<p><a href=\"/v\">y</a></p>\n"},
		// Blocks that can interrupt a paragraph still do.
		{"[x]: /u\n- a", "<ul>\n<li>a</li>\n</ul>\n"},
		{"[x]: /u\n# h", "<h1>h</h1>\n"},
		{"[x]: /u\n---", "<hr />\n"},
		{"[x]: /u\n\n    code", "<pre><code>code\n</code></pre>\n"},
	} {
		if got := string(ToHTML([]byte(tc.input), parser.NewCommonMark(), nil)); got != tc.want {
			t.Errorf("input %q: want %q, got %q", tc.input, tc.want, got)
		}
	}
}

// A blank line between an indented code block and the next block in a list
// item makes the list loose.
func TestCommonMarkLooseListAfterIndentedCode(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"-     code\n\n  para\n", "<ul>\n<li>\n<pre><code>code\n</code></pre>\n<p>para</p>\n</li>\n</ul>\n"},
		{"- a\n-     code\n\n  para\n", "<ul>\n<li>\n<p>a</p>\n</li>\n<li>\n<pre><code>code\n</code></pre>\n<p>para</p>\n</li>\n</ul>\n"},
		{"1.     code\n\n\n   para\n", "<ol>\n<li>\n<pre><code>code\n</code></pre>\n<p>para</p>\n</li>\n</ol>\n"},
		// Without a blank line the list stays tight.
		{"-     code\n- b\n", "<ul>\n<li>\n<pre><code>code\n</code></pre>\n</li>\n<li>b</li>\n</ul>\n"},
		// Blank lines inside the code block still don't make the list loose.
		{"-     a\n\n      b\n", "<ul>\n<li>\n<pre><code>a\n\nb\n</code></pre>\n</li>\n</ul>\n"},
	} {
		if got := string(ToHTML([]byte(tc.input), parser.NewCommonMark(), nil)); got != tc.want {
			t.Errorf("input %q: want %q, got %q", tc.input, tc.want, got)
		}
	}
}

// A list item can begin with at most one blank line, but once it has content
// it continues after blank lines like an item that starts on the marker line.
func TestCommonMarkListItemStartingWithBlankLine(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"-\n  foo\n\n  bar\n", "<ul>\n<li>\n<p>foo</p>\n<p>bar</p>\n</li>\n</ul>\n"},
		{"-\n  foo\n\n      bar\n", "<ul>\n<li>\n<p>foo</p>\n<pre><code>bar\n</code></pre>\n</li>\n</ul>\n"},
		{"1.\n   - a\n\n     b\n", "<ol>\n<li>\n<ul>\n<li>\n<p>a</p>\n<p>b</p>\n</li>\n</ul>\n</li>\n</ol>\n"},
		// An item that is still empty ends at the blank line (spec example 280).
		{"-\n\n  foo\n", "<ul>\n<li></li>\n</ul>\n<p>foo</p>\n"},
	} {
		if got := string(ToHTML([]byte(tc.input), parser.NewCommonMark(), nil)); got != tc.want {
			t.Errorf("input %q: want %q, got %q", tc.input, tc.want, got)
		}
	}
}

// A lazy continuation line indented by 4 spaces is paragraph text, also in a
// list item that is indented by less than that.
func TestCommonMarkIndentedLazyLineInListItem(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"> - foo\n    # bar\n", "<blockquote>\n<ul>\n<li>foo\n# bar</li>\n</ul>\n</blockquote>\n"},
		{"> - foo\n\t# bar\n", "<blockquote>\n<ul>\n<li>foo\n# bar</li>\n</ul>\n</blockquote>\n"},
		{"> 1. foo\n    ***\n", "<blockquote>\n<ol>\n<li>foo\n***</li>\n</ol>\n</blockquote>\n"},
		{"> - foo\n    - bar\n", "<blockquote>\n<ul>\n<li>foo\n- bar</li>\n</ul>\n</blockquote>\n"},
		{"> - foo\n    ```\n", "<blockquote>\n<ul>\n<li>foo\n```</li>\n</ul>\n</blockquote>\n"},
		{"> - > foo\n    > bar\n", "<blockquote>\n<ul>\n<li>\n<blockquote>\n<p>foo\n&gt; bar</p>\n</blockquote>\n</li>\n</ul>\n</blockquote>\n"},
		{"> - - foo\n    # bar\n", "<blockquote>\n<ul>\n<li>\n<ul>\n<li>foo\n# bar</li>\n</ul>\n</li>\n</ul>\n</blockquote>\n"},
		// a lazy line does not change container state, so another lazy line still continues the paragraph
		{"> - - foo\n    # bar\nlazy2\n", "<blockquote>\n<ul>\n<li>\n<ul>\n<li>foo\n# bar\nlazy2</li>\n</ul>\n</li>\n</ul>\n</blockquote>\n"},
		{"> - - foo\n    ```\nlazy2\n", "<blockquote>\n<ul>\n<li>\n<ul>\n<li>foo\n```\nlazy2</li>\n</ul>\n</li>\n</ul>\n</blockquote>\n"},
		// with the quote marker, the line isn't lazy and starts a block
		{"> - foo\n>   # bar\n", "<blockquote>\n<ul>\n<li>foo\n<h1>bar</h1>\n</li>\n</ul>\n</blockquote>\n"},
	} {
		if got := string(ToHTML([]byte(tc.input), parser.NewCommonMark(), nil)); got != tc.want {
			t.Errorf("input %q:\nwant %q\n got %q", tc.input, tc.want, got)
		}
	}
}

// A lazy continuation line can follow paragraph text of a nested list item
// whose content is indented 4 or more columns into the outer item.
func TestCommonMarkLazyLineInNestedListItem(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"- 1.  a\n\n       b\nc\n", "<ul>\n<li>\n<ol>\n<li>\n<p>a</p>\n<p>b\nc</p>\n</li>\n</ol>\n</li>\n</ul>\n"},
		{"> 1.  one\n>\n>     two\nlazy\n", "<blockquote>\n<ol>\n<li>\n<p>one</p>\n<p>two\nlazy</p>\n</li>\n</ol>\n</blockquote>\n"},
		{"-  10.  foo\n\n        bar\n baz\n", "<ul>\n<li>\n<ol start=\"10\">\n<li>\n<p>foo</p>\n<p>bar\nbaz</p>\n</li>\n</ol>\n</li>\n</ul>\n"},
		{"- 1.  a\n\n           code\n", "<ul>\n<li>\n<ol>\n<li>\n<p>a</p>\n<pre><code> code\n</code></pre>\n</li>\n</ol>\n</li>\n</ul>\n"},
		// an item that began empty ends at a blank line, so b is code in the outer item
		{"- 1.\n\n       b\nc\n", "<ul>\n<li>\n<ol>\n<li></li>\n</ol>\n<pre><code> b\n</code></pre>\n</li>\n</ul>\n<p>c</p>\n"},
		{"> 1.\n>\n>      b\nc\n", "<blockquote>\n<ol>\n<li></li>\n</ol>\n<pre><code> b\n</code></pre>\n</blockquote>\n<p>c</p>\n"},
		// "10. b" can't interrupt a paragraph, so it opens no item
		{"- a\n  10. b\n\n        c\nd\n", "<ul>\n<li>\n<p>a\n10. b</p>\n<pre><code>  c\n</code></pre>\n</li>\n</ul>\n<p>d</p>\n"},
		// a marker inside fenced code opens no item
		{"- ```\n  1.  x\n  ```\n\n       b\nc\n", "<ul>\n<li>\n<pre><code>1.  x\n</code></pre>\n<pre><code> b\n</code></pre>\n</li>\n</ul>\n<p>c</p>\n"},
		// an HTML block that a blank line ends leaves the paragraph after it open
		{"- <div>\n\n  a\nb\n", "<ul>\n<li>\n<div>\n<p>a\nb</p>\n</li>\n</ul>\n"},
		// items inside a nested block quote are read at their own indentation too
		{"> > 1.  one\n> >\n> >     two\nlazy\n", "<blockquote>\n<blockquote>\n<ol>\n<li>\n<p>one</p>\n<p>two\nlazy</p>\n</li>\n</ol>\n</blockquote>\n</blockquote>\n"},
		{"- > 1.  one\n  >\n  >     two\n  lazy\n", "<ul>\n<li>\n<blockquote>\n<ol>\n<li>\n<p>one</p>\n<p>two\nlazy</p>\n</li>\n</ol>\n</blockquote>\n</li>\n</ul>\n"},
		{"> - > 1.  one\n>   >\n>   >     two\nlazy\n", "<blockquote>\n<ul>\n<li>\n<blockquote>\n<ol>\n<li>\n<p>one</p>\n<p>two\nlazy</p>\n</li>\n</ol>\n</blockquote>\n</li>\n</ul>\n</blockquote>\n"},
		// a lazy line that has the quote markers keeps the item in the quotes open
		{"> > 1.  one\n> >\n> >     two\n> >   lazy\n> >\n> >     three\nlazy2\n", "<blockquote>\n<blockquote>\n<ol>\n<li>\n<p>one</p>\n<p>two\nlazy</p>\n<p>three\nlazy2</p>\n</li>\n</ol>\n</blockquote>\n</blockquote>\n"},
		{">   > 1.  > - b\n> >      <div>\n  >         f\n", "<blockquote>\n<blockquote>\n<ol>\n<li>\n<blockquote>\n<ul>\n<li>b</li>\n</ul>\n</blockquote>\n <div>\n</li>\n</ol>\n</blockquote>\n<pre><code>    f\n</code></pre>\n</blockquote>\n"},
		// a blank line without the marker ends the quote and the item in it
		{"> 1.  a\n\n>     b\nc\n", "<blockquote>\n<ol>\n<li>a</li>\n</ol>\n</blockquote>\n<blockquote>\n<pre><code>b\n</code></pre>\n</blockquote>\n<p>c</p>\n"},
	} {
		if got := string(ToHTML([]byte(tc.input), parser.NewCommonMark(), nil)); got != tc.want {
			t.Errorf("input %q: want %q, got %q", tc.input, tc.want, got)
		}
	}
}

// A tab after a nested list or quote marker advances to the next tab stop of
// the line, not of the container's content.
func TestCommonMarkTabsInNestedContainers(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		// the first tab is at column 3, so it is one column wide
		{"- -\t\tfoo\n", "<ul>\n<li>\n<ul>\n<li>\n<pre><code>foo\n</code></pre>\n</li>\n</ul>\n</li>\n</ul>\n"},
		// the - is at column 3, so the first tab is four columns wide
		{">> -\t\tfoo\n", "<blockquote>\n<blockquote>\n<ul>\n<li>\n<pre><code>   foo\n</code></pre>\n</li>\n</ul>\n</blockquote>\n</blockquote>\n"},
		{"1. >\t\tfoo\n", "<ol>\n<li>\n<blockquote>\n<pre><code>   foo\n</code></pre>\n</blockquote>\n</li>\n</ol>\n"},
		{"* > \tfoo\tbaz\t\tbim\n", "<ul>\n<li>\n<blockquote>\n<pre><code>foo\tbaz\t\tbim\n</code></pre>\n</blockquote>\n</li>\n</ul>\n"},
		// tabs in the text stay
		{"- -\tfoo\tbar\n", "<ul>\n<li>\n<ul>\n<li>foo\tbar</li>\n</ul>\n</li>\n</ul>\n"},
		{"- 1.\t\tfoo\n", "<ul>\n<li>\n<ol>\n<li>\n<pre><code>   foo\n</code></pre>\n</li>\n</ol>\n</li>\n</ul>\n"},
		// tabs in fenced code, HTML blocks and indented code stay
		{"- ```\n  -\tfoo\n  > \tfoo\n  ```\n", "<ul>\n<li>\n<pre><code>-\tfoo\n&gt; \tfoo\n</code></pre>\n</li>\n</ul>\n"},
		{"> ```\n> -\tfoo\n> >\tfoo\n> ```\n", "<blockquote>\n<pre><code>-\tfoo\n&gt;\tfoo\n</code></pre>\n</blockquote>\n"},
		{"- <div>\n  > \tfoo\n  </div>\n", "<ul>\n<li>\n<div>\n> \tfoo\n</div>\n</li>\n</ul>\n"},
		{"-     >\tx\n", "<ul>\n<li>\n<pre><code>&gt;\tx\n</code></pre>\n</li>\n</ul>\n"},
		{"-       - \tfoo\n", "<ul>\n<li>\n<pre><code>  - \tfoo\n</code></pre>\n</li>\n</ul>\n"},
		{"- foo\n\n      >\tbar\n", "<ul>\n<li>\n<p>foo</p>\n<pre><code>&gt;\tbar\n</code></pre>\n</li>\n</ul>\n"},
		// a list item that can't interrupt a paragraph is text
		{"- a\n  10.\tb\n", "<ul>\n<li>a\n10.\tb</li>\n</ul>\n"},
		// the whole tabs after the indentation of code stay
		{"-\t\t\tfoo\n", "<ul>\n<li>\n<pre><code>  \tfoo\n</code></pre>\n</li>\n</ul>\n"},
		{"- -\t\t\tfoo\n", "<ul>\n<li>\n<ul>\n<li>\n<pre><code>\tfoo\n</code></pre>\n</li>\n</ul>\n</li>\n</ul>\n"},
		{"> -\t\t\tfoo\n", "<blockquote>\n<ul>\n<li>\n<pre><code>\tfoo\n</code></pre>\n</li>\n</ul>\n</blockquote>\n"},
		// in fenced code, only the columns the line loses become spaces
		{"- ```\n  \t\tfoo\n  ```\n", "<ul>\n<li>\n<pre><code>\t\tfoo\n</code></pre>\n</li>\n</ul>\n"},
		{"-\n   ```\n  \t>>  \t\n", "<ul>\n<li>\n<pre><code> &gt;&gt;  \t\n</code></pre>\n</li>\n</ul>\n"},
		{"- *   ```\n  \t  \n a\t\n", "<ul>\n<li>\n<ul>\n<li>\n<pre><code>\n</code></pre>\n</li>\n</ul>\n</li>\n</ul>\n<p>a</p>\n"},
		// and in an HTML block
		{"-  - <div>- \n\t\t10.- \n", "<ul>\n<li>\n<ul>\n<li>\n<div>- \n   10.- \n</li>\n</ul>\n</li>\n</ul>\n"},
		// a line indented to an open nested item is indented from its content
		{"* 10.\n\t  \t  -10.\n", "<ul>\n<li>\n<ol start=\"10\">\n<li>\n<pre><code>-10.\n</code></pre>\n</li>\n</ol>\n</li>\n</ul>\n"},
		// a line that closes the fenced code or HTML block's container
		{"-\n\t1.   > ```\t<div>\n\t\t- 1. \n", "<ul>\n<li>\n<ol>\n<li>\n<blockquote>\n<pre><code class=\"language-&lt;div&gt;\"></code></pre>\n</blockquote>\n</li>\n</ol>\n<pre><code>  - 1. \n</code></pre>\n</li>\n</ul>\n"},
		{"* 1. <div>a\n  \t```\n", "<ul>\n<li>\n<ol>\n<li>\n<div>a\n</li>\n</ol>\n<pre><code></code></pre>\n</li>\n</ul>\n"},
		// a nested marker can move content off a tab stop again
		{"1.  > \t1. * a\nb\n", "<ol>\n<li>\n<blockquote>\n<ol>\n<li>\n<ul>\n<li>a\nb</li>\n</ul>\n</li>\n</ol>\n</blockquote>\n</li>\n</ol>\n"},
	} {
		if got := string(ToHTML([]byte(tc.input), parser.NewCommonMark(), nil)); got != tc.want {
			t.Errorf("input %q: want %q, got %q", tc.input, tc.want, got)
		}
	}
}

// Cases from the regression suites of cmark, commonmark.js, markdown-it and
// pulldown-cmark that the spec examples don't cover.
func TestCommonMarkOtherImplementationsRegressions(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		// a byte order mark isn't content
		{"\ufeff# Hi\n", "<h1>Hi</h1>\n"},
		// language- isn't added twice
		{"```language-r\nx <- 1\n```\n\n```r\nx <- 1\n```\n", "<pre><code class=\"language-r\">x &lt;- 1\n</code></pre>\n<pre><code class=\"language-r\">x &lt;- 1\n</code></pre>\n"},
		// the language is the first word of the info string after references
		// are decoded
		{"```&#x9;js\n```\n```&#x20;js\n```\n```&#x20;\n```\n", "<pre><code class=\"language-js\"></code></pre>\n<pre><code class=\"language-js\"></code></pre>\n<pre><code></code></pre>\n"},
		// character references are decoded in autolinks
		{"<http://&gt;>\n", "<p><a href=\"http://%3E\">http://&gt;</a></p>\n"},
		// a blank line of fenced code in a list item keeps its spaces
		{"- ```\n    \n  ```\n", "<ul>\n<li>\n<pre><code>  \n</code></pre>\n</li>\n</ul>\n"},
		// a blank line in fenced code or an HTML block that the next item
		// closes doesn't make the list loose
		{"- ```\n  code\n\n- b\n", "<ul>\n<li>\n<pre><code>code\n\n</code></pre>\n</li>\n<li>b</li>\n</ul>\n"},
		{"- <pre>html\n\n- </pre>\n- b\n", "<ul>\n<li>\n<pre>html\n\n</li>\n<li>\n</pre>\n</li>\n<li>b</li>\n</ul>\n"},
		// an HTML block opened by <script>, <pre>, <style> or <textarea> ends
		// at the end tag of any of them
		{"<script>\nx\n</TEXTAREA>\n*y*\n", "<script>\nx\n</TEXTAREA>\n<p><em>y</em></p>\n"},
		{"<style>a</script>\n*b*\n", "<style>a</script>\n<p><em>b</em></p>\n"},
		{"<textarea\n</pRe>\n+\n", "<textarea\n</pRe>\n<ul>\n<li></li>\n</ul>\n"},
	} {
		if got := string(ToHTML([]byte(tc.input), parser.NewCommonMark(), nil)); got != tc.want {
			t.Errorf("input %q:\nwant %q\n got %q", tc.input, tc.want, got)
		}
	}
}

// The rule of three compares the lengths of the whole delimiter runs, not what
// is left of them after some of their delimiters closed earlier emphasis.
func TestCommonMarkRuleOfThreeUsesRunLength(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"*a***b*", "<p><em>a</em>*<em>b</em></p>\n"},
		{"foo.*.*bar**", "<p>foo.*.<em>bar</em>*</p>\n"},
		{"*(**foo*)*)*", "<p><em>(*<em>foo</em>)</em>)*</p>\n"},
		{"**foo*&**'", "<p><em><em>foo</em>&amp;</em>*'</p>\n"},
		{"****foo***o", "<p>*<em><strong>foo</strong></em>o</p>\n"},
	} {
		if got := string(ToHTML([]byte(tc.input), parser.NewCommonMark(), nil)); got != tc.want {
			t.Errorf("input %q: want %q, got %q", tc.input, tc.want, got)
		}
	}
}

// A line ending is a hard break when the two characters before it are
// spaces, even if a tab comes before those spaces.
func TestCommonMarkHardBreakAfterTab(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"a\t  \nb", "<p>a<br />\nb</p>\n"},
		{"a \t  \nb", "<p>a<br />\nb</p>\n"},
		{"*a*\t   \nb", "<p><em>a</em><br />\nb</p>\n"},
		{"a\t  \nb\n===", "<h1>a<br />\nb</h1>\n"},
		// a tab after the spaces, or a single space, isn't a hard break
		{"a  \t\nb", "<p>a\nb</p>\n"},
		{"a\t \nb", "<p>a\nb</p>\n"},
		{"a\t\t\nb", "<p>a\nb</p>\n"},
	} {
		if got := string(ToHTML([]byte(tc.input), parser.NewCommonMark(), nil)); got != tc.want {
			t.Errorf("input %q: want %q, got %q", tc.input, tc.want, got)
		}
	}
}

// A declaration starts with "<!" and an ASCII letter of either case.
func TestCommonMarkLowercaseDeclarations(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"<!doctype html>", "<!doctype html>\n"},
		{"<!foo bar>\n\nok", "<!foo bar>\n<p>ok</p>\n"},
		{"<!b\n\nok", "<!b\n\nok\n"},
		{"a <!b2/> c", "<p>a <!b2/> c</p>\n"},
		{"a <!doctype html> c", "<p>a <!doctype html> c</p>\n"},
		{"<!DOCTYPE html>", "<!DOCTYPE html>\n"},
		{"a <!DOCTYPE html> c", "<p>a <!DOCTYPE html> c</p>\n"},
		// "<!" must be followed by a letter.
		{"<!1 x>", "<p>&lt;!1 x&gt;</p>\n"},
		{"a <!-x> c", "<p>a &lt;!-x&gt; c</p>\n"},
	} {
		if got := string(ToHTML([]byte(tc.input), parser.NewCommonMark(), nil)); got != tc.want {
			t.Errorf("input %q: want %q, got %q", tc.input, tc.want, got)
		}
	}
}

func TestCommonMarkAdversarialInputs(t *testing.T) {
	for name, input := range map[string]string{
		"open brackets":                    strings.Repeat("[", 32768),
		"balanced brackets":                strings.Repeat("[", 16384) + strings.Repeat("]", 16384),
		"unclosed angles":                  "text " + strings.Repeat("<", 32768),
		"unclosed comments":                "text " + strings.Repeat("<!-- ", 8192),
		"unclosed processing instructions": "text " + strings.Repeat("<? ", 8192),
		"unclosed CDATA":                   "text " + strings.Repeat("<![CDATA[ ", 8192),
		"unclosed destinations":            strings.Repeat("[a](", 8192),
		"unclosed titles":                  strings.Repeat("[a](b \" ", 8192),
		"unmatched delimiters":             strings.Repeat("a_b*c ", 8192),
		"nested emphasis":                  strings.Repeat("*", 16384) + "a" + strings.Repeat("*", 16384),
		"backtick runs":                    strings.Repeat("`", 32768),
		"nested containers":                strings.Repeat("> ", 8192) + "a\n",
		"nested list markers":              strings.Repeat("- ", 16384) + "a\n",
		"nested mixed list markers":        strings.Repeat("- ", 16384) + "*\n",
		"nested quoted lists":              strings.Repeat("> - ", 8192) + "a\n",
		"nested quotes with spaces":        strings.Repeat(">  ", 16384) + "a\n",
		"nested quotes with tabs":          strings.Repeat(">\t", 16384) + "a\n",
		"nested lists in quotes":           strings.Repeat("- >  ", 8192) + "a\n",
	} {
		t.Run(name, func(t *testing.T) {
			p := parser.New()
			p.Opts.Flags = parser.CommonMark
			parseWithParserShortTimeout(t, input, p)
		})
	}
}

func FuzzCommonMark(f *testing.F) {
	for _, example := range commonMarkExamples(f) {
		f.Add([]byte(example.Markdown))
	}
	f.Add([]byte("a | b\n--|--\n1 | ~~2~~\n\nsee http://a.com/(x)."))
	f.Fuzz(func(t *testing.T, input []byte) {
		p := parser.New()
		p.Opts.Flags = parser.CommonMark
		fuzzCommonMark(t, input, p)
		fuzzCommonMark(t, input, parser.NewCommonMarkWithExtensions(parser.CommonMarkExtensions))
	})
}

func fuzzCommonMark(t *testing.T, input []byte, p *parser.Parser) {
	fuzzParsed(t, input, p, html.UseXHTML)
}

func TestCommonMarkASTIntegration(t *testing.T) {
	p := parser.New()
	p.Opts.Flags = parser.CommonMark
	doc := Parse([]byte("# heading\n\n[old][ref]\n\n[ref]: /original \"title\"\n"), p)
	var foundHeading, foundLink, foundDefinition bool
	ast.WalkFunc(doc, func(node ast.Node, entering bool) ast.WalkStatus {
		if !entering {
			return ast.GoToNext
		}
		for i, child := range node.GetChildren() {
			if child.GetParent() != node {
				t.Fatal("incorrect AST parent")
			}
			if i > 0 && ast.GetPrevNode(child) != node.GetChildren()[i-1] {
				t.Fatal("incorrect AST previous sibling")
			}
			if i+1 < len(node.GetChildren()) && ast.GetNextNode(child) != node.GetChildren()[i+1] {
				t.Fatal("incorrect AST next sibling")
			}
		}
		switch n := node.(type) {
		case *ast.Heading:
			foundHeading = true
		case *ast.Link:
			foundLink = true
			n.Destination = []byte("/changed")
		case *ast.ReferenceDefinition:
			foundDefinition = true
			if string(n.Label) != "ref" || string(n.Destination) != "/original" || string(n.Title) != "title" {
				t.Fatalf("incorrect reference definition: %+v", n)
			}
		}
		return ast.GoToNext
	})
	if !foundHeading || !foundLink || !foundDefinition {
		t.Fatal("missing standard AST nodes")
	}
	r := html.NewRenderer(html.RendererOptions{
		RenderNodeHook: func(w io.Writer, node ast.Node, entering bool) (ast.WalkStatus, bool) {
			if _, ok := node.(*ast.Heading); ok {
				if entering {
					io.WriteString(w, "<header>custom</header>\n")
				}
				return ast.SkipChildren, true
			}
			return ast.GoToNext, false
		},
	})
	want := "<header>custom</header>\n<p><a href=\"/changed\" title=\"title\">old</a></p>\n"
	if got := string(Render(doc, r)); got != want {
		t.Fatalf("want %q, got %q", want, got)
	}
}

func TestCommonMarkReferenceOverride(t *testing.T) {
	p := parser.New()
	p.Opts.Flags = parser.CommonMark
	p.ReferenceOverride = func(label string) (*parser.Reference, bool) {
		switch label {
		case "override":
			return &parser.Reference{Link: "/override", Title: "new title"}, true
		case "reject":
			return nil, true
		default:
			return nil, false
		}
	}
	input := "[override] [reject] [fallback]\n\n[override]: /old\n[reject]: /old\n[fallback]: /fallback\n"
	want := "<p><a href=\"/override\" title=\"new title\">override</a> [reject] <a href=\"/fallback\">fallback</a></p>\n"
	if got := string(ToHTML([]byte(input), p, nil)); got != want {
		t.Fatalf("want %q, got %q", want, got)
	}
}

func TestCommonMarkNewlinesAndNUL(t *testing.T) {
	for _, input := range []string{"a\x00b\nc", "a\x00b\rc", "a\x00b\r\nc"} {
		p := parser.New()
		p.Opts.Flags = parser.CommonMark
		want := "<p>a\ufffdb\nc</p>\n"
		if got := string(ToHTML([]byte(input), p, nil)); got != want {
			t.Errorf("input %q: want %q, got %q", input, want, got)
		}
	}
}

func TestCommonMarkReferenceParagraphBoundaries(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		// Next-line destination cannot swallow setext underlines or interrupting blocks.
		{"[a]:\n-\n", "<h2>[a]:</h2>\n"},
		{"[a]:\n=\n", "<h1>[a]:</h1>\n"},
		{"[a]:\n---\n", "<h2>[a]:</h2>\n"},
		{"[a]:\n - \n", "<h2>[a]:</h2>\n"},
		{"[a]:\n***\n", "<p>[a]:</p>\n<hr />\n"},
		{"[a]:\n```\n", "<p>[a]:</p>\n<pre><code></code></pre>\n"},
		{"[a]:\n> q\n", "<p>[a]:</p>\n<blockquote>\n<p>q</p>\n</blockquote>\n"},
		{"[a]:\n1. x\n", "<p>[a]:</p>\n<ol>\n<li>x</li>\n</ol>\n"},
		{"[a]:\n<div>\n", "<p>[a]:</p>\n<div>\n"},
		{"[a]:\n# h\n", "<p>[a]:</p>\n<h1>h</h1>\n"},
		{"[a]:\n-\n\n[a]\n", "<h2>[a]:</h2>\n<p>[a]</p>\n"},
		// Plain next line (with or without indentation) and non-interrupting lines are still destinations.
		{"[a]:\n/x\n\n[a]\n", "<p><a href=\"/x\">a</a></p>\n"},
		{"[a]:\n   /x\n\n[a]\n", "<p><a href=\"/x\">a</a></p>\n"},
		{"[a]:\n    /x\n\n[a]\n", "<p><a href=\"/x\">a</a></p>\n"},
		{"[a]:\n<span>\n\n[a]\n", "<p><a href=\"span\">a</a></p>\n"},
		// Lazy continuation lines cannot be setext underlines, so they remain paragraph text.
		{"> [a]:\n=\n\n[a]\n", "<blockquote>\n</blockquote>\n<p><a href=\"=\">a</a></p>\n"},
		// An empty list item is not lazy text: it closes the quote and starts a list.
		{"> [a]:\n-\n\n[a]\n", "<blockquote>\n<p>[a]:</p>\n</blockquote>\n<ul>\n<li></li>\n</ul>\n<p>[a]</p>\n"},
		// Multi-line labels cannot cross setext underlines or interrupting blocks.
		{"[\n-\n]: /url\n", "<h2>[</h2>\n<p>]: /url</p>\n"},
		{"[\n> q\n]: /url\n", "<p>[</p>\n<blockquote>\n<p>q\n]: /url</p>\n</blockquote>\n"},
		{"[\n***\n]: /url\n", "<p>[</p>\n<hr />\n<p>]: /url</p>\n"},
		{"[\n```\n]: /url\n", "<p>[</p>\n<pre><code>]: /url\n</code></pre>\n"},
		{"[\n# h\n]: /url\n", "<p>[</p>\n<h1>h</h1>\n<p>]: /url</p>\n"},
		// Multi-line titles cannot cross setext underlines or interrupting blocks.
		{"[a]: /url \"title\n> q\n\"\n\n[a]\n", "<p>[a]: /url &quot;title</p>\n<blockquote>\n<p>q\n&quot;</p>\n</blockquote>\n<p>[a]</p>\n"},
		{"[a]: /url \"title\n---\n\"\n\n[a]\n", "<h2>[a]: /url &quot;title</h2>\n<p>&quot;</p>\n<p>[a]</p>\n"},
		{"[a]: /url\n\"title\n> q\n\"\n\n[a]\n", "<p>&quot;title</p>\n<blockquote>\n<p>q\n&quot;</p>\n</blockquote>\n<p><a href=\"/url\">a</a></p>\n"},
		{"[a]: /url\n\"title\n-\n\"\n\n[a]\n", "<h2>&quot;title</h2>\n<p>&quot;</p>\n<p><a href=\"/url\">a</a></p>\n"},
		// Setext underlines immediately following complete definitions.
		{"[a]: /url\n---\n", "<hr />\n"},
		{"[a]: /url\n-\n", "<p>-</p>\n"},
		{"[a]: /url\n===\n---\n", "<h2>===</h2>\n"},
	} {
		if got := string(ToHTML([]byte(tc.input), parser.NewCommonMark(), nil)); got != tc.want {
			t.Errorf("input %q:\nwant: %q\n got: %q", tc.input, tc.want, got)
		}
	}

	// With Tables enabled, a table header interrupts before a next-line destination.
	p := parser.NewCommonMarkWithExtensions(parser.Tables)
	input := "[a]:\n|a|b|\n|---|---|\n|x|y|\n\n[a]\n"
	want := "<p>[a]:</p>\n\n<table>\n<thead>\n<tr>\n<th>a</th>\n<th>b</th>\n</tr>\n</thead>\n\n<tbody>\n<tr>\n<td>x</td>\n<td>y</td>\n</tr>\n</tbody>\n</table>\n<p>[a]</p>\n"
	if got := string(ToHTML([]byte(input), p, nil)); got != want {
		t.Errorf("tables input %q:\nwant: %q\n got: %q", input, want, got)
	}
}

// A line without the quote marker that starts a list item closes the quote:
// the item does not interrupt the paragraph, so the rule that an empty item or
// one numbered other than 1 cannot do so does not make the line lazy text.
func TestCommonMarkListItemAfterBlockQuote(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		// an item numbered other than 1 starts a list after the quote
		{"> foo\n2. bar\n", "<blockquote>\n<p>foo</p>\n</blockquote>\n<ol start=\"2\">\n<li>bar</li>\n</ol>\n"},
		{"> foo\n2) bar\n", "<blockquote>\n<p>foo</p>\n</blockquote>\n<ol start=\"2\">\n<li>bar</li>\n</ol>\n"},
		// so does an empty item
		{"> foo\n-\n", "<blockquote>\n<p>foo</p>\n</blockquote>\n<ul>\n<li></li>\n</ul>\n"},
		{"> foo\n- \nbar\n", "<blockquote>\n<p>foo</p>\n</blockquote>\n<ul>\n<li></li>\n</ul>\n<p>bar</p>\n"},
		// after nested quotes too
		{"> > foo\n0. bar\n", "<blockquote>\n<blockquote>\n<p>foo</p>\n</blockquote>\n</blockquote>\n<ol start=\"0\">\n<li>bar</li>\n</ol>\n"},
		// the item does not join a list inside the quote
		{"> - a\n-\n", "<blockquote>\n<ul>\n<li>a</li>\n</ul>\n</blockquote>\n<ul>\n<li></li>\n</ul>\n"},
		{"> - a\n> - b\n*\n", "<blockquote>\n<ul>\n<li>a</li>\n<li>b</li>\n</ul>\n</blockquote>\n<ul>\n<li></li>\n</ul>\n"},
		// a lazy line of an enclosing quote stays lazy
		{"> 1. > a\n    14. b\n", "<blockquote>\n<ol>\n<li>\n<blockquote>\n<p>a\n14. b</p>\n</blockquote>\n</li>\n</ol>\n</blockquote>\n"},
		// an indented marker is still lazy text
		{"> foo\n    - bar\n", "<blockquote>\n<p>foo\n- bar</p>\n</blockquote>\n"},
	} {
		if got := string(ToHTML([]byte(tc.input), parser.NewCommonMark(), nil)); got != tc.want {
			t.Errorf("input %q: want %q, got %q", tc.input, tc.want, got)
		}
	}
}
