package markdown

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gomarkdown/markdown/parser"
)

// Markdown 1.0.3 reference tests

var (
	refFiles = []string{
		"Amps and angle encoding",
		"Auto links",
		"Backslash escapes",
		"Blockquotes with code blocks",
		"Code Blocks",
		"Code Spans",
		"Horizontal rules",
		"Inline HTML (Advanced)",
		"Inline HTML (Simple)",
		"Inline HTML comments",
		"Links, inline style",
		"Links, reference style",
		"Links, shortcut references",
		"Literal quotes in titles",
		"Markdown Documentation - Basics",
		"Markdown Documentation - Syntax",
		"Nested blockquotes",
		"Ordered and unordered lists",
		"Strong and em together",
		"Tabs",
		"Tidyness",
		// New tests added for gomarkdown
		"Entities",
	}
)

func TestReference(t *testing.T) {
	files := append(refFiles, "Hard-wrapped paragraphs with list-like lines")
	doTestsReference(t, files, 0)
}

func TestReference_EXTENSION_NO_EMPTY_LINE_BEFORE_BLOCK(t *testing.T) {
	files := append(refFiles, "Hard-wrapped paragraphs with list-like lines no empty line before block")
	doTestsReference(t, files, parser.NoEmptyLineBeforeBlock)
}

// benchResultAnchor is an anchor variable to store the result of a benchmarked
// code so that the compiler can't optimize away the call to runMarkdown()
var benchResultAnchor string

func benchFile(b *testing.B, basename string) {
	params := TestParams{extensions: parser.CommonExtensions}
	filename := filepath.Join("testdata", basename+".text")
	inputBytes, err := os.ReadFile(filename)
	if err != nil {
		b.Errorf("Couldn't open '%s', error: %v\n", filename, err)
		return
	}

	test := string(inputBytes)
	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		benchResultAnchor = runMarkdown(test, params)
	}
}

func BenchmarkReferenceAmps(b *testing.B) {
	benchFile(b, "Amps and angle encoding")
}

func BenchmarkReferenceAutoLinks(b *testing.B) {
	benchFile(b, "Auto links")
}

func BenchmarkReferenceBackslashEscapes(b *testing.B) {
	benchFile(b, "Backslash escapes")
}

func BenchmarkReferenceBlockquotesWithCodeBlocks(b *testing.B) {
	benchFile(b, "Blockquotes with code blocks")
}

func BenchmarkReferenceCodeBlocks(b *testing.B) {
	benchFile(b, "Code Blocks")
}

func BenchmarkReferenceCodeSpans(b *testing.B) {
	benchFile(b, "Code Spans")
}

func BenchmarkIssue265(b *testing.B) {
	benchFile(b, "issue265-slow-binary")
}

func BenchmarkReferenceHardWrappedPara(b *testing.B) {
	benchFile(b, "Hard-wrapped paragraphs with list-like lines")
}
func BenchmarkReferenceHorizontalRules(b *testing.B) {
	benchFile(b, "Horizontal rules")
}
func BenchmarkReferenceInlineHTMLAdvances(b *testing.B) {
	benchFile(b, "Inline HTML (Advanced)")
}
func BenchmarkReferenceInlineHTMLSimple(b *testing.B) {
	benchFile(b, "Inline HTML (Simple)")
}
func BenchmarkReferenceInlineHTMLComments(b *testing.B) {
	benchFile(b, "Inline HTML comments")
}
func BenchmarkReferenceLinksInline(b *testing.B) {
	benchFile(b, "Links, inline style")
}
func BenchmarkReferenceLinksReference(b *testing.B) {
	benchFile(b, "Links, reference style")
}
func BenchmarkReferenceLinksShortcut(b *testing.B) {
	benchFile(b, "Links, shortcut references")
}
func BenchmarkReferenceLiterQuotesInTitles(b *testing.B) {
	benchFile(b, "Literal quotes in titles")
}

func BenchmarkReferenceMarkdownBasics(b *testing.B) {
	benchFile(b, "Markdown Documentation - Basics")
}

func BenchmarkReferenceMarkdownSyntax(b *testing.B) {
	benchFile(b, "Markdown Documentation - Syntax")
}

func BenchmarkReferenceNestedBlockquotes(b *testing.B) {
	benchFile(b, "Nested blockquotes")
}

func BenchmarkReferenceOrderedAndUnorderedLists(b *testing.B) {
	benchFile(b, "Ordered and unordered lists")
}

func BenchmarkReferenceStrongAndEm(b *testing.B) {
	benchFile(b, "Strong and em together")
}

func BenchmarkReferenceTabs(b *testing.B) {
	benchFile(b, "Tabs")
}

func BenchmarkReferenceTidyness(b *testing.B) {
	benchFile(b, "Tidyness")
}

