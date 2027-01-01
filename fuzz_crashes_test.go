package markdown

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gomarkdown/markdown/ast"
	"github.com/gomarkdown/markdown/html"
	"github.com/gomarkdown/markdown/parser"
)

// crashes found with go-fuzz

func TestCrash1(t *testing.T) {
	tests := []string{
		": \n\n0\n00",
		">>>0```\n\n:\n```",
		">0```\n: \n\n0\n```",
		">>>>0```\n\n:\n```",
		"0\n\n:\n00",
		">>0```\n\n:\n```",
		"[0]:<",
		">0\n>\n:\n00",
		": : \n\n\t0\n00",
		"0\n: : \n\n\t0\n00",
		"0\n\n:\n00",
		"0\n\n: [0]:<",
		"[0]:<",
	}
	for _, test := range tests {
		Parse([]byte(test), nil)
	}
}

func parseWithShortTimeout(t *testing.T, test string) {
	c := make(chan bool, 1)
	go func() {
		Parse([]byte(test), nil)
		c <- true
	}()
	select {
	case <-c:
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out parsing %#v\n", test)
	}
}

func parseWithParserShortTimeout(t *testing.T, input string, p *parser.Parser) {
	t.Helper()
	done := make(chan struct{}, 1)
	go func() {
		p.Parse([]byte(input))
		done <- struct{}{}
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out parsing %d bytes", len(input))
	}
}
func TestInfinite1(t *testing.T) {
	test := "[[[[[[\n\t: ]]]]]]\n\n: " + "\n\n:(()"
	parseWithShortTimeout(t, test)
}

func TestInfinite2(t *testing.T) {
	test := ":\x00\x00\x00\x01V\n>* \x00\x80e\n\t* \n\n:\t"
	parseWithShortTimeout(t, test)
}

func TestInfinite3(t *testing.T) {
	test := "\xa2 \n\t: \n: "
	parseWithShortTimeout(t, test)
}

func TestIssue330FuzzCrasher(t *testing.T) {
	data, err := os.ReadFile("testdata/issue330-crasher.md")
	if err != nil {
		t.Fatal(err)
	}
	parseWithShortTimeout(t, string(data))
}

// GHSA-cv23-7vc5-jfh7: empty/short link destinations panic IsSafeURL when Safelink is on.
func TestGHSA_cv23_7vc5_jfh7_SafelinkEmptyDestination(t *testing.T) {
	opts := html.RendererOptions{Flags: html.CommonFlags | html.Safelink}
	renderer := html.NewRenderer(opts)
	inputs := []string{
		"[x]()",
		"[x](.)",
		"[x](..)",
		"[x](/)",
		"[x](http://example.com)",
		"[x](javascript:alert(1))",
	}
	for _, input := range inputs {
		t.Run(input, func(t *testing.T) {
			// Must not panic.
			_ = ToHTML([]byte(input), nil, renderer)
		})
	}
}

// tableRow indexed data[i] after skipChar advanced i to len(data) on a row
// whose cell is only whitespace, panicking with index out of range.
func TestTableRowTrailingSpaceCrasher(t *testing.T) {
	inputs := []string{
		" -|\n| ",
		"a|b\n-|-\n| ",
		" -|\n|  \t",
	}
	for _, input := range inputs {
		// Must not panic (Tables is enabled via the default CommonExtensions).
		_ = ToHTML([]byte(input), nil, nil)
	}
}

// GHSA-85vw-wvf9-r522: a run of unmatched '[' made link() rescan the rest of
// the buffer from each '[', which is quadratic. Same for a balanced run of
// '[' ... ']' that does not resolve to a reference.
func TestGHSA_85vw_wvf9_r522_UnmatchedOpenBrackets(t *testing.T) {
	n := 32 * 1024
	input := strings.Repeat("[", n)
	parseWithShortTimeout(t, input)
	got := string(ToHTML([]byte(input), nil, nil))
	want := "<p>" + strings.Repeat("[", n) + "</p>\n"
	if got != want {
		t.Fatalf("got %d bytes, want %d", len(got), len(want))
	}
}

