package markdown

import (
	"bytes"
	"strings"
	"testing"

	"github.com/gomarkdown/markdown/ast"
	"github.com/gomarkdown/markdown/html"
	"github.com/gomarkdown/markdown/parser"
)

func TestPrefixHeaderNoExtensions(t *testing.T) {
	doTestsBlock(t, "PrefixHeaderNoExtensions.tests", 0)
}

func TestPrefixHeaderSpaceExtension(t *testing.T) {
	doTestsBlock(t, "PrefixHeaderSpaceExtension.tests", parser.SpaceHeadings)
}

func TestPrefixHeaderSpaceIdExtension(t *testing.T) {
	tests := []string{
		"## C# {#csharp}\n", "<h2 id=\"csharp\">C#</h2>\n",
		"## C# {#csharp} ##\n", "<h2 id=\"csharp\">C#</h2>\n",
		"## Header ## {#h}\n", "<h2 id=\"h\">Header</h2>\n",
		"# {#id}\n", "",
		"# {#id} #\n", "",
	}
	doTestsParam(t, tests, TestParams{extensions: parser.SpaceHeadings | parser.HeadingIDs})
}

func TestPrefixHeaderIdAfterBraceInText(t *testing.T) {
	// a "{#" earlier in the heading text must not hide the trailing {#id}
	tests := []string{
		"# Use {#name} for ids {#ids}\n", "<h1 id=\"ids\">Use {#name} for ids</h1>\n",
		"# Use {#name for ids {#ids}\n", "<h1 id=\"ids\">Use {#name for ids</h1>\n",
		"# Use {#name} for ids\n", "<h1>Use {#name} for ids</h1>\n",
	}
	doTestsParam(t, tests, TestParams{extensions: parser.HeadingIDs})
}

func TestHeadingTrailingAttributes(t *testing.T) {
	// With Attributes enabled, a trailing {#id .class} on a heading is an
	// attribute list, not an id containing a space.
	tests := []string{
		"## foo {#myid .bar}\n", "<h2 id=\"myid\" class=\"bar\">foo</h2>\n",
		"## foo {#myid .bar} ##\n", "<h2 id=\"myid\" class=\"bar\">foo</h2>\n",
		"## foo ## {#myid .bar}\n", "<h2 id=\"myid\" class=\"bar\">foo</h2>\n",
		"## foo ## {#myid}\n", "<h2 id=\"myid\">foo</h2>\n",
		"## foo {.bar}\n", "<h2 class=\"bar\">foo</h2>\n",
		"## foo {key=\"v\" .bar}\n", "<h2 class=\"bar\" key=\"v\">foo</h2>\n",
		"foo {#myid .bar}\n---\n", "<h2 id=\"myid\" class=\"bar\">foo</h2>\n",
		"## foo {#myid .bar} trailing\n", "<h2>foo {#myid .bar} trailing</h2>\n",
		"{#first .a}\n## foo {#second .b}\n", "<h2 id=\"first\" class=\"a b\">foo</h2>\n",
	}
	doTestsParam(t, tests, TestParams{extensions: parser.HeadingIDs | parser.Attributes})
	doTestsParam(t, []string{
		"## C# {#csharp .lang}\n", "<h2 id=\"csharp\" class=\"lang\">C#</h2>\n",
		"## foo ## {#myid .bar}\n", "<h2 id=\"myid\" class=\"bar\">foo</h2>\n",
	}, TestParams{extensions: parser.SpaceHeadings | parser.HeadingIDs | parser.Attributes})
}

func TestPrefixHeaderIdExtension(t *testing.T) {
	doTestsBlock(t, "PrefixHeaderIdExtension.tests", parser.HeadingIDs)
}

func TestPrefixHeaderIdExtensionWithPrefixAndSuffix(t *testing.T) {
	tests := readTestFile2(t, "PrefixHeaderIdExtensionWithPrefixAndSuffix.tests")

	parameters := html.RendererOptions{
		HeadingIDPrefix: "PRE:",
		HeadingIDSuffix: ":POST",
	}

	doTestsParam(t, tests, TestParams{
		extensions:      parser.HeadingIDs,
		Flags:           html.UseXHTML,
		RendererOptions: parameters,
	})
}

func TestPrefixAutoHeaderIdExtension(t *testing.T) {
	doTestsBlock(t, "PrefixAutoHeaderIdExtension.tests", parser.AutoHeadingIDs)
}

func TestPrefixAutoHeaderIdExtensionWithPrefixAndSuffix(t *testing.T) {
	tests := readTestFile2(t, "PrefixAutoHeaderIdExtensionWithPrefixAndSuffix.tests")
	parameters := html.RendererOptions{
		HeadingIDPrefix: "PRE:",
		HeadingIDSuffix: ":POST",
	}

	doTestsParam(t, tests, TestParams{
		extensions:      parser.AutoHeadingIDs,
		Flags:           html.UseXHTML,
		RendererOptions: parameters,
	})
}

func TestPrefixMultipleHeaderExtensions(t *testing.T) {
	doTestsBlock(t, "PrefixMultipleHeaderExtensions.tests", parser.AutoHeadingIDs|parser.HeadingIDs)
}

func TestPrefixHeaderMmarkExtension(t *testing.T) {
	doTestsBlock(t, "PrefixHeaderMmarkExtension.tests", parser.Mmark)
}

func TestSpecialHeadingRequiresMmark(t *testing.T) {
	configs := []struct {
		name       string
		extensions parser.Extensions
		special    bool
	}{
		{"none", parser.NoExtensions, false},
		{"common", parser.CommonExtensions, false},
		{"heading IDs", parser.HeadingIDs | parser.AutoHeadingIDs, false},
		{"Mmark", parser.Mmark, true},
		{"Mmark with common", parser.Mmark | parser.CommonExtensions, true},
	}
	tests := []struct {
		name  string
		input string
		plain string
		mmark string
	}{
		{
			"standalone",
			".# Appendix\n",
			"<p>.# Appendix</p>\n",
			"<h1 class=\"special\">Appendix</h1>\n",
		},
		{
			"paragraph",
			"Before\n.# Appendix\nAfter\n",
			"<p>Before\n.# Appendix\nAfter</p>\n",
			"<p>Before</p>\n\n<h1 class=\"special\">Appendix</h1>\n\n<p>After</p>\n",
		},
		{
			"list",
			"* item\n.# Appendix\n* next\n",
			"<ul>\n<li>item\n.# Appendix</li>\n<li>next</li>\n</ul>\n",
			"<ul>\n<li><p>item</p>\n\n<h1 class=\"special\">Appendix</h1></li>\n\n<li><p>next</p></li>\n</ul>\n",
		},
	}
	for _, config := range configs {
		t.Run(config.name, func(t *testing.T) {
			for _, test := range tests {
				t.Run(test.name, func(t *testing.T) {
					want := test.plain
					if config.special {
						want = test.mmark
					}
					got := runMarkdown(test.input, TestParams{extensions: config.extensions})
					if got != want {
						t.Errorf("input %q: got %q, want %q", test.input, got, want)
					}
				})
			}
		})
	}
	t.Run("default parser", func(t *testing.T) {
		got := string(ToHTML([]byte(".# Appendix\n"), nil, nil))
		want := "<p>.# Appendix</p>\n"
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})
}

func TestUnderlineHeaders(t *testing.T) {
	doTestsBlock(t, "UnderlineHeaders.tests", 0)
}

// UnderlineHeaders.tests always ends an input with a newline, so an
// underline that is the last bytes of the input is tested here.
func TestUnderlineHeadersAtEndOfInput(t *testing.T) {
	tests := []string{
		"Sub\n---",
		"<h2>Sub</h2>\n",

		"Title\n==",
		"<h1>Title</h1>\n",

		"Sub\n--- ",
		"<h2>Sub</h2>\n",

		"> Quote\n> ===",
		"<blockquote>\n<h1>Quote</h1>\n</blockquote>\n",
	}
	doTestsParam(t, tests, TestParams{Flags: html.UseXHTML})
}

