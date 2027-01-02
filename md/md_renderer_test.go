package md

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gomarkdown/markdown"
	"github.com/gomarkdown/markdown/ast"
	"github.com/gomarkdown/markdown/parser"
)

func TestRenderDocument(t *testing.T) {
	source := []byte("# title\n* aaa\n* bbb\n* ccc")
	input := markdown.Parse(source, nil)
	expected := "# title\n\n* aaa\n* bbb\n* ccc\n\n"
	testRendering(t, input, expected)
}

func TestRenderListFollowedByHeadingRoundTrip(t *testing.T) {
	source := []byte("# Header1\n* list item\n\n# Header2\n")
	p := parser.NewWithExtensions(parser.CommonExtensions)
	input := p.Parse(source)

	expected := "# Header1\n\n* list item\n\n# Header2\n\n"
	testRendering(t, input, expected)

	output := markdown.Render(input, NewRenderer())
	p = parser.NewWithExtensions(parser.CommonExtensions)
	roundTripped := p.Parse(output)
	if len(input.GetChildren()) != len(roundTripped.GetChildren()) {
		t.Fatalf("round-trip changed top-level node count: got %d, want %d\n%s",
			len(roundTripped.GetChildren()), len(input.GetChildren()), output)
	}
}

func TestRenderText(t *testing.T) {
	var input ast.Node = &ast.Text{Leaf: ast.Leaf{Literal: []byte(string("Hello"))}}
	expected := "Hello"
	testRendering(t, input, expected)
}

// testSameHTML renders source to Markdown, reparses it and checks that it still
// means the same by comparing the HTML of both.
func testSameHTML(t *testing.T, newParser func() *parser.Parser, source string, opts ...RendererOpt) string {
	t.Helper()
	output := markdown.Render(newParser().Parse([]byte(source)), NewRenderer(opts...))
	want := markdown.ToHTML([]byte(source), newParser(), nil)
	got := markdown.ToHTML(output, newParser(), nil)
	if string(got) != string(want) {
		t.Errorf("rendered %q as %q\nHTML: %q\nwant: %q", source, output, got, want)
	}
	return string(output)
}

var (
	testLegacyParser = func() *parser.Parser { return parser.NewWithExtensions(parser.CommonExtensions) }
	testParsers      = map[string]func() *parser.Parser{"legacy": testLegacyParser, "commonmark": parser.NewCommonMark}
)

func TestRenderTextEscaping(t *testing.T) {
	for _, source := range []string{
		"\\*x\\*\n", "\\_x\\_\n", "\\`x\\`\n", "\\[a\\](b)\n", "a\\\\b\n",
		"\\# x\n", "\\- x\n", "\\+ x\n", "\\> x\n", "1\\. foo\n", "1\\) foo\n", "\\---\n",
		"&lt;script&gt;alert(1)&lt;/script&gt;\n", "\\<b>\n", "_a*b_\n", "*a\\*b*\n",
		"a\\*b *c*\n",
	} {
		for name, p := range testParsers {
			t.Run(name+" "+source, func(t *testing.T) {
				testSameHTML(t, p, source)
			})
		}
	}

	for _, source := range []string{
		"\\![a](b)\n", "\\~~x\\~~\n", "\\&amp;\n", "\\&amp; \\&#35;\n", "&amp;amp;\n", "\\$x\\$\n",
		// _ next to a symbol or a curly quote is not inside of a word
		"https://x.example/a_b_™\n", "“\\_a\\_”\n",
		// the link text is the URL, and a pair of dollars in it must not become math
		"https://x.example/a$x$b\n", "<https://x.example/a$x$b>\n", "<mailto:a$x$b@c.com>\n", "<mailto://a$x$b@c.com>\n",
	} {
		for name, p := range testParsers {
			t.Run(name+" "+source, func(t *testing.T) {
				testSameHTML(t, p, source)
			})
		}
	}

	// nothing to escape
	for _, source := range []string{
		"snake_case and a-b and 1.5 and a < b and C.\n",
		"-5 and +5 and 1.x\n",
		"AT&T and a & b and wow! [a](b)\n",
	} {
		for name, p := range testParsers {
			t.Run(name+" "+source, func(t *testing.T) {
				if got := testSameHTML(t, p, source); got != source+"\n" {
					t.Errorf("got %q, want %q", got, source+"\n")
				}
			})
		}
	}

	// the legacy parser only decodes escapes and entities in image descriptions
	source := "![a*b](c)\n"
	if got := testSameHTML(t, testLegacyParser, source); got != source+"\n" {
		t.Errorf("got %q, want %q", got, source+"\n")
	}
	testSameHTML(t, parser.NewCommonMark, source)
}

func TestRenderImageDescriptionEscapes(t *testing.T) {
	for _, source := range []string{
		"![Tom & Jerry \\&amp; \\[x\\] a\\\\b*c](d)\n",
		"![a \\[ b](c) and [d](e)\n",
		"![a \\` b](c) and `d`\n",
		"![a\\\\](c)\n",
		"$b ![a\\$](c)\n",
	} {
		if got := testSameHTML(t, testLegacyParser, source); got != source+"\n" {
			t.Errorf("got %q, want %q", got, source+"\n")
		}
		testSameHTML(t, parser.NewCommonMark, source)
	}
	testSameHTML(t, testLegacyParser, "| a |\n| --- |\n| ![b\\|c &amp; d](e) |\n")
}

func TestRenderLeadingColonInParagraph(t *testing.T) {
	for _, source := range []string{
		"\\: def\n",
		"\\: def tail\n",
		"x\n\n\\: def\n",
		"> \\: def\n",
		"- item\n\n  \\: def\n",
		"\\: def\n: real\n",
		"\\: def\n\nnext\n",
		"\\:  \ny\n",
	} {
		t.Run(source, func(t *testing.T) {
			testSameHTML(t, testLegacyParser, source)
		})
	}

	// A colon without following whitespace is not a definition list item.
	if got := testSameHTML(t, testLegacyParser, "\\:def\n"); got != ":def\n\n" {
		t.Errorf("rendered %q as %q, want %q", "\\:def\n", got, ":def\n\n")
	}
	// A colon at the end of the line stays unescaped.
	if got := testSameHTML(t, testLegacyParser, "\\:\n"); got != ":\n\n" {
		t.Errorf("rendered %q as %q, want %q", "\\:\n", got, ":\n\n")
	}
	// CommonMark has no DefinitionLists extension, so it is left as text.
	if got := testSameHTML(t, parser.NewCommonMark, "\\: def\n"); got != ": def\n\n" {
		t.Errorf("CommonMark rendered %q as %q, want %q", "\\: def\n", got, ": def\n\n")
	}
	// CommonMark also leaves a colon at the end of the line unescaped.
	if got := testSameHTML(t, parser.NewCommonMark, "\\:\n"); got != ":\n\n" {
		t.Errorf("CommonMark rendered %q as %q, want %q", "\\:\n", got, ":\n\n")
	}
	// A Softbreak node is written as a newline, not a space, so a colon
	// directly before it does not need escaping.
	para := &ast.Paragraph{}
	ast.AppendChild(para, &ast.Text{Leaf: ast.Leaf{Literal: []byte(":")}})
	ast.AppendChild(para, &ast.Softbreak{})
	ast.AppendChild(para, &ast.Text{Leaf: ast.Leaf{Literal: []byte("y")}})
	testRendering(t, para, ":\ny\n\n")
	// The legacy parser keeps the soft break in the next Text node, and md
	// joins that newline to a space, so the colon needs the escape there.
	if got := string(markdown.Render(testLegacyParser().Parse([]byte("\\:\ny\n")), NewRenderer())); got != "\\: y\n\n" {
		t.Errorf("legacy rendered %q as %q, want %q", "\\:\ny\n", got, "\\: y\n\n")
	}
}

func TestRenderStrong(t *testing.T) {
	var input ast.Node = &ast.Strong{}
	ast.AppendChild(input, &ast.Text{Leaf: ast.Leaf{Literal: []byte(string("Hello"))}})
	expected := "**Hello**"
	testRendering(t, input, expected)
}

func TestRenderHeading(t *testing.T) {
	var input ast.Node = &ast.Heading{Level: 3}
	ast.AppendChild(input, &ast.Text{Leaf: ast.Leaf{Literal: []byte(string("Hello"))}})
	expected := "### Hello\n\n"
	testRendering(t, input, expected)
}

func TestRenderHeadingID(t *testing.T) {
	source := []byte("# T {#myid}\n")
	input := parser.NewWithExtensions(parser.CommonExtensions).Parse(source)
	expected := "# T {#myid}\n\n"
	testRendering(t, input, expected)
}

func TestRenderCommonMarkMultiLineHeadingAutoID(t *testing.T) {
	newParser := func() *parser.Parser {
		return parser.NewCommonMarkWithExtensions(parser.CommonMarkExtensions)
	}
	for _, source := range []string{
		"one  \ntwo\n===\n",
		"one\\\n*two*\n---\n",
		"one <b\nclass=\"x\">two</b>\n===\n",
	} {
		testSameHTML(t, newParser, source)
	}
}

func TestRenderEmph(t *testing.T) {
	var input ast.Node = &ast.Emph{}
	ast.AppendChild(input, &ast.Text{Leaf: ast.Leaf{Literal: []byte(string("Hello"))}})
	expected := "*Hello*"
	testRendering(t, input, expected)
}

func TestRenderDel(t *testing.T) {
	var input ast.Node = &ast.Del{}
	ast.AppendChild(input, &ast.Text{Leaf: ast.Leaf{Literal: []byte(string("Hello"))}})
	expected := "~~Hello~~"
	testRendering(t, input, expected)
}

func TestRenderLink(t *testing.T) {
	var input ast.Node = &ast.Link{Title: []byte(string("Hello")), Destination: []byte(string("hello.io"))}
	ast.AppendChild(input, &ast.Text{Leaf: ast.Leaf{Literal: []byte(string("Hello World !"))}})
	expected := "[Hello World !](hello.io \"Hello\")"
	testRendering(t, input, expected)
}