func BenchmarkReference(b *testing.B) {
	params := TestParams{extensions: parser.CommonExtensions}
	files := append(refFiles, "Hard-wrapped paragraphs with list-like lines")
	var tests []string
	for _, basename := range files {
		filename := filepath.Join("testdata", basename+".text")
		inputBytes, err := os.ReadFile(filename)
		if err != nil {
			b.Errorf("Couldn't open '%s', error: %v\n", filename, err)
			continue
		}
		tests = append(tests, string(inputBytes))
	}
	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		for _, test := range tests {
			benchResultAnchor = runMarkdown(test, params)
		}
	}
}

// A reference label matches its definition after collapsing consecutive
// internal whitespace to a single space, as in CommonMark mode: the
// definition and the use may space the label differently.
func TestReferenceLabelWhitespace(t *testing.T) {
	doTestsParam(t, []string{
		"[foo][a  b]\n\n[a b]: /url\n",
		"<p><a href=\"/url\">foo</a></p>\n",

		"[foo][a b]\n\n[a  b]: /url\n",
		"<p><a href=\"/url\">foo</a></p>\n",

		"[a  b]\n\n[a b]: /url\n",
		"<p><a href=\"/url\">a  b</a></p>\n",

		"[foo][a\tb]\n\n[a b]: /url\n",
		"<p><a href=\"/url\">foo</a></p>\n",

		"![foo][a  b]\n\n[a b]: /img.png\n",
		"<p><img src=\"/img.png\" alt=\"foo\"></p>\n",
	}, TestParams{extensions: parser.CommonExtensions})

	// A whitespace-only label must not match an empty footnote [^].
	doTestsParam(t, []string{
		"[^] and [   ]\n\n[^]: fn text\n",
		"<p><sup class=\"footnote-ref\" id=\"fnref:\"><a href=\"#fn:\">1</a></sup> and [   ]</p>\n\n" +
			"<div class=\"footnotes\">\n\n<hr>\n\n<ol>\n<li id=\"fn:\">fn text</li>\n</ol>\n\n</div>\n",
	}, TestParams{extensions: parser.CommonExtensions | parser.Footnotes})
}

// A footnote definition and a link reference definition may share a
// label: [^x] resolves to the footnote and [x] to the link, whichever
// definition comes first, and neither resolves to the other kind.
func TestFootnoteAndReferenceSameLabel(t *testing.T) {
	footnote := "<sup class=\"footnote-ref\" id=\"fnref:x\"><a href=\"#fn:x\">1</a></sup>"
	list := "\n<div class=\"footnotes\">\n\n<hr>\n\n<ol>\n<li id=\"fn:x\">footnote</li>\n</ol>\n\n</div>\n"
	doTestsParam(t, []string{
		"Text[^x] [link][x] [x]\n\n[^x]: footnote\n[x]: http://ref\n",
		"<p>Text" + footnote + " <a href=\"http://ref\">link</a> <a href=\"http://ref\">x</a></p>\n" + list,

		"Text[^x] [link][x] [x]\n\n[x]: http://ref\n[^x]: footnote\n",
		"<p>Text" + footnote + " <a href=\"http://ref\">link</a> <a href=\"http://ref\">x</a></p>\n" + list,

		"[x] and Text[^x]\n\n[^x]: footnote\n",
		"<p>[x] and Text" + footnote + "</p>\n" + list,

		"[x] and Text[^x]\n\n[x]: http://ref\n",
		"<p><a href=\"http://ref\">x</a> and Text[^x]</p>\n",
	}, TestParams{extensions: parser.CommonExtensions | parser.Footnotes})
}

// A reference destination in angle brackets may contain spaces, like the
// inline form [foo](</my uri>) and CommonMark mode: the brackets, not
// whitespace, delimit it.
func TestReferenceAngleDestinationWithSpaces(t *testing.T) {
	doTestsParam(t, []string{
		"[foo][bar]\n\n[bar]: </my uri>\n",
		"<p><a href=\"/my uri\">foo</a></p>\n",

		"[foo][bar]\n\n[bar]: </my uri> \"title\"\n",
		"<p><a href=\"/my uri\" title=\"title\">foo</a></p>\n",

		"[bar]\n\n[bar]: <https://example.com/x y> (title)\n",
		"<p><a href=\"https://example.com/x y\" title=\"title\">bar</a></p>\n",

		"![foo][bar]\n\n[bar]: <my image.png> 'title'\n",
		"<p><img src=\"my image.png\" alt=\"foo\" title=\"title\"></p>\n",

		// An unclosed bracket is not a definition, even with a trailing backslash.
		"[foo][bar]\n\n[bar]: </my uri\n",
		"<p>[foo][bar]</p>\n\n<p>[bar]: &lt;/my uri</p>\n",

		"[foo][bar]\n\n[bar]: </my uri\\\nx>\n",
		"<p>[foo][bar]</p>\n\n<p>[bar]: </my uri\\\nx></p>\n",
	}, TestParams{extensions: parser.CommonExtensions})
}