func TestUnderlineHeadersIDExtension(t *testing.T) {
	tests := []string{
		"Header 1 {#someid}\n===\n", "<h1 id=\"someid\">Header 1</h1>\n",
		"text\n*Header* 2   {#someid}  \n---\n", "<p>text</p>\n\n<h2 id=\"someid\"><em>Header</em> 2</h2>\n",
		"Header {#someid}\t\n===\n", "<h1 id=\"someid\">Header</h1>\n",
		"Header {#someid} trailing\n===\n", "<h1>Header {#someid} trailing</h1>\n",
		"Header {#someid\n===\n", "<h1>Header {#someid</h1>\n",
		"{#someid}\n===\n", "<h1>{#someid}</h1>\n",
	}
	doTestsParam(t, tests, TestParams{extensions: parser.HeadingIDs})
}

func TestUnderlineHeadersAutoIDs(t *testing.T) {
	doTestsBlock(t, "UnderlineHeadersAutoIDs.tests", parser.AutoHeadingIDs)
}

func TestHorizontalRule(t *testing.T) {
	doTestsBlock(t, "HorizontalRule.tests", 0)
}

func TestUnorderedList(t *testing.T) {
	doTestsBlock(t, "UnorderedList.tests", 0)
}

func TestOrderedList(t *testing.T) {
	doTestsBlock(t, "OrderedList.tests", 0)
}

func TestDefinitionList(t *testing.T) {
	doTestsBlock(t, "DefinitionList.tests", parser.DefinitionLists)
}

func TestNestedDefinitionList(t *testing.T) {
	doTestsBlock(t, "NestedDefinitionList.tests", parser.DefinitionLists)
}

func TestPreformattedHtml(t *testing.T) {
	doTestsBlock(t, "PreformattedHtml.tests", 0)
}

func TestPreformattedHtmlLax(t *testing.T) {
	doTestsBlock(t, "PreformattedHtmlLax.tests", parser.LaxHTMLBlocks)
}

// An HTML block that ends the input is a block even without a final newline.
func TestHTMLBlockAtEndOfInput(t *testing.T) {
	for input, want := range map[string]string{
		"<div>x</div>":                           "<div>x</div>\n",
		"a\n\n<div>\n*x*\n</div>":                "<p>a</p>\n\n<div>\n*x*\n</div>\n",
		"<table>\n<tr><td>x</td></tr>\n</table>": "<table>\n<tr><td>x</td></tr>\n</table>\n",
		"<!-- a -->":                             "<!-- a -->\n",
		"<hr>":                                   "<hr>\n",
		"> <div>x</div>":                         "<blockquote>\n<div>x</div>\n</blockquote>\n",
	} {
		if got := string(ToHTML([]byte(input), nil, nil)); got != want {
			t.Errorf("%q: got %q, want %q", input, got, want)
		}
	}
}

// A final newline doesn't change how HTML at the end of the input is parsed.
func TestHTMLBlockFinalNewlineIrrelevant(t *testing.T) {
	inputs := []string{
		"<div>x</div>", "<div>\nx\n</div>", "<div>\n\n*x*\n\n</div>",
		"<div>x</div>\n<div>y</div>", "foo\n\n<div>x</div>", "a\n<div>x</div>",
		"> <div>x</div>", "- <div>x</div>", "<!-- a -->", "a\n<!-- c -->",
		"<hr>", "<hr/>", "<p>a</p>", "<div>x</div>y", "<ins>x</ins>",
	}
	extensions := []parser.Extensions{
		parser.CommonExtensions,
		parser.CommonExtensions | parser.LaxHTMLBlocks,
		parser.CommonExtensions | parser.MarkdownInHTML,
	}
	for _, exts := range extensions {
		for _, flags := range []html.Flags{html.CommonFlags, html.CommonFlags | html.SkipHTML} {
			for _, commonMark := range []bool{false, true} {
				render := func(input string) string {
					p := parser.NewWithExtensions(exts)
					if commonMark {
						p.Opts.Flags |= parser.CommonMark
					}
					r := html.NewRenderer(html.RendererOptions{Flags: flags})
					return string(ToHTML([]byte(input), p, r))
				}
				for _, input := range inputs {
					if got, want := render(input), render(input+"\n"); got != want {
						t.Errorf("exts %x flags %x commonMark %v %q: got %q, with final newline %q",
							exts, flags, commonMark, input, got, want)
					}
				}
			}
		}
	}
}

func TestFencedCodeBlock(t *testing.T) {
	doTestsBlock(t, "FencedCodeBlock.tests", parser.FencedCode)
}

// A line that starts with a code span of three backticks opens no fence, so
// the text up to the next fence isn't code.
func TestCodeSpanAtLineStartIsNotFence(t *testing.T) {
	const fenced = "\n\ntext\n\n```\nx\n```\n"
	const rest = "\n\n<p>text</p>\n\n<pre><code>x\n</code></pre>\n"
	doTestsParam(t, []string{
		"```foo``` bar" + fenced,
		"<p><code>foo</code> bar</p>" + rest,

		"a\n```foo``` bar" + fenced,
		"<p>a\n<code>foo</code> bar</p>" + rest,

		"- a\n```foo``` bar\n- b\n",
		"<ul>\n<li>a\n<code>foo</code> bar</li>\n<li>b</li>\n</ul>\n",

		"> ```foo``` bar\n>\n> ```\n> x\n> ```\n",
		"<blockquote>\n<p><code>foo</code> bar</p>\n\n<pre><code>x\n</code></pre>\n</blockquote>\n",

		// a backtick that closes no code span is part of the info string
		"``` a`b\nx\n```\n",
		"<pre><code class=\"language-a`b\">x\n</code></pre>\n",
	}, TestParams{extensions: parser.CommonExtensions})
}

// The info string can have text after a {} block, as in MyST and R Markdown.
func TestFenceWithTextAfterBraces(t *testing.T) {
	doTestsParam(t, []string{
		"```{code-cell} python\n# comment\n\nx = 1\n```\n\ntext\n",
		"<pre><code class=\"language-{code-cell}\"># comment\n\nx = 1\n</code></pre>\n\n<p>text</p>\n",

		// the braces are dropped when nothing follows them
		"```{python} \nx = 1\n```\n",
		"<pre><code class=\"language-python\">x = 1\n</code></pre>\n",

		"```{python}\t\nx = 1\n```\n",
		"<pre><code class=\"language-python\">x = 1\n</code></pre>\n",
	}, TestParams{extensions: parser.CommonExtensions})
}

func TestFencedCodeInsideBlockquotes(t *testing.T) {
	doTestsBlock(t, "FencedCodeInsideBlockquotes.tests", parser.FencedCode)
}

func TestTable(t *testing.T) {
	doTestsBlock(t, "Table.tests", parser.Tables)
}

func TestUnorderedListWith_EXTENSION_NO_EMPTY_LINE_BEFORE_BLOCK(t *testing.T) {
	doTestsBlock(t, "UnorderedListWith_EXTENSION_NO_EMPTY_LINE_BEFORE_BLOCK.tests", parser.NoEmptyLineBeforeBlock)
}

func TestOrderedList_EXTENSION_NO_EMPTY_LINE_BEFORE_BLOCK(t *testing.T) {
	doTestsBlock(t, "OrderedList_EXTENSION_NO_EMPTY_LINE_BEFORE_BLOCK.tests", parser.NoEmptyLineBeforeBlock)
}

func TestFencedCodeBlock_EXTENSION_NO_EMPTY_LINE_BEFORE_BLOCK(t *testing.T) {
	doTestsBlock(t, "FencedCodeBlock_EXTENSION_NO_EMPTY_LINE_BEFORE_BLOCK.tests", parser.FencedCode|parser.NoEmptyLineBeforeBlock)
}

func TestMathBlock(t *testing.T) {
	doTestsBlock(t, "MathBlock.tests", parser.CommonExtensions)
}

func TestDefinitionListWithFencedCodeBlock(t *testing.T) {
	doTestsBlock(t, "DefinitionListWithFencedCodeBlock.tests", parser.FencedCode|parser.DefinitionLists)
}