func TestRenderImage(t *testing.T) {
	var input ast.Node = &ast.Image{Title: []byte(string("Hello")), Destination: []byte(string("hello.io"))}
	ast.AppendChild(input, &ast.Text{Leaf: ast.Leaf{Literal: []byte(string("Hello World !"))}})
	expected := "![Hello World !](hello.io \"Hello\")"
	testRendering(t, input, expected)
}

func TestRenderTitleQuotes(t *testing.T) {
	titleOf := func(n ast.Node) []byte {
		var title []byte
		ast.WalkFunc(n, func(node ast.Node, entering bool) ast.WalkStatus {
			switch node := node.(type) {
			case *ast.Link:
				title = node.Title
			case *ast.Image:
				title = node.Title
			}
			return ast.GoToNext
		})
		return title
	}
	for _, source := range []string{
		"[a](b 'c\"d')\n",
		"![a](b 'c\"d')\n",
		"[a][r]\n\n[r]: /u 'c\"d'\n",
	} {
		for name, p := range map[string]func() *parser.Parser{"legacy": parser.New, "commonmark": parser.NewCommonMark} {
			output := markdown.Render(p().Parse([]byte(source)), NewRenderer())
			if got := titleOf(p().Parse(output)); string(got) != `c"d` {
				t.Errorf("%s: rendered %q as %q; got title %q", name, source, output, got)
			}
		}
	}

	// both kinds of quotes can only be written with a backslash
	input := &ast.Link{Title: []byte(`c"d'e`), Destination: []byte("b")}
	output := markdown.Render(input, NewRenderer())
	if got := titleOf(parser.NewCommonMark().Parse(append([]byte("["+"a"), output[1:]...))); string(got) != `c"d'e` {
		t.Errorf("rendered as %q; got title %q", output, got)
	}
}

// testSameHTMLLinkModes calls testSameHTML with links rendered inline and in
// the footer.
func testSameHTMLLinkModes(t *testing.T, newParser func() *parser.Parser, source string) {
	t.Helper()
	for _, footer := range []bool{false, true} {
		name := source + " inline"
		if footer {
			name = source + " footer"
		}
		t.Run(name, func(t *testing.T) {
			testSameHTML(t, newParser, source, WithRenderInFooter(footer))
		})
	}
}

func TestRenderCommonMarkTitleEscapes(t *testing.T) {
	for _, source := range []string{
		`[link](/page "C:\\docs\\")`,
		`![image](/image.png "C:\\docs\\")`,
		`[link](/page "&amp;amp; &#38;copy;")`,
		`![image](/image.png "&amp;quot;")`,
		`[link](/page "literal \\* and \\&amp;")`,
		`[link](/page 'a"b\\c')`,
		`[link](/page "a\"b'c\\d")`,
		`[link](/page "")`,
		`![image](/image.png "")`,
		"[link][ref]\n\n[ref]: /page \"\"\n",
		`[link](/page "ordinary title")`,
		"[link][ref]\n\n[ref]: /page \"C:\\\\docs\\\\\"\n",
		"[link][ref]\n\n[ref]: /page \"&amp;amp;\"\n",
	} {
		testSameHTMLLinkModes(t, parser.NewCommonMark, source)
	}
}

func TestRenderLegacyTitleEscapes(t *testing.T) {
	for _, source := range []string{
		`[link](/page "C:\\docs\\")`,
		`![image](/image.png "C:\\docs\\")`,
		`[link](/page "&amp;amp; &#38;copy;")`,
		`![image](/image.png "&amp;quot;")`,
		`[link](/page "b\"c'd")`,
		`[link](/page 'b"c\'d')`,
		"| a | b |\n| --- | --- |\n| [link](/page \"a\\|b\\\"c'd\") | kept |\n",
		// the parser decodes the title, so a literal entity is escaped again
		`[link](/page "x &amp; y")`,
		`[link](/page "a\&amp;b")`,
		`[link](/page "C:\dir")`,
		`[link](/page "a\"b'c")`,
	} {
		testSameHTMLLinkModes(t, testLegacyParser, source)
	}
}

// Runs of up to 12 * on each side of a word parse as stacks of emphasis and
// strong up to 6 deep, with leftover * as text, next to a word or not.
func TestRenderStackedEmphasisRoundTrips(t *testing.T) {
	for name, newParser := range testParsers {
		t.Run(name, func(t *testing.T) {
			for open := 1; open <= 12; open++ {
				for close := 1; close <= 12; close++ {
					for _, around := range [][2]string{{"", ""}, {"foo", "baz"}, {"foo", ""}, {"", "baz"}, {"foo ", " baz"}} {
						source := around[0] + strings.Repeat("*", open) + "bar" + strings.Repeat("*", close) + around[1] + "\n"
						testSameHTML(t, newParser, source)
					}
				}
			}
		})
	}
}

// Cases found by rendering the CommonMark spec examples and fuzzed input back
// to Markdown.
func TestRenderRoundTrips(t *testing.T) {
	both := []string{
		"```\n```\n",               // empty fenced code block
		"### foo \\###\n",          // escaped closing sequence
		"## foo #\\##\n",           //
		"# C\\#\n",                 // without SpaceHeadings # is stripped without a space
		"*_foo_*\n",                // emphasis in emphasis
		"_*foo*_\n",                //
		"**_foo_**\n",              // emphasis in strong
		"*__foo__*\n",              // strong in emphasis
		"_**foo**_\n",              //
		"***foo***\n",              //
		"**__foo__**\n",            // strong in strong
		"__**foo**__\n",            //
		"*__a__*_b_\n",             // strong in emphasis next to emphasis
		"foo***bar***\n",           // strong in emphasis after a word
		"***bar***baz\n",           //
		"foo***bar***baz\n",        // strong in emphasis inside a word
		"*foo**bar***\n",           //
		"[x](/a\\>)\n",             // > in a destination
		"[x](/a\\<b)\n",            //
		"- a\n\n  ***\n- b\n",      // thematic break in a list item
		"* * a\n",                  // list at the start of a list item
		"- ---\n",                  // a thematic break, not a list
		"x\n\n- foo\n- ***\n\ny\n", //

		// strong in strong in strong inside a word
		"foo******bar******baz\n",
		"foo******bar*********baz\n",
	}
	for name, newParser := range testParsers {
		t.Run(name, func(t *testing.T) {
			for _, source := range both {
				testSameHTMLLinkModes(t, newParser, source)
			}
		})
	}
	for _, source := range []string{
		"### foo ###     \n",                // trailing # after spaces is text
		"[foo][ref\\[]\n\n[ref\\[]: /uri\n", // labels are in source form
		"[bar\\\\]: /uri\n\n[bar\\\\]\n",    //
		"[foo]:\n\n[foo]\n",                 // definition without destination
		"<https://example.com/\\[\\>\n",     // autolink ending in >
		"\\\nb\n",                           // hard line break at the start of a paragraph
		"- \\\n",                            // and of a list item
		"a\\\n\\\nb\n",                      // two hard line breaks in a row
		"a\\\n \\\nb\n",                     // the second break is indented
		"> a  \n>  \\\n> b\n",               // and in a block quote
	} {
		testSameHTMLLinkModes(t, testLegacyParser, source)
	}
	for _, source := range []string{
		"- Foo\n- * * *\n", // - --- would be a thematic break
		"0. ok\n",          // list starting at 0
		"\\\n00\n",         // hard line break at the start of a paragraph
		"* *\n\t*\n",       // * * * would be a thematic break
		"0  \n0\n-\n",      // multi-line setext heading
		// a block marker that starts a multi-line setext heading stays escaped
		"1984\\. A  \nnovel\n===\n",
		"1984\\) A  \nnovel\n---\n",
		"\\- a\\\nb\n===\n",
		"\\+ a\\\nb\n---\n",
		"\\# a\\\nb\n===\n",
		"\\> a\\\nb\n===\n",
		"> 1984\\. A  \n> novel\n> ===\n",
		"a\\\n\\===\n",     // escaped setext underline after a hard line break
		"a  \n    ===\n",   // and one too indented to be an underline
		"> a\\\n===\n",     // and one in a lazy continuation line
		"<A0:\x7f>\n",      // control character in a destination
		"[x](<a\x01b>)\n",  //
		"~~~.\n",           // . is the language
		"``` .go x\n```\n", //
	} {
		testSameHTMLLinkModes(t, parser.NewCommonMark, source)
	}
}

func TestRenderLinkDestinations(t *testing.T) {
	sources := []string{
		`[l](/a\\b)`,
		`[l](docs\guide.md)`,
		`![i](docs\guide.png)`,
		"[l][r]\n\n[r]: docs\\guide.md\n",
		`[l](/a\(b)`,
		`[l](/a\)b)`,
		`[l](/a(b)c)`,
		`[l](\<a)`,
		`[l](<>)`,
		`[guide](<> "Coming soon")`,
		`![logo](<> "Company logo")`,
		`[l](</a b>)`,
		`[show](<Concert &#39;26.pdf>)`,
		`[show](<Concert&#12;&#39;26.pdf>)`,
		`[show](<Concert&#13;&#39;26.pdf>)`,
		`![logo](<my &quot;cover&quot;.png> "Caption")`,
		`![i](/a\(b "t")`,
		"[l][r]\n\n[r]: /a\\(b\n",
		"[l][r]\n\n[r]: </a b>\n",
		// an empty destination is written as <>, or a title or the next line
		// would be taken as the destination
		"[l][r]\n\n[r]: <>\n",
		"[l][r]\n\n[r]: <> \"t\"\n",
		"[l][r]\n\n[r]: <>\n[s]: /v\n\n[m][s]\n",
		"[l][r]\n\n[r]: <>\n\n/x\n",
	}
	for name, newParser := range testParsers {
		t.Run(name, func(t *testing.T) {
			for _, source := range sources {
				testSameHTMLLinkModes(t, newParser, source)
			}
		})
	}
	// an entity is decoded, and a literal one is escaped when written again
	for _, source := range []string{
		`[l](/a&amp;amp;b)`,
		`![i](/a&amp;amp;b)`,
		"[l][r]\n\n[r]: /a&amp;amp;b\n",
		`[l](/a\&amp;b)`,
		`![i](/a\&amp;b)`,
		"[l][r]\n\n[r]: /a\\&amp;b\n",
		"x https://a.org/a\\&amp;b\n",
	} {
		for name, newParser := range testParsers {
			t.Run(name+" "+source, func(t *testing.T) {
				testSameHTMLLinkModes(t, newParser, source)
			})
		}
	}
	// an '&' that starts no entity stays as it is
	testRendering(t, testLegacyParser().Parse([]byte("[l](/?a=1&b=2)\n")), "[l](/?a=1&b=2)\n\n")
	// a legacy destination ending in " (...)" must escape its parens so it isn't
	// re-parsed as a parenthesized title
	for _, source := range []string{`[t](</u (a)>)`, `[t](/u \(a\))`, `[t](</u (a) (b)>)`} {
		testSameHTML(t, testLegacyParser, source)
	}
}

