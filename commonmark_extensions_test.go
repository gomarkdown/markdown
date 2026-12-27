package markdown

import (
	"bytes"
	"strings"
	"testing"

	"github.com/gomarkdown/markdown/ast"
	"github.com/gomarkdown/markdown/html"
	"github.com/gomarkdown/markdown/md"
	"github.com/gomarkdown/markdown/parser"
)

func commonMarkExtHTML(input string, extensions parser.Extensions) string {
	return string(ToHTML([]byte(input), parser.NewCommonMarkWithExtensions(extensions), nil))
}

func TestCommonMarkTableEmptyCells(t *testing.T) {
	input := "||second|third|\n|---|---|---|\n|first||third|\n|first|second||\n  ||second|third|\n"
	want := "<table>\n<thead>\n<tr>\n<th></th>\n<th>second</th>\n<th>third</th>\n</tr>\n</thead>\n\n" +
		"<tbody>\n<tr>\n<td>first</td>\n<td></td>\n<td>third</td>\n</tr>\n\n" +
		"<tr>\n<td>first</td>\n<td>second</td>\n<td></td>\n</tr>\n\n" +
		"<tr>\n<td></td>\n<td>second</td>\n<td>third</td>\n</tr>\n</tbody>\n</table>\n"
	if got := commonMarkExtHTML(input, parser.Tables); got != want {
		t.Errorf("want:\n%s\ngot:\n%s", want, got)
	}
}

func TestCommonMarkEscapedAutolinkPunctuationInLinkText(t *testing.T) {
	tests := []struct{ input, want string }{
		{`[https://x.example/a\*b\*](/u)`, `<a href="/u">https://x.example/a*b*</a>`},
		{`[see https://x.example/a\_\_](/u)`, `<a href="/u">see https://x.example/a__</a>`},
		{`![https://x.example/a\_](/u)`, `<img src="/u" alt="https://x.example/a_" />`},
		{`[https://x.example/a\)](/u)`, `<a href="/u">https://x.example/a)</a>`},
		{`[https://x.example/a\;](/u)`, `<a href="/u">https://x.example/a;</a>`},
		{`[https://x.example/a\]\<b](/u)`, `<a href="/u">https://x.example/a]&lt;b</a>`},
		// the backslash is escaped, not the *
		{`[https://x.example/a\\*](/u)`, `<a href="/u">https://x.example/a\*</a>`},
		// an escaped '&' starts no entity, so the URL isn't cut before it
		{`[https://x.example/a\&amp;](/u)`, `<a href="/u">https://x.example/a&amp;amp;</a>`},
		{`[x https://x.example/a\&copy; y](/u)`, `<a href="/u">x https://x.example/a&amp;copy; y</a>`},
		{`[https://x.example/a\\&amp;](/u)`, `<a href="/u">https://x.example/a\&amp;</a>`},
		// not in link text
		{`https://x.example/a\*`, `<a href="https://x.example/a%5C">https://x.example/a\</a>*`},
	}
	for _, test := range tests {
		want := "<p>" + test.want + "</p>\n"
		if got := commonMarkExtHTML(test.input, parser.CommonExtensions); got != want {
			t.Errorf("%q\nwant:\n%s\ngot:\n%s", test.input, want, got)
		}
	}

	newParser := func() *parser.Parser { return parser.NewCommonMarkWithExtensions(parser.CommonExtensions) }
	for _, input := range []string{
		// the md renderer writes this autolink as a link with an escaped text
		"<https://x.example/a*b*>",
		// the text is split as "...a&amp" ";", and the md renderer must
		// still escape the '&'
		`[https://x.example/a\&amp;](/u)`,
		`[https://x.example/a\&amp;]`,
	} {
		rendered := Render(Parse([]byte(input), newParser()), md.NewRenderer())
		want := string(ToHTML([]byte(input), newParser(), nil))
		if got := string(ToHTML(rendered, newParser(), nil)); got != want {
			t.Errorf("%q rendered as %q\nwant:\n%s\ngot:\n%s", input, rendered, want, got)
		}
	}
}

func TestLegacyTableRetainsColspan(t *testing.T) {
	input := "|one|two|three|\n|---|---|---|\n|wide||last|\n"
	legacy := parser.NewWithExtensions(parser.Tables)
	if got := string(ToHTML([]byte(input), legacy, nil)); !strings.Contains(got, `<td colspan="2">wide</td>`) {
		t.Errorf("expected the legacy colspan, got:\n%s", got)
	}
}

func TestTableColspanLastRowWithoutNewline(t *testing.T) {
	// The last row has no newline after it: the columns its colspan covers
	// must not get padding cells.
	for _, input := range []string{
		"|one|two|three|\n|---|---|---|\n|wide||last|",
		"|one|two|three|\n|---|---|---|\n|first|wide||",
	} {
		got := string(ToHTML([]byte(input), parser.NewWithExtensions(parser.Tables), nil))
		if n := strings.Count(got, "<td"); n != 2 {
			t.Errorf("%q: got %d cells, want 2:\n%s", input, n, got)
		}
	}
}