// The code loses the indentation of the fence and keeps its own.
func TestIndentedFencedCodeIndentation(t *testing.T) {
	doTestsParam(t, []string{
		"  ```\n  x\n    y\n  ```\n",
		"<pre><code>x\n  y\n</code></pre>\n",

		"   ~~~ py\n   if x:\n       y()\n   ~~~\n",
		"<pre><code class=\"language-py\">if x:\n    y()\n</code></pre>\n",

		// a line with less indentation than the fence, and an empty one
		"   ```\n x\n\n   y\n```\n",
		"<pre><code>x\n\ny\n</code></pre>\n",

		// a tab keeps the columns past the fence
		"  ```\n  x\n\ty\n  ```\n",
		"<pre><code>x\n  y\n</code></pre>\n",

		// the fence isn't indented
		"```\n  x\n\ty\n```\n",
		"<pre><code>  x\n\ty\n</code></pre>\n",

		">   ```\n>   x\n>     y\n>   ```\n",
		"<blockquote>\n<pre><code>x\n  y\n</code></pre>\n</blockquote>\n",

		// a list item loses 4 columns, and the code the other 2
		"- a\n\n      ```\n      x\n        y\n      ```\n",
		"<ul>\n<li><p>a</p>\n\n<pre><code>x\n  y\n</code></pre></li>\n</ul>\n",
	}, TestParams{extensions: parser.CommonExtensions})
}

// A tab after the '>' of a quote counts its columns from the start of the
// line, and one of them can be the space after the '>'.
func TestQuoteTabIndentation(t *testing.T) {
	doTestsParam(t, []string{
		">\tfoo\n",
		"<blockquote>\n<p>foo</p>\n</blockquote>\n",

		">\t\tfoo\n",
		"<blockquote>\n<pre><code>  foo\n</code></pre>\n</blockquote>\n",

		"> \tfoo\n",
		"<blockquote>\n<p>foo</p>\n</blockquote>\n",

		// the content starts at a tab stop, so the tab stays
		"  > \t\tfoo\n",
		"<blockquote>\n<pre><code>\tfoo\n</code></pre>\n</blockquote>\n",

		">\t```\n>\tx\n>\t  y\n>\t```\n",
		"<blockquote>\n<pre><code>x\n  y\n</code></pre>\n</blockquote>\n",

		// code keeps its tabs
		">\t```\n>\t\ty\n> ```\n",
		"<blockquote>\n<pre><code>\ty\n</code></pre>\n</blockquote>\n",

		"> ```\n> \ty\n> \t```\n",
		"<blockquote>\n<pre><code>\ty\n</code></pre>\n</blockquote>\n",

		// two spaces + '>' + tab: the tab only supplies the optional space after '>'
		"  >\tfoo\n",
		"<blockquote>\n<p>foo</p>\n</blockquote>\n",

		"> ```\n  >\tfoo\n  >\t\tbar\n  >\t```\n",
		"<blockquote>\n<pre><code>foo\n\tbar\n</code></pre>\n</blockquote>\n",

		// two tabs after '>' make an indented code block, not a fence opener
		">\t\t```\n\noutside\n\n```\n",
		"<blockquote>\n<pre><code>  ```\n</code></pre>\n</blockquote>\n\n<p>outside</p>\n\n<p>```</p>\n",
	}, TestParams{extensions: parser.CommonExtensions})
}

// The code of a fence on the line of a definition loses the columns before
// the fence, as in a list item.
func TestFencedCodeInDefinitionIndentation(t *testing.T) {
	doTestsParam(t, []string{
		"Term\n: ```\n  x\n    y\n  ```\n",
		"<dl>\n<dt>Term</dt>\n<dd>\n<pre><code>x\n  y\n</code></pre>\n</dd>\n</dl>\n",

		"Term\n:   ```\n    x\n      y\n    ```\n",
		"<dl>\n<dt>Term</dt>\n<dd>\n<pre><code>x\n  y\n</code></pre>\n</dd>\n</dl>\n",

		// a tab after the marker
		"Term\n:\t```\n\tx\n\t  y\n\t```\n",
		"<dl>\n<dt>Term</dt>\n<dd>\n<pre><code>x\n  y\n</code></pre>\n</dd>\n</dl>\n",

		// a term that looks like a fence
		"```\n: x\n",
		"<dl>\n<dt>```</dt>\n<dd>x</dd>\n</dl>\n",

		// a line starting with ':' without a space/tab does not continue a definition list
		"Term\n: def\n\npara\n:notadef\n",
		"<dl>\n<dt>Term</dt>\n<dd>def</dd>\n</dl>\n\n<p>para\n:notadef</p>\n",
	}, TestParams{extensions: parser.CommonExtensions | parser.DefinitionLists})
}

// The code loses the indentation of the fence and keeps its own.
func TestFencedCodeInListItemIndentation(t *testing.T) {
	doTestsParam(t, []string{
		// a tab after the marker
		"-\t```\n\tx\n\t  y\n\t```\n",
		"<ul>\n<li>\n<pre><code>x\n  y\n</code></pre>\n</li>\n</ul>\n",

		"1.\t```\n\tx\n\t  y\n\t```\n",
		"<ol>\n<li>\n<pre><code>x\n  y\n</code></pre>\n</li>\n</ol>\n",

		"- a\n  ```py\n  if x:\n    y()\n  ```\n",
		"<ul>\n<li>a\n\n<pre><code class=\"language-py\">if x:\n  y()\n</code></pre>\n</li>\n</ul>\n",

		"1. a\n   ```\n   x\n\n       y\n   ```\n2. b\n",
		"<ol>\n<li>a\n\n<pre><code>x\n\n    y\n</code></pre>\n</li>\n<li>b</li>\n</ol>\n",

		"- a\n\t```\n\tx\n\t\ty\n\t```\n",
		"<ul>\n<li>a\n\n<pre><code>x\n\ty\n</code></pre>\n</li>\n</ul>\n",

		// a line with less indentation than the fence
		"- a\n  ```\n x\n  y\n  ```\n",
		"<ul>\n<li>a\n\n<pre><code>x\ny\n</code></pre>\n</li>\n</ul>\n",

		// the closing fence has more indentation than the opening one
		"- a\n  ```\n  x\n      ```\n\n    b\n",
		"<ul>\n<li><p>a</p>\n\n<pre><code>x\n</code></pre>\n<p>b</p></li>\n</ul>\n",

		"- a\n  1. b\n     ```\n     x\n       y\n     ```\n  2. c\n",
		"<ul>\n<li>a\n\n<ol>\n<li>b\n\n<pre><code>x\n  y\n</code></pre>\n</li>\n<li>c</li>\n</ol></li>\n</ul>\n",

		// an item that starts with the fence
		"- ```yaml\n  - name: a\n    value: b\n  ```\n- next\n",
		"<ul>\n<li>\n<pre><code class=\"language-yaml\">- name: a\n  value: b\n</code></pre>\n</li>\n<li>next</li>\n</ul>\n",

		"1. ```\n   x\n     y\n   ```\n2. b\n",
		"<ol>\n<li>\n<pre><code>x\n  y\n</code></pre>\n</li>\n<li>b</li>\n</ol>\n",

		// a code span is not a fence
		"- ```go``` x\n  - y\n",
		"<ul>\n<li><code>go</code> x\n\n<ul>\n<li>y</li>\n</ul></li>\n</ul>\n",

		// a fence after a blank line, indented to the content of the item
		"- a\n\n  ```\n  x\n    y\n  ```\n\n- b\n",
		"<ul>\n<li><p>a</p>\n\n<pre><code>x\n  y\n</code></pre></li>\n\n<li><p>b</p></li>\n</ul>\n",

		// a fence indented by more than 4 columns in a tight item
		"  1. a\n     ```sh\n     x\n       y\n     ```\n  2. b\n",
		"<ol>\n<li>a\n<pre><code class=\"language-sh\">x\n  y\n</code></pre></li>\n<li>b</li>\n</ol>\n",

		// and one that is never closed, which is text
		"- a\n     ```\n     x\n\n     y\n- b\n",
		"<ul>\n<li>a\n ```\n x\n\n y</li>\n<li>b</li>\n</ul>\n",

		// a ~~~ fence in a tight item
		"- a\n  ~~~\n  x\n  ~~~\n- b\n",
		"<ul>\n<li>a\n<pre><code>x\n</code></pre></li>\n<li>b</li>\n</ul>\n",

		"- ~~~\n  * a\n  ~~~\n",
		"<ul>\n<li>\n<pre><code>* a\n</code></pre></li>\n</ul>\n",

		// a tab keeps the columns past the fence
		"- a\n  ```\n  x\n\ty\n  ```\n",
		"<ul>\n<li>a\n\n<pre><code>x\n  y\n</code></pre>\n</li>\n</ul>\n",

		// a nested item that starts with the fence
		"- a\n  - ```\n    x\n      y\n    ```\n",
		"<ul>\n<li>a\n\n<ul>\n<li>\n<pre><code>x\n  y\n</code></pre>\n</li>\n</ul></li>\n</ul>\n",

		"- a\n    -   ```\n        x\n          y\n        ```\n",
		"<ul>\n<li>a\n\n<ul>\n<li>\n<pre><code>x\n  y\n</code></pre>\n</li>\n</ul></li>\n</ul>\n",

		"- a\n  - ```\n    - x\n    ```\n  - b\n- c\n",
		"<ul>\n<li>a\n\n<ul>\n<li>\n<pre><code>- x\n</code></pre>\n</li>\n<li>b</li>\n</ul></li>\n<li>c</li>\n</ul>\n",

		"- a\n  1. ```go\n     x\n       y\n     ```\n",
		"<ul>\n<li>a\n\n<ol>\n<li>\n<pre><code class=\"language-go\">x\n  y\n</code></pre>\n</li>\n</ol></li>\n</ul>\n",
	}, TestParams{extensions: parser.CommonExtensions})
}