// A CommonMark destination with spaces doesn't come from the parser, which
// percent-encodes them, but can be in a document made in code.
func TestRenderCommonMarkDestinationWithSpace(t *testing.T) {
	link := &ast.Link{Destination: []byte("/a b<c>")}
	ast.AppendChild(link, &ast.Text{Leaf: ast.Leaf{Literal: []byte("l")}})
	para := &ast.Paragraph{}
	ast.AppendChild(para, link)
	doc := &ast.Document{CommonMark: true}
	ast.AppendChild(doc, para)
	output := markdown.Render(doc, NewRenderer())
	got := markdown.ToHTML(output, parser.NewCommonMark(), nil)
	if want := `<p><a href="/a%20b%3Cc%3E">l</a></p>` + "\n"; string(got) != want {
		t.Errorf("rendered as %q; got %q, want %q", output, got, want)
	}
}

// The legacy parser doesn't take a reference definition with no
// destination, so such a link stays inline. One with spaces in its
// destination can go to the footer between angle brackets.
func TestRenderLegacyFooterFallback(t *testing.T) {
	for _, source := range []string{`[l]()`} {
		output := testSameHTML(t, testLegacyParser, source, WithRenderInFooter(true))
		if strings.Contains(output, "]:") {
			t.Errorf("rendered %q with a definition: %q", source, output)
		}
	}
	// Legacy destinations with spaces and unbalanced parentheses still round-trip.
	for _, source := range []string{`[l](/a b\)c)`, `[l](/a b\(c)`} {
		testSameHTML(t, testLegacyParser, source)
		testSameHTML(t, testLegacyParser, source, WithRenderInFooter(true))
	}
}

func TestRenderFooterMultilineTitle(t *testing.T) {
	const source = "[doc](/a \"One\nTwo\") and [site](/b \"Single\")"
	footer := WithRenderInFooter(true)
	legacy := testSameHTML(t, testLegacyParser, source, footer)
	if strings.Contains(legacy, "[doc]:") || !strings.Contains(legacy, "[site]:") {
		t.Errorf("only the single-line title should go in the legacy footer: %q", legacy)
	}
	commonMark := testSameHTML(t, parser.NewCommonMark, source, footer)
	if !strings.Contains(commonMark, "[doc]:") || !strings.Contains(commonMark, "[site]:") {
		t.Errorf("both titles should go in the CommonMark footer: %q", commonMark)
	}
}

func TestRenderCode(t *testing.T) {
	input := &ast.Code{}
	input.Literal = []byte(string("val x : Int = 42"))
	expected := "`val x : Int = 42`"
	testRendering(t, input, expected)
}

// testCodeRoundTrip renders a code node with the given literal, reparses the
// output and checks that it is exactly one code span holding want.
func testCodeRoundTrip(t *testing.T, p *parser.Parser, literal, want string) {
	t.Helper()
	input := &ast.Code{Leaf: ast.Leaf{Literal: []byte(literal)}}
	output := markdown.Render(input, NewRenderer())
	var codes []string
	ast.WalkFunc(markdown.Parse(output, p), func(node ast.Node, entering bool) ast.WalkStatus {
		if code, ok := node.(*ast.Code); ok && entering {
			codes = append(codes, string(code.Literal))
		}
		return ast.GoToNext
	})
	if len(codes) != 1 || codes[0] != want {
		t.Fatalf("rendered %q as %q; parsed code literals: %q, want %q", literal, output, codes, want)
	}
}

func TestRenderCodeRoundTrip(t *testing.T) {
	for _, literal := range []string{
		"plain code", "a`b", "a``b", "a`b``c", "`code", "code`", "`", "``",
		" code ", "  code  ", "   ", " a", "a ", "` ", " `",
	} {
		t.Run(literal, func(t *testing.T) {
			testCodeRoundTrip(t, parser.NewCommonMark(), literal, literal)
		})
	}
}

// CommonMark turns line endings in a code span into spaces, so that is the
// most that can survive. A literal ending in a line ending also loses that
// trailing space: padding after it is stripped as the next line's indentation.
func TestRenderCodeRoundTripNewlines(t *testing.T) {
	for _, tt := range []struct{ literal, want string }{
		{"a\nb", "a b"},
		{"a``\nb", "a`` b"},
		{"\na ", " a "},
		{" a\n", " a"},
		{"\na\n", " a"},
	} {
		t.Run(tt.literal, func(t *testing.T) {
			testCodeRoundTrip(t, parser.NewCommonMark(), tt.literal, tt.want)
		})
	}
}

// The legacy parser trims spaces at the edges of a code span, so those can't
// round trip. It also treats a multi-line span with a 3 backtick delimiter as
// a code block.
func TestRenderCodeRoundTripLegacy(t *testing.T) {
	for _, literal := range []string{
		"plain code", "a`b", "a``b", "a`b``c", "`code", "code`", "`", "``",
		"a\nb", "a``\nb", "a`b``\nc", "\na\n",
	} {
		t.Run(literal, func(t *testing.T) {
			testCodeRoundTrip(t, parser.New(), literal, literal)
		})
	}
}

// The delimiter doesn't get longer than needed: 3 backticks or more could open
// a fence, and the emphasis scanner pairs single backticks.
func TestRenderCodeShortestDelimiter(t *testing.T) {
	testSameHTML(t, testLegacyParser, "`b\n```\n`\n")
	testSameHTML(t, testLegacyParser, "*see ` `` * ` now*\n")
	testRendering(t, &ast.Code{Leaf: ast.Leaf{Literal: []byte("a``b")}}, "`a``b`")
	testRendering(t, &ast.Code{Leaf: ast.Leaf{Literal: []byte("a`b``c")}}, "````a`b``c````")
}

func TestRenderCodeEmpty(t *testing.T) {
	testRendering(t, &ast.Code{}, "")
}

func TestRenderCodeBlock(t *testing.T) {
	input := &ast.CodeBlock{Info: []byte(string("scala"))}
	input.Literal = []byte(string("val x : Int = 42"))
	expected := "\n```scala\nval x : Int = 42\n```\n\n"
	testRendering(t, input, expected)
}

func TestRenderCodeBlockFence(t *testing.T) {
	for _, source := range []string{
		"````\n```\nx\n```\n````\n",
		"    a\n    ```\n    b\n",
	} {
		for name, p := range map[string]func() *parser.Parser{"legacy": parser.New, "commonmark": parser.NewCommonMark} {
			doc := p().Parse([]byte(source))
			want := ast.GetFirstChild(doc).(*ast.CodeBlock).Literal
			output := markdown.Render(doc, NewRenderer())
			children := p().Parse(output).GetChildren()
			if len(children) != 1 {
				t.Fatalf("%s: rendered %q as %q; got %d blocks", name, source, output, len(children))
			}
			if got := children[0].(*ast.CodeBlock).Literal; string(got) != string(want) {
				t.Errorf("%s: rendered %q as %q; got literal %q, want %q", name, source, output, got, want)
			}
		}
	}
}

func TestRenderCodeBlockInfo(t *testing.T) {
	for _, tt := range []struct{ info, expected string }{
		{"go", "\n```go\nz\n```\n\n"},
		{".go", "\n```go\nz\n```\n\n"},
		{" go title=x ", "\n```go title=x\nz\n```\n\n"},
		{"a`b", "\n~~~a`b\nz\n~~~\n\n"},
	} {
		input := &ast.CodeBlock{Info: []byte(tt.info), Leaf: ast.Leaf{Literal: []byte("z\n")}}
		testRendering(t, input, tt.expected)
	}

	input := parser.NewCommonMark().Parse([]byte("~~~ a`b\nz\n~~~\n"))
	output := markdown.Render(input, NewRenderer())
	reparsed := parser.NewCommonMark().Parse(output)
	code, ok := ast.GetFirstChild(reparsed).(*ast.CodeBlock)
	if !ok || string(code.Info) != "a`b" {
		t.Errorf("rendered as %q, which doesn't keep the info string", output)
	}
}

func TestRenderCodeBlockInfoRoundTrip(t *testing.T) {
	for name, p := range testParsers {
		for _, source := range []string{
			"~~~ go title=\"&amp;lt;tag&amp;gt;\"\nz\n~~~\n",
			"~~~ go path=src&#92;*\nz\n~~~\n",
			"~~~ ~go `example`\nz\n~~~\n",
			"```\\{go}\nz\n```\n",
			"```\\{go\nz\n```\n",
			"```{code-cell} python\nz\n```\n",
		} {
			input := p().Parse([]byte(source))
			want := ast.GetFirstChild(input).(*ast.CodeBlock)
			output := markdown.Render(input, NewRenderer())
			got, ok := ast.GetFirstChild(p().Parse(output)).(*ast.CodeBlock)
			if !ok || string(got.Info) != string(want.Info) || string(got.Literal) != string(want.Literal) {
				t.Errorf("%s: rendered %q as %q, which doesn't keep the code block and its info string", name, source, output)
			}
		}
	}
}