// Without the CommonMark mode, repeated pipes at the start of a row are empty
// cells too, because there is no cell before them that could span columns.
func TestTableEmptyFirstCells(t *testing.T) {
	input := "||A|B|\n|---|---|---|\n|r|1|2|\n|| 3 | 4 |\n|||5|\n||wide||\n"
	want := "<table>\n<thead>\n<tr>\n<th></th>\n<th>A</th>\n<th>B</th>\n</tr>\n</thead>\n\n" +
		"<tbody>\n<tr>\n<td>r</td>\n<td>1</td>\n<td>2</td>\n</tr>\n\n" +
		"<tr>\n<td></td>\n<td>3</td>\n<td>4</td>\n</tr>\n\n" +
		"<tr>\n<td></td>\n<td></td>\n<td>5</td>\n</tr>\n\n" +
		"<tr>\n<td></td>\n<td colspan=\"2\">wide</td>\n</tr>\n</tbody>\n</table>\n"
	if got := string(ToHTML([]byte(input), parser.NewWithExtensions(parser.Tables), nil)); got != want {
		t.Errorf("want:\n%s\ngot:\n%s", want, got)
	}
}

func TestTablePipeOnlyRows(t *testing.T) {
	const head = "<table>\n<thead>\n<tr>\n<th>a</th>\n<th>b</th>\n</tr>\n</thead>\n\n<tbody>\n"
	const empty = "<tr>\n<td></td>\n<td></td>\n</tr>\n"
	const xy = "<tr>\n<td>x</td>\n<td>y</td>\n</tr>\n"
	const end = "</tbody>\n</table>\n"
	const foot = "</tbody>\n\n<tfoot>\n"
	const footEnd = "</tfoot>\n</table>\n"
	tests := []struct{ rows, want string }{
		{"|\n", empty + end},
		{"||\n", empty + end},
		{"|||", empty + end},
		{"  |||\n", empty + end},
		{"||||\n", empty + end},
		// rows after it stay in the body
		{"|||\n|x|y|\n", empty + "\n" + xy + end},
		{"|x|y|\n||\n|||\n", xy + "\n" + empty + "\n" + empty + end},
		// a footer needs a '=', and can have an empty row
		{"|x|y|\n|===|===|\n|||\n", xy + foot + empty + footEnd},
		{"|x|y|\n=|\n|x|y|\n", xy + foot + xy + footEnd},
		{"|x|y|\n||=\n|x|y|\n", xy + foot + xy + footEnd},
	}
	for _, test := range tests {
		input := "|a|b|\n|---|---|\n" + test.rows
		want := head + test.want
		if got := commonMarkExtHTML(input, parser.Tables); got != want {
			t.Errorf("CommonMark %q\nwant:\n%s\ngot:\n%s", input, want, got)
		}
		legacy := parser.NewWithExtensions(parser.Tables)
		if got := string(ToHTML([]byte(input), legacy, nil)); got != want {
			t.Errorf("legacy %q\nwant:\n%s\ngot:\n%s", input, want, got)
		}
	}
}

// A cell after a colspan belongs to the column after the ones it covers: it has
// the alignment of that column, and it can be empty.
func TestTableCellsAfterColspan(t *testing.T) {
	const head = "|a|b|c|d|\n|:--|:-:|--:|---|\n"
	tests := []struct{ row, want string }{
		{"| wide || 5 | x |", `<td align="left" colspan="2">wide</td>` + "\n" + `<td align="right">5</td>` + "\n<td>x</td>\n"},
		{"| wide || | x |", `<td align="left" colspan="2">wide</td>` + "\n" + `<td align="right"></td>` + "\n<td>x</td>\n"},
		{"| wide ||", `<td align="left" colspan="2">wide</td>` + "\n" + `<td align="right"></td>` + "\n<td></td>\n"},
		{"| a | wide || x |", `<td align="left">a</td>` + "\n" + `<td align="center" colspan="2">wide</td>` + "\n<td>x</td>\n"},
		{"| a || b ||", `<td align="left" colspan="2">a</td>` + "\n" + `<td align="right" colspan="2">b</td>` + "\n"},
		// a row that is too wide keeps its text
		{"| a |||| b |", `<td align="left" colspan="4">a</td>` + "\n<td>b</td>\n"},
	}
	for _, test := range tests {
		// with and without a newline after the last row
		for _, end := range []string{"\n", ""} {
			got := string(ToHTML([]byte(head+test.row+end), parser.NewWithExtensions(parser.Tables), nil))
			if want := "<tbody>\n<tr>\n" + test.want + "</tr>\n"; !strings.Contains(got, want) {
				t.Errorf("%q\nwant:\n%s\ngot:\n%s", test.row+end, want, got)
			}
		}
	}
}