func TestGHSA_85vw_wvf9_r522_BalancedBrackets(t *testing.T) {
	n := 16 * 1024
	input := strings.Repeat("[", n) + strings.Repeat("]", n)
	parseWithShortTimeout(t, input)
}

func TestGHSA_85vw_wvf9_r522_InnerShortcutStillResolves(t *testing.T) {
	input := "[[[foo]]]\n\n[foo]: /url\n"
	got := string(ToHTML([]byte(input), nil, nil))
	if !strings.Contains(got, `<a href="/url">foo</a>`) {
		t.Fatalf("inner shortcut was not resolved:\n%s", got)
	}
}

func TestGHSA_85vw_wvf9_r522_InnerInlineStillResolves(t *testing.T) {
	input := "[[foo](/url)]\n"
	got := string(ToHTML([]byte(input), nil, nil))
	if !strings.Contains(got, `<a href="/url">foo</a>`) {
		t.Fatalf("inner inline link was not resolved:\n%s", got)
	}
}

func TestGHSA_85vw_wvf9_r522_NestedReferenceStyle(t *testing.T) {
	input := "[foo [bar] baz][ref]\n\n[ref]: /url\n"
	got := string(ToHTML([]byte(input), nil, nil))
	if !strings.Contains(got, `<a href="/url">`) {
		t.Fatalf("nested reference-style link was not resolved:\n%s", got)
	}
}

func TestGHSA_85vw_wvf9_r522_NestedReferenceOverride(t *testing.T) {
	p := parser.New()
	p.ReferenceOverride = func(reference string) (*parser.Reference, bool) {
		if reference == "[foo]" {
			return &parser.Reference{Link: "/url"}, true
		}
		return nil, false
	}
	got := string(ToHTML([]byte("[[foo]]\n"), p, nil))
	if !strings.Contains(got, `<a href="/url">`) {
		t.Fatalf("ReferenceOverride was not applied to nested label:\n%s", got)
	}
}

// GHSA-h7w2-xgxh-p66q: helperFindEmphChar used to scan to the end of the
// buffer for every emphasis marker followed by an unmatched '['.
func TestGHSA_h7w2_xgxh_p66q_UnmatchedEmphasisBrackets(t *testing.T) {
	const n = 80 * 1024
	input := strings.Repeat("*[", n)
	parseWithShortTimeout(t, input)
}

// GHSA-gh59-v2qj-64pw: balanced nested brackets scanned data[1:txtE] for
// newlines, built multiline referenceIDs, hashed collapsed [..][] labels, and
// counted runes in CommonMark labels in O(n^2).
func TestGHSA_gh59_v2qj_64pw_BalancedNestedBrackets(t *testing.T) {
	const k = 100 * 1024
	for name, input := range map[string]string{
		"nested":              strings.Repeat("[", k) + strings.Repeat("]", k),
		"nested newline":      strings.Repeat("[", k) + "\n" + strings.Repeat("]", k),
		"nested collapsed":    strings.Repeat("[", k) + strings.Repeat("][]", k),
		"nested with ref def": "[a]: /u\n\n" + strings.Repeat("[", k) + strings.Repeat("]", k),
		"collapsed with ref":  "[a]: /u\n\n" + strings.Repeat("[", k) + strings.Repeat("][]", k),
	} {
		t.Run(name, func(t *testing.T) {
			parseWithShortTimeout(t, input)
			parseWithParserShortTimeout(t, input, parser.NewCommonMark())
		})
	}
}