func TestRenderParagraph(t *testing.T) {
	input := &ast.Paragraph{}
	ast.AppendChild(input, &ast.Text{Leaf: ast.Leaf{Literal: []byte(string("Hello World !"))}})
	expected := "Hello World !\n\n"
	testRendering(t, input, expected)
}

func TestRenderDoubleParagraph(t *testing.T) {
	input := markdown.Parse([]byte("Paragraph 1\n\nParagraph 2"), nil)

	expected := "Paragraph 1\n\nParagraph 2\n\n"

	testRendering(t, input, expected)
}

func TestRenderCodeWithParagraph(t *testing.T) {
	input := markdown.Parse([]byte("```\nnpm run build\nnpm run test:e2e:dev\n```"), nil)

	expected := "\n```\nnpm run build\nnpm run test:e2e:dev\n```\n\n"

	testRendering(t, input, expected)
}

func TestRenderHTMLSpan(t *testing.T) {
	input := &ast.HTMLSpan{}
	input.Literal = []byte(string("hello"))
	expected := "hello"
	testRendering(t, input, expected)
}

func TestRenderHTMLBlock(t *testing.T) {
	input := &ast.HTMLBlock{}
	input.Literal = []byte(string("hello"))
	expected := "\nhello\n\n"
	testRendering(t, input, expected)
}

func TestRenderList(t *testing.T) {
	source := []byte("* aaa\n* bbb\n* ccc\n* ddd\n")
	input := markdown.Parse(source, nil)
	expected := "* aaa\n* bbb\n* ccc\n* ddd\n\n"
	testRendering(t, input, expected)

	source = []byte("+ aaa\n+ bbb\n+ ccc\n+ ddd\n")
	input = markdown.Parse(source, nil)
	expected = "+ aaa\n+ bbb\n+ ccc\n+ ddd\n\n"
	testRendering(t, input, expected)

	source = []byte("- aaa\n- bbb\n- ccc\n- ddd\n")
	input = markdown.Parse(source, nil)
	expected = "- aaa\n- bbb\n- ccc\n- ddd\n\n"
	testRendering(t, input, expected)

	source = []byte("- aaa\n-\n- bbb\n")
	input = markdown.Parse(source, nil)
	expected = "- aaa\n- \n- bbb\n\n"
	testRendering(t, input, expected)

	source = []byte("1. aaa\n2. bbb\n3. ccc\n4. ddd\n")
	input = markdown.Parse(source, nil)
	expected = "1. aaa\n2. bbb\n3. ccc\n4. ddd\n\n"
	testRendering(t, input, expected)

	source = []byte("1. aaa\n1. bbb\n1. ccc\n1. ddd\n")
	input = markdown.Parse(source, nil)
	expected = "1. aaa\n2. bbb\n3. ccc\n4. ddd\n\n"
	testRendering(t, input, expected)

	source = []byte("1. aaa\n3. bbb\n8. ccc\n1. ddd\n")
	input = markdown.Parse(source, nil)
	expected = "1. aaa\n2. bbb\n3. ccc\n4. ddd\n\n"
	testRendering(t, input, expected)

	source = []byte("* aaa\n    * aaa1\n    * aaa2\n* bbb\n* ccc\n* ddd\n")
	input = markdown.Parse(source, nil)
	expected = "* aaa\n    * aaa1\n    * aaa2\n* bbb\n* ccc\n* ddd\n\n"
	testRendering(t, input, expected)

	source = []byte("* aaa\n    * aaa1\n\n")
	input = markdown.Parse(source, nil)
	expected = "* aaa\n    * aaa1\n\n"
	testRendering(t, input, expected)

	source = []byte("* aaa\n    * aaa1\n        * aaa1.1\n\n")
	input = markdown.Parse(source, nil)
	expected = "* aaa\n    * aaa1\n        * aaa1.1\n\n"
	testRendering(t, input, expected)

	source = []byte("1. aaa\n    1. aaa1\n\n")
	input = markdown.Parse(source, nil)
	expected = "1. aaa\n    1. aaa1\n\n"
	testRendering(t, input, expected)

	source = []byte("1. aaa\n    1. aaa1\n        1. aaa1.1\n\n")
	input = markdown.Parse(source, nil)
	expected = "1. aaa\n    1. aaa1\n        1. aaa1.1\n\n"
	testRendering(t, input, expected)

	source = []byte("This is an [example](https://example.com) and another [website](https://github.com).")
	input = markdown.Parse(source, nil)
	rendererOpts := []RendererOpt{WithRenderInFooter(true)}
	expected = "This is an [example] and another [website].\n\n\n[example]: https://example.com\n[website]: https://github.com\n"
	testRendering(t, input, expected, rendererOpts...)
}

func TestRenderListItemBlocks(t *testing.T) {
	for _, source := range []string{
		"* a\n\n    para2\n\n* c\n",
		"* a\n\n    ```\n    x\n\n    y\n    ```\n* c\n",
		"* a\n    * n\n\n    tail\n",
		"* a\n\n* b\n",
		"1. a\n\n    b\n\n2. c\n",
		"* a\n\n    * n\n\n        deep\n\n    tail\n\n* b\n",
		"* a\n\n    <div>x</div>\n\n* b\n",
	} {
		for name, p := range testParsers {
			t.Run(name+" "+source, func(t *testing.T) {
				testSameHTML(t, p, source)
			})
		}
	}
	testSameHTML(t, parser.NewCommonMark, "1. Build\n   ***\n   Test\n")
	testSameHTML(t, parser.NewCommonMark, "* a\n  ___\n* b\n")
	testSameHTML(t, parser.NewCommonMark, "100. a\n\n     b\n")
}

func TestRenderDefinitionList(t *testing.T) {
	for _, source := range []string{
		"Term\n: def\n",
		"T1\n: d1\n\nT2\n: d2\n",
		"T\n: d1\n: d2\n",
		"T\n\n: d\n\n    para\n",
		"*T*\n: *d*\n\nafter\n",
	} {
		t.Run(source, func(t *testing.T) {
			testSameHTML(t, testLegacyParser, source)
		})
	}
	testRendering(t, testLegacyParser().Parse([]byte("Term\n: def\n")), "Term\n: def\n\n")
}

func TestRenderFootnotes(t *testing.T) {
	footnotes := func() *parser.Parser {
		return parser.NewWithExtensions(parser.CommonExtensions | parser.Footnotes)
	}
	for _, source := range []string{
		"a[^1]\n\n[^1]: note\n",
		"a[^x] b[^y] c[^x]\n\n[^x]: *one*\n\n[^y]: two\n",
		"a[^long-id]\n\n[^long-id]: para\n\n    more\n\n    * list\n\nafter\n",
		"a^[inline note]\n",
		"* item[^1]\n\n[^1]: note\n",
	} {
		t.Run(source, func(t *testing.T) {
			testSameHTML(t, footnotes, source)
		})
	}
	for _, source := range []string{
		"[1](/guide) note[^1]\n\n[^1]: details\n",
		"[Docs](/guide) note[^docs]\n\n[^docs]: details\n",
		"[ref](/guide) note^[ref]\n",
		"[doc](/a) [doc](/b) note[^doc-2]\n\n[^doc-2]: details\n",
	} {
		testSameHTML(t, footnotes, source, WithRenderInFooter(true))
	}
	input := footnotes().Parse([]byte("a[^1]\n\n[^1]: note\n"))
	testRendering(t, input, "a[^1]\n\n[^1]: note\n\n")
	input = footnotes().Parse([]byte("a^[Hello, world.]\n"))
	testRendering(t, input, "a[^Hello-world]\n\n[^Hello-world]: Hello, world.\n\n")
}

func TestRenderLinksInFooter(t *testing.T) {
	footer := WithRenderInFooter(true)
	for _, source := range []string{
		"[*a*](u)\n",
		"[`a`](u)\n",
		"[![i](s)](u)\n",
		"[](u)\n",
		"[ ](u)\n",
		"[link](x) [ ](y)\n",
		"x [a](u \"t\") y\n",
		"[a](u)(y)\n",
		"[a](u): y\n",
		"[a\\]b](u)\n",
		"[a][r] and [r]\n\n[r]: /z\n",
	} {
		for name, p := range testParsers {
			t.Run(name+" "+source, func(t *testing.T) {
				testSameHTML(t, p, source, footer)
			})
		}
	}
	input := parser.NewCommonMark().Parse([]byte("[*a*](u)\n"))
	testRendering(t, input, "[*a*]\n\n\n[*a*]: u\n", footer)
}

func TestRenderLinksInFooterLabelLength(t *testing.T) {
	footer := WithRenderInFooter(true)
	label := strings.Repeat("界", 999)
	// A label of 999 characters fits, but a suffix to avoid a collision does not.
	input := parser.NewCommonMark().Parse([]byte("[" + label + "](x)\n"))
	testRendering(t, input, "["+label+"]\n\n\n["+label+"]: x\n", footer)
	testSameHTML(t, parser.NewCommonMark, "["+label+"a](x)\n", footer)
	testSameHTML(t, parser.NewCommonMark, "["+label+"](x) ["+label+"](y)\n", footer)
}

func TestRenderShortcutReferenceBeforeLink(t *testing.T) {
	for name, p := range testParsers {
		t.Run(name, func(t *testing.T) {
			testSameHTML(t, p, "[a][] [b]\n\n[a]: /x\n[b]: /y\n")
		})
	}
}