// In CommonMark mode a line without a pipe is a row, as in GFM example 202. It
// ends the table only at a blank line, at the start of another block, or as a
// lazy continuation line of a container.
func TestCommonMarkTableRowWithoutPipe(t *testing.T) {
	const head = "<table>\n<thead>\n<tr>\n<th>a</th>\n<th>b</th>\n</tr>\n</thead>\n\n<tbody>\n"
	const bar = "<tr>\n<td>bar</td>\n<td></td>\n</tr>\n"
	const end = "</tbody>\n</table>\n"
	tests := []struct{ input, want string }{
		// GFM example 202
		{"| abc | def |\n| --- | --- |\n| bar | baz |\nbar\n\nbar\n",
			"<table>\n<thead>\n<tr>\n<th>abc</th>\n<th>def</th>\n</tr>\n</thead>\n\n<tbody>\n" +
				"<tr>\n<td>bar</td>\n<td>baz</td>\n</tr>\n\n" + bar + end + "<p>bar</p>\n"},
		// GFM example 201
		{"| abc | def |\n| --- | --- |\n| bar | baz |\n> bar\n",
			"<table>\n<thead>\n<tr>\n<th>abc</th>\n<th>def</th>\n</tr>\n</thead>\n\n<tbody>\n" +
				"<tr>\n<td>bar</td>\n<td>baz</td>\n</tr>\n" + end + "<blockquote>\n<p>bar</p>\n</blockquote>\n"},
		// a blank line ends the table
		{"|a|b|\n|-|-|\nbar\n\nbaz\n", head + bar + end + "<p>baz</p>\n"},
		{"|a|b|\n|-|-|\nbar\n# h\n", head + bar + end + "<h1>h</h1>\n"},
		{"|a|b|\n|-|-|\nbar\n```\ncode\n```\n", head + bar + end + "<pre><code>code\n</code></pre>\n"},
		{"|a|b|\n|-|-|\nbar\n***\n", head + bar + end + "<hr />\n"},
		{"|a|b|\n|-|-|\nbar\n- item\n", head + bar + end + "<ul>\n<li>item</li>\n</ul>\n"},
		{"|a|b|\n|-|-|\nbar\n<div>\nx\n</div>\n", head + bar + end + "<div>\nx\n</div>\n"},
		// a line with a pipe that starts another block ends the table too
		{"|a|b|\n|-|-|\n|x|y|\n- |g|h|\n", head + "<tr>\n<td>x</td>\n<td>y</td>\n</tr>\n" + end + "<ul>\n<li>|g|h|</li>\n</ul>\n"},
		{"|a|b|\n|-|-|\n|x|y|\n> q | r\n", head + "<tr>\n<td>x</td>\n<td>y</td>\n</tr>\n" + end + "<blockquote>\n<p>q | r</p>\n</blockquote>\n"},
		{"|a|b|\n|-|-|\nbar\n# h | i\n", head + bar + end + "<h1>h | i</h1>\n"},
		// four spaces start an indented code block, which ends the table
		{"|a|b|\n|-|-|\nbar\n    code\n", head + bar + end + "<pre><code>code\n</code></pre>\n"},
		// GitHub ends the table at these starts, which have no paragraph to interrupt
		{"|a|b|\n|-|-|\nbar\n2. two\n", head + bar + end + "<ol start=\"2\">\n<li>two</li>\n</ol>\n"},
		{"|a|b|\n|-|-|\nbar\n1) one\n", head + bar + end + "<ol>\n<li>one</li>\n</ol>\n"},
		{"|a|b|\n|-|-|\nbar\n2. a | b\n", head + bar + end + "<ol start=\"2\">\n<li>a | b</li>\n</ol>\n"},
		{"|a|b|\n|-|-|\nbar\n* \n", head + bar + end + "<ul>\n<li></li>\n</ul>\n"},
		{"|a|b|\n|-|-|\nbar\n<my-tag>\n", head + bar + end + "<my-tag>\n"},
		{"|a|b|\n|-|-|\nbar\n    code | x\n", head + bar + end + "<pre><code>code | x\n</code></pre>\n"},
		// GitHub keeps these as rows
		{"|a|b|\n|-|-|\nbar\n<span>x</span>\n", head + bar + "\n<tr>\n<td><span>x</span></td>\n<td></td>\n</tr>\n" + end},
		{"|a|b|\n|-|-|\nbar\n<my-tag> | x\n", head + bar + "\n<tr>\n<td><my-tag></td>\n<td>x</td>\n</tr>\n" + end},
		{"|a|b|\n|-|-|\nbar\n[foo]: /url\n", head + bar + "\n<tr>\n<td>[foo]: /url</td>\n<td></td>\n</tr>\n" + end},
		{"|a|b|\n|-|-|\nbar\n===\n", head + bar + "\n<tr>\n<td>===</td>\n<td></td>\n</tr>\n" + end},
		{"|a|b|\n|-|-|\nbar\n:  definition\n", head + bar + "\n<tr>\n<td>:  definition</td>\n<td></td>\n</tr>\n" + end},
		{"|a|b|\n|-|-|\nbar\n$$\n", head + bar + "\n<tr>\n<td>$$</td>\n<td></td>\n</tr>\n" + end},
		// tables cannot lazily continue a block quote or list item (GFM)
		{"> |a|b|\n> |-|-|\n> |x|y|\nlazy | z\n",
			"<blockquote>\n\n<table>\n<thead>\n<tr>\n<th>a</th>\n<th>b</th>\n</tr>\n</thead>\n\n<tbody>\n" +
				"<tr>\n<td>x</td>\n<td>y</td>\n</tr>\n" + end + "</blockquote>\n<p>lazy | z</p>\n"},
		// rows after the first keep their order
		{"|a|b|\n|-|-|\nbar\n|x|y|\n", head + bar + "\n<tr>\n<td>x</td>\n<td>y</td>\n</tr>\n" + end},
		// a lazy line closes the quote before it, even after a no-pipe row or delimiter starting with '-'
		{"> |a|b|\n> |-|-|\n> |c|d|\nlazy\n",
			"<blockquote>\n\n<table>\n<thead>\n<tr>\n<th>a</th>\n<th>b</th>\n</tr>\n</thead>\n\n<tbody>\n" +
				"<tr>\n<td>c</td>\n<td>d</td>\n</tr>\n" + end + "</blockquote>\n<p>lazy</p>\n"},
		{"> |a|b|\n> |-|-|\n> bar\nlazy\n",
			"<blockquote>\n\n" + head + bar + end + "</blockquote>\n<p>lazy</p>\n"},
		{"> a | b\n> - | -\nlazy\n",
			"<blockquote>\n\n<table>\n<thead>\n<tr>\n<th>a</th>\n<th>b</th>\n</tr>\n</thead>\n\n<tbody>\n" + end + "</blockquote>\n<p>lazy</p>\n"},
		{"- |a|b|\n  |-|-|\n  |c|d|\nlazy\n",
			"<ul>\n<li>\n\n<table>\n<thead>\n<tr>\n<th>a</th>\n<th>b</th>\n</tr>\n</thead>\n\n<tbody>\n" +
				"<tr>\n<td>c</td>\n<td>d</td>\n</tr>\n" + end + "</li>\n</ul>\n<p>lazy</p>\n"},
		// a lazy delimiter line cannot start a table inside a block quote
		{"> |a|b|\n|-|-|\n",
			"<blockquote>\n<p>|a|b|\n|-|-|</p>\n</blockquote>\n"},
	}
	for _, test := range tests {
		if got := commonMarkExtHTML(test.input, parser.Tables); got != test.want {
			t.Errorf("%q\nwant:\n%s\ngot:\n%s", test.input, test.want, got)
		}
	}
}