// An item without an empty line in a list that a later item makes loose.
func TestFencedCodeInItemBeforeLooseItem(t *testing.T) {
	doTestsParam(t, []string{
		"- From the command line:\n  ```sh\n  run\n  ```\n- From a file:\n\n  text\n",
		"<ul>\n<li><p>From the command line:</p>\n\n<pre><code class=\"language-sh\">run\n</code></pre></li>\n\n<li><p>From a file:</p>\n\n<p>text</p></li>\n</ul>\n",

		"1. ```\n   x\n   ```\n2. b\n\n   text\n",
		"<ol>\n<li>\n<pre><code>x\n</code></pre></li>\n\n<li><p>b</p>\n\n<p>text</p></li>\n</ol>\n",

		"- a\n  ```\n  x\n  ```\n  - nested\n- b\n\n  text\n",
		"<ul>\n<li><p>a</p>\n\n<pre><code>x\n</code></pre>\n<ul>\n<li>nested</li>\n</ul></li>\n\n<li><p>b</p>\n\n<p>text</p></li>\n</ul>\n",

		"Term\n: a\n  ```\n  x\n  ```\n: b\n\n    text\n",
		"<dl>\n<dt>Term</dt>\n<dd><p>a</p>\n\n<pre><code>x\n</code></pre></dd>\n<dd><p>b</p>\n\n<p>text</p></dd>\n</dl>\n",
	}, TestParams{extensions: parser.CommonExtensions})

	// without FencedCode, literal backticks do not trigger block re-parsing
	doTestsParam(t, []string{
		"- ```\n  ---\n- b\n\n  text\n",
		"<ul>\n<li><p>```\n---</p></li>\n\n<li><p>b</p>\n\n<p>text</p></li>\n</ul>\n",
	}, TestParams{extensions: 0})

	// sibling links stay consistent when a nested list follows the split fence
	doc := parser.NewWithExtensions(parser.CommonExtensions).Parse([]byte("- a\n  ```\n  x\n  ```\n  - nested\n- b\n\n  text\n"))
	item := ast.GetFirstChild(ast.GetFirstChild(doc))
	children := item.GetChildren()
	for i, child := range children {
		var wantPrev, wantNext ast.Node
		if i > 0 {
			wantPrev = children[i-1]
		}
		if i+1 < len(children) {
			wantNext = children[i+1]
		}
		if got := ast.GetPrevNode(child); got != wantPrev {
			t.Errorf("child %d prev = %T, want %T", i, got, wantPrev)
		}
		if got := ast.GetNextNode(child); got != wantNext {
			t.Errorf("child %d next = %T, want %T", i, got, wantNext)
		}
	}
}

// Text after a blank line belongs to the item if it is indented to its content.
func TestListItemTextAfterBlankLine(t *testing.T) {
	doTestsParam(t, []string{
		"- a\n\n  b\n",
		"<ul>\n<li><p>a</p>\n\n<p>b</p></li>\n</ul>\n",

		"1. a\n\n   b\n\n   ```\n   x\n   ```\n\n2. c\n",
		"<ol>\n<li><p>a</p>\n\n<p>b</p>\n\n<pre><code>x\n</code></pre></li>\n\n<li><p>c</p></li>\n</ol>\n",

		// the text belongs to the outer item
		"- a\n  - b\n\n  c\n",
		"<ul>\n<li><p>a</p>\n\n<ul>\n<li>b</li>\n</ul>\n\n<p>c</p></li>\n</ul>\n",

		// less indentation than the content ends the list
		"- a\n\n b\n",
		"<ul>\n<li>a</li>\n</ul>\n\n<p>b</p>\n",

		"1. a\n\n  b\n",
		"<ol>\n<li>a</li>\n</ol>\n\n<p>b</p>\n",

		// a definition list still needs 4 spaces
		"a\n: b\n\n  c\n",
		"<dl>\n<dt>a</dt>\n<dd>b</dd>\n</dl>\n\n<p>c</p>\n",
	}, TestParams{extensions: parser.CommonExtensions})
}

// So do a block quote and a heading.
func TestListItemBlockAfterBlankLine(t *testing.T) {
	doTestsParam(t, []string{
		"- a\n\n  > b\n  > c\n- d\n",
		"<ul>\n<li><p>a</p>\n\n<blockquote>\n<p>b\nc</p>\n</blockquote>\n</li>\n\n<li><p>d</p></li>\n</ul>\n",

		"1. a\n\n   > b\n\n   c\n\n2. d\n",
		"<ol>\n<li><p>a</p>\n\n<blockquote>\n<p>b</p>\n</blockquote>\n\n<p>c</p></li>\n\n<li><p>d</p></li>\n</ol>\n",

		"- a\n\n  ## b\n\n  c\n- d\n",
		"<ul>\n<li><p>a</p>\n\n<h2>b</h2>\n\n<p>c</p></li>\n\n<li><p>d</p></li>\n</ul>\n",

		// blocks in the quote
		"- a\n\n  > ```\n  > x\n  > ```\n  > - y\n- b\n",
		"<ul>\n<li><p>a</p>\n\n<blockquote>\n<pre><code>x\n</code></pre>\n\n<ul>\n<li>y</li>\n</ul>\n</blockquote>\n</li>\n\n<li><p>b</p></li>\n</ul>\n",

		// they belong to the outer item
		"- a\n  - b\n\n  > c\n- d\n",
		"<ul>\n<li><p>a</p>\n\n<ul>\n<li>b</li>\n</ul>\n\n<blockquote>\n<p>c</p>\n</blockquote>\n</li>\n\n<li><p>d</p></li>\n</ul>\n",

		"- a\n  - b\n\n  # c\n",
		"<ul>\n<li><p>a</p>\n\n<ul>\n<li>b</li>\n</ul>\n\n<h1>c</h1></li>\n</ul>\n",

		// less indentation than the content ends the list
		"1. a\n\n  > b\n",
		"<ol>\n<li>a</li>\n</ol>\n\n<blockquote>\n<p>b</p>\n</blockquote>\n",

		"1. a\n\n  # b\n",
		"<ol>\n<li>a</li>\n</ol>\n\n<h1>b</h1>\n",

		"- a\n\n  > b\n> c\n",
		"<ul>\n<li><p>a</p>\n\n<blockquote>\n<p>b</p>\n</blockquote>\n</li>\n</ul>\n\n<blockquote>\n<p>c</p>\n</blockquote>\n",

		// a definition list still needs 4 spaces
		"a\n: b\n\n  > c\n",
		"<dl>\n<dt>a</dt>\n<dd>b</dd>\n</dl>\n\n<blockquote>\n<p>c</p>\n</blockquote>\n",
	}, TestParams{extensions: parser.CommonExtensions})
}