// A fence on the first line of an item starts at the indent of the lines
// after it, so the code keeps its own indentation.
func TestRenderListItemStartingWithFence(t *testing.T) {
	for _, source := range []string{
		"- ```yaml\n  - name: a\n    value: b\n  ```\n- next\n",
		"1. ```\n   x\n     y\n   ```\n2. b\n",
		"- ~~~\n  x\n  ~~~\n\n- b\n",
		"- a\n  - ```\n    x\n      y\n    ```\n",
		"- a\n  1. ```go\n     x\n       y\n     ```\n",
		"- a\n\n  ```\n  x\n    y\n  ```\n\n- b\n",
		// a nested item on the first line that starts with a fence
		"- - ```go\n    x\n      y\n    ```\n- next\n",
		"1. - ```go\n     x\n     ```\n2. next\n",
	} {
		for name, p := range testParsers {
			t.Run(name+" "+source, func(t *testing.T) {
				testSameHTML(t, p, source)
			})
		}
	}
	testSameHTML(t, testLegacyParser, "T\n: - ```go\n    x\n    ```\n")
	// a definition term starting with a 3-backtick code span must not be padded
	testSameHTML(t, testLegacyParser, "``` ``a`` ```\n: def\n")
	testRendering(t, testLegacyParser().Parse([]byte("- ```\n  x\n  ```\n")), "-   ```\n    x\n    ```\n\n")
	testRendering(t, testLegacyParser().Parse([]byte("- - ```\n    x\n    ```\n")), "-   *   ```\n        x\n        ```\n\n")
}

// The legacy parser keeps a fenced block in the text of a tight list item. A
// blank line after it would make the list loose.
func TestRenderFenceInTightListItem(t *testing.T) {
	for _, source := range []string{
		"- a:\n  ```sh\n  x\n  ```\n  after\n- b\n",
		"1. a\n2. b:\n   ```\n   x\n   ```\n   *c* d\n3. e\n",
		"- ```\n  x\n  ```\n  after\n- b\n",
		"- a\n  ```\n  x\n  ```\n  ```\n  y\n  ```\n  after\n- b\n",
		"- a\n  ```\n  x\n  ```\n- after\n",
		"- a\n  ```\n  x\n  ```\n  - b\n- c\n",
		"- a\n  - b\n    ```\n    x\n    ```\n    after\n- c\n",
		// text that would start a list or heading if it wasn't escaped
		"- a\n  ```\n  x\n  ```\n  1\\. b\n- c\n",
		"- a\n  ```\n  x\n  ```\n  \\# b\n- c\n",
		"- a\n  ```\n  x\n  ```\n  \\: b\n- c\n",
		// a hard break
		"- a\n  ```\n  x\n  ```\n  \\\n  b\n- c\n",
		// loose
		"- a\n\n  ```\n  x\n  ```\n\n  after\n- b\n",
	} {
		for name, p := range testParsers {
			t.Run(name+" "+source, func(t *testing.T) {
				testSameHTML(t, p, source)
			})
		}
	}
	const start = "- a \n    ```\n    x\n    ```\n    "
	for source, want := range map[string]string{
		"```\n  y\n  ```\n  b": "```\n    y\n    ```\n    b",
		// only the line break right after the fence is dropped
		"`b`\n  c":               "`b` c",
		"<b>b</b>\n  c":          "<b>b</b> c",
		"`b`\n  ```\n  y\n  ```": "`b` \n    ```\n    y\n    ```",
	} {
		source = "- a\n  ```\n  x\n  ```\n  " + source + "\n- c\n"
		testRendering(t, testLegacyParser().Parse([]byte(source)), start+want+"\n- c\n\n")
	}
	testRendering(t, testLegacyParser().Parse([]byte("- a\n  ```\n  x\n  ```  \n  b\n- c\n")), start+"\\\n    b\n- c\n\n")
}

func TestRenderManyAmpersandsLinear(t *testing.T) {
	// Many '&' without ';' followed by a split text node must stay linear and
	// still escape an entity split across the boundary.
	source := strings.Repeat("&a ", 5000) + "\\&amp;\\*\n"
	testSameHTML(t, testLegacyParser, source)
	testSameHTML(t, parser.NewCommonMark, source)
}

func TestRenderListItemStartingWithBlockQuote(t *testing.T) {
	for _, source := range []string{
		"- > question\n  >\n  answer\n- next\n",
		"- > question\n  >\n  [ref]: /guide\n  [ref]\n",
		"1. > question\n   >\n   answer\n",
		"- - > question\n    >\n    answer\n",
		"- > a\n- next\n",
		"1. > a\n   >\n   > b\n2. next\n",
		"- > a\n  >\n  > b\n",
		"- - > a\n    >\n    > b\n- next\n",
		"- a\n  - > b\n    >\n    > c\n  - d\n",
		"- > ```go\n  > x\n  > ```\n",
	} {
		for name, p := range testParsers {
			t.Run(name+" "+source, func(t *testing.T) {
				testSameHTML(t, p, source)
			})
		}
	}
	for _, source := range []string{
		"- > question\n  >\n  <span>\n  hi\n  </span>\n- next\n",
		"- > question\n  >\n  <span/>\n- next\n",
		"- > question\n  >\n  line1\\\n  line2\n  ===\n- next\n",
	} {
		t.Run("commonmark "+source, func(t *testing.T) {
			testSameHTML(t, parser.NewCommonMark, source)
		})
	}
	cmExt := func() *parser.Parser {
		return parser.NewCommonMarkWithExtensions(parser.CommonMarkExtensions)
	}
	testSameHTML(t, cmExt, "- > question\n  >\n  | a |\n  | - |\n  | 1 |\n- next\n")
	testSameHTML(t, testLegacyParser, "term\n: > a\n  >\n  > b\n")
}

func TestRenderShortcutReferenceBeforeParenthesis(t *testing.T) {
	for _, source := range []string{
		"[a][] (b) c\n\n[a]: /x\n",
		"[a][] b (c)\n\n[a]: /x\n",
		"[a][]  \n(b)\n\n[a]: /x\n",
		"[a][]  \n[b]\n\n[a]: /x\n[b]: /y\n",
	} {
		for name, p := range testParsers {
			t.Run(name+" "+source, func(t *testing.T) {
				testSameHTML(t, p, source)
			})
		}
	}
	for name, p := range testParsers {
		t.Run(name+" footer", func(t *testing.T) {
			testSameHTML(t, p, "[a](/x) (b)\n", WithRenderInFooter(true))
		})
	}

	// citations, cross references and index entries of Mmark
	mmark := func() *parser.Parser { return parser.NewWithExtensions(parser.CommonExtensions | parser.Mmark) }
	for _, source := range []string{
		"[a][] (#b)\n\n[a]: /x\n",
		"[a][](#b)\n\n[a]: /x\n",
		"[a][] (!b)\n\n[a]: /x\n",
		"[a][] [@b]\n\n[a]: /x\n",
	} {
		t.Run("mmark "+source, func(t *testing.T) { testSameHTML(t, mmark, source) })
	}

	// the brackets are only there when they are needed
	testRendering(t, parser.NewCommonMark().Parse([]byte("[a](/x) (b)\n")), "[a] (b)\n\n\n[a]: /x\n", WithRenderInFooter(true))
	testRendering(t, testLegacyParser().Parse([]byte("[a][] (b)\n\n[a]: /x\n")), "[a][] (b)\n\n[a]: /x\n")
	testRendering(t, testLegacyParser().Parse([]byte("[a][]\n(b)\n\n[a]: /x\n")), "[a][] (b)\n\n[a]: /x\n")
	testRendering(t, testLegacyParser().Parse([]byte("[a][] b (c)\n\n[a]: /x\n")), "[a] b (c)\n\n[a]: /x\n")
}

func TestRenderLinksInFooterLabelCollisions(t *testing.T) {
	footer := WithRenderInFooter(true)
	for _, source := range []string{
		"[Straße](x) [STRASSE](y)\n",
		"[Straße](x) [STRASSE](x)\n",
		"[STRASSE](x) and [t][Straße]\n\n[Straße]: /z\n",
		"[a]: /one\n[A]: /two\n\n[a](/two)\n",
		"[Straße]: /one\n[STRASSE]: /two\n\n[Straße](/two)\n",
		"[a  b]: /x\n\n[a b](/x)\n",
		"[a  b]: /x\n\n[a b](/y)\n",
		"[a  b]: /x\n\n[t][a  b] and [a b](/y)\n",
		"[a](x) [a](y)\n",
		"[a](x) [A](y) [a](x) [a](y)\n",
		"[a](x \"t\") [a](x)\n",
		"[r](x) and [t][r]\n\n[r]: /z\n",
		"[r](/z) and [t][r]\n\n[r]: /z\n",
		"[![i](s)](x) [![j](s)](y)\n",
	} {
		for name, p := range testParsers {
			t.Run(name+" "+source, func(t *testing.T) {
				testSameHTML(t, p, source, footer)
			})
		}
	}

	// CommonMark treats a non-breaking space as part of the label.
	testSameHTML(t, parser.NewCommonMark, "[a\u00a0b](x) [a b](x)\n", footer)

	input := testLegacyParser().Parse([]byte("[a](x) [a](y) [a](x)\n"))
	testRendering(t, input, "[a][] [a][a-2] [a]\n\n\n[a-2]: y\n[a]: x\n", footer)

	// the label is free again in the next document
	r := NewRenderer(footer)
	markdown.Render(testLegacyParser().Parse([]byte("[a](x)\n")), r)
	got := string(markdown.Render(testLegacyParser().Parse([]byte("[a](y)\n")), r))
	if expected := "[a]\n\n\n[a]: y\n"; got != expected {
		t.Errorf("[%s] is not equal to [%s]", got, expected)
	}
}

func TestRenderBlockQuote(t *testing.T) {
	for _, source := range []string{
		"> q\n",
		"> a\n>\n> b\n",
		"> a\n>\n> > nested\n>\n> ```\n> x\n>\n> y\n> ```\n",
		"> * a\n> * b\n\nafter\n",
		"* a\n\n    > q\n\n* b\n",
	} {
		for name, p := range testParsers {
			t.Run(name+" "+source, func(t *testing.T) {
				testSameHTML(t, p, source)
			})
		}
	}
	input := parser.NewCommonMark().Parse([]byte("> a\n>\n> b\n"))
	testRendering(t, input, "> a\n>\n> b\n\n")
}