// GHSA-jfg4-7rxq-3qmh: an indented kramdown-style after-block IAL with no
// preceding block caused paragraph() to return 0 and Parser.Block to loop
// forever.
func TestGHSA_jfg4_7rxq_3qmh_IndentedAfterBlockIAL(t *testing.T) {
	tests := []struct {
		name  string
		ext   parser.Extensions
		input string
		want  string
	}{
		{"start of document", parser.CommonExtensions | parser.Attributes, " {:.}", "<p>{:.}</p>\n"},
		{"indented class", parser.CommonExtensions | parser.Attributes, " {: .a}\n", "<p>{: .a}</p>\n"},
		{"three spaces", parser.CommonExtensions | parser.Attributes, "   {: .a}\n", "<p>{: .a}</p>\n"},
		{"after blank line", parser.CommonExtensions | parser.Attributes, "\n {:.}\n", "<p>{:.}</p>\n"},
		{"after prefix attr", parser.CommonExtensions | parser.Attributes, "{: .a}\n {:.}\n", "<p class=\"a\">{:.}</p>\n"},
		{"after footnote def", parser.CommonExtensions | parser.Attributes | parser.Footnotes, "[^1]: note\n {:.}\n", "<p>{:.}</p>\n"},
		{"after empty heading", parser.Attributes, "#\n {:.}\n", "<p>{:.}</p>\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p := parser.NewWithExtensions(tc.ext)
			parseWithParserShortTimeout(t, tc.input, p)
			got := string(ToHTML([]byte(tc.input), parser.NewWithExtensions(tc.ext), nil))
			if got != tc.want {
				t.Errorf("%q: got %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

// GHSA-54j2-vhqv-pjwc: codeSpan read the info string of every code span of
// three backticks, and for a "{" with no "}" that read to the end of the
// line, which is quadratic for a long line of such spans.
func TestGHSA_54j2_vhqv_pjwc_CodeSpanInfoString(t *testing.T) {
	const n = 64 * 1024
	for _, input := range []string{
		strings.Repeat("``` { ", n),
		strings.Repeat("``` a ", n),
	} {
		parseWithShortTimeout(t, input)
		p := parser.NewWithExtensions(0)
		parseWithParserShortTimeout(t, input, p)
	}
}

// Inline caches are kept for the buffer of each Inline call. A nested call,
// such as for the content of each emphasis, replaced them, and the caller
// then scanned to the end of its buffer again for the next '<'.
func TestInlineCachesSurviveNestedInline(t *testing.T) {
	const n = 192 * 1024
	for _, input := range []string{
		strings.Repeat("_=<", n),
		strings.Repeat("<*-", n),
	} {
		parseWithShortTimeout(t, input)
	}
}

// With Mmark, every "<<" searched the rest of the buffer for the ">>" of a
// callout.
func TestMmarkUnclosedCallouts(t *testing.T) {
	const n = 128 * 1024
	for _, input := range []string{
		strings.Repeat("<", n),
		strings.Repeat("<<  >", n/4),
	} {
		parseWithParserShortTimeout(t, input, parser.NewWithExtensions(parser.CommonExtensions|parser.Mmark))
	}
	got := string(ToHTML([]byte("a <<1>> b << 2 >> c <<x>>\n"), parser.NewWithExtensions(parser.CommonExtensions|parser.Mmark), nil))
	if strings.Count(got, "callout") != 2 {
		t.Errorf("callouts: got %q", got)
	}
}

// The search for the closer of emphasis skips links. When every opener is
// inside link text, each search walked over all the links after it.
func TestEmphasisInsideLinkTexts(t *testing.T) {
	const n = 16 * 1024
	for _, input := range []string{
		strings.Repeat("*$]([_", n),
		strings.Repeat("*[_](", n),
	} {
		parseWithShortTimeout(t, input)
	}
}

// A repeated footnote fragment or reference id gets the next free suffix.
// Trying every suffix from -2 again for each one was quadratic.
func TestRepeatedFootnotesAreLinear(t *testing.T) {
	const n = 40 * 1024
	for _, input := range []string{
		strings.Repeat("^[a] ", n),
		strings.Repeat("[^x] ", n) + "\n\n[^x]: X\n",
	} {
		done := make(chan struct{}, 1)
		go func() {
			ToHTML([]byte(input), parser.NewWithExtensions(parser.CommonExtensions|parser.Footnotes), nil)
			done <- struct{}{}
		}()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Fatalf("timed out rendering %q...", input[:10])
		}
	}
}

// helperFindEmphChar skips autolinks. Looking for one must not scan to the
// end of the buffer for every '<' that nothing closes.
func TestEmphasisUnclosedAutolinks(t *testing.T) {
	const n = 64 * 1024
	for _, input := range []string{
		"_a " + strings.Repeat("<xyz:", n),
		"**a " + strings.Repeat("<a@b", n),
	} {
		parseWithShortTimeout(t, input)
	}
}

// GHSA-c9jw-c68c-f39j: findHTMLCloseTag scanned to the end of the buffer for
// every unclosed block-level HTML tag, which is quadratic.
func TestGHSA_c9jw_c68c_f39j_UnclosedHTMLBlocks(t *testing.T) {
	for name, input := range map[string]string{
		"div":            strings.Repeat("<div>\n\n", 32*1024),
		"p":              strings.Repeat("<p>\n\n", 32*1024),
		"near-miss":      strings.Repeat("<p>\n</p>x\n\n", 32*1024),
		"nested":         strings.Repeat("<p>\n\n<div>\n\n<p>\n\n</div>\n\n", 8*1024),
		"mixed tags":     strings.Repeat("<div>\n\n<section>\n\n<table>\n\n", 16*1024),
		"paragraph lazy": strings.Repeat("a\n<div>\n", 32*1024),
	} {
		t.Run(name, func(t *testing.T) {
			p := parser.NewWithExtensions(parser.CommonExtensions | parser.LaxHTMLBlocks)
			parseWithParserShortTimeout(t, input, p)
			parseWithShortTimeout(t, input)
		})
	}
}

func TestGHSA_c9jw_c68c_f39j_ClosedAfterUnclosed(t *testing.T) {
	input := "<div>\n\n<p>\nx\n</p>\n\n<div>\n"
	got := string(ToHTML([]byte(input), nil, nil))
	want := "<p><div></p>\n\n<p>\nx\n</p>\n\n<p><div></p>\n"
	if got != want {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
}

func TestUnclosedInlineLinkDestinationsLinear(t *testing.T) {
	inputs := []string{
		strings.Repeat("[x](", 32*1024),
		strings.Repeat(`[x](- "title"`, 32*1024),
	}
	for _, input := range inputs {
		parseWithParserShortTimeout(t, input, parser.New())
	}
}

func TestUnclosedFencedBlocksLinear(t *testing.T) {
	input := strings.Repeat("```x\n", 16*1024)
	parseWithParserShortTimeout(t, input, parser.New())
}

func TestAutolinkClosingPunctuationLinear(t *testing.T) {
	input := strings.Repeat("http://x) ", 32*1024)
	parseWithParserShortTimeout(t, input, parser.New())
}

func TestBracketBackslashRunLinear(t *testing.T) {
	input := strings.Repeat("\\", 128*1024) + "["
	parseWithParserShortTimeout(t, input, parser.New())
}

func TestDuplicateAutoHeadingIDsLinear(t *testing.T) {
	input := strings.Repeat("# x\n", 8*1024)
	extensions := parser.CommonExtensions | parser.AutoHeadingIDs
	parseWithParserShortTimeout(t, input, parser.NewWithExtensions(extensions))
}

func TestUnclosedMmarkCitationsLinear(t *testing.T) {
	input := strings.Repeat("[@", 32*1024)
	extensions := parser.CommonExtensions | parser.Mmark
	parseWithParserShortTimeout(t, input, parser.NewWithExtensions(extensions))
}

func TestUnclosedMmarkIndexesLinear(t *testing.T) {
	input := strings.Repeat("(!", 64*1024)
	extensions := parser.CommonExtensions | parser.Mmark
	parseWithParserShortTimeout(t, input, parser.NewWithExtensions(extensions))
}

// The search for the closer of an emphasis opener walked through every later
// delimiter that can't close it, such as each ** for a single *, so a run of
// openers was quadratic.
func TestUnmatchedEmphasisRunsLinear(t *testing.T) {
	for name, input := range map[string]string{
		"double before bracket":       strings.Repeat("**[ ", 32*1024),
		"double before bracket lines": strings.Repeat("**[\n", 32*1024),
		"underscores":                 strings.Repeat("__[", 32*1024),
		"strikethrough":               strings.Repeat("~~[", 32*1024),
		// a failed search moved past an escaped delimiter as if it had found
		// one and searched to the end of the buffer again
		"escaped delimiters": strings.Repeat("*\\", 64*1024),
	} {
		t.Run(name, func(t *testing.T) {
			parseWithShortTimeout(t, input)
		})
	}
}

// An unclosed inline attribute list after each link was scanned to the end of
// the line.
func TestUnclosedInlineAttributesLinear(t *testing.T) {
	p := parser.NewWithExtensions(parser.CommonExtensions | parser.InlineAttributes)
	parseWithParserShortTimeout(t, strings.Repeat("![a](b){", 64*1024), p)
}

func TestInlineAttributesBrace(t *testing.T) {
	for input, want := range map[string]string{
		`[a](b){title="x{y"}`: `<p><a href="b" title="x{y">a</a></p>` + "\n",
		`[a](b){.x{y}`:        `<p><a href="b">a</a>{.x{y}</p>` + "\n",
		`[a](b){.x}{.y}`:      `<p><a href="b" class="x">a</a>{.y}</p>` + "\n",
	} {
		p := parser.NewWithExtensions(parser.CommonExtensions | parser.InlineAttributes)
		if got := string(ToHTML([]byte(input), p, nil)); got != want {
			t.Errorf("%s: got %q, want %q", input, got, want)
		}
	}
}

// Each unclosed HTML comment block searched for "-->" to the end of the
// buffer, also when a later "-->" can't end it.
func TestUnclosedHTMLCommentBlocksLinear(t *testing.T) {
	for name, input := range map[string]string{
		"unclosed":         strings.Repeat("<!--\n\n", 64*1024),
		"closer not alone": strings.Repeat("<!--\n\n", 64*1024) + "-->x\n",
	} {
		t.Run(name, func(t *testing.T) {
			for _, exts := range []parser.Extensions{parser.CommonExtensions, parser.CommonExtensions | parser.LaxHTMLBlocks | parser.MarkdownInHTML} {
				parseWithParserShortTimeout(t, input, parser.NewWithExtensions(exts))
			}
		})
	}
}

func TestHTMLCommentBlocks(t *testing.T) {
	for input, want := range map[string]string{
		"<!-- a -->\n\nb\n":      "<!-- a -->\n\n<p>b</p>\n",
		"<!-->\n\nb\n":           "<p>&lt;!&ndash;&gt;</p>\n\n<p>b</p>\n",
		"<!-- a --> x\n\nb\n":    "<p><!-- a --> x</p>\n\n<p>b</p>\n",
		"a\n<!-- b -->\n\nc\n":   "<p>a\n<!-- b --></p>\n\n<p>c</p>\n",
		"<!--\na\n-->\n\nb\n":    "<!--\na\n-->\n\n<p>b</p>\n",
		"<!-- a\n\nb -->\n\nc\n": "<!-- a\n\nb -->\n\n<p>c</p>\n",
	} {
		if got := string(ToHTML([]byte(input), nil, nil)); got != want {
			t.Errorf("%q: got %q, want %q", input, got, want)
		}
	}
}

// Each title block split the rest of the document into lines.
func TestTitleBlocksLinear(t *testing.T) {
	p := parser.NewWithExtensions(parser.CommonExtensions | parser.Titleblock)
	parseWithParserShortTimeout(t, strings.Repeat("% a\n\n", 64*1024), p)
}

func TestTitleBlocks(t *testing.T) {
	for input, want := range map[string]string{
		"% Title\n% Author\n\ntext\n": "<h1 class=\"title\">Title\nAuthor</h1>\n\n<p>text</p>\n",
		"% Title\ntext\n":             "<h1 class=\"title\">Title</h1>\n\n<p>text</p>\n",
		// without a newline at the end it's not a title block, and there used
		// to be an empty one before the text
		"%a\n%b": "<p>%a\n%b</p>\n",
	} {
		p := parser.NewWithExtensions(parser.CommonExtensions | parser.Titleblock)
		if got := string(ToHTML([]byte(input), p, nil)); got != want {
			t.Errorf("%q: got %q, want %q", input, got, want)
		}
	}
}

// A short reference to a long destination used many times made the output
// quadratic in the input. Like cmark, references stop being resolved once
// they have expanded to more than the size of the document or 100KB.
func TestReferenceExpansionLimit(t *testing.T) {
	const n = 256 * 1024
	url := "/" + strings.Repeat("a", n/2)
	for name, input := range map[string]string{
		"links":     "[r]: " + url + "\n\n" + strings.Repeat("[r]", n/6) + "\n",
		"images":    "[r]: " + url + "\n\n" + strings.Repeat("![r]", n/8) + "\n",
		"full":      "[r]: " + url + "\n\n" + strings.Repeat("[x][r]", n/12) + "\n",
		"collapsed": "[r]: " + url + "\n\n" + strings.Repeat("[r][]", n/10) + "\n",
		"titles":    "[r]: /u \"" + strings.Repeat("a", n/2) + "\"\n\n" + strings.Repeat("[r]", n/6) + "\n",
	} {
		for pname, p := range map[string]func() *parser.Parser{"legacy": parser.New, "commonmark": parser.NewCommonMark} {
			out := ToHTML([]byte(input), p(), nil)
			if len(out) > 4*len(input) {
				t.Errorf("%s %s: %d bytes of input made %d bytes of output", pname, name, len(input), len(out))
			}
			if !strings.Contains(string(out), `href="`+url) && !strings.Contains(string(out), `src="`+url) && name != "titles" {
				t.Errorf("%s %s: the first references were not resolved", pname, name)
			}
		}
	}
}

func TestReferenceExpansionBelowLimit(t *testing.T) {
	// 1000 uses of a 50 byte destination are well below the limit
	url := "/" + strings.Repeat("a", 49)
	input := "[r]: " + url + "\n\n" + strings.Repeat("[r] a ", 1000) + "\n"
	for pname, p := range map[string]func() *parser.Parser{"legacy": parser.New, "commonmark": parser.NewCommonMark} {
		if got := strings.Count(string(ToHTML([]byte(input), p(), nil)), `href="`+url+`"`); got != 1000 {
			t.Errorf("%s: %d of 1000 references resolved", pname, got)
		}
	}
}

// References from ReferenceOverride come from the application, and the text
// of a footnote is rendered once however often it's referenced, so neither
// counts toward the limit.
func TestReferenceExpansionExceptions(t *testing.T) {
	long := strings.Repeat("a", 64*1024)
	p := parser.New()
	p.ReferenceOverride = func(reference string) (*parser.Reference, bool) {
		return &parser.Reference{Link: "/" + long}, reference == "r"
	}
	if got := strings.Count(string(ToHTML([]byte(strings.Repeat("[r] a ", 100)), p, nil)), "<a "); got != 100 {
		t.Errorf("ReferenceOverride: %d of 100 references resolved", got)
	}

	p = parser.NewWithExtensions(parser.CommonExtensions | parser.Footnotes)
	input := strings.Repeat("a[^1] ", 100) + "\n\n[^1]: " + long + "\n"
	if got := strings.Count(string(ToHTML([]byte(input), p, nil)), `<sup class="footnote-ref"`); got != 100 {
		t.Errorf("footnotes: %d of 100 references resolved", got)
	}
}

// Rows with one cell under a header with many columns were each padded with
// empty cells, which made the output quadratic in the input. Like
// cmark-gfm, padding stops after the size of the document or 100KB cells.
func TestTablePaddingLimit(t *testing.T) {
	const cols = 8 * 1024
	input := strings.Repeat("|a", cols) + "|\n" + strings.Repeat("|-", cols) + "|\n" + strings.Repeat("|x|\n", cols)
	out := ToHTML([]byte(input), nil, nil)
	if len(out) > 2*1024*1024 {
		t.Errorf("%d bytes of input made %d bytes of output", len(input), len(out))
	}
	if got := strings.Count(string(out), "<td>x</td>"); got != cols {
		t.Errorf("%d of %d rows kept their cell", got, cols)
	}

	// a short table is padded as before
	got := string(ToHTML([]byte("|a|b|c|\n|-|-|-|\n|x|\n|y|z|\n"), nil, nil))
	if strings.Count(got, "<td></td>") != 3 {
		t.Errorf("short rows were not padded: %q", got)
	}
}

// Nested list markers on one line called isHRule on every marker, scanning to
// the end of the line each time and making parsing quadratic.
func TestNestedListMarkersLinear(t *testing.T) {
	const n = 16 * 1024
	for name, input := range map[string]string{
		"dashes":       strings.Repeat("- ", n) + "a\n",
		"asterisks":    strings.Repeat("* ", n) + "a\n",
		"trailing hr":  strings.Repeat("- ", n) + "* * *\n",
		"trailing nul": strings.Repeat("- ", n) + "\x00\n",
		"nested lines": "- a\n" + strings.Repeat("  "+strings.Repeat("- ", 4096)+"b\n", 8),
	} {
		t.Run(name, func(t *testing.T) {
			parseWithParserShortTimeout(t, input, parser.New())
		})
	}
}

// The text of an inline footnote is parsed on its own, so inline footnotes in
// inline footnotes were not limited, and parsing them was quadratic.
func TestNestedInlineFootnotes(t *testing.T) {
	const n = 20000
	source := strings.Repeat("^[", n) + "x" + strings.Repeat("]", n)
	p := parser.NewWithExtensions(parser.CommonExtensions | parser.Footnotes)
	start := time.Now()
	doc := p.Parse([]byte(source))
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("parsing nested footnotes took %s; possible O(n^2)", elapsed)
	}
	notes := 0
	ast.WalkFunc(doc, func(node ast.Node, entering bool) ast.WalkStatus {
		if link, ok := node.(*ast.Link); ok && entering && link.NoteID != 0 {
			notes++
		}
		return ast.GoToNext
	})
	if notes != 64 {
		t.Fatalf("got %d nested footnotes, want 64", notes)
	}
}

// Searching for the end of emphasis became quadratic on unclosed link
// destinations after '[' and on inWord-dependent failures that were not
// memoized (GHSA-fh57-8v98-qmmr).
func TestEmphasisSearchLinear(t *testing.T) {
	const n = 40000
	for name, input := range map[string]string{
		"star unclosed link":  strings.Repeat("*[", n/2) + strings.Repeat("](", n/2),
		"under unclosed link": strings.Repeat("_[", n/2) + strings.Repeat("](", n/2),
		"nested parens link":  strings.Repeat("*[", n/3) + strings.Repeat("]((", n/3) + strings.Repeat("))", n/3),
		"spaced parens link":  strings.Repeat("*[", n/3) + strings.Repeat("]( ", n/3) + strings.Repeat(")", n/3),
		"triple star inword":  strings.Repeat("***(*", n/5) + strings.Repeat("b c", n/3),
		"triple tilde inword": strings.Repeat("~~~(~", n/5) + strings.Repeat("b c", n/3),
		"link fallback tail":  strings.Repeat("*a**", n/4) + "[x](" + strings.Repeat("b", n) + "*c",
		"under run inword":    "a" + strings.Repeat("_", 4*n),
		"under runs inword":   "__a" + strings.Repeat("__a", n),
	} {
		t.Run(name, func(t *testing.T) {
			parseWithParserShortTimeout(t, input, parser.New())
		})
	}
}

// CommonMark autolink trimming rescanned for '&' on every trailing semicolon,
// and emphasis opener searches walked past removed floor delimiters
// (GHSA-6c7v-8wh5-85fx).
func TestCommonMarkInlineLinear(t *testing.T) {
	const n = 80000
	for name, tc := range map[string]struct {
		input string
		p     func() *parser.Parser
	}{
		"bare url semicolons": {
			input: "http://a" + strings.Repeat(";", n),
			p:     func() *parser.Parser { return parser.NewCommonMarkWithExtensions(parser.CommonMarkExtensions) },
		},
		"bare url amp semicolons": {
			input: "http://a&foo;" + strings.Repeat(";", n),
			p:     func() *parser.Parser { return parser.NewCommonMarkWithExtensions(parser.CommonMarkExtensions) },
		},
		"unmatched delims ext": {
			input: strings.Repeat("* ~~", n/8) + strings.Repeat("**_", n/6),
			p:     func() *parser.Parser { return parser.NewCommonMarkWithExtensions(parser.CommonMarkExtensions) },
		},
		"unmatched delims plain": {
			input: strings.Repeat("* **a", n/10) + strings.Repeat("**_", n/6),
			p:     parser.NewCommonMark,
		},
	} {
		t.Run(name, func(t *testing.T) {
			parseWithParserShortTimeout(t, tc.input, tc.p())
		})
	}
}