// The first line of an item can start a heading, or a nested item with a fence,
// as a later line can. Text that is not a heading stays text.
// A list or a horizontal rule on the first line of a tight list item is a block.
func TestListItemStartingWithList(t *testing.T) {
	tests := []string{
		"- - a\n",
		"<ul>\n<li>\n\n<ul>\n<li>a</li>\n</ul></li>\n</ul>\n",

		"- - a\n  - b\n- c\n",
		"<ul>\n<li>\n\n<ul>\n<li>a</li>\n<li>b</li>\n</ul></li>\n<li>c</li>\n</ul>\n",

		"1. - a\n   - b\n2. c\n",
		"<ol>\n<li>\n\n<ul>\n<li>a</li>\n<li>b</li>\n</ul></li>\n<li>c</li>\n</ol>\n",

		// indented by 4, but not to the content of the first nested item
		"1. - a\n    - b\n2. c\n",
		"<ol>\n<li>\n\n<ul>\n<li>a</li>\n<li>b</li>\n</ul></li>\n<li>c</li>\n</ol>\n",

		"-   1. a\n    2. b\n",
		"<ul>\n<li>\n\n<ol>\n<li>a</li>\n<li>b</li>\n</ol></li>\n</ul>\n",

		"- - a\n    - b\n  - c\n",
		"<ul>\n<li>\n\n<ul>\n<li>a\n\n<ul>\n<li>b</li>\n</ul></li>\n<li>c</li>\n</ul></li>\n</ul>\n",

		"- - a\n\n\t- b\n",
		"<ul>\n<li>\n<ul>\n<li><p>a</p>\n\n<ul>\n<li>b</li>\n</ul></li>\n</ul></li>\n</ul>\n",

		"- ***\n- b\n",
		"<ul>\n<li>\n<hr>\n</li>\n<li>b</li>\n</ul>\n",

		// thematic breaks made of list marker characters are not nested lists
		"* - - -\n* b\n",
		"<ul>\n<li>\n<hr>\n</li>\n<li>b</li>\n</ul>\n",

		"- * * *\n  - b\n",
		"<ul>\n<li>\n<hr>\n\n\n<ul>\n<li>b</li>\n</ul></li>\n</ul>\n",

		// extra spaces or a tab after the nested marker count toward its content column
		"- -   a\n    - b\n",
		"<ul>\n<li>\n\n<ul>\n<li>a</li>\n<li>b</li>\n</ul></li>\n</ul>\n",

		"-   -\ta\n      - b\n",
		"<ul>\n<li>\n\n<ul>\n<li>a</li>\n<li>b</li>\n</ul></li>\n</ul>\n",

		// wide outer marker (>= 8 columns)
		"100000. - a\n        - b\n",
		"<ol>\n<li>\n\n<ul>\n<li>a</li>\n<li>b</li>\n</ul></li>\n</ol>\n",

		"100000. - a\n          - b\n",
		"<ol>\n<li>\n\n<ul>\n<li>a\n\n<ul>\n<li>b</li>\n</ul></li>\n</ul></li>\n</ol>\n",

		// nested fence when indent (4) is less than lineCol (5)
		"100. - a\n    - ```go\n      x\n        y\n      ```\n",
		"<ol>\n<li>\n\n<ul>\n<li>a</li>\n<li>\n<pre><code class=\"language-go\">x\n  y\n</code></pre>\n</li>\n</ul></li>\n</ol>\n",

		"- 1.5 kg\n- -a\n",
		"<ul>\n<li>1.5 kg</li>\n<li>-a</li>\n</ul>\n",
	}
	doTestsParam(t, tests, TestParams{extensions: parser.CommonExtensions})
}

func TestListItemFirstLineBlocks(t *testing.T) {
	doTestsParam(t, []string{
		"- # Title\n- next\n",
		"<ul>\n<li>\n<h1>Title</h1></li>\n<li>next</li>\n</ul>\n",

		"1. ## Setup\n2. next\n",
		"<ol>\n<li>\n<h2>Setup</h2></li>\n<li>next</li>\n</ol>\n",

		"- # Title\n  para\n- next\n",
		"<ul>\n<li>\n<h1>Title</h1>\npara</li>\n<li>next</li>\n</ul>\n",

		"- # a\n- # b\n",
		"<ul>\n<li>\n<h1>a</h1></li>\n<li>\n<h1>b</h1></li>\n</ul>\n",

		// a loose item has always parsed its first line as a block
		"- # a\n\n- b\n",
		"<ul>\n<li>\n<h1>a</h1></li>\n\n<li><p>b</p></li>\n</ul>\n",

		"- - # Nested\n- next\n",
		"<ul>\n<li>\n\n<ul>\n<li>\n<h1>Nested</h1></li>\n</ul></li>\n<li>next</li>\n</ul>\n",

		// not headings: no space after the #, or a hashtag
		"- #hashtag\n- next\n",
		"<ul>\n<li>#hashtag</li>\n<li>next</li>\n</ul>\n",

		"- #\n- next\n",
		"<ul>\n<li>#</li>\n<li>next</li>\n</ul>\n",

		"- - ```go\n    x\n    ```\n- next\n",
		"<ul>\n<li>\n\n<ul>\n<li>\n<pre><code class=\"language-go\">x\n</code></pre>\n</li>\n</ul></li>\n<li>next</li>\n</ul>\n",

		"- - ~~~go\n    x\n    ~~~\n- next\n",
		"<ul>\n<li>\n\n<ul>\n<li>\n<pre><code class=\"language-go\">x\n</code></pre></li>\n</ul></li>\n<li>next</li>\n</ul>\n",

		"1. - ```go\n     x\n     ```\n2. next\n",
		"<ol>\n<li>\n\n<ul>\n<li>\n<pre><code class=\"language-go\">x\n</code></pre>\n</li>\n</ul></li>\n<li>next</li>\n</ol>\n",

		// after the markers of more than one nested item
		"- - - # H\n- next\n",
		"<ul>\n<li>\n\n<ul>\n<li>\n\n<ul>\n<li>\n<h1>H</h1></li>\n</ul></li>\n</ul></li>\n<li>next</li>\n</ul>\n",

		"- - - ```go\n      x\n        y\n      ```\n- next\n",
		"<ul>\n<li>\n\n<ul>\n<li>\n\n<ul>\n<li>\n<pre><code class=\"language-go\">x\n  y\n</code></pre>\n</li>\n</ul></li>\n</ul></li>\n<li>next</li>\n</ul>\n",

		"- 1. - ```\n       x\n       ```\n",
		"<ul>\n<li>\n\n<ol>\n<li>\n\n<ul>\n<li>\n<pre><code>x\n</code></pre>\n</li>\n</ul></li>\n</ol></li>\n</ul>\n",

		// on a later line
		"- a\n  - - ```\n      x\n      ```\n",
		"<ul>\n<li>a\n\n<ul>\n<li>\n\n<ul>\n<li>\n<pre><code>x\n</code></pre>\n</li>\n</ul></li>\n</ul></li>\n</ul>\n",

		// extra spaces after a nested marker before a heading
		"- -  # Nested\n- next\n",
		"<ul>\n<li>\n\n<ul>\n<li>\n<h1>Nested</h1></li>\n</ul></li>\n<li>next</li>\n</ul>\n",

		// deeply nested fence closes cleanly even past 7 columns of indent
		"- - - - ```go\n        x\n        ```\n\n  > quote\n",
		"<ul>\n<li>\n<ul>\n<li>\n\n<ul>\n<li>\n\n<ul>\n<li>\n<pre><code class=\"language-go\">x\n</code></pre>\n</li>\n</ul></li>\n</ul></li>\n</ul>\n\n<blockquote>\n<p>quote</p>\n</blockquote>\n</li>\n</ul>\n",
	}, TestParams{extensions: parser.CommonExtensions})
}

// A nested item in a definition can start with a fence, as in a list item, on
// the first line of the definition or on a later one.
func TestDefinitionNestedFence(t *testing.T) {
	const code = "<pre><code class=\"language-go\">x\n</code></pre>"
	doTestsParam(t, []string{
		"T\n: - ```go\n    x\n    ```\n",
		"<dl>\n<dt>T</dt>\n<dd>\n\n<ul>\n<li>\n" + code + "\n</li>\n</ul></dd>\n</dl>\n",

		"T\n: - ~~~go\n    x\n    ~~~\n",
		"<dl>\n<dt>T</dt>\n<dd>\n\n<ul>\n<li>\n" + code + "</li>\n</ul></dd>\n</dl>\n",

		"T\n: 1. ```go\n     x\n     ```\n",
		"<dl>\n<dt>T</dt>\n<dd>\n\n<ol>\n<li>\n" + code + "\n</li>\n</ol></dd>\n</dl>\n",

		"T\n: - ```go\n    x\n    ```\n: next\n",
		"<dl>\n<dt>T</dt>\n<dd>\n\n<ul>\n<li>\n" + code + "\n</li>\n</ul></dd>\n<dd>next</dd>\n</dl>\n",

		"T\n: d\n  - ```go\n    x\n    ```\n",
		"<dl>\n<dt>T</dt>\n<dd>d\n\n<ul>\n<li>\n" + code + "\n</li>\n</ul></dd>\n</dl>\n",

		// not nested
		"T\n: ```go\n  x\n  ```\n",
		"<dl>\n<dt>T</dt>\n<dd>\n" + code + "\n</dd>\n</dl>\n",
	}, TestParams{extensions: parser.CommonExtensions})
}