func TestRenderInlineAndLeafNodes(t *testing.T) {
	for _, source := range []string{
		"a\n\n---\n\nb\n",
		"foo  \nbar\n",
		"foo  \n\\# bar\n",
		"* a  \n  b\n",
	} {
		for name, p := range testParsers {
			t.Run(name+" "+source, func(t *testing.T) {
				testSameHTML(t, p, source)
			})
		}
	}
	for _, source := range []string{
		"a $x+y$ b\n",
		"a $$x+y$$ b\n",
		"$$\nx\n$$\n",
		"foo\\\nbar\n",
	} {
		t.Run(source, func(t *testing.T) {
			testSameHTML(t, testLegacyParser, source)
		})
	}
	withExtensions := func(e parser.Extensions) func() *parser.Parser {
		return func() *parser.Parser { return parser.NewWithExtensions(e) }
	}
	testSameHTML(t, withExtensions(parser.SuperSubscript), "H~2~O and x^2^\n")
	testRendering(t, withExtensions(parser.NonBlockingSpace)().Parse([]byte("a\\ b\n")), "a&nbsp;b\n\n")
	testRendering(t, &ast.Softbreak{}, "\n")
}

func TestRenderAutolinkWithSuperscript(t *testing.T) {
	newParser := func() *parser.Parser {
		return parser.NewWithExtensions(parser.CommonExtensions | parser.SuperSubscript)
	}
	for _, source := range []string{
		"https://example.org/search?q=x^2+y^2\n",
		"<https://example.org/search?q=x^2+y^2>\n",
		"[x^2^](https://example.org/)\n",
	} {
		testSameHTMLLinkModes(t, newParser, source)
	}
}

func TestRenderTable(t *testing.T) {
	for _, source := range []string{
		"a|b\n-|-\n1|2\n",
		"| a | b | c | d |\n|:--|--:|:-:|---|\n| 1 | 2 | 3 | 4 |\n",
		"| a | b |\n|---|---|\n| x \\| y | `p|q` |\n",
		"| *a* | [l](u) |\n|---|---|\n| | z |\n\nafter\n",
		"| a | b | c |\n|---|---|---|\n| 1 || 3 |\n",
		"| a || c |\n|:--|:-:|--:|\n| 1 || 3 |\n| 1 | 2 | 3 |\n",
		"| a | b |\n|---|---|\n| 1 | 2 |\n===|===\n| f | g |\n",
		"|---|---|\n| 1 | 2 |\n",
		"* x\n\n    | a | b |\n    |---|---|\n    | 1 | 2 |\n\n* y\n",
	} {
		t.Run(source, func(t *testing.T) {
			testSameHTML(t, testLegacyParser, source)
		})
	}
	input := testLegacyParser().Parse([]byte("a|b\n:-|-:\n1|2\n"))
	testRendering(t, input, "| a | b |\n| :--- | ---: |\n| 1 | 2 |\n\n")
}

func TestRenderListInlineLineBreakKeepsEmphasis(t *testing.T) {
	source := "* *a*\n*b*\n"
	for name, p := range testParsers {
		t.Run(name, func(t *testing.T) {
			output := markdown.Render(p().Parse([]byte(source)), NewRenderer())
			if strings.Contains(string(output), "*a**b*") || strings.Contains(string(output), "*a*b*") {
				t.Fatalf("line break glued emphasis together: %q", output)
			}
			got := markdown.ToHTML(output, p(), nil)
			if !strings.Contains(string(got), "<em>a</em>") || !strings.Contains(string(got), "<em>b</em>") {
				t.Fatalf("rendered %q as %q\nHTML: %s", source, output, got)
			}
		})
	}
}

func TestRenderAdjacentEmphasisKeepsApart(t *testing.T) {
	// Emphasis or strong siblings with no text between them (written with
	// mixed delimiters) must not render with the same delimiter on both sides,
	// or *a*_b_ would glue into *a**b* and reparse as a single <em>a**b</em>
	// instead of two spans. testSameHTML reparses the rendered Markdown and
	// checks the HTML still matches.
	for _, source := range []string{
		"*a*_b_\n", "_a_*b*\n", "**a**__b__\n", "*a*_b_*c*\n", "*a*__b__\n",
		"*a*_b_*c*_d_\n", "**a**__b__**c**\n", "_a_*__b__*\n", "x*a*_b_\n",
		// _ can't close before a word, so the first span gets it instead
		"_a_*b*c\n", "_a_**b**c\n", "__a__*b*c\n", "x *a*_b_ y\n",
		// a word on both sides: * on both, split by the rule of 3
		"x*a***b**y\n",
	} {
		for name, p := range testParsers {
			t.Run(name+" "+source, func(t *testing.T) {
				testSameHTML(t, p, source)
			})
		}
	}
}

func TestRenderEmphasisInsideEmphasis(t *testing.T) {
	// Outside CommonMark *a *b* c* is not emphasis in emphasis, so the inner
	// one needs the other delimiter.
	for _, source := range []string{
		"_The *Titanic* sank_\n", "*The _Titanic_ sank*\n",
		"_a *b*_\n", "_*a* b_\n", "_a \"*b*\" c_\n",
		"_a *b* **c** d_\n", "_a **b *c* d** e_\n",
		"_a *b*__c__ d_\n", "_a *b*__c__*d* e_\n",
	} {
		for name, p := range testParsers {
			t.Run(name+" "+source, func(t *testing.T) {
				testSameHTML(t, p, source)
			})
		}
	}
}

func TestRenderEmphasisNextToPunctuationInsideEmphasis(t *testing.T) {
	// A * between punctuation can both open and close emphasis, so in
	// **a!*, b* the rule of 3 keeps it from matching the ** before it.
	for _, source := range []string{
		"*_a!_, b*\n", "_*a!*, b_\n", "*_(a)_. b*\n", "**__a!__, b**\n",
		"(*a, _b!_*)\n", "(**a, __b!__**)\n", "*_a_ b*\n", "*_a!_ b _c_*\n",
	} {
		t.Run(source, func(t *testing.T) {
			testSameHTML(t, parser.NewCommonMark, source)
		})
	}
}

func TestRenderLongEmphasisRun(t *testing.T) {
	// A long run of adjacent emphasis must stay apart and render in linear
	// time: each run is resolved once, not once per node.
	source := strings.Repeat("*a*_b_", 5000) + "c\n"
	for name, p := range testParsers {
		t.Run(name, func(t *testing.T) {
			testSameHTML(t, p, source)
		})
	}
}

func TestRenderCommonMarkAutoHeadingID(t *testing.T) {
	newParser := func() *parser.Parser {
		return parser.NewCommonMarkWithExtensions(parser.CommonMarkExtensions)
	}
	source := "# Hello\n"
	output := testSameHTML(t, newParser, source)
	if strings.Contains(output, "{#") {
		t.Errorf("auto id written into heading text: %q", output)
	}
}

func TestRenderSpecialHeadingAndTitleBlock(t *testing.T) {
	mmark := func() *parser.Parser {
		return parser.NewWithExtensions(parser.CommonExtensions | parser.Mmark)
	}
	testSameHTML(t, mmark, ".# Header 1\n")
	title := func() *parser.Parser {
		return parser.NewWithExtensions(parser.CommonExtensions | parser.Titleblock)
	}
	testSameHTML(t, title, "% Title\n% Author\n\ntext\n")
}

func TestRenderImageAltWhitespace(t *testing.T) {
	for name, p := range testParsers {
		t.Run(name, func(t *testing.T) {
			testSameHTML(t, p, "![foo  bar](u)\n")
		})
	}
}

func TestRenderTableDestinationPipe(t *testing.T) {
	parsers := map[string]func() *parser.Parser{
		"legacy": testLegacyParser,
		"commonmark+ext": func() *parser.Parser {
			return parser.NewCommonMarkWithExtensions(parser.CommonMarkExtensions)
		},
	}
	for _, source := range []string{
		"| [a](http://ex.com/a\\|b) |\n| --- |\n| x |\n",
		"| ![a](http://ex.com/a\\|b) |\n| --- |\n| x |\n",
	} {
		for name, p := range parsers {
			t.Run(name+" "+source, func(t *testing.T) {
				testSameHTML(t, p, source)
			})
		}
	}
}

func TestRenderCommonMarkTableTitlePipe(t *testing.T) {
	newParser := func() *parser.Parser {
		return parser.NewCommonMarkWithExtensions(parser.CommonMarkExtensions)
	}
	for _, cell := range []string{
		"[link](/url \"a\\|b\")",
		"![image](/url \"a\\|b\")",
		"[link](/url \"a&#124;b\")",
		"[link](/url \"a&#92;&#124;b\")",
	} {
		t.Run(cell, func(t *testing.T) {
			source := "| first | second |\n| --- | --- |\n| " + cell + " | kept |\n"
			testSameHTML(t, newParser, source)
		})
	}
}

// codeSpanTexts returns the literal of each code span in node.
func codeSpanTexts(node ast.Node) []string {
	var texts []string
	ast.WalkFunc(node, func(node ast.Node, entering bool) ast.WalkStatus {
		if code, ok := node.(*ast.Code); ok && entering {
			texts = append(texts, string(code.Literal))
		}
		return ast.GoToNext
	})
	return texts
}