// The spaces before the first pipe of a row aren't a cell, unless the table is
// written without the outer pipes.
func TestTableIndentedRow(t *testing.T) {
	const head = "<table>\n<thead>\n<tr>\n<th>a</th>\n<th>b</th>\n</tr>\n</thead>\n\n"
	const body = "<tbody>\n<tr>\n<td>x</td>\n<td>y</td>\n</tr>\n</tbody>\n"
	const foot = "\n<tfoot>\n<tr>\n<td>1</td>\n<td>2</td>\n</tr>\n</tfoot>\n"
	const colspan = "<tbody>\n<tr>\n<td colspan=\"2\">x</td>\n</tr>\n</tbody>\n"
	tests := []struct{ rows, want string }{
		{" |x|y|\n", body},
		{"  | x | y |\n", body},
		{"   | x | y\n", body},
		{"\t|x|y|\n", body},
		{"  x | y\n", body},
		{"|x|y|\n|===|===|\n  |1|2|\n", body + foot},
		{"  |x||\n", colspan},
	}
	check := func(input, want string) {
		legacy := parser.NewWithExtensions(parser.Tables)
		if got := string(ToHTML([]byte(input), legacy, nil)); got != want {
			t.Errorf("%q\nwant:\n%s\ngot:\n%s", input, want, got)
		}
	}
	for _, test := range tests {
		input := "|a|b|\n|---|---|\n" + test.rows
		check(input, head+test.want+"</table>\n")
	}

	check("a | b\n--|--\n  | y\n", head+"<tbody>\n<tr>\n<td></td>\n<td>y</td>\n</tr>\n</tbody>\n</table>\n")
}

// As in the CommonMark mode, the header and the delimiter row can be indented
// up to 3 spaces.
func TestTableIndentedHeader(t *testing.T) {
	const want = "<table>\n<thead>\n<tr>\n<th>a</th>\n<th>b</th>\n</tr>\n</thead>\n\n" +
		"<tbody>\n<tr>\n<td>x</td>\n<td>y</td>\n</tr>\n</tbody>\n</table>\n"
	tests := []struct{ input, want string }{
		{"  |a|b|\n  |---|---|\n  |x|y|\n", want},
		{"|a|b|\n |---|---|\n|x|y|\n", want},
		{"|a|b|\n   |---|---|\n|x|y|\n", want},
		{"   |a|b|\n|---|---|\n|x|y|\n", want},
		{"  a|b\n  ---|---\n  x|y\n", want},
		// also when it interrupts a paragraph
		{"text\n  |a|b|\n  |---|---|\n  |x|y|\n", "<p>text</p>\n\n" + want},
		// 4 spaces are too many
		{"|a|b|\n    |---|---|\n|x|y|\n", "<p>|a|b|\n    |---|---|\n|x|y|</p>\n"},
		{"    |a|b|\n    |---|---|\n", "<pre><code>|a|b|\n|---|---|\n</code></pre>\n"},
	}
	for _, test := range tests {
		legacy := parser.NewWithExtensions(parser.Tables)
		if got := string(ToHTML([]byte(test.input), legacy, html.NewRenderer(html.RendererOptions{}))); got != test.want {
			t.Errorf("%q\nwant:\n%s\ngot:\n%s", test.input, test.want, got)
		}
	}
}