// The first line of an item can start a block quote. The next lines of the quote
// must be indented to it, or else they end the list.
func TestListItemStartsWithBlockQuote(t *testing.T) {
	doTestsParam(t, []string{
		"- > a\n- next\n",
		"<ul>\n<li>\n<blockquote>\n<p>a</p>\n</blockquote>\n</li>\n<li>next</li>\n</ul>\n",

		"1. > a\n   > b\n2. next\n",
		"<ol>\n<li>\n<blockquote>\n<p>a\nb</p>\n</blockquote>\n</li>\n<li>next</li>\n</ol>\n",

		"- > a\n  >\n  > b\n",
		"<ul>\n<li>\n<blockquote>\n<p>a</p>\n\n<p>b</p>\n</blockquote>\n</li>\n</ul>\n",

		"- > a\n  b\n",
		"<ul>\n<li>\n<blockquote>\n<p>a\nb</p>\n</blockquote>\n</li>\n</ul>\n",

		"- - > a\n    > b\n- next\n",
		"<ul>\n<li>\n\n<ul>\n<li>\n<blockquote>\n<p>a\nb</p>\n</blockquote>\n</li>\n</ul></li>\n<li>next</li>\n</ul>\n",

		"100. > a\n     > b\n",
		"<ol>\n<li>\n<blockquote>\n<p>a\nb</p>\n</blockquote>\n</li>\n</ol>\n",

		"-\t> a\n\t> b\n",
		"<ul>\n<li>\n<blockquote>\n<p>a\nb</p>\n</blockquote>\n</li>\n</ul>\n",

		"- > ```\n  > x\n  > ```\n",
		"<ul>\n<li>\n<blockquote>\n<pre><code>x\n</code></pre>\n</blockquote>\n</li>\n</ul>\n",

		"term\n: > a\n  > b\n",
		"<dl>\n<dt>term</dt>\n<dd>\n<blockquote>\n<p>a\nb</p>\n</blockquote>\n</dd>\n</dl>\n",

		// a quote that is not indented, or follows text, still ends the list
		"- > a\n> b\n",
		"<ul>\n<li>\n<blockquote>\n<p>a</p>\n</blockquote>\n</li>\n</ul>\n\n<blockquote>\n<p>b</p>\n</blockquote>\n",

		"- text\n  > a\n",
		"<ul>\n<li>text</li>\n</ul>\n\n<blockquote>\n<p>a</p>\n</blockquote>\n",

		// deeply nested items and wide markers (>= 8 columns before '>')
		"- - - - > a\n        > b\n- next\n",
		"<ul>\n<li>\n\n<ul>\n<li>\n\n<ul>\n<li>\n\n<ul>\n<li>\n<blockquote>\n<p>a\nb</p>\n</blockquote>\n</li>\n</ul></li>\n</ul></li>\n</ul></li>\n<li>next</li>\n</ul>\n",

		"100000. > a\n        > b\n",
		"<ol>\n<li>\n<blockquote>\n<p>a\nb</p>\n</blockquote>\n</li>\n</ol>\n",

		// nested item starting with a block quote on a later line
		"- a\n  - > b\n    > c\n  - d\n",
		"<ul>\n<li>a\n\n<ul>\n<li>\n<blockquote>\n<p>b\nc</p>\n</blockquote>\n</li>\n<li>d</li>\n</ul></li>\n</ul>\n",

		// after a blank line and another paragraph, an insufficiently indented quote ends the list
		"- > a\n\n    text\n  > b\n",
		"<ul>\n<li>\n<blockquote>\n<p>a</p>\n</blockquote>\n\n<p>text</p></li>\n</ul>\n\n<blockquote>\n<p>b</p>\n</blockquote>\n",
	}, TestParams{extensions: parser.CommonExtensions})
}

// A block quote can follow the text of an item without an empty line, if it is
// indented by 4 columns. The list stays tight.
func TestListItemTextThenBlockQuote(t *testing.T) {
	quote := "<blockquote>\n<p>b</p>\n</blockquote>\n"
	doTestsParam(t, []string{
		"- a\n    > b\n- next\n",
		"<ul>\n<li>a\n" + quote + "</li>\n<li>next</li>\n</ul>\n",

		"1. a\n\t> b\n2. next\n",
		"<ol>\n<li>a\n" + quote + "</li>\n<li>next</li>\n</ol>\n",

		// after more than one line of text
		"- a\n    a\n    > b\n",
		"<ul>\n<li>a\na\n" + quote + "</li>\n</ul>\n",

		// blocks in the quote
		"- a\n    > ```\n    > x\n    > ```\n    > - y\n- next\n",
		"<ul>\n<li>a\n<blockquote>\n<pre><code>x\n</code></pre>\n\n<ul>\n<li>y</li>\n</ul>\n</blockquote>\n</li>\n<li>next</li>\n</ul>\n",

		// in a nested item
		"- a\n    - n\n        > b\n    - m\n",
		"<ul>\n<li>a\n\n<ul>\n<li>n\n" + quote + "</li>\n<li>m</li>\n</ul></li>\n</ul>\n",

		// before a nested list
		"- a\n    > b\n\n    - n\n",
		"<ul>\n<li><p>a</p>\n\n" + quote + "\n<ul>\n<li>n</li>\n</ul></li>\n</ul>\n",

		"term\n: a\n    > b\n",
		"<dl>\n<dt>term</dt>\n<dd>a\n" + quote + "</dd>\n</dl>\n",

		// not a quote: escaped, in a fence, or indented too much
		"- a\n    \\> b\n",
		"<ul>\n<li>a\n&gt; b</li>\n</ul>\n",

		"- a\n    ```\n    > b\n    ```\n",
		"<ul>\n<li>a\n\n<pre><code>&gt; b\n</code></pre>\n</li>\n</ul>\n",

		"- a\n        > b\n",
		"<ul>\n<li>a\n    &gt; b</li>\n</ul>\n",
	}, TestParams{extensions: parser.CommonExtensions})
}

// A horizontal rule ends a list without an empty line before it, as it ends a
// paragraph.
func TestListThenHorizontalRule(t *testing.T) {
	tests := []string{
		"- a\n- b\n---\nc\n",
		"<ul>\n<li>a</li>\n<li>b</li>\n</ul>\n\n<hr>\n\n<p>c</p>\n",

		"1. a\n * * *\n2. b\n",
		"<ol>\n<li>a</li>\n</ol>\n\n<hr>\n\n<ol>\n<li>b</li>\n</ol>\n",

		"- a\n    - b\n***\nc\n",
		"<ul>\n<li>a\n\n<ul>\n<li>b</li>\n</ul></li>\n</ul>\n\n<hr>\n\n<p>c</p>\n",

		"> - a\n> ___\n> b\n",
		"<blockquote>\n<ul>\n<li>a</li>\n</ul>\n\n<hr>\n\n<p>b</p>\n</blockquote>\n",

		// not in a fence, and not if it is indented to the content of the item
		"- ```\n  ---\n  ```\n",
		"<ul>\n<li>\n<pre><code>---\n</code></pre>\n</li>\n</ul>\n",

		"- a\n  ***\n",
		"<ul>\n<li>a\n***</li>\n</ul>\n",
	}
	doTestsParam(t, tests, TestParams{extensions: parser.FencedCode})
}