// A table cell ends at an unescaped |. CommonMark unescapes \| when it reads a
// cell, so a code span in a cell holds a bare |, which is written back as \|
// or the next parse would split the cell. Each case checks the Markdown that
// is written, then that parsing it again gives the same HTML and code span.
func TestRenderCommonMarkTableCodeSpanPipe(t *testing.T) {
	newParser := func() *parser.Parser {
		return parser.NewCommonMarkWithExtensions(parser.CommonMarkExtensions)
	}
	for _, tt := range []struct{ name, source, want, code string }{
		{
			name:   "escaped pipe",
			source: "| `a \\| b` |\n| --- |\n| c |\n",
			want:   "| `a \\| b` |\n| --- |\n| c |\n\n",
			code:   "a | b",
		},
		{
			name:   "several pipes",
			source: "| h |\n| --- |\n| `a \\| b \\| c` |\n",
			want:   "| h |\n| --- |\n| `a \\| b \\| c` |\n\n",
			code:   "a | b | c",
		},
		{
			name:   "header cell",
			source: "| `a \\| b` |\n| --- |\n| c |\n",
			want:   "| `a \\| b` |\n| --- |\n| c |\n\n",
			code:   "a | b",
		},
		{
			name:   "pipes at both edges",
			source: "| `\\|` |\n| --- |\n| c |\n",
			want:   "| `\\|` |\n| --- |\n| c |\n\n",
			code:   "|",
		},
		// An even number of backslashes is not an escape, and a pipe in a code
		// span doesn't end a cell, so the backslashes are part of the code span.
		{
			name:   "escaped backslash before pipe",
			source: "| `a\\\\| b` |\n| --- |\n| c |\n",
			want:   "| `a\\\\\\| b` |\n| --- |\n| c |\n\n",
			code:   "a\\\\| b",
		},
		{
			name:   "escaped backslash then escaped pipe",
			source: "| `a\\\\\\| b` |\n| --- |\n| c |\n",
			want:   "| `a\\\\\\| b` |\n| --- |\n| c |\n\n",
			code:   "a\\\\| b",
		},
		// An unescaped pipe in a code span doesn't end a cell in this parser.
		{
			name:   "unescaped pipe",
			source: "| `p|q` |\n| --- |\n| c |\n",
			want:   "| `p\\|q` |\n| --- |\n| c |\n\n",
			code:   "p|q",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			output := string(markdown.Render(newParser().Parse([]byte(tt.source)), NewRenderer()))
			if output != tt.want {
				t.Errorf("rendered %q as %q, want %q", tt.source, output, tt.want)
			}
			testSameHTML(t, newParser, tt.source)
			codes := codeSpanTexts(newParser().Parse([]byte(output)))
			if len(codes) != 1 || codes[0] != tt.code {
				t.Errorf("parsed %q as code spans %q, want [%q]", output, codes, tt.code)
			}
		})
	}

	// Outside a table a pipe in a code span is not escaped.
	for name, p := range testParsers {
		source := "`a | b`\n"
		if got := testSameHTML(t, p, source); got != source+"\n" {
			t.Errorf("%s: rendered %q as %q, want %q", name, source, got, source+"\n")
		}
	}

	// The legacy parser keeps \| in a code span, so it isn't escaped again.
	source := "| f \\| b |\n| --- |\n| `a \\| b` |\n"
	if got := testSameHTML(t, testLegacyParser, source); got != source+"\n" {
		t.Errorf("rendered %q as %q, want %q", source, got, source+"\n")
	}
}

func htmlSpanLiterals(node ast.Node) []string {
	var literals []string
	ast.WalkFunc(node, func(node ast.Node, entering bool) ast.WalkStatus {
		if span, ok := node.(*ast.HTMLSpan); ok && entering {
			literals = append(literals, string(span.Literal))
		}
		return ast.GoToNext
	})
	return literals
}

// Raw HTML in a table cell is written back as it was parsed, so the same \| that
// a code span gets is needed: CommonMark unescapes \| when it reads a cell, and
// a bare | in an attribute would end the cell at the next parse.
func TestRenderCommonMarkTableHTMLSpanPipe(t *testing.T) {
	newParser := func() *parser.Parser {
		return parser.NewCommonMarkWithExtensions(parser.CommonMarkExtensions)
	}
	for _, tt := range []struct{ name, source, want, tag string }{
		{
			name:   "escaped pipe",
			source: "| <span title=\"a \\| b\">x</span> |\n| --- |\n| c |\n",
			want:   "| <span title=\"a \\| b\">x</span> |\n| --- |\n| c |\n\n",
			tag:    "<span title=\"a | b\">",
		},
		{
			name:   "several pipes",
			source: "| <span title=\"a \\| b\" class=\"c \\| d\">x</span> |\n| --- |\n| c |\n",
			want:   "| <span title=\"a \\| b\" class=\"c \\| d\">x</span> |\n| --- |\n| c |\n\n",
			tag:    "<span title=\"a | b\" class=\"c | d\">",
		},
		// An even number of backslashes is not an escape, so the backslashes
		// stay and only the pipe was unescaped.
		{
			name:   "escaped backslash then escaped pipe",
			source: "| <span title=\"a\\\\\\| b\">x</span> |\n| --- |\n| c |\n",
			want:   "| <span title=\"a\\\\\\| b\">x</span> |\n| --- |\n| c |\n\n",
			tag:    "<span title=\"a\\\\| b\">",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			// the opening and closing tags are separate spans around the text
			spans := []string{tt.tag, "</span>"}
			if got := htmlSpanLiterals(newParser().Parse([]byte(tt.source))); !slices.Equal(got, spans) {
				t.Fatalf("parsed %q as raw HTML %q, want %q", tt.source, got, spans)
			}
			output := string(markdown.Render(newParser().Parse([]byte(tt.source)), NewRenderer()))
			if output != tt.want {
				t.Errorf("rendered %q as %q, want %q", tt.source, output, tt.want)
			}
			testSameHTML(t, newParser, tt.source)
			if got := htmlSpanLiterals(newParser().Parse([]byte(output))); !slices.Equal(got, spans) {
				t.Errorf("parsed %q as raw HTML %q, want %q", output, got, spans)
			}
		})
	}

	// Outside a table a pipe in raw HTML is not escaped.
	for name, p := range testParsers {
		source := "<span title=\"a | b\">x</span>\n"
		if got := testSameHTML(t, p, source); got != source+"\n" {
			t.Errorf("%s: rendered %q as %q, want %q", name, source, got, source+"\n")
		}
	}

	// The legacy parser keeps \| in raw HTML, so it isn't escaped again.
	source := "| <span title=\"a \\| b\">x</span> |\n| --- |\n| c |\n"
	if got := testSameHTML(t, testLegacyParser, source); got != source+"\n" {
		t.Errorf("rendered %q as %q, want %q", source, got, source+"\n")
	}
}

// An autolink is written as an inline link. Its text goes through the text
// path, which escapes | in a cell, and the parser percent-encodes | in the
// destination, so a pipe in an autolink is escaped without a special case.
func TestRenderCommonMarkTableAutolinkPipe(t *testing.T) {
	newParser := func() *parser.Parser {
		return parser.NewCommonMarkWithExtensions(parser.CommonMarkExtensions)
	}
	source := "| <http://e.com/a\\|b> |\n| --- |\n| c |\n"
	want := "| [http://e.com/a\\|b](http://e.com/a%7Cb) |\n| --- |\n| c |\n\n"
	if got := testSameHTML(t, newParser, source); got != want {
		t.Errorf("rendered %q as %q, want %q", source, got, want)
	}
}