func TestCommonMarkTableIndentedHeader(t *testing.T) {
	want := "<table>\n<thead>\n<tr>\n<th>a</th>\n<th>b</th>\n</tr>\n</thead>\n\n" +
		"<tbody>\n<tr>\n<td>x</td>\n<td>y</td>\n</tr>\n</tbody>\n</table>\n"
	tests := []struct{ prefix, input, want string }{
		{"", "  |a|b|\n  |---|---|\n  |x|y|\n", want},
		{"", "|a|b|\n |---|---|\n|x|y|\n", want},
		{"", "|a|b|\n   |---|---|\n|x|y|\n", want},
		{"", "   |a|b|\n|---|---|\n|x|y|\n", want},
		{"", "  a|b\n  ---|---\n  x|y\n", want},
		// also when it interrupts a paragraph
		{"<p>text</p>\n\n", "text\n  |a|b|\n  |---|---|\n  |x|y|\n", want},
		// 4 spaces are too many
		{"", "|a|b|\n    |---|---|\n|x|y|\n", "<p>|a|b|\n|---|---|\n|x|y|</p>\n"},
		// nothing after the indentation
		{"", "|a|b|\n  ", "<p>|a|b|</p>\n"},
	}
	for _, test := range tests {
		want := test.prefix + test.want
		if got := commonMarkExtHTML(test.input, parser.Tables); got != want {
			t.Errorf("%q\nwant:\n%s\ngot:\n%s", test.input, want, got)
		}
	}
}

func TestCommonMarkTableColumnMismatch(t *testing.T) {
	tests := []string{
		"|a||b|\n|---|---|\n|x|y|\n",
		"||a|b|\n|---|---|\n|x|y|\n",
		"|a|b|\n|---|---|---|\n|x|y|\n",
		"|a|b|\n|---|\n|x|y|\n",
		"|a|b|\n|---||---|\n|x|y|\n",
		"a|b|c\n---|---\nx|y\n",
		"|a||b|\n|:--|:-:|\n|x|y|\n",
		"text\n|---|---|\n|x|y|\n",
	}
	for _, input := range tests {
		want := "<p>" + strings.TrimSuffix(input, "\n") + "</p>\n"
		if got := commonMarkExtHTML(input, parser.Tables); got != want {
			t.Errorf("%q\nwant:\n%s\ngot:\n%s", input, want, got)
		}
	}

	// a table without a header that doesn't follow a paragraph line
	headerless := "<table>\n<tbody>\n<tr>\n<td>x</td>\n<td>y</td>\n</tr>\n</tbody>\n</table>\n"
	for _, test := range []struct{ input, want string }{
		{"|---|---|\n|x|y|\n", headerless},
		{"text\n\n|---|---|\n|x|y|\n", "<p>text</p>\n\n" + headerless},
		{"# h\n|---|---|\n|x|y|\n", "<h1>h</h1>\n\n" + headerless},
	} {
		if got := commonMarkExtHTML(test.input, parser.Tables); got != test.want {
			t.Errorf("%q\nwant:\n%s\ngot:\n%s", test.input, test.want, got)
		}
	}
}

func TestCommonMarkTableDashHeader(t *testing.T) {
	dashes := "<table>\n<thead>\n<tr>\n<th>-</th>\n<th>-</th>\n</tr>\n</thead>\n\n<tbody>\n</tbody>\n</table>\n"
	longer := strings.Replace(dashes, "<tbody>\n", "<tbody>\n<tr>\n<td>x</td>\n<td>y</td>\n</tr>\n", 1)
	tests := []struct{ input, want string }{
		{"| - | - |\n|---|---|\n", dashes},
		{"text\n| - | - |\n|---|---|\n", "<p>text</p>\n\n" + dashes},
		{"text\n| - | - |\n  |---|---|\n| x | y |\n", "<p>text</p>\n\n" + longer},
		{"text\n|-|-|\n|---|\n", "<p>text\n|-|-|\n|---|</p>\n"},
		// a header row with a different number of columns is a delimiter row
		{"|-|\n|-|-|\n", "<table>\n<tbody>\n<tr>\n<td>-</td>\n</tr>\n</tbody>\n</table>\n"},
	}
	for _, test := range tests {
		if got := commonMarkExtHTML(test.input, parser.Tables); got != test.want {
			t.Errorf("%q\nwant:\n%s\ngot:\n%s", test.input, test.want, got)
		}
	}

	// the legacy parser always reads it as a table without a header
	legacy := string(ToHTML([]byte("|-|-|\n|-|-|\n"), parser.NewWithExtensions(parser.Tables), nil))
	if want := "<table>\n<tbody>\n<tr>\n<td>-</td>\n<td>-</td>\n</tr>\n</tbody>\n</table>\n"; legacy != want {
		t.Errorf("legacy\nwant:\n%s\ngot:\n%s", want, legacy)
	}
}