// A horizontal rule without the prefix ends a block quote without an empty line
// before it. It is not a line of the quote or the underline of its last line.
func TestBlockQuoteThenHorizontalRule(t *testing.T) {
	tests := []string{
		"> a\n---\nb\n",
		"<blockquote>\n<p>a</p>\n</blockquote>\n\n<hr>\n\n<p>b</p>\n",

		"> a\nb\n * * *\n> c\n",
		"<blockquote>\n<p>a\nb</p>\n</blockquote>\n\n<hr>\n\n<blockquote>\n<p>c</p>\n</blockquote>\n",

		"> - a\n___\nb\n",
		"<blockquote>\n<ul>\n<li>a</li>\n</ul>\n</blockquote>\n\n<hr>\n\n<p>b</p>\n",

		// with the prefix, it is a line of the quote
		"> a\n> ---\n> b\n",
		"<blockquote>\n<h2>a</h2>\n\n<p>b</p>\n</blockquote>\n",

		"> a\n>\n> ***\n> b\n",
		"<blockquote>\n<p>a</p>\n\n<hr>\n\n<p>b</p>\n</blockquote>\n",

		// not in a fence
		"> ```\n---\n> ```\n",
		"<blockquote>\n<pre><code>---\n</code></pre>\n</blockquote>\n",
	}
	doTestsParam(t, tests, TestParams{extensions: parser.FencedCode})
}

func TestListWithFencedCodeBlockAndHeader(t *testing.T) {
	doTestsBlock(t, "ListWithFencedCodeBlockAndHeader.tests", parser.FencedCode)
}

func TestTitleBlock_EXTENSION_TITLEBLOCK(t *testing.T) {
	doTestsBlock(t, "TitleBlock_EXTENSION_TITLEBLOCK.tests", parser.Titleblock)
}

func TestBlockComments(t *testing.T) {
	doTestsBlock(t, "BlockComments.tests", 0)
}

func TestBug168(t *testing.T) {
	doTestsBlock(t, "bug168.tests", 0)
}

func TestBug196(t *testing.T) {
	extensions := parser.AutoHeadingIDs
	doTestsBlock(t, "bug196.tests", extensions)
}

func TestBug242(t *testing.T) {
	extensions := parser.AutoHeadingIDs
	doTestsBlock(t, "bug242.tests", extensions)
}

func TestTOC(t *testing.T) {
	tests := readTestFile2(t, "TOC.tests")
	doTestsParam(t, tests, TestParams{
		extensions: parser.HeadingIDs,
		Flags:      html.UseXHTML | html.TOC,
	})
}

func TestCompletePage(t *testing.T) {
	tests := readTestFile2(t, "CompletePage.tests")
	doTestsParam(t, tests, TestParams{Flags: html.UseXHTML | html.CompletePage})
}

func TestSpaceHeadings(t *testing.T) {
	tests := readTestFile2(t, "SpaceHeadings.tests")
	doTestsParam(t, tests, TestParams{extensions: parser.SpaceHeadings})
}

// An ATX heading may be indented by up to three spaces, like the other
// blocks; four spaces make it an indented code block.
func TestIndentedPrefixHeading(t *testing.T) {
	doTestsParam(t, []string{
		" # one\n", "<h1>one</h1>\n",
		"  ## two\n", "<h2>two</h2>\n",
		"   ### three ##\n", "<h3>three</h3>\n",
		"    # code\n", "<pre><code># code\n</code></pre>\n",
		">  # quoted\n", "<blockquote>\n<h1>quoted</h1>\n</blockquote>\n",
		"para\n  # heading\n", "<p>para</p>\n\n<h1>heading</h1>\n",
	}, TestParams{extensions: parser.CommonExtensions})
}

func TestIndentedSetextHeading(t *testing.T) {
	doTestsParam(t, []string{
		"Foo\n ---\n", "<h2>Foo</h2>\n",
		"Foo\n  ---\n", "<h2>Foo</h2>\n",
		"Foo\n   ---\n", "<h2>Foo</h2>\n",
		"Foo\n ===\n", "<h1>Foo</h1>\n",
		"Foo\n   ===  \n", "<h1>Foo</h1>\n",
		"> Foo\n>  ---\n", "<blockquote>\n<h2>Foo</h2>\n</blockquote>\n",
		"Foo\n    ---\n", "<p>Foo\n    ---</p>\n",
	}, TestParams{extensions: parser.CommonExtensions})
}

// An HTML block may be indented by up to three spaces, like the other
// blocks; four spaces make it an indented code block.
func TestIndentedHTMLBlock(t *testing.T) {
	doTestsParam(t, []string{
		" <div>\nx\n</div>\n", "<div>\nx\n</div>\n",
		"  <pre>\nx\n</pre>\n", "<pre>\nx\n</pre>\n",
		"   <!-- c -->\n", "<!-- c -->\n",
		"    <div>\n", "<pre><code>&lt;div&gt;\n</code></pre>\n",
	}, TestParams{extensions: parser.CommonExtensions})

	doTestsParam(t, []string{
		"para\n  <div>\nx\n</div>\n", "<p>para</p>\n\n<div>\nx\n</div>\n",
		"para\n    <div>\nx\n</div>\n", "<p>para\n    <div>\nx\n</div></p>\n",
	}, TestParams{extensions: parser.CommonExtensions | parser.LaxHTMLBlocks})
}

func TestCodeInList(t *testing.T) {
	tests := readTestFile2(t, "code_in_list.test")
	exts := parser.CommonExtensions
	doTestsParam(t, tests, TestParams{extensions: exts})
}

// Code in a list item or a footnote keeps its blank lines.
func TestCodeBlankLinesInList(t *testing.T) {
	doTestsParam(t, []string{
		"- a\n  ```\n  x\n\n\n  y\n  ```\n- b\n",
		"<ul>\n<li>a\n\n<pre><code>x\n\n\ny\n</code></pre>\n</li>\n<li>b</li>\n</ul>\n",

		"- a\n\n  ```\n  x\n\n\n  y\n  ```\n",
		"<ul>\n<li><p>a</p>\n\n<pre><code>x\n\n\ny\n</code></pre></li>\n</ul>\n",

		"- a\n    - b\n\n        ```\n        x\n\n\n        y\n        ```\n",
		"<ul>\n<li><p>a</p>\n\n<ul>\n<li><p>b</p>\n\n<pre><code>x\n\n\ny\n</code></pre></li>\n</ul></li>\n</ul>\n",

		// indented code
		"- a\n\n        x\n\n        y\n\n\n        z\n",
		"<ul>\n<li><p>a</p>\n\n<pre><code>x\n\ny\n\n\nz\n</code></pre></li>\n</ul>\n",

		// a definition
		"a\n: b\n\n    ```\n    x\n\n\n    y\n    ```\n",
		"<dl>\n<dt>a</dt>\n<dd><p>b</p>\n\n<pre><code>x\n\n\ny\n</code></pre></dd>\n</dl>\n",

		// blank lines outside of code only separate the blocks
		"- a\n\n\n    b\n\n\n- c\n",
		"<ul>\n<li><p>a</p>\n\n<p>b</p></li>\n\n<li><p>c</p></li>\n</ul>\n",

		"a[^1]\n\n[^1]: b\n\n    ```\n    x\n\n\n    y\n    ```\n\n\n    c\n",
		"<p>a<sup class=\"footnote-ref\" id=\"fnref:1\"><a href=\"#fn:1\">1</a></sup></p>\n\n" +
			"<div class=\"footnotes\">\n\n<hr>\n\n<ol>\n<li id=\"fn:1\"><p>b</p>\n\n" +
			"<pre><code>x\n\n\ny\n</code></pre>\n<p>c</p></li>\n</ol>\n\n</div>\n",
	}, TestParams{extensions: parser.CommonExtensions | parser.Footnotes})
}

func TestBug346(t *testing.T) {
	tests := readTestFile2(t, "bug346.tests")
	exts := parser.CommonExtensions
	doTestsParam(t, tests, TestParams{extensions: exts})
}

func TestLists(t *testing.T) {
	tests := readTestFile2(t, "Lists.tests")
	exts := parser.CommonExtensions
	doTestsParam(t, tests, TestParams{extensions: exts})
}

func TestBug126(t *testing.T) {
	// there's a space after end of table header, which used to break table parsing
	input := "> ```\n> fenced pre block 1\n> ```\n\n```\nfenced pre block 2\n````\n"
	p := parser.NewWithExtensions(parser.CommonExtensions)
	doc := p.Parse([]byte(input))
	var buf bytes.Buffer
	ast.Print(&buf, doc)
	got := buf.String()
	exp := "BlockQuote\n  CodeBlock: 'fenced pre block 1\\n'\nParagraph\n  Text '```\\nfenced pre block 2\\n````'\n"
	if got != exp {
		t.Errorf("\nInput   [%#v]\nExpected[%#v]\nGot     [%#v]\n",
			input, exp, got)
	}
}