func TestEmptyTextDoesNotCountAsNumber(t *testing.T) {
	para := &ast.Paragraph{}
	ast.AppendChild(para, &ast.Text{Leaf: ast.Leaf{Literal: []byte("a")}})
	ast.AppendChild(para, &ast.Text{})
	ast.AppendChild(para, &ast.Text{Leaf: ast.Leaf{Literal: []byte(".")}})
	if got := string(markdown.Render(para, NewRenderer())); strings.Contains(got, `\`) {
		t.Fatalf("empty text made the period look like it followed a number: %q", got)
	}

	para = &ast.Paragraph{}
	ast.AppendChild(para, &ast.Text{Leaf: ast.Leaf{Literal: []byte("1")}})
	ast.AppendChild(para, &ast.Text{})
	ast.AppendChild(para, &ast.Text{Leaf: ast.Leaf{Literal: []byte(".")}})
	if got := string(markdown.Render(para, NewRenderer())); !strings.Contains(got, `\.`) {
		t.Fatalf("period after a number was not escaped: %q", got)
	}
}

func TestRenderAttributesRoundTrip(t *testing.T) {
	newParser := func() *parser.Parser {
		return parser.NewWithExtensions(parser.CommonExtensions | parser.Attributes | parser.InlineAttributes)
	}
	for _, source := range []string{
		"{#id3 .myclass fontsize=\"tiny\"}\n# Header 1\n",
		"hello\n{: .cls}\n",
		"para\n{: #p1 .cls data-x=\"1\"}\n",
		"[text](url){:.btn}\n",
		"[docs](https://example.com){.external target=\"_blank\"}\n",
		"![logo](logo.png){width=\"64\"}\n",
		"{.the-class}\n![alt](/img.png)\n",
		"---\n{: .rule}\n",
		"{.list}\n* a\n* b\n",
		"```\ncode\n```\n{: .highlight}\n",
		"> hi\n{: .q}\n",
		"{title=\"say \\\"hi\\\"\" data-dir=\"C:\\\\\" data-re=\"\\d+\"}\npara\n",
		"[text](url){title=\"say \\\"hi\\\"\"}\n",
	} {
		t.Run(source, func(t *testing.T) {
			testSameHTML(t, newParser, source)
		})
	}
}

func TestRenderMmarkNodes(t *testing.T) {
	mmark := func() *parser.Parser {
		return parser.NewWithExtensions(parser.CommonExtensions | parser.Mmark | parser.Attributes)
	}
	for _, source := range []string{
		"A> aside\nA>\nA> more\n",
		"{frontmatter}\n\na\n\n{mainmatter}\n\nb\n\n{backmatter}\n\nc\n",
		"```\ncode\n```\nFigure: cap *x* {#id}\n\nafter\n",
		"> q\n\nQuote: cap\n\nafter\n",
		"| a | b |\n|---|---|\n| 1 | 2 |\nTable: cap\n\nafter\n",
		"!---\n![a](b)\n\n![c](d)\n!---\nFigure: cap\n\nafter\n",
		"!---\n```\ncode\n```\n!---\n\nafter\n",
		"!---\n> q\n!---\n\nafter\n",
		"!---\n| a |\n|---|\n| 1 |\n!---\n\nafter\n",
		"!----\n!---\n> q\n!---\n!----\n\nafter\n",
		"{.wide}\n!---\n> q\n!---\nFigure: cap\n\nafter\n",
		"{.wide}\n> q\n\nQuote: cap\n\nafter\n",
		"see (#ref) and (#ref, sec 1)\n",
		"[@a] and [@!a, p. 3; @-b]\n",
		"(!item) (!!item, sub)\n",
		"```\ncode <<1>>\n```\n",
	} {
		t.Run(source, func(t *testing.T) {
			testSameHTML(t, mmark, source)
		})
	}
	for _, source := range []string{
		"{.wide}\n> q\n\nQuote: cap\n",
		"{.wide}\n```\ncode\n```\nFigure: cap\n",
	} {
		got := testSameHTML(t, mmark, source)
		if n := strings.Count(got, "{.wide}"); n != 1 {
			t.Errorf("%q: rendered {.wide} %d times, want 1:\n%s", source, n, got)
		}
	}
}

// customLeaf is the kind of node a parser hook can add.
type customLeaf struct{ ast.Leaf }

func TestRenderUnknownNodes(t *testing.T) {
	testRendering(t, &customLeaf{ast.Leaf{Literal: []byte("x")}}, "x")

	type customContainer struct{ ast.Container }
	input := &customContainer{}
	ast.AppendChild(input, &ast.Text{Leaf: ast.Leaf{Literal: []byte("y")}})
	testRendering(t, input, "y")
}

func TestRenderReferenceDefinitionRoundTrip(t *testing.T) {
	source := []byte("Hello [world][wiki-world]\n\n[wiki-world]: https://wikipedia.com/blah-blah-blah \"Wiki\"\n")
	p := parser.NewWithExtensions(parser.CommonExtensions)
	input := p.Parse(source)
	expected := "Hello [world][wiki-world]\n\n[wiki-world]: https://wikipedia.com/blah-blah-blah \"Wiki\"\n"
	testRendering(t, input, expected)
}

// A paragraph right after a reference definition that looks like a link
// title must stay a paragraph.
func TestRenderParagraphAfterReferenceDefinition(t *testing.T) {
	for name, p := range testParsers {
		for _, source := range []string{
			"[a]: /u\n\n(note)\n",
			"[a]: /u\n\n\"quoted\"\n",
			"see [a]\n\n[a]: /u\n[b]: /v\n\n(note)\n",
		} {
			t.Run(name+"/"+source, func(t *testing.T) {
				testSameHTML(t, p, source)
			})
		}
	}
	// a tight list item, which a blank line would make loose
	testSameHTML(t, parser.NewCommonMark, "- [a]: /u\n  \\(note)\n- b\n")
	testSameHTML(t, parser.NewCommonMark, "- [a]: /u\n  \\\"quoted\\\"\n- b\n")
	testRendering(t, parser.NewCommonMark().Parse([]byte("- [a]: /u\n  &#32;(note)\n- b\n")), "- [a]: /u\n   \\(note)\n- b\n\n")
	// a definition list term
	testSameHTML(t, testLegacyParser, "[a]: /u\n\n(term)\n: definition\n")
	// consecutive definitions stay together
	testRendering(t, parser.NewCommonMark().Parse([]byte("[a]: /u\n[b]: /v\n\ntext\n")), "[a]: /u\n[b]: /v\n\ntext\n\n")
}

func TestRenderHTMLBlockAfterList(t *testing.T) {
	tests := []struct{ input, want string }{
		{"*   a\n\n  <!-- b -->\n", "* a\n\n\n<!-- b -->\n\n\n"},
		{"1.  a\n\n   <div>\n   b\n   </div>\n", "1. a\n\n\n<div>\n   b\n   </div>\n\n\n"},
		{"* a\n\n  <div>b</div>\n", "* a\n\n  <div>b</div>\n\n"},
	}
	for _, test := range tests {
		doc := parser.NewCommonMark().Parse([]byte(test.input))
		got := string(markdown.Render(doc, NewRenderer()))
		if got != test.want {
			t.Errorf("rendered %q as %q, want %q", test.input, got, test.want)
		}
	}
}

func TestRenderShortcutReferenceRoundTrip(t *testing.T) {
	source := []byte("[ref]\n\n[ref]: /url/\n")
	p := parser.NewWithExtensions(parser.CommonExtensions)
	input := p.Parse(source)
	expected := "[ref]\n\n[ref]: /url/\n"
	testRendering(t, input, expected)
}

func TestRenderOrderedListMarker(t *testing.T) {
	input := parser.NewCommonMark().Parse([]byte("3. a\n4. b\n"))
	testRendering(t, input, "3. a\n4. b\n\n")

	input = parser.NewCommonMark().Parse([]byte("1) a\n2) b\n"))
	testRendering(t, input, "1) a\n2) b\n\n")

	input = parser.NewWithExtensions(parser.CommonExtensions | parser.OrderedListStart).Parse([]byte("3. a\n4. b\n"))
	testRendering(t, input, "3. a\n4. b\n\n")

	input = parser.NewWithExtensions(parser.CommonExtensions | parser.OrderedListStart).Parse([]byte("0. a\n1. b\n"))
	testRendering(t, input, "0. a\n1. b\n\n")
}

// The flags of the list make it ordered, as in HTML, also if a list that wasn't
// parsed doesn't set them on its items.
func TestRenderOrderedListFlagOnList(t *testing.T) {
	newList := func(listFlags, itemFlags ast.ListType) ast.Node {
		list := &ast.List{ListFlags: listFlags, Start: 3, Tight: true}
		for _, s := range []string{"a", "b"} {
			item := &ast.ListItem{ListFlags: itemFlags}
			para := &ast.Paragraph{}
			ast.AppendChild(para, &ast.Text{Leaf: ast.Leaf{Literal: []byte(s)}})
			ast.AppendChild(item, para)
			ast.AppendChild(list, item)
		}
		return list
	}
	testRendering(t, newList(ast.ListTypeOrdered, 0), "3. a\n4. b\n\n")
	testRendering(t, newList(0, ast.ListTypeOrdered), "* a\n* b\n\n")
}

func TestRenderParagraphSeparator(t *testing.T) {
	// the last child writing nothing doesn't make the paragraph empty
	input := &ast.Paragraph{}
	ast.AppendChild(input, &ast.Text{Leaf: ast.Leaf{Literal: []byte("a")}})
	ast.AppendChild(input, &ast.HTMLSpan{})
	testRendering(t, input, "a\n\n")

	// output before an empty paragraph doesn't make it non-empty
	doc := &ast.Document{}
	heading := &ast.Heading{Level: 1}
	ast.AppendChild(heading, &ast.Text{Leaf: ast.Leaf{Literal: []byte("t")}})
	ast.AppendChild(doc, heading)
	ast.AppendChild(doc, &ast.Paragraph{})
	testRendering(t, doc, "# t\n\n")
}

func TestRenderZeroValueRenderer(t *testing.T) {
	input := markdown.Parse([]byte("1. a\n2. b\n"), nil)
	got := string(markdown.Render(input, &Renderer{}))
	if expected := "1. a\n2. b\n\n"; got != expected {
		t.Errorf("[%s] is not equal to [%s]", got, expected)
	}
}

func TestRenderReusedRendererFooter(t *testing.T) {
	r := NewRenderer(WithRenderInFooter(true))
	markdown.Render(markdown.Parse([]byte("[a](x)\n"), nil), r)
	got := string(markdown.Render(markdown.Parse([]byte("[b](y)\n"), nil), r))
	if expected := "[b]\n\n\n[b]: y\n"; got != expected {
		t.Errorf("[%s] is not equal to [%s]", got, expected)
	}
}

func testRendering(t *testing.T, input ast.Node, expected string, opts ...RendererOpt) {
	renderer := NewRenderer(opts...)
	result := string(markdown.Render(input, renderer))
	if strings.Compare(result, expected) != 0 {
		t.Errorf("[%s] is not equal to [%s]", result, expected)
	}
}

func TestRenderListItemStartingWithList(t *testing.T) {
	for _, source := range []string{
		"- - a\n  - b\n- c\n",
		"1. - a\n   - b\n2. c\n",
		"- - a\n    - b\n  - c\n",
		"- - a\n\n  - b\n",
		"- - - a\n    - b\n  - c\n",
	} {
		for name, p := range testParsers {
			t.Run(name+" "+source, func(t *testing.T) {
				testSameHTML(t, p, source)
			})
		}
	}
	testSameHTML(t, testLegacyParser, "term\n: - a\n  - b\n")
	testRendering(t, testLegacyParser().Parse([]byte("- - a\n  - b\n- c\n")), "-   * a\n    * b\n- c\n\n")
}

// Every image used to look for the document from its own node, which is
// quadratic for nested images.
func TestNestedImagesScaling(t *testing.T) {
	const n = 100000
	source := strings.Repeat("![", n) + "x" + strings.Repeat("](a)", n)
	doc := parser.NewCommonMark().Parse([]byte(source))
	start := time.Now()
	got := string(markdown.Render(doc, NewRenderer()))
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("rendering nested images took %s; possible O(n^2) lookup", elapsed)
	}
	if strings.TrimSpace(got) != source {
		t.Fatal("nested images changed")
	}

	// Deeply nested emphasis containing hard breaks also used to walk up to the
	// document for every break.
	const emphN = 40000
	emphSource := strings.Repeat("*a\\\n", emphN) + "x" + strings.Repeat("*", emphN)
	emphDoc := parser.NewCommonMark().Parse([]byte(emphSource))
	start = time.Now()
	_ = markdown.Render(emphDoc, NewRenderer())
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("rendering nested emphasis with hard breaks took %s; possible O(n^2) lookup", elapsed)
	}
}

// Every strong used to look at the whole stack it is in, which is quadratic for
// nested strong.
func TestNestedStrongScaling(t *testing.T) {
	const n = 20000
	source := strings.Repeat("**", n) + "x" + strings.Repeat("**", n)
	doc := parser.NewCommonMark().Parse([]byte(source))
	start := time.Now()
	got := string(markdown.Render(doc, NewRenderer()))
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("rendering nested strong took %s; possible O(n^2) lookup", elapsed)
	}
	if strings.TrimSpace(got) != source {
		t.Fatal("nested strong changed")
	}
}