func TestTableDelimiterRowAlone(t *testing.T) {
	const table = "<table>\n<tbody>\n<tr>\n<td>x</td>\n<td>y</td>\n</tr>\n</tbody>\n</table>\n"
	tests := []struct{ input, want string }{
		{":-|-:\n", "<p>:-|-:</p>\n"},
		{"|-|\n\ntext\n", "<p>|-|</p>\n<p>text</p>\n"},
		{"text\n|-|-|\n\ntext\n", "<p>text\n|-|-|</p>\n<p>text</p>\n"},
		{"* |-|\n", "<ul>\n<li>|-|</li>\n</ul>\n"},
		{"-|-\nx | y\n", table},
	}
	for _, test := range tests {
		legacy := string(ToHTML([]byte(test.input), parser.NewWithExtensions(parser.Tables), nil))
		if got := strings.ReplaceAll(legacy, "\n\n", "\n"); got != test.want {
			t.Errorf("legacy %q\nwant:\n%s\ngot:\n%s", test.input, test.want, got)
		}
		commonMark := commonMarkExtHTML(test.input, parser.Tables)
		if got := strings.ReplaceAll(commonMark, "\n\n", "\n"); got != test.want {
			t.Errorf("CommonMark %q\nwant:\n%s\ngot:\n%s", test.input, test.want, got)
		}
	}
}

func TestCommonMarkTableDashesRoundTrip(t *testing.T) {
	tests := []string{
		"|---|---|\n|\\---|---|\n|x|y|\n",
		"|---|---|\n|\\:--|:-:|\n|---|---|\n",
		"|---|\n|\\---|\n",
		"|---|---|\n|===|===|\n|---|---|\n",
		"|---|---|\n|---|---|\n|---|---|\n",
		"|a|b|\n|---|---|\n|---|---|\n",
	}
	for _, input := range tests {
		doc := parser.NewCommonMarkWithExtensions(parser.Tables).Parse([]byte(input))
		output := string(Render(doc, md.NewRenderer()))
		want := commonMarkExtHTML(input, parser.Tables)
		if got := commonMarkExtHTML(output, parser.Tables); got != want {
			t.Errorf("%q rendered as %q\nwant:\n%s\ngot:\n%s", input, output, want, got)
		}
	}
}

func TestCommonMarkExtensions(t *testing.T) {
	all := parser.CommonMarkExtensions
	tests := []struct {
		name, input, want string
		extensions        parser.Extensions
	}{
		{"table", "| a | b |\n|:--|--:|\n| 1 | *2* |\n", "<table>\n<thead>\n<tr>\n<th align=\"left\">a</th>\n<th align=\"right\">b</th>\n</tr>\n</thead>\n\n<tbody>\n<tr>\n<td align=\"left\">1</td>\n<td align=\"right\"><em>2</em></td>\n</tr>\n</tbody>\n</table>\n", all},
		{"table interrupts paragraph", "text\na | b\n--|--\n1 | 2\n", "<p>text</p>\n\n<table>\n<thead>\n<tr>\n<th>a</th>\n<th>b</th>\n</tr>\n</thead>\n\n<tbody>\n<tr>\n<td>1</td>\n<td>2</td>\n</tr>\n</tbody>\n</table>\n", all},
		{"table off", "a | b\n--|--\n", "<p>a | b\n--|--</p>\n", parser.NoExtensions},
		{"table in list", "- a | b\n  --|--\n  1 | 2\n", "<ul>\n<li>\n\n<table>\n<thead>\n<tr>\n<th>a</th>\n<th>b</th>\n</tr>\n</thead>\n\n<tbody>\n<tr>\n<td>1</td>\n<td>2</td>\n</tr>\n</tbody>\n</table>\n</li>\n</ul>\n", all},
		{"strikethrough", "a ~~b~~ c\n", "<p>a <del>b</del> c</p>\n", all},
		{"strikethrough with emphasis", "~~*b*~~ **~~c~~**\n", "<p><del><em>b</em></del> <strong><del>c</del></strong></p>\n", all},
		{"single tilde", "~5 MB to ~10 MB ~a~\n", "<p>~5 MB to ~10 MB ~a~</p>\n", all},
		{"escaped tildes", "\\~~a~~\n", "<p>~~a~~</p>\n", all},
		{"strikethrough off", "~~b~~\n", "<p>~~b~~</p>\n", parser.NoExtensions},
		{"autolink", "see https://example.com/a_b_c.\n", "<p>see <a href=\"https://example.com/a_b_c\">https://example.com/a_b_c</a>.</p>\n", all},
		{"autolink parens", "(see https://en.wikipedia.org/wiki/A_(b))\n", "<p>(see <a href=\"https://en.wikipedia.org/wiki/A_(b)\">https://en.wikipedia.org/wiki/A_(b)</a>)</p>\n", all},
		{"autolink emphasis", "*http://a.com*\n", "<p><em><a href=\"http://a.com\">http://a.com</a></em></p>\n", all},
		{"autolink entity", "http://a.com/?x&amp;\n", "<p><a href=\"http://a.com/?x\">http://a.com/?x</a>&amp;</p>\n", all},
		{"autolink in link", "[go to http://a.com](http://b.com)\n", "<p><a href=\"http://b.com\">go to http://a.com</a></p>\n", all},
		{"autolink in anchor", "<a href=\"http://b.com\">http://a.com</a>\n", "<p><a href=\"http://b.com\">http://a.com</a></p>\n", all},
		{"autolink in code", "`http://a.com`\n", "<p><code>http://a.com</code></p>\n", all},
		{"autolink mid word", "xhttp://a.com\n", "<p>xhttp://a.com</p>\n", all},
		{"autolink scheme only", "http:// and mailto:\n", "<p>http:// and mailto:</p>\n", all},
		{"angle autolink", "<http://a.com>\n", "<p><a href=\"http://a.com\">http://a.com</a></p>\n", all},
		{"autolink off", "http://a.com\n", "<p>http://a.com</p>\n", parser.NoExtensions},
		{"heading ids", "# Hello World\n\nSetext\n---\n\n# Hello World\n", "<h1 id=\"hello-world\">Hello World</h1>\n<h2 id=\"setext\">Setext</h2>\n<h1 id=\"hello-world-1\">Hello World</h1>\n", all},
		{"heading ids off", "# Hello\n", "<h1>Hello</h1>\n", parser.NoExtensions},
		{"unsupported extensions ignored", "Term\n: definition\n", "<p>Term\n: definition</p>\n", parser.CommonExtensions},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := commonMarkExtHTML(tc.input, tc.extensions); got != tc.want {
				t.Errorf("markdown: %q\nwant: %q\n got: %q", tc.input, tc.want, got)
			}
		})
	}
}