func TestPull288(t *testing.T) {
	input := "```go\nfmt.Println(\"Hello world!\")\n```\n"
	p := parser.NewWithExtensions(parser.CommonExtensions)
	doc := p.Parse([]byte(input))
	var buf bytes.Buffer
	ast.Print(&buf, doc)
	got := buf.String()
	exp := "CodeBlock:go 'fmt.Println(\"Hello world!\")\\n'\n"
	if got != exp {
		t.Errorf("\nInput   [%#v]\nExpected[%#v]\nGot     [%#v]\n",
			input, exp, got)
	}
}

func TestOrderedListStartIndented(t *testing.T) {
	for _, input := range []string{"4. b\n", " 4. b\n", "   4. b\n", "x\n\n 4. b\n"} {
		p := parser.NewWithExtensions(parser.CommonExtensions | parser.OrderedListStart)
		if got := string(ToHTML([]byte(input), p, nil)); !strings.Contains(got, `<ol start="4">`) {
			t.Errorf("input %q: got %q, want a list starting at 4", input, got)
		}
	}
}

// A list numbered from 0 keeps start="0": 0 is a number here, not "not set".
func TestOrderedListStartZero(t *testing.T) {
	p := parser.NewWithExtensions(parser.CommonExtensions | parser.OrderedListStart)
	doc := p.Parse([]byte("0. a\n1. b\n"))
	got := string(Render(doc, html.NewRenderer(html.RendererOptions{})))
	if want := "<ol start=\"0\">\n<li>a</li>\n<li>b</li>\n</ol>\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	// ListStartSet belongs on the List, not on its ListItems, and ast.Print shows start=0.
	list := doc.GetChildren()[0].(*ast.List)
	if list.ListFlags&ast.ListStartSet == 0 {
		t.Errorf("list missing ListStartSet")
	}
	for _, item := range list.GetChildren() {
		if item.(*ast.ListItem).ListFlags&ast.ListStartSet != 0 {
			t.Errorf("list item should not have ListStartSet")
		}
	}
	var buf bytes.Buffer
	ast.Print(&buf, doc)
	if !strings.Contains(buf.String(), "start=0 ") {
		t.Errorf("ast.Print = %q, want start=0", buf.String())
	}
}

func TestSec1(t *testing.T) {
	ext := parser.CommonExtensions |
		parser.Attributes |
		parser.OrderedListStart |
		parser.SuperSubscript |
		parser.Mmark

	// [@] is a citation whose only segment is too short to name a destination,
	// so the paragraph is empty. The other unmatched forms stay text.
	// [@@] and [@#] are informative citations.
	tests := []struct{ in, want string }{
		{"[@]", "<p></p>\n"},
		{"[#]", "<p>[#]</p>\n"},
		{"[@", "<p>[@</p>\n"},
		{"[#", "<p>[#</p>\n"},
		{"[@@]", "<p><cite class=\"informative\"><a href=\"#@\"><sup>[@]</sup></a></cite></p>\n"},
		{"[@#]", "<p><cite class=\"informative\"><a href=\"##\"><sup>[#]</sup></a></cite></p>\n"},
	}
	for _, test := range tests {
		p := parser.NewWithExtensions(ext)
		got := string(ToHTML([]byte(test.in), p, nil))
		if got != test.want {
			t.Errorf("%q:\ngot  %q\nwant %q", test.in, got, test.want)
		}
	}
}

func TestEscapedHeadingID(t *testing.T) {
	tests := []string{
		"# Use \\{#id}\n", "<h1>Use {#id}</h1>\n",
		"## The \\{#each} block ##\n", "<h2>The {#each} block</h2>\n",
		"# Use \\{#id} ##\n", "<h1>Use {#id}</h1>\n",
		"Use \\{#id}\n===\n", "<h1>Use {#id}</h1>\n",
		"# Use \\\\{#id}\n", "<h1 id=\"id\">Use \\</h1>\n",
		"Use \\\\{#id}\n===\n", "<h1 id=\"id\">Use \\</h1>\n",
	}
	doTestsParam(t, tests, TestParams{extensions: parser.HeadingIDs})

	captionTests := []string{
		"```\ncode\n```\nFigure: Use \\{#id}\n",
		"<figure>\n<pre><code>code\n</code></pre>\n<figcaption>Use {#id}</figcaption>\n</figure>\n",
		"```\ncode\n```\nFigure: Use \\\\{#id}\n",
		"<figure id=\"id\">\n<pre><code>code\n</code></pre>\n<figcaption>Use \\</figcaption>\n</figure>\n",
	}
	doTestsParam(t, captionTests, TestParams{extensions: parser.FencedCode | parser.Mmark})
}

func TestHeadingIDClassListWithoutAttributes(t *testing.T) {
	// {#id .class} is an attribute list. Without the Attributes
	// extension it must not be read as an id containing a space,
	// which loses the class and produces an invalid id.
	tests := []string{
		"# Head {#a .b}\n", "<h1>Head {#a .b}</h1>\n",
		"Head {#a .b}\n---\n", "<h2>Head {#a .b}</h2>\n",
		"# Head {#a}\n", "<h1 id=\"a\">Head</h1>\n",
	}
	doTestsParam(t, tests, TestParams{extensions: parser.HeadingIDs})
	// With Attributes, an invalid list (unquoted value) is not an id either.
	doTestsParam(t, []string{
		"# Head {#a .b key=value}\n", "<h1>Head {#a .b key=value}</h1>\n",
	}, TestParams{extensions: parser.HeadingIDs | parser.Attributes})
}

// The blocks of an item in a nested list stay in that item.
func TestNestedListItemBlocks(t *testing.T) {
	check := func(src, want string) {
		t.Helper()
		got := string(ToHTML([]byte(src), parser.NewWithExtensions(parser.CommonExtensions), nil))
		if got != want {
			t.Errorf("src: %q\ngot:  %q\nwant: %q", src, got, want)
		}
	}
	list := func(block string) string {
		return "<ul>\n<li><p>a</p>\n\n<ul>\n<li><p>b</p>\n\n" + block + "</li>\n\n<li><p>d</p></li>\n</ul></li>\n</ul>\n"
	}
	for _, tt := range []struct{ block, want string }{
		{"c", "<p>c</p>"},
		{"c\ne", "<p>c\ne</p>"},
		{"c\n---", "<h2>c</h2>"},
		{"# c", "<h1>c</h1>"},
		{"> c\n> e", "<blockquote>\n<p>c\ne</p>\n</blockquote>\n"},
		{"```\nc\n\n  e\n```", "<pre><code>c\n\n  e\n</code></pre>"},
		{"| c |\n|---|", "<table>\n<thead>\n<tr>\n<th>c</th>\n</tr>\n</thead>\n\n<tbody>\n</tbody>\n</table>\n"},
	} {
		for _, indent := range []string{"  ", "    "} {
			content := strings.ReplaceAll(tt.block, "\n", "\n"+indent+"  ")
			src := "- a\n\n" + indent + "- b\n\n" + indent + "  " + content + "\n\n" + indent + "- d\n"
			check(src, list(tt.want))
		}
	}

	// text that is only indented to the content of the outer item
	check("- a\n\n  - b\n\n  c\n", "<ul>\n<li><p>a</p>\n\n<ul>\n<li>b</li>\n</ul>\n\n<p>c</p></li>\n</ul>\n")
	check("- a\n\n    - b\n\n    c\n", "<ul>\n<li><p>a</p>\n\n<ul>\n<li>b</li>\n</ul>\n\n<p>c</p></li>\n</ul>\n")
	// three levels
	check("1. a\n   - b\n     - c\n\n       d\n\n     e\n\n   f\n",
		"<ol>\n<li><p>a</p>\n\n<ul>\n<li><p>b</p>\n\n<ul>\n<li><p>c</p>\n\n<p>d</p></li>\n</ul>\n\n<p>e</p></li>\n</ul>\n\n<p>f</p></li>\n</ol>\n")
}