type testDirective struct {
	ast.Container
}

func TestCommonMarkParserHook(t *testing.T) {
	marker := []byte(":box\n")
	hook := func(data []byte) (ast.Node, []byte, int) {
		if !bytes.HasPrefix(data, marker) {
			return nil, nil, 0
		}
		end := bytes.Index(data[len(marker):], marker)
		if end < 0 {
			return nil, nil, 0
		}
		inner := data[len(marker) : len(marker)+end]
		return &testDirective{}, inner, 2*len(marker) + end
	}
	input := ":box\n# Title\n\n- *item*\n:box\n\n- a\n\n  :box\n  b\n  :box\n"
	for _, withHook := range []bool{true, false} {
		p := parser.NewCommonMarkWithExtensions(parser.NoExtensions)
		if !withHook {
			p = parser.NewCommonMark()
		}
		p.Opts.ParserHook = hook
		doc := p.Parse([]byte(input))
		var got []string
		ast.WalkFunc(doc, func(node ast.Node, entering bool) ast.WalkStatus {
			if entering {
				if _, ok := node.(*testDirective); ok {
					var kids []string
					for _, c := range node.GetChildren() {
						kids = append(kids, typeName(c))
					}
					got = append(got, strings.Join(kids, ","))
				}
			}
			return ast.GoToNext
		})
		want := []string{"Heading,List", "Paragraph"}
		if !withHook {
			want = nil
		}
		if strings.Join(got, ";") != strings.Join(want, ";") {
			t.Errorf("hook %v: got %q, want %q", withHook, got, want)
		}
	}
}

func typeName(n ast.Node) string {
	switch n.(type) {
	case *ast.Heading:
		return "Heading"
	case *ast.List:
		return "List"
	case *ast.Paragraph:
		return "Paragraph"
	}
	return "other"
}

// Apart from heading ids, the extensions change only the CommonMark examples
// with bare URLs, which become links.
func TestCommonMarkExtensionsSpec(t *testing.T) {
	bareURLs := map[int]bool{602: true, 608: true, 611: true}
	for _, example := range commonMarkExamples(t) {
		got := commonMarkExtHTML(example.Markdown, parser.CommonMarkExtensions&^parser.AutoHeadingIDs)
		if (got != example.HTML) != bareURLs[example.Example] {
			t.Errorf("%d: %q\nwant: %q\n got: %q", example.Example, example.Markdown, example.HTML, got)
		}
	}
}

func TestCommonMarkExtensionsAdversarialInputs(t *testing.T) {
	for name, input := range map[string]string{
		"tildes":                 strings.Repeat("~~a ", 16384),
		"nested strikethrough":   strings.Repeat("~~", 16384) + "a" + strings.Repeat("~~", 16384),
		"closing parens":         "http://a" + strings.Repeat(")", 32768),
		"opening parens":         "http://a" + strings.Repeat("(", 32768),
		"semicolons":             "http://a" + strings.Repeat("&b;", 16384),
		"many urls":              strings.Repeat("http://a ", 16384),
		"urls in brackets":       strings.Repeat("[http://a", 16384),
		"anchors":                strings.Repeat("<a>http://a ", 8192),
		"pipes":                  strings.Repeat("a|b\n", 16384),
		"table rows":             "a|b\n-|-\n" + strings.Repeat("|", 32768),
		"backticks in pipe rows": strings.Repeat("|`", 16384) + "\n-|-\n",
		"headings":               strings.Repeat("# a\n", 16384),
	} {
		t.Run(name, func(t *testing.T) {
			parseWithParserShortTimeout(t, input, parser.NewCommonMarkWithExtensions(parser.CommonMarkExtensions))
		})
	}
}

func TestCommonMarkTableEscapedPipe(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		// Verbatim example from GFM "Tables (extension)" ("Include a pipe in a
		// cell's content by escaping it, including inside other inline spans").
		{
			name:  "gfm spec verbatim",
			input: "| f\\|oo  |\n| ------ |\n| b `\\|` az |\n| b **\\|** im |\n",
			want:  "<table>\n<thead>\n<tr>\n<th>f|oo</th>\n</tr>\n</thead>\n\n<tbody>\n<tr>\n<td>b <code>|</code> az</td>\n</tr>\n\n<tr>\n<td>b <strong>|</strong> im</td>\n</tr>\n</tbody>\n</table>\n",
		},
		{
			name:  "code span escaped pipe",
			input: "| f \\| b |\n| --- |\n| `a \\| b` |\n",
			want:  "<table>\n<thead>\n<tr>\n<th>f | b</th>\n</tr>\n</thead>\n\n<tbody>\n<tr>\n<td><code>a | b</code></td>\n</tr>\n</tbody>\n</table>\n",
		},
		{
			name:  "code span triple backslash pipe",
			input: "| h |\n| - |\n| `a \\\\\\| b` |\n",
			want:  "<table>\n<thead>\n<tr>\n<th>h</th>\n</tr>\n</thead>\n\n<tbody>\n<tr>\n<td><code>a \\\\| b</code></td>\n</tr>\n</tbody>\n</table>\n",
		},
		{
			name:  "multi-column code span escaped pipe",
			input: "| a | b |\n| - | - |\n| `x\\|y` | z |\n",
			want:  "<table>\n<thead>\n<tr>\n<th>a</th>\n<th>b</th>\n</tr>\n</thead>\n\n<tbody>\n<tr>\n<td><code>x|y</code></td>\n<td>z</td>\n</tr>\n</tbody>\n</table>\n",
		},
		{
			name:  "control escaped pipe outside code",
			input: "| a | b |\n| - | - |\n| x \\| y | plain |\n",
			want:  "<table>\n<thead>\n<tr>\n<th>a</th>\n<th>b</th>\n</tr>\n</thead>\n\n<tbody>\n<tr>\n<td>x | y</td>\n<td>plain</td>\n</tr>\n</tbody>\n</table>\n",
		},
		// The next two controls pin existing repository cell-splitting behavior
		// (unescaped `|` in code spans, even backslashes before `|`) rather than
		// GFM spec behavior, ensuring this fix does not alter cell splitting.
		{
			name:  "control unescaped pipe inside code",
			input: "| a | b |\n| - | - |\n| `p|q` | r |\n",
			want:  "<table>\n<thead>\n<tr>\n<th>a</th>\n<th>b</th>\n</tr>\n</thead>\n\n<tbody>\n<tr>\n<td><code>p|q</code></td>\n<td>r</td>\n</tr>\n</tbody>\n</table>\n",
		},
		{
			name:  "control double backslash before cell separator",
			input: "| a | b |\n| - | - |\n| x\\\\| y |\n",
			want:  "<table>\n<thead>\n<tr>\n<th>a</th>\n<th>b</th>\n</tr>\n</thead>\n\n<tbody>\n<tr>\n<td>x\\</td>\n<td>y</td>\n</tr>\n</tbody>\n</table>\n",
		},
		{
			name:  "control double backslash before pipe inside code",
			input: "| h |\n| - |\n| `a\\\\|b` |\n",
			want:  "<table>\n<thead>\n<tr>\n<th>h</th>\n</tr>\n</thead>\n\n<tbody>\n<tr>\n<td><code>a\\\\|b</code></td>\n</tr>\n</tbody>\n</table>\n",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := commonMarkExtHTML(tc.input, parser.Tables); got != tc.want {
				t.Errorf("want:\n%s\ngot:\n%s", tc.want, got)
			}
		})
	}
}

// The backticks of the first cell close nothing, so the pipe after them
// separates two cells.
func TestTableUnmatchedBacktickRun(t *testing.T) {
	input := "| a | b |\n|---|---|\n| `` | `|` |\n"
	want := "<td>``</td>\n<td><code>|</code></td>\n"
	for name, p := range map[string]*parser.Parser{
		"legacy":     parser.NewWithExtensions(parser.Tables),
		"commonmark": parser.NewCommonMarkWithExtensions(parser.Tables),
	} {
		if got := string(ToHTML([]byte(input), p, html.NewRenderer(html.RendererOptions{}))); !strings.Contains(got, want) {
			t.Errorf("%s\nwant: %q\ngot:  %q", name, want, got)
		}
	}
}

func TestLegacyTablePreservesEscapedPipeInCodeSpan(t *testing.T) {
	input := "| f \\| b |\n| --- |\n| `a \\| b` |\n"
	legacy := parser.NewWithExtensions(parser.Tables)
	if got := string(ToHTML([]byte(input), legacy, nil)); !strings.Contains(got, `<code>a \| b</code>`) {
		t.Errorf("expected legacy table to keep \\| in code span, got:\n%s", got)
	}
}
