package markdown

import (
	"bytes"
	"regexp"
	"slices"
	"testing"

	"strings"

	"github.com/gomarkdown/markdown/ast"
	"github.com/gomarkdown/markdown/html"
	"github.com/gomarkdown/markdown/parser"
)

func TestEmphasis(t *testing.T) {
	tests := readTestFile2(t, "emphasis.test")
	doTestsInlineParam(t, tests, TestParams{})
}

func TestBug279(t *testing.T) {
	var tests = []string{
		"**bold *ital***\n",
		"<p><strong>bold <em>ital</em></strong></p>\n",
		"**bold *ital* more**\n",
		"<p><strong>bold <em>ital</em> more</strong></p>\n",
		"*ital **bold***\n",
		"<p><em>ital <strong>bold</strong></em></p>\n",
		"**no inner star**\n",
		"<p><strong>no inner star</strong></p>\n",
	}
	doTestsInlineParam(t, tests, TestParams{})
}

func TestBug309(t *testing.T) {
	var tests = []string{
		`*f*—`,
		"<p><em>f</em>—</p>\n",
	}
	p := TestParams{}
	p.extensions = parser.NoIntraEmphasis
	doTestsInlineParam(t, tests, p)
}

func TestNoIntraEmphasis(t *testing.T) {
	var tests = []string{
		"_a_\n",
		"<p><em>a</em></p>\n",

		"*a*\u2122 _b_\u00a9 *c*\u20ac\n",
		"<p><em>a</em>\u2122 <em>b</em>\u00a9 <em>c</em>\u20ac</p>\n",

		"*done*\U0001F389 \U0001F389*done*\n",
		"<p><em>done</em>\U0001F389 \U0001F389<em>done</em></p>\n",

		"5*\u20ac3 and 4*\u20ac2, a_b_\u2122\n",
		"<p>5*\u20ac3 and 4*\u20ac2, a_b_\u2122</p>\n",

		"*caf*\u00e9\n",
		"<p>*caf*\u00e9</p>\n",

		"_snake_case_\n",
		"<p><em>snake_case</em></p>\n",

		"_a b_c d_ e\n",
		"<p><em>a b_c d</em> e</p>\n",

		"_a_b_c_ d\n",
		"<p><em>a_b_c</em> d</p>\n",

		"*a*b*\n",
		"<p><em>a*b</em></p>\n",

		"**_a_b c_**\n",
		"<p><strong><em>a_b c</em></strong></p>\n",

		"***a_b c***\n",
		"<p><strong><em>a_b c</em></strong></p>\n",

		"a_b_c\n",
		"<p>a_b_c</p>\n",

		// an underscore inside a word doesn't open emphasis
		"find_all('dt', class_='sig')\n",
		"<p>find_all('dt', class_='sig')</p>\n",

		"a_b_ c, d_e_. _f_\n",
		"<p>a_b_ c, d_e_. <em>f</em></p>\n",

		// or strong emphasis
		"mcp__github__create_issue\n",
		"<p>mcp__github__create_issue</p>\n",

		"a__b__ c, a__b_ c, a_____b, a___b___. __d__\n",
		"<p>a__b__ c, a__b_ c, a_____b, a___b___. <strong>d</strong></p>\n",

		// or closes it
		"__a__b__ ___a___b___ __a__b\n",
		"<p><strong>a__b</strong> <strong><em>a___b</em></strong> __a__b</p>\n",

		// an escaped underscore is not part of the run
		"a\\__b_ a\\___b__\n",
		"<p>a_<em>b</em> a_<strong>b</strong></p>\n",

		// next to punctuation they are not inside a word
		"__init__.py (__a__) \"__b__\" __c__\u2122\n",
		"<p><strong>init</strong>.py (<strong>a</strong>) &quot;<strong>b</strong>&quot; <strong>c</strong>\u2122</p>\n",

		// stars still open and close strong emphasis inside a word
		"a**b**c\n",
		"<p>a<strong>b</strong>c</p>\n",

		// neither does a star between a word and punctuation
		"by Bo Li*, Fanyi Pu*, and Ge Zhang\n",
		"<p>by Bo Li*, Fanyi Pu*, and Ge Zhang</p>\n",

		"n*(n+1)*(n+2)\n",
		"<p>n*(n+1)*(n+2)</p>\n",

		"a*\"b\"*\n",
		"<p>a*&quot;b&quot;*</p>\n",

		"a *(b)* (*c*), d*e*\n",
		"<p>a <em>(b)</em> (<em>c</em>), d<em>e</em></p>\n",

		// nothing closes it
		"_a_b\n",
		"<p>_a_b</p>\n",

		// after punctuation it opens emphasis
		"_a (_b_) c\n",
		"<p>_a (<em>b</em>) c</p>\n",

		"_a “_b_” c\n",
		"<p>_a “<em>b</em>” c</p>\n",

		// one inside a word doesn't reach past the next one
		"a_b “_c_”\n",
		"<p>a_b “<em>c</em>”</p>\n",

		"a_b [c](/d_e_/f)\n",
		"<p>a_b <a href=\"/d_e_/f\">c</a></p>\n",

		"a_b ![c](d_e_.png)\n",
		"<p>a_b <img src=\"d_e_.png\" alt=\"c\" /></p>\n",

		// or into the destination of a link
		"_a_b [c](d_e_) f_\n",
		"<p><em>a_b <a href=\"d_e_\">c</a> f</em></p>\n",

		"_a [b](c_) d_\n",
		"<p><em>a <a href=\"c_\">b</a> d</em></p>\n",

		// or into an autolink
		"_a b_c <https://x.org/d_e_/f> g_\n",
		"<p><em>a b_c <a href=\"https://x.org/d_e_/f\">https://x.org/d_e_/f</a> g</em></p>\n",

		"_a <https://x.org/d_/e> g_\n",
		"<p><em>a <a href=\"https://x.org/d_/e\">https://x.org/d_/e</a> g</em></p>\n",

		"_a <b@c_d_.org> e_\n",
		"<p><em>a <a href=\"mailto:b@c_d_.org\">b@c_d_.org</a> e</em></p>\n",

		// a '<' that doesn't start an autolink is text
		"_a < b_ c\n",
		"<p><em>a &lt; b</em> c</p>\n",

		"_a <b c_ d\n",
		"<p><em>a &lt;b c</em> d</p>\n",
	}
	doTestsInlineParam(t, tests, TestParams{extensions: parser.NoIntraEmphasis})
}

func TestReferenceOverride(t *testing.T) {
	var tests = []string{
		"test [ref1][]\n",
		"<p>test <a href=\"http://www.ref1.com/\" title=\"Reference 1\">ref1</a></p>\n",

		"test [my ref][ref1]\n",
		"<p>test <a href=\"http://www.ref1.com/\" title=\"Reference 1\">my ref</a></p>\n",

		"test [ref2][]\n\n[ref2]: http://www.leftalone.com/ (Ref left alone)\n",
		"<p>test <a href=\"http://www.overridden.com/\" title=\"Reference Overridden\">ref2</a></p>\n",

		"test [ref3][]\n\n[ref3]: http://www.leftalone.com/ (Ref left alone)\n",
		"<p>test <a href=\"http://www.leftalone.com/\" title=\"Ref left alone\">ref3</a></p>\n",

		"test [ref4][]\n\n[ref4]: http://zombo.com/ (You can do anything)\n",
		"<p>test [ref4][]</p>\n",

		"test [!(*http.ServeMux).ServeHTTP][] complicated ref\n",
		"<p>test <a href=\"http://localhost:6060/pkg/net/http/#ServeMux.ServeHTTP\" title=\"ServeHTTP docs\">!(*http.ServeMux).ServeHTTP</a> complicated ref</p>\n",

		"test [ref5][]\n",
		"<p>test <a href=\"http://www.ref5.com/\" title=\"Reference 5\">Moo</a></p>\n",

		"test [ref6]\n",
		"<p>test <a href=\"http://www.ref6.com/\" title=\"Reference 6\">Moo</a></p>\n",
	}
	doTestsInlineParam(t, tests, TestParams{
		referenceOverride: func(reference string) (rv *parser.Reference, overridden bool) {
			switch reference {
			case "ref1":
				// just an overridden reference exists without definition
				return &parser.Reference{
					Link:  "http://www.ref1.com/",
					Title: "Reference 1"}, true
			case "ref2":
				// overridden exists and reference defined
				return &parser.Reference{
					Link:  "http://www.overridden.com/",
					Title: "Reference Overridden"}, true
			case "ref3":
				// not overridden and reference defined
				return nil, false
			case "ref4":
				// overridden missing and defined
				return nil, true
			case "!(*http.ServeMux).ServeHTTP":
				return &parser.Reference{
					Link:  "http://localhost:6060/pkg/net/http/#ServeMux.ServeHTTP",
					Title: "ServeHTTP docs"}, true
			case "ref5":
				return &parser.Reference{
					Link:  "http://www.ref5.com/",
					Title: "Reference 5",
					Text:  "Moo",
				}, true
			case "ref6":
				return &parser.Reference{
					Link:  "http://www.ref6.com/",
					Title: "Reference 6",
					Text:  "Moo",
				}, true
			}
			return nil, false
		},
	})
}

func TestStrong(t *testing.T) {
	var tests = []string{
		"nothing inline\n",
		"<p>nothing inline</p>\n",

		"simple **inline** test\n",
		"<p>simple <strong>inline</strong> test</p>\n",

		"**at the** beginning\n",
		"<p><strong>at the</strong> beginning</p>\n",

		"at the **end**\n",
		"<p>at the <strong>end</strong></p>\n",

		"**try two** in **one line**\n",
		"<p><strong>try two</strong> in <strong>one line</strong></p>\n",

		"over **two\nlines** test\n",
		"<p>over <strong>two\nlines</strong> test</p>\n",

		"odd **number of** markers** here\n",
		"<p>odd <strong>number of</strong> markers** here</p>\n",

		"odd **number\nof** markers** here\n",
		"<p>odd <strong>number\nof</strong> markers** here</p>\n",

		"simple __inline__ test\n",
		"<p>simple <strong>inline</strong> test</p>\n",

		"__at the__ beginning\n",
		"<p><strong>at the</strong> beginning</p>\n",

		"at the __end__\n",
		"<p>at the <strong>end</strong></p>\n",

		"__try two__ in __one line__\n",
		"<p><strong>try two</strong> in <strong>one line</strong></p>\n",

		"over __two\nlines__ test\n",
		"<p>over <strong>two\nlines</strong> test</p>\n",

		"odd __number of__ markers__ here\n",
		"<p>odd <strong>number of</strong> markers__ here</p>\n",

		"odd __number\nof__ markers__ here\n",
		"<p>odd <strong>number\nof</strong> markers__ here</p>\n",

		"mix of **markers__\n",
		"<p>mix of **markers__</p>\n",

		"**`/usr`** : this folder is named `usr`\n",
		"<p><strong><code>/usr</code></strong> : this folder is named <code>usr</code></p>\n",

		"**`/usr`** :\n\n this folder is named `usr`\n",
		"<p><strong><code>/usr</code></strong> :</p>\n\n<p>this folder is named <code>usr</code></p>\n",
	}
	doTestsInline(t, tests)
}

func TestStrongShort(t *testing.T) {
	var tests = []string{
		"**`/usr`** :\n\n this folder is named `usr`\n",
		"<p><strong><code>/usr</code></strong> :</p>\n\n<p>this folder is named <code>usr</code></p>\n",
	}
	doTestsInline(t, tests)

}
func TestEmphasisMix(t *testing.T) {
	var tests = []string{
		"***triple emphasis***\n",
		"<p><strong><em>triple emphasis</em></strong></p>\n",

		"***triple\nemphasis***\n",
		"<p><strong><em>triple\nemphasis</em></strong></p>\n",

		"___triple emphasis___\n",
		"<p><strong><em>triple emphasis</em></strong></p>\n",

		"***triple emphasis___\n",
		"<p>***triple emphasis___</p>\n",

		"*italics **and bold** end*\n",
		"<p><em>italics <strong>and bold</strong> end</em></p>\n",

		"*italics **and bold***\n",
		"<p><em>italics <strong>and bold</strong></em></p>\n",

		"***bold** and italics*\n",
		"<p><em><strong>bold</strong> and italics</em></p>\n",

		"***italics* and bold**\n",
		"<p><strong><em>italics</em> and bold</strong></p>\n",

		"___italics_ and bold__\n",
		"<p><strong><em>italics</em> and bold</strong></p>\n",

		"***italics* and *italics***\n",
		"<p><strong><em>italics</em> and <em>italics</em></strong></p>\n",

		"***italics* and not bold\n",
		"<p>**<em>italics</em> and not bold</p>\n",

		"*start **bold** and italics*\n",
		"<p><em>start <strong>bold</strong> and italics</em></p>\n",

		"*__triple emphasis__*\n",
		"<p><em><strong>triple emphasis</strong></em></p>\n",

		"__*triple emphasis*__\n",
		"<p><strong><em>triple emphasis</em></strong></p>\n",

		"**improper *nesting** is* bad\n",
		"<p><strong>improper *nesting</strong> is* bad</p>\n",

		"*improper **nesting* is** bad\n",
		"<p><em>improper **nesting</em> is** bad</p>\n",
	}
	doTestsInline(t, tests)
}

func TestEmphasisLink(t *testing.T) {
	var tests = []string{
		"[first](before) *text[second] (inside)text* [third](after)\n",
		"<p><a href=\"before\">first</a> <em>text<a href=\"inside\">second</a>text</em> <a href=\"after\">third</a></p>\n",

		"*incomplete [link] definition*\n",
		"<p><em>incomplete [link] definition</em></p>\n",

		"max_conns in [Go](/Go_(lang)) and more\n",
		"<p>max_conns in <a href=\"/Go_(lang)\">Go</a> and more</p>\n",

		"_see [Go](/Go_(lang)) here_\n",
		"<p><em>see <a href=\"/Go_(lang)\">Go</a> here</em></p>\n",

		"*see [a](/b*(c(d)*e)) here*\n",
		"<p><em>see <a href=\"/b*(c(d)*e)\">a</a> here</em></p>\n",

		"*see [a](/b(c* here\n",
		"<p><em>see [a](/b(c</em> here</p>\n",

		"*it's [emphasis*] (not link)\n",
		"<p><em>it's [emphasis</em>] (not link)</p>\n",

		"*it's [emphasis*] and *[asterisk]\n",
		"<p><em>it's [emphasis</em>] and *[asterisk]</p>\n",
	}
	doTestsInline(t, tests)
}

func TestStrikeThrough(t *testing.T) {
	var tests = []string{
		"nothing inline\n",
		"<p>nothing inline</p>\n",

		"simple ~~inline~~ test\n",
		"<p>simple <del>inline</del> test</p>\n",

		"~~at the~~ beginning\n",
		"<p><del>at the</del> beginning</p>\n",

		"at the ~~end~~\n",
		"<p>at the <del>end</del></p>\n",

		"~~try two~~ in ~~one line~~\n",
		"<p><del>try two</del> in <del>one line</del></p>\n",

		"over ~~two\nlines~~ test\n",
		"<p>over <del>two\nlines</del> test</p>\n",

		"odd ~~number of~~ markers~~ here\n",
		"<p>odd <del>number of</del> markers~~ here</p>\n",

		"odd ~~number\nof~~ markers~~ here\n",
		"<p>odd <del>number\nof</del> markers~~ here</p>\n",
	}
	doTestsInline(t, tests)
}

// Delimiters in a code span don't close emphasis.
func TestEmphasisAroundCodeSpan(t *testing.T) {
	var tests = []string{
		"**all ``**/*.go`` files**\n",
		"<p><strong>all <code>**/*.go</code> files</strong></p>\n",

		"*a ``b* ` c`` d*\n",
		"<p><em>a <code>b* ` c</code> d</em></p>\n",

		"*a `` ` `` b* and `c*`\n",
		"<p><em>a <code>`</code> b</em> and <code>c*</code></p>\n",

		// in brackets that are not a link
		"**takes [`**kwargs`] here**\n",
		"<p><strong>takes [<code>**kwargs</code>] here</strong></p>\n",

		"_takes [`_x`] here_\n",
		"<p><em>takes [<code>_x</code>] here</em></p>\n",

		"*a [ `*` b*\n",
		"<p><em>a [ <code>*</code> b</em></p>\n",

		"*a [\\* b] c*\n",
		"<p><em>a [* b] c</em></p>\n",

		"**[``]``** closes ``[``\n",
		"<p><strong>[<code>]</code></strong> closes <code>[</code></p>\n",

		// in the text of a link, next to one with a title
		"*see [a*b](/u \"t\") here*\n",
		"<p><em>see <a href=\"/u\" title=\"t\">a*b</a> here</em></p>\n",

		// a backtick in a link is not the start of a code span
		"[it`s](u) and *a [b* c] and `d`\n",
		"<p><a href=\"u\">it`s</a> and <em>a [b</em> c] and <code>d</code></p>\n",

		// a backtick without a closing one is text
		"*a ` b* c\n",
		"<p><em>a ` b</em> c</p>\n",

		"*a [`` b*] c\n",
		"<p><em>a [`` b</em>] c</p>\n",
	}
	doTestsInline(t, tests)
}

func TestCodeSpan(t *testing.T) {
	var tests = []string{
		"`source code`\n",
		"<p><code>source code</code></p>\n",

		"` source code with spaces `\n",
		"<p><code>source code with spaces</code></p>\n",

		"` source code with spaces `not here\n",
		"<p><code>source code with spaces</code>not here</p>\n",

		"a `single marker\n",
		"<p>a `single marker</p>\n",

		"a single multi-tick marker with ``` no text\n",
		"<p>a single multi-tick marker with ``` no text</p>\n",

		"markers with ` ` a space\n",
		"<p>markers with  a space</p>\n",

		"`source code` and a `stray\n",
		"<p><code>source code</code> and a `stray</p>\n",

		"`source *with* _awkward characters_ in it`\n",
		"<p><code>source *with* _awkward characters_ in it</code></p>\n",

		"`split over\ntwo lines`\n",
		"<p><code>split over\ntwo lines</code></p>\n",

		"```multiple ticks``` for the marker\n",
		"<p><code>multiple ticks</code> for the marker</p>\n",

		"```multiple ticks `with` ticks inside```\n",
		"<p><code>multiple ticks `with` ticks inside</code></p>\n",

		// a longer run doesn't close the span either
		"type ` ``` ` or ` ~~~ ` first\n",
		"<p>type <code>```</code> or <code>~~~</code> first</p>\n",

		"open it with ` ```js `, not `` ` ``\n",
		"<p>open it with <code>```js</code>, not <code>`</code></p>\n",

		"`one``two` and ``one```two``\n",
		"<p><code>one``two</code> and <code>one```two</code></p>\n",

		"a `stray and ``code``\n",
		"<p>a `stray and <code>code</code></p>\n",

		// a run that nothing closes is text, and the code after it is found
		"open it with ``` and `code` in it\n",
		"<p>open it with ``` and <code>code</code> in it</p>\n",

		"from ``1.0 || 2.0` to `3.0`\n",
		"<p>from ``1.0 || 2.0<code>to</code>3.0`</p>\n",

		"*a `` b* and `c*`\n",
		"<p><em>a `` b</em> and <code>c*</code></p>\n",

		"\\```a`` b\n",
		"<p>`<code>a</code> b</p>\n",

		// not a code block, because the first line can't open a fence
		"``` a ````\ncode\n```\n",
		"<p><code>a ````\ncode\n</code></p>\n",

		"`@param {(string|number)} n`",
		"<p><code>@param {(string|number)} n</code></p>\n",
	}
	doTestsInlineParam(t, tests, TestParams{})

	tp := TestParams{
		extensions: parser.Mmark,
	}
	doTestsInlineParam(t, tests, tp)
}

func TestCodeBlock(t *testing.T) {
	var tests = []string{
		"1. This is an item\n" +
			"   ```java\n" +
			"   int a = 1;\n" +
			"   ```\n" +
			"1. This is another item\n",
		"<ol>\n<li>This is an item\n\n<pre><code class=\"language-java\">int a = 1;\n</code></pre>\n</li>\n<li>This is another item</li>\n</ol>\n",

		"- a\n  ```\n  b\n  ```\n",
		"<ul>\n<li>a\n\n<pre><code>b\n</code></pre>\n</li>\n</ul>\n",

		// spaces after the opening fence
		"- a\n  ``` go  \n  b\n  ```\n",
		"<ul>\n<li>a\n\n<pre><code class=\"language-go\">b\n</code></pre>\n</li>\n</ul>\n",

		"- a\n  ``` {go}  \n  b\n  ```\n",
		"<ul>\n<li>a\n\n<pre><code class=\"language-go\">b\n</code></pre>\n</li>\n</ul>\n",

		// a tab after {go}
		"- a\n  ```{go}\t\n  b\n  ```\n",
		"<ul>\n<li>a\n\n<pre><code class=\"language-go\">b\n</code></pre>\n</li>\n</ul>\n",

		// an empty first line is part of the code
		"- a\n  ```\n\n  b\n  ```\n",
		"<ul>\n<li>a\n\n<pre><code>\nb\n</code></pre>\n</li>\n</ul>\n",
	}
	doTestsInlineParam(t, tests, TestParams{
		extensions: parser.FencedCode,
	})
}

func TestLineBreak(t *testing.T) {
	var tests = []string{
		"this line  \nhas a break\n",
		"<p>this line<br />\nhas a break</p>\n",

		"this line \ndoes not\n",
		"<p>this line\ndoes not</p>\n",

		"this line\\\ndoes not\n",
		"<p>this line\\\ndoes not</p>\n",

		"this line\\ \ndoes not\n",
		"<p>this line\\\ndoes not</p>\n",

		"this has an   \nextra space\n",
		"<p>this has an<br />\nextra space</p>\n",
	}
	doTestsInline(t, tests)

	tests = []string{
		"this line  \nhas a break\n",
		"<p>this line<br />\nhas a break</p>\n",

		"this line \ndoes not\n",
		"<p>this line\ndoes not</p>\n",

		"this line\\\nhas a break\n",
		"<p>this line<br />\nhas a break</p>\n",

		"this line\\ \ndoes not\n",
		"<p>this line\\\ndoes not</p>\n",

		"this has an   \nextra space\n",
		"<p>this has an<br />\nextra space</p>\n",
	}
	doTestsInlineParam(t, tests, TestParams{
		extensions: parser.BackslashLineBreak})
}

// A newline that ends a tight list item, a term, a definition or a footnote has
// no next line to break to.
func TestNoLineBreakAtEndOfBlock(t *testing.T) {
	doTestsParam(t, []string{
		"- a\n- b\n  c\n", "<ul>\n<li>a</li>\n<li>b<br>\nc</li>\n</ul>\n",
		"1. a\n    - b\n2. c\n", "<ol>\n<li>a\n\n<ul>\n<li>b</li>\n</ul></li>\n<li>c</li>\n</ol>\n",
		"T\n: d\n  e\n", "<dl>\n<dt>T</dt>\n<dd>d<br>\ne</dd>\n</dl>\n",
	}, TestParams{extensions: parser.CommonExtensions | parser.HardLineBreak})

	doTestsParam(t, []string{
		"- a  \n- b  \n  c  \n", "<ul>\n<li>a</li>\n<li>b<br>\nc</li>\n</ul>\n",
		"T  \n: d  \n", "<dl>\n<dt>T</dt>\n<dd>d</dd>\n</dl>\n",
	}, TestParams{extensions: parser.CommonExtensions})

	// as at the end of a paragraph, the backslash is literal
	doTestsParam(t, []string{
		"- a\\\n- b\\\n  c\n", "<ul>\n<li>a\\</li>\n<li>b<br>\nc</li>\n</ul>\n",
		"a\\\n", "<p>a\\</p>\n",
	}, TestParams{extensions: parser.CommonExtensions | parser.BackslashLineBreak})

	// a break at the end of link text is kept: the paragraph goes on after it
	doTestsParam(t, []string{
		"[a\n](u) b\n", "<p><a href=\"u\">a<br>\n</a> b</p>\n",
	}, TestParams{extensions: parser.CommonExtensions | parser.HardLineBreak})
	doTestsParam(t, []string{
		"[a  \n](u) b\n", "<p><a href=\"u\">a<br>\n</a> b</p>\n",
	}, TestParams{extensions: parser.CommonExtensions})
	doTestsParam(t, []string{
		"[a\\\n](u) b\n", "<p><a href=\"u\">a<br>\n</a> b</p>\n",
	}, TestParams{extensions: parser.CommonExtensions | parser.BackslashLineBreak})

	got := runMarkdown("a[^1]\n\n[^1]: note\n", TestParams{extensions: parser.Footnotes | parser.HardLineBreak})
	if want := "<li id=\"fn:1\">note</li>"; !strings.Contains(got, want) {
		t.Errorf("got %q, want it to contain %q", got, want)
	}
}

func TestInlineLink(t *testing.T) {
	var tests = []string{
		"[foo](/bar/)\n",
		"<p><a href=\"/bar/\">foo</a></p>\n",

		"[foo with a title](/bar/ \"title\")\n",
		"<p><a href=\"/bar/\" title=\"title\">foo with a title</a></p>\n",

		"[foo with a title](/bar/\t\"title\")\n",
		"<p><a href=\"/bar/\" title=\"title\">foo with a title</a></p>\n",

		"[foo with a title](/bar/ \"title\"  )\n",
		"<p><a href=\"/bar/\" title=\"title\">foo with a title</a></p>\n",

		"[foo with a title](/bar/ title with no quotes)\n",
		"<p><a href=\"/bar/ title with no quotes\">foo with a title</a></p>\n",

		"[foo]()\n",
		"<p><a href=\"\">foo</a></p>\n",

		"![foo](/bar/)\n",
		"<p><img src=\"/bar/\" alt=\"foo\" /></p>\n",

		"![foo with a title](/bar/ \"title\")\n",
		"<p><img src=\"/bar/\" alt=\"foo with a title\" title=\"title\" /></p>\n",

		"![foo with a title](/bar/\t\"title\")\n",
		"<p><img src=\"/bar/\" alt=\"foo with a title\" title=\"title\" /></p>\n",

		"![foo with a title](/bar/ \"title\"  )\n",
		"<p><img src=\"/bar/\" alt=\"foo with a title\" title=\"title\" /></p>\n",

		"![foo with a title](/bar/ title with no quotes)\n",
		"<p><img src=\"/bar/ title with no quotes\" alt=\"foo with a title\" /></p>\n",

		"![](img.jpg)\n",
		"<p><img src=\"img.jpg\" alt=\"\" /></p>\n",

		"[link](url)\n",
		"<p><a href=\"url\">link</a></p>\n",

		"[Some site](https://somesite.com/?\"something%20in%20quotes\"(blah)harp)\n",
		"<p><a href=\"https://somesite.com/?&quot;something%20in%20quotes&quot;(blah)harp\">Some site</a></p>\n",

		"![foo]()\n",
		"<p><img src=\"\" alt=\"foo\" /></p>\n",

		"[a link]\t(/with_a_tab/)\n",
		"<p><a href=\"/with_a_tab/\">a link</a></p>\n",

		"[a link]  (/with_spaces/)\n",
		"<p><a href=\"/with_spaces/\">a link</a></p>\n",

		"[text (with) [[nested] (brackets)]](/url/)\n",
		"<p><a href=\"/url/\">text (with) [[nested] (brackets)]</a></p>\n",

		"[text (with) [broken nested] (brackets)]](/url/)\n",
		"<p>[text (with) <a href=\"brackets\">broken nested</a>]](/url/)</p>\n",

		"[text\nwith a newline](/link/)\n",
		"<p><a href=\"/link/\">text\nwith a newline</a></p>\n",

		"[text in brackets] [followed](/by a link/)\n",
		"<p>[text in brackets] <a href=\"/by a link/\">followed</a></p>\n",

		"[link with\\] a closing bracket](/url/)\n",
		"<p><a href=\"/url/\">link with] a closing bracket</a></p>\n",

		"[link with\\[ an opening bracket](/url/)\n",
		"<p><a href=\"/url/\">link with[ an opening bracket</a></p>\n",

		"[link with\\) a closing paren](/url/)\n",
		"<p><a href=\"/url/\">link with) a closing paren</a></p>\n",

		"[link with\\( an opening paren](/url/)\n",
		"<p><a href=\"/url/\">link with( an opening paren</a></p>\n",

		"[link](  with whitespace)\n",
		"<p><a href=\"with whitespace\">link</a></p>\n",

		"[link](  with whitespace   )\n",
		"<p><a href=\"with whitespace\">link</a></p>\n",

		"[![image](someimage)](with image)\n",
		"<p><a href=\"with image\"><img src=\"someimage\" alt=\"image\" /></a></p>\n",

		"[link](url \"one quote - broken markdown)\n",
		"<p>[link](url &quot;one quote - broken markdown)</p>\n",

		"[link](url 'one quote - broken markdown)\n",
		"<p>[link](url 'one quote - broken markdown)</p>\n",

		"[link](<url>)\n",
		"<p><a href=\"url\">link</a></p>\n",

		"[link & ampersand](/url/)\n",
		"<p><a href=\"/url/\">link &amp; ampersand</a></p>\n",

		"[link &amp; ampersand](/url/)\n",
		"<p><a href=\"/url/\">link &amp; ampersand</a></p>\n",

		"[link](/url/&query)\n",
		"<p><a href=\"/url/&amp;query\">link</a></p>\n",

		"[[t]](/t)\n",
		"<p><a href=\"/t\">[t]</a></p>\n",

		"[link](</>)\n",
		"<p><a href=\"/\">link</a></p>\n",

		"[link](<./>)\n",
		"<p><a href=\"./\">link</a></p>\n",

		"[link](<../>)\n",
		"<p><a href=\"../\">link</a></p>\n",

		"[disambiguation](http://en.wikipedia.org/wiki/Disambiguation_(disambiguation))",
		"<p><a href=\"http://en.wikipedia.org/wiki/Disambiguation_(disambiguation)\">disambiguation</a></p>\n",
	}
	doLinkTestsInline(t, tests)

}

func TestRelAttrLink(t *testing.T) {
	var nofollowTests = []string{
		"[foo](http://bar.com/foo/)\n",
		"<p><a href=\"http://bar.com/foo/\" rel=\"nofollow\">foo</a></p>\n",

		"[foo](/bar/)\n",
		"<p><a href=\"/bar/\">foo</a></p>\n",

		"[foo](/)\n",
		"<p><a href=\"/\">foo</a></p>\n",

		"[foo](./)\n",
		"<p><a href=\"./\">foo</a></p>\n",

		"[foo](../)\n",
		"<p><a href=\"../\">foo</a></p>\n",

		"[foo](../bar)\n",
		"<p><a href=\"../bar\">foo</a></p>\n",
	}
	doTestsInlineParam(t, nofollowTests, TestParams{
		Flags: html.Safelink | html.NofollowLinks,
	})

	var noreferrerTests = []string{
		"[foo](http://bar.com/foo/)\n",
		"<p><a href=\"http://bar.com/foo/\" rel=\"noreferrer\">foo</a></p>\n",

		"[foo](/bar/)\n",
		"<p><a href=\"/bar/\">foo</a></p>\n",
	}
	doTestsInlineParam(t, noreferrerTests, TestParams{
		Flags: html.Safelink | html.NoreferrerLinks,
	})

	var nofollownoreferrerTests = []string{
		"[foo](http://bar.com/foo/)\n",
		"<p><a href=\"http://bar.com/foo/\" rel=\"nofollow noreferrer\">foo</a></p>\n",

		"[foo](/bar/)\n",
		"<p><a href=\"/bar/\">foo</a></p>\n",
	}
	doTestsInlineParam(t, nofollownoreferrerTests, TestParams{
		Flags: html.Safelink | html.NofollowLinks | html.NoreferrerLinks,
	})

	var noopenernoreferrerTests = []string{
		"[foo](http://bar.com/foo/)\n",
		"<p><a href=\"http://bar.com/foo/\" rel=\"noreferrer noopener\">foo</a></p>\n",

		"[foo](/bar/)\n",
		"<p><a href=\"/bar/\">foo</a></p>\n",
	}
	doTestsInlineParam(t, noopenernoreferrerTests, TestParams{
		Flags: html.Safelink | html.NoopenerLinks | html.NoreferrerLinks,
	})
}

func TestHrefTargetBlank(t *testing.T) {
	var tests = []string{
		// internal link
		"[foo](/bar/)\n",
		"<p><a href=\"/bar/\">foo</a></p>\n",

		"[foo](/)\n",
		"<p><a href=\"/\">foo</a></p>\n",

		"[foo](./)\n",
		"<p><a href=\"./\">foo</a></p>\n",

		"[foo](./bar)\n",
		"<p><a href=\"./bar\">foo</a></p>\n",

		"[foo](../)\n",
		"<p><a href=\"../\">foo</a></p>\n",

		"[foo](../bar)\n",
		"<p><a href=\"../bar\">foo</a></p>\n",

		"[foo](bar.html)\n",
		"<p><a href=\"bar.html\">foo</a></p>\n",

		"[foo](bar/a:b)\n",
		"<p><a href=\"bar/a:b\">foo</a></p>\n",

		"[foo](?q=1)\n",
		"<p><a href=\"?q=1\">foo</a></p>\n",

		// external link
		"[foo](http://example.com)\n",
		"<p><a href=\"http://example.com\" target=\"_blank\">foo</a></p>\n",
	}
	doTestsInlineParam(t, tests, TestParams{
		Flags: html.Safelink | html.HrefTargetBlank,
	})
}

func TestExternalLinkAttrsWithAbsolutePrefix(t *testing.T) {
	var tests = []string{
		"[foo](/bar/)\n",
		"<p><a href=\"https://example.org/bar/\">foo</a></p>\n",

		"[foo](#top)\n",
		"<p><a href=\"https://example.org/#top\">foo</a></p>\n",

		"[foo](http://example.com)\n",
		"<p><a href=\"http://example.com\" target=\"_blank\" rel=\"nofollow\">foo</a></p>\n",
	}
	doTestsInlineParam(t, tests, TestParams{
		Flags:           html.HrefTargetBlank | html.NofollowLinks,
		RendererOptions: html.RendererOptions{AbsolutePrefix: "https://example.org"},
	})
}

func TestSafeInlineLink(t *testing.T) {
	var tests = []string{
		"[foo](/bar/)\n",
		"<p><a href=\"/bar/\">foo</a></p>\n",

		"[foo](/)\n",
		"<p><a href=\"/\">foo</a></p>\n",

		"[foo](./)\n",
		"<p><a href=\"./\">foo</a></p>\n",

		"[foo](../)\n",
		"<p><a href=\"../\">foo</a></p>\n",

		"[foo](http://bar/)\n",
		"<p><a href=\"http://bar/\">foo</a></p>\n",

		"[foo](https://bar/)\n",
		"<p><a href=\"https://bar/\">foo</a></p>\n",

		"[foo](ftp://bar/)\n",
		"<p><a href=\"ftp://bar/\">foo</a></p>\n",

		"[foo](mailto:bar/)\n",
		"<p><a href=\"mailto:bar/\">foo</a></p>\n",

		"[foo](monero:4AfUP827TeRZ1cck3tZThgZbRCEwBrpcJTkA1LCiyFVuMH4b5y59bKMZHGb9y58K3gSjWDCBsB4RkGsGDhsmMG5R2qmbLeW)\n",
		"<p><a href=\"monero:4AfUP827TeRZ1cck3tZThgZbRCEwBrpcJTkA1LCiyFVuMH4b5y59bKMZHGb9y58K3gSjWDCBsB4RkGsGDhsmMG5R2qmbLeW\">foo</a></p>\n",

		"[foo](bitcoin:bc1qxy2kgdygjrsqtzq2n0yrf2493p83kkfjhx0wlh)\n",
		"<p><a href=\"bitcoin:bc1qxy2kgdygjrsqtzq2n0yrf2493p83kkfjhx0wlh\">foo</a></p>\n",

		// Not considered safe
		"[foo](baz://bar/)\n",
		"<p><tt>foo</tt></p>\n",
	}
	doSafeTestsInline(t, tests)
}

func TestReferenceLink(t *testing.T) {
	var tests = []string{
		"[link][ref]\n",
		"<p>[link][ref]</p>\n",

		"[link][ref]\n   [ref]: /url/ \"title\"\n",
		"<p><a href=\"/url/\" title=\"title\">link</a></p>\n",

		"[link][ref]\n   [ref]: /url/\n",
		"<p><a href=\"/url/\">link</a></p>\n",

		"   [ref]: /url/\n",
		"",

		"   [ref]: /url/\n[ref2]: /url/\n [ref3]: /url/\n",
		"",

		"   [ref]: /url/\n[ref2]: /url/\n [ref3]: /url/\n    [4spaces]: /url/\n",
		"<pre><code>[4spaces]: /url/\n</code></pre>\n",

		"[hmm](ref2)\n   [ref]: /url/\n[ref2]: /url/\n [ref3]: /url/\n",
		"<p><a href=\"ref2\">hmm</a></p>\n",

		"[ref]\n",
		"<p>[ref]</p>\n",

		"[ref]\n   [ref]: /url/ \"title\"\n",
		"<p><a href=\"/url/\" title=\"title\">ref</a></p>\n",

		"[ref]\n   [ref]: ../url/ \"title\"\n",
		"<p><a href=\"../url/\" title=\"title\">ref</a></p>\n",

		"[link][ref]\n   [ref]: /url/",
		"<p><a href=\"/url/\">link</a></p>\n",

		// Issue #244: reference definitions stay in the AST but must not
		// change HTML output.
		"Hello [world][wiki-world]\n\n[wiki-world]: https://wikipedia.com/blah-blah-blah\n",
		"<p>Hello <a href=\"https://wikipedia.com/blah-blah-blah\">world</a></p>\n",

		// a title can be on the next line
		"[ref]\n\n[ref]: /url/\n\"title\"\n",
		"<p><a href=\"/url/\" title=\"title\">ref</a></p>\n",

		// text that only starts like a title is a paragraph, not a title too
		"[ref]\n\n[ref]: /url/\n(note) text\n",
		"<p><a href=\"/url/\">ref</a></p>\n\n<p>(note) text</p>\n",

		"[ref]\n\n[ref]: /url/\n'a' text\n",
		"<p><a href=\"/url/\">ref</a></p>\n\n<p>'a' text</p>\n",
	}
	doLinkTestsInline(t, tests)
}

func parseTestCases(s string) []string {
	parts := strings.Split(s, "+++")
	if len(parts)%2 != 0 {
		panic("odd test tuples")
	}
	for i, s := range parts {
		parts[i] = strings.TrimLeft(s, "\n")
	}
	return parts
}

var testTagsTestCases = `a <span>tag</span>
+++
<p>a <span>tag</span></p>
+++
<span>tag</span>
+++
<p><span>tag</span></p>
+++
<span>mismatch</spandex>
+++
<p><span>mismatch</spandex></p>
+++
a <singleton /> tag
+++
<p>a <singleton /> tag</p>
`

func TestParseTestCases(t *testing.T) {
	var exp = []string{
		"a <span>tag</span>\n",
		"<p>a <span>tag</span></p>\n",

		"<span>tag</span>\n",
		"<p><span>tag</span></p>\n",

		"<span>mismatch</spandex>\n",
		"<p><span>mismatch</spandex></p>\n",

		"a <singleton /> tag\n",
		"<p>a <singleton /> tag</p>\n",
	}
	got := parseTestCases(testTagsTestCases)
	for i, sGot := range got {
		sExp := exp[i]
		if sExp != sGot {
			t.Errorf("\nExpected[%#v]\nGot     [%#v]\n", sExp, sGot)
		}
	}
}

func TestTags(t *testing.T) {
	tests := parseTestCases(testTagsTestCases)
	doTestsInline(t, tests)
}

func TestAutoLink(t *testing.T) {
	var tests = []string{
		"http://foo.com/\n",
		"<p><a href=\"http://foo.com/\">http://foo.com/</a></p>\n",

		"1 http://foo.com/\n",
		"<p>1 <a href=\"http://foo.com/\">http://foo.com/</a></p>\n",

		"1http://foo.com/\n",
		"<p>1<a href=\"http://foo.com/\">http://foo.com/</a></p>\n",

		"1.http://foo.com/\n",
		"<p>1.<a href=\"http://foo.com/\">http://foo.com/</a></p>\n",

		"1. http://foo.com/\n",
		"<ol>\n<li><a href=\"http://foo.com/\">http://foo.com/</a></li>\n</ol>\n",

		"-http://foo.com/\n",
		"<p>-<a href=\"http://foo.com/\">http://foo.com/</a></p>\n",

		"- http://foo.com/\n",
		"<ul>\n<li><a href=\"http://foo.com/\">http://foo.com/</a></li>\n</ul>\n",

		"_http://foo.com/\n",
		"<p>_<a href=\"http://foo.com/\">http://foo.com/</a></p>\n",

		"令狐http://foo.com/\n",
		"<p>令狐<a href=\"http://foo.com/\">http://foo.com/</a></p>\n",

		"令狐 http://foo.com/\n",
		"<p>令狐 <a href=\"http://foo.com/\">http://foo.com/</a></p>\n",

		"ahttp://foo.com/\n",
		"<p>ahttp://foo.com/</p>\n",

		">http://foo.com/\n",
		"<blockquote>\n<p><a href=\"http://foo.com/\">http://foo.com/</a></p>\n</blockquote>\n",

		"> http://foo.com/\n",
		"<blockquote>\n<p><a href=\"http://foo.com/\">http://foo.com/</a></p>\n</blockquote>\n",

		"go to <http://foo.com/>\n",
		"<p>go to <a href=\"http://foo.com/\">http://foo.com/</a></p>\n",

		"a secure <https://link.org>\n",
		"<p>a secure <a href=\"https://link.org\">https://link.org</a></p>\n",

		"an email <mailto:some@one.com>\n",
		"<p>an email <a href=\"mailto:some@one.com\">some@one.com</a></p>\n",

		"an email <mailto:some@one.com>\n",
		"<p>an email <a href=\"mailto:some@one.com\">some@one.com</a></p>\n",

		"an email <some@one.com>\n",
		"<p>an email <a href=\"mailto:some@one.com\">some@one.com</a></p>\n",

		"an email <some_one@two.com>\n",
		"<p>an email <a href=\"mailto:some_one@two.com\">some_one@two.com</a></p>\n",

		"a scheme has no underscore <some_one:two@three.com>\n",
		"<p>a scheme has no underscore <some_one:two@three.com></p>\n",

		"an ftp <ftp://old.com>\n",
		"<p>an ftp <a href=\"ftp://old.com\">ftp://old.com</a></p>\n",

		"an ftp <ftp:old.com>\n",
		"<p>an ftp <a href=\"ftp:old.com\">ftp:old.com</a></p>\n",

		"a link with <http://new.com?query=foo&bar>\n",
		"<p>a link with <a href=\"http://new.com?query=foo&amp;bar\">" +
			"http://new.com?query=foo&amp;bar</a></p>\n",

		"quotes mean a tag <http://new.com?query=\"foo\"&bar>\n",
		"<p>quotes mean a tag <http://new.com?query=\"foo\"&bar></p>\n",

		"quotes mean a tag <http://new.com?query='foo'&bar>\n",
		"<p>quotes mean a tag <http://new.com?query='foo'&bar></p>\n",

		"unless escaped <http://new.com?query=\\\"foo\\\"&bar>\n",
		"<p>unless escaped <a href=\"http://new.com?query=&quot;foo&quot;&amp;bar\">" +
			"http://new.com?query=&quot;foo&quot;&amp;bar</a></p>\n",

		"even a > can be escaped <http://new.com?q=\\>&etc>\n",
		"<p>even a &gt; can be escaped <a href=\"http://new.com?q=&gt;&amp;etc\">" +
			"http://new.com?q=&gt;&amp;etc</a></p>\n",

		"<a href=\"http://fancy.com\">http://fancy.com</a>\n",
		"<p><a href=\"http://fancy.com\">http://fancy.com</a></p>\n",

		"<a href=\"http://fancy.com\">This is a link</a>\n",
		"<p><a href=\"http://fancy.com\">This is a link</a></p>\n",

		"<a href=\"http://www.fancy.com/A_B.pdf\">http://www.fancy.com/A_B.pdf</a>\n",
		"<p><a href=\"http://www.fancy.com/A_B.pdf\">http://www.fancy.com/A_B.pdf</a></p>\n",

		"(<a href=\"http://www.fancy.com/A_B\">http://www.fancy.com/A_B</a> (\n",
		"<p>(<a href=\"http://www.fancy.com/A_B\">http://www.fancy.com/A_B</a> (</p>\n",

		"(<a href=\"http://www.fancy.com/A_B\">http://www.fancy.com/A_B</a> (part two: <a href=\"http://www.fancy.com/A_B\">http://www.fancy.com/A_B</a>)).\n",
		"<p>(<a href=\"http://www.fancy.com/A_B\">http://www.fancy.com/A_B</a> (part two: <a href=\"http://www.fancy.com/A_B\">http://www.fancy.com/A_B</a>)).</p>\n",

		"http://www.foo.com<br />\n",
		"<p><a href=\"http://www.foo.com\">http://www.foo.com</a><br /></p>\n",

		"http://foo.com/viewtopic.php?f=18&amp;t=297",
		"<p><a href=\"http://foo.com/viewtopic.php?f=18&amp;t=297\">http://foo.com/viewtopic.php?f=18&amp;t=297</a></p>\n",

		"http://foo.com/viewtopic.php?param=&quot;18&quot;zz",
		"<p><a href=\"http://foo.com/viewtopic.php?param=&quot;18&quot;zz\">http://foo.com/viewtopic.php?param=&quot;18&quot;zz</a></p>\n",

		"http://foo.com/viewtopic.php?param=&quot;18&quot;",
		"<p><a href=\"http://foo.com/viewtopic.php?param=&quot;18&quot;\">http://foo.com/viewtopic.php?param=&quot;18&quot;</a></p>\n",

		"<a href=\"https://fancy.com\">https://fancy.com</a>\n",
		"<p><a href=\"https://fancy.com\">https://fancy.com</a></p>\n",

		"https://en.wikipedia.org/wiki/Go_(language) is\n",
		"<p><a href=\"https://en.wikipedia.org/wiki/Go_(language)\">https://en.wikipedia.org/wiki/Go_(language)</a> is</p>\n",

		"(see https://en.wikipedia.org/wiki/Go_(language))\n",
		"<p>(see <a href=\"https://en.wikipedia.org/wiki/Go_(language)\">https://en.wikipedia.org/wiki/Go_(language)</a>)</p>\n",

		"((https://example.com/a))\n",
		"<p>((<a href=\"https://example.com/a\">https://example.com/a</a>))</p>\n",

		"https://example.com/a)) stray\n",
		"<p><a href=\"https://example.com/a\">https://example.com/a</a>)) stray</p>\n",

		"[(https://example.com/a_(b))]\n",
		"<p>[(<a href=\"https://example.com/a_(b)\">https://example.com/a_(b)</a>)]</p>\n",

		"set it to \"https://example.com/a\".\n",
		"<p>set it to &quot;<a href=\"https://example.com/a\">https://example.com/a</a>&quot;.</p>\n",

		"'https://example.com/a', or \"https://example.com/a\";\n",
		"<p>'<a href=\"https://example.com/a\">https://example.com/a</a>', or &quot;<a href=\"https://example.com/a\">https://example.com/a</a>&quot;;</p>\n",

		"is it https://example.com/a? No: https://example.com/a!\n",
		"<p>is it <a href=\"https://example.com/a\">https://example.com/a</a>? No: <a href=\"https://example.com/a\">https://example.com/a</a>!</p>\n",

		"at https://example.com/a: x, https://example.com/a...\n",
		"<p>at <a href=\"https://example.com/a\">https://example.com/a</a>: x, <a href=\"https://example.com/a\">https://example.com/a</a>...</p>\n",

		"(see https://example.com/a.)\n",
		"<p>(see <a href=\"https://example.com/a\">https://example.com/a</a>.)</p>\n",

		"https://example.com/?a=\"b\"&c=it's:d. end\n",
		"<p><a href=\"https://example.com/?a=&quot;b&quot;&amp;c=it's:d\">https://example.com/?a=&quot;b&quot;&amp;c=it's:d</a>. end</p>\n",

		"https://example.com/a\\? end\n",
		"<p><a href=\"https://example.com/a?\">https://example.com/a?</a> end</p>\n",

		// an even run of backslashes escapes itself, not the trailing punctuation
		"https://example.com/a\\\\. end\n",
		"<p><a href=\"https://example.com/a\\\">https://example.com/a\\</a>. end</p>\n",
	}
	doLinkTestsInline(t, tests)
}

// Links can't contain links, so an autolink in the text of one is only text.
func TestAutoLinkInLinkText(t *testing.T) {
	doLinkTestsInline(t, []string{
		"[<http://a.com/1>][v] [see <me@a.com>](/u)\n\n[v]: http://a.com/1/\n",
		"<p><a href=\"http://a.com/1/\">http://a.com/1</a> <a href=\"/u\">see me@a.com</a></p>\n",
	})
}

// An entity in a URL is the character it names, also in the link text, which
// Smartypants used to show as "&amp;amp;".
func TestAutoLinkEntity(t *testing.T) {
	tests := []string{
		"https://example.com/?a=1&amp;b=2&copy;\n",
		"<p><a href=\"https://example.com/?a=1&amp;b=2©\">https://example.com/?a=1&amp;b=2©</a></p>\n",

		"https://example.com/&amp;.\n",
		"<p><a href=\"https://example.com/&amp;\">https://example.com/&amp;</a>.</p>\n",

		"<https://example.com/?a=1&#38;b=2>\n",
		"<p><a href=\"https://example.com/?a=1&amp;b=2\">https://example.com/?a=1&amp;b=2</a></p>\n",

		// not an entity
		"https://example.com/a&b; https://example.com/&notit;\n",
		"<p><a href=\"https://example.com/a&amp;b;\">https://example.com/a&amp;b;</a> <a href=\"https://example.com/&amp;notit;\">https://example.com/&amp;notit;</a></p>\n",
	}
	doLinkTestsInline(t, tests)
	doTestsInlineParam(t, tests, TestParams{Flags: html.Smartypants})

	// an escaped '&' starts no entity, and the text shows "&amp;" as written
	for _, flags := range []html.Flags{0, html.Smartypants} {
		got := runMarkdown("https://example.com/a\\&amp;b\n", TestParams{extensions: parser.Autolink, Flags: flags})
		if want := ">https://example.com/a&amp;amp;b</a>"; !strings.Contains(got, want) {
			t.Errorf("flags %d: got %q, want it to contain %q", flags, got, want)
		}
	}
}

// As in CommonMark, a link title has its escapes and entities decoded. A
// backslash escapes only ASCII punctuation.
func TestLinkTitleEscapes(t *testing.T) {
	doLinkTestsInline(t, []string{
		"[t](/u \"x &amp; y &copy; &#169;\")\n",
		"<p><a href=\"/u\" title=\"x &amp; y © ©\">t</a></p>\n",

		"[t](/u \"a \\\"q\\\" b\") [t](/u 'a \\' b') [t](/u \"a\\*b\")\n",
		"<p><a href=\"/u\" title=\"a &quot;q&quot; b\">t</a> <a href=\"/u\" title=\"a ' b\">t</a> <a href=\"/u\" title=\"a*b\">t</a></p>\n",

		// an escaped '&' and a backslash that escapes nothing stay
		"[t](/u \"a\\&amp;b\") [t](/u \"C:\\dir\") [t](/u \"a\\\\b\")\n",
		"<p><a href=\"/u\" title=\"a&amp;amp;b\">t</a> <a href=\"/u\" title=\"C:\\dir\">t</a> <a href=\"/u\" title=\"a\\b\">t</a></p>\n",

		"![i](/u \"x &amp; y\")\n",
		"<p><img src=\"/u\" alt=\"i\" title=\"x &amp; y\" /></p>\n",

		"[t]\n\n[t]: /u \"a \\\"q\\\" &amp;\"\n",
		"<p><a href=\"/u\" title=\"a &quot;q&quot; &amp;\">t</a></p>\n",
	})
}

// An image description is text too: its escapes and entities are decoded.
func TestImageDescriptionUnescape(t *testing.T) {
	doLinkTestsInline(t, []string{
		"![Tom &amp; Jerry &copy; \\[a\\_b\\]](/u) ![C:\\dir \\&amp; *x*](/u)\n",
		"<p><img src=\"/u\" alt=\"Tom &amp; Jerry © [a_b]\" /> <img src=\"/u\" alt=\"C:\\dir &amp;amp; *x*\" /></p>\n",

		"![a \\&lt;b&gt; &quot;c&quot;][r]\n\n[r]: /u\n",
		"<p><img src=\"/u\" alt=\"a &amp;lt;b&gt; &quot;c&quot;\" /></p>\n",
	})
}

// With a space before it, `(url)` is still the destination of a link, but an
// aside in parentheses is text.
func TestLinkTextBeforeAside(t *testing.T) {
	doLinkTestsInline(t, []string{
		"[t] (/u) [t]\n(/u \"title\")\n",
		"<p><a href=\"/u\">t</a> <a href=\"/u\" title=\"title\">t</a></p>\n",

		"a [regular expression] (aka \"regex\")\n\n[regular expression]: /re\n",
		"<p>a <a href=\"/re\">regular expression</a> (aka &quot;regex&quot;)</p>\n",

		"[ref] (see the docs) [ref] (unclosed\n\n[ref]: /u\n",
		"<p><a href=\"/u\">ref</a> (see the docs) <a href=\"/u\">ref</a> (unclosed</p>\n",

		"fix [skip ci] (by Jane Doe) ![logo]\n(our new logo)\n",
		"<p>fix [skip ci] (by Jane Doe) ![logo]\n(our new logo)</p>\n",

		"fix [skip ci] ([#12](/12)) ![logo]\n([new][ref])\n\n[ref]: /u\n",
		"<p>fix [skip ci] (<a href=\"/12\">#12</a>) ![logo]\n(<a href=\"/u\">new</a>)</p>\n",

		// without the space it is the destination
		"[t]([a](/b)) [t] (/u?a[]=1)\n",
		"<p><a href=\"[a](/b)\">t</a> <a href=\"/u?a[]=1\">t</a></p>\n",
	})
}

// As in CommonMark, a title can be in parentheses, which it can only have
// escaped. Otherwise they stay part of the destination.
func TestLinkTitleInParentheses(t *testing.T) {
	doLinkTestsInline(t, []string{
		"[t](/u (title)) [t](/u (a \\) \\( b)) [t](/u  (title)  )\n",
		"<p><a href=\"/u\" title=\"title\">t</a> <a href=\"/u\" title=\"a ) ( b\">t</a> <a href=\"/u\" title=\"title\">t</a></p>\n",

		"[t](/u\n(title)) [t](/a(b) (title)) [t](<a b> (title))\n",
		"<p><a href=\"/u\" title=\"title\">t</a> <a href=\"/a(b)\" title=\"title\">t</a> <a href=\"a b\" title=\"title\">t</a></p>\n",

		"![i](/u (x &amp; y))\n",
		"<p><img src=\"/u\" alt=\"i\" title=\"x &amp; y\" /></p>\n",

		// an empty title is none, as with quotes
		"[t](/u ())\n",
		"<p><a href=\"/u\">t</a></p>\n",

		// not a title: a '(' inside, or text after it
		"[t](/u (a (b) c)) [t](/u (x) y)\n",
		"<p><a href=\"/u (a (b) c)\">t</a> <a href=\"/u (x) y\">t</a></p>\n",
	})
}

// As in text, a backslash in a destination escapes only ASCII punctuation. It
// also escapes a space, which would end the destination.
func TestLinkDestinationBackslash(t *testing.T) {
	doLinkTestsInline(t, []string{
		"[t](docs\\guide.md) ![i](docs\\guide.png)\n",
		"<p><a href=\"docs\\guide.md\">t</a> <img src=\"docs\\guide.png\" alt=\"i\" /></p>\n",

		"[t]\n\n[t]: docs\\guide.md\n",
		"<p><a href=\"docs\\guide.md\">t</a></p>\n",

		"<https://example.com/a\\b> https://example.com/a\\b\n",
		"<p><a href=\"https://example.com/a\\b\">https://example.com/a\\b</a> <a href=\"https://example.com/a\\b\">https://example.com/a\\b</a></p>\n",

		"[t](/a\\_b\\)c\\\\d) [t](my\\ file.md)\n",
		"<p><a href=\"/a_b)c\\d\">t</a> <a href=\"my file.md\">t</a></p>\n",
	})
}

// The parser decodes an entity in a link destination, and an escaped '&' starts
// none, as in CommonMark.
func TestLinkDestinationEntity(t *testing.T) {
	doLinkTestsInline(t, []string{
		"[t](/a&amp;b) [t](/a\\&amp;b) [t](/?a=1&b=2)\n",
		"<p><a href=\"/a&amp;b\">t</a> <a href=\"/a&amp;amp;b\">t</a> <a href=\"/?a=1&amp;b=2\">t</a></p>\n",

		"![i](/a\\&amp;b)\n",
		"<p><img src=\"/a&amp;amp;b\" alt=\"i\" /></p>\n",

		"[t]\n\n[t]: /a\\&amp;b\n",
		"<p><a href=\"/a&amp;amp;b\">t</a></p>\n",

		"https://example.com/a\\&amp;b\n",
		"<p><a href=\"https://example.com/a&amp;amp;b\">https://example.com/a&amp;amp;b</a></p>\n",
	})
}

var footnoteTests = []string{
	"testing footnotes.[^a]\n\n[^a]: This is the note\n",
	`<p>testing footnotes.<sup class="footnote-ref" id="fnref:a"><a href="#fn:a">1</a></sup></p>

<div class="footnotes">

<hr />

<ol>
<li id="fn:a">This is the note</li>
</ol>

</div>
`,

	`testing long[^b] notes.

[^b]: Paragraph 1

	Paragraph 2

	` + "```\n\tsome code\n\t```" + `

	Paragraph 3

No longer in the footnote
`,
	`<p>testing long<sup class="footnote-ref" id="fnref:b"><a href="#fn:b">1</a></sup> notes.</p>

<p>No longer in the footnote</p>

<div class="footnotes">

<hr />

<ol>
<li id="fn:b"><p>Paragraph 1</p>

<p>Paragraph 2</p>

<p>
<pre><code>some code
</code></pre>
</p>

<p>Paragraph 3</p></li>
</ol>

</div>
`,

	`testing[^c] multiple[^d] notes.

[^c]: this is [note] c


omg

[^d]: this is note d

what happens here

[note]: /link/c

`,
	`<p>testing<sup class="footnote-ref" id="fnref:c"><a href="#fn:c">1</a></sup> multiple<sup class="footnote-ref" id="fnref:d"><a href="#fn:d">2</a></sup> notes.</p>

<p>omg</p>

<p>what happens here</p>

<div class="footnotes">

<hr />

<ol>
<li id="fn:c">this is <a href="/link/c">note</a> c</li>

<li id="fn:d">this is note d</li>
</ol>

</div>
`,

	"testing inline^[this is the note] notes.\n",
	`<p>testing inline<sup class="footnote-ref" id="fnref:this-is-the-note"><a href="#fn:this-is-the-note">1</a></sup> notes.</p>

<div class="footnotes">

<hr />

<ol>
<li id="fn:this-is-the-note">this is the note</li>
</ol>

</div>
`,

	"testing multiple[^1] types^[inline note] of notes[^2]\n\n[^2]: the second deferred note\n[^1]: the first deferred note\n\n\twhich happens to be a block\n",
	`<p>testing multiple<sup class="footnote-ref" id="fnref:1"><a href="#fn:1">1</a></sup> types<sup class="footnote-ref" id="fnref:inline-note"><a href="#fn:inline-note">2</a></sup> of notes<sup class="footnote-ref" id="fnref:2"><a href="#fn:2">3</a></sup></p>

<div class="footnotes">

<hr />

<ol>
<li id="fn:1"><p>the first deferred note</p>

<p>which happens to be a block</p></li>

<li id="fn:inline-note">inline note</li>

<li id="fn:2">the second deferred note</li>
</ol>

</div>
`,

	`This is a footnote[^1]^[and this is an inline footnote]

[^1]: the footnote text.

    may be multiple paragraphs.
`,
	`<p>This is a footnote<sup class="footnote-ref" id="fnref:1"><a href="#fn:1">1</a></sup><sup class="footnote-ref" id="fnref:and-this-is-an-i"><a href="#fn:and-this-is-an-i">2</a></sup></p>

<div class="footnotes">

<hr />

<ol>
<li id="fn:1"><p>the footnote text.</p>

<p>may be multiple paragraphs.</p></li>

<li id="fn:and-this-is-an-i">and this is an inline footnote</li>
</ol>

</div>
`,

	"empty footnote[^]\n\n[^]: fn text",
	"<p>empty footnote<sup class=\"footnote-ref\" id=\"fnref:\"><a href=\"#fn:\">1</a></sup></p>\n\n<div class=\"footnotes\">\n\n<hr />\n\n<ol>\n<li id=\"fn:\">fn text</li>\n</ol>\n\n</div>\n",

	"Some text.[^note1]\n\n[^note1]: fn1",
	"<p>Some text.<sup class=\"footnote-ref\" id=\"fnref:note1\"><a href=\"#fn:note1\">1</a></sup></p>\n\n<div class=\"footnotes\">\n\n<hr />\n\n<ol>\n<li id=\"fn:note1\">fn1</li>\n</ol>\n\n</div>\n",

	"Some text.[^note1][^note2]\n\n[^note1]: fn1\n[^note2]: fn2\n",
	"<p>Some text.<sup class=\"footnote-ref\" id=\"fnref:note1\"><a href=\"#fn:note1\">1</a></sup><sup class=\"footnote-ref\" id=\"fnref:note2\"><a href=\"#fn:note2\">2</a></sup></p>\n\n<div class=\"footnotes\">\n\n<hr />\n\n<ol>\n<li id=\"fn:note1\">fn1</li>\n\n<li id=\"fn:note2\">fn2</li>\n</ol>\n\n</div>\n",

	`Bla bla [^1] [WWW][w3]

[^1]: This is a footnote

[w3]: http://www.w3.org/
`,
	`<p>Bla bla <sup class="footnote-ref" id="fnref:1"><a href="#fn:1">1</a></sup> <a href="http://www.w3.org/">WWW</a></p>

<div class="footnotes">

<hr />

<ol>
<li id="fn:1">This is a footnote</li>
</ol>

</div>
`,

	`This is exciting![^fn1]

[^fn1]: Fine print
`,
	`<p>This is exciting!<sup class="footnote-ref" id="fnref:fn1"><a href="#fn:fn1">1</a></sup></p>

<div class="footnotes">

<hr />

<ol>
<li id="fn:fn1">Fine print</li>
</ol>

</div>
`,

	`This text does not reference a footnote.

[^footnote]: But it has a footnote! And it gets omitted.
`,
	"<p>This text does not reference a footnote.</p>\n",

	`testing footnotes.[^a]
 test footnotes the second.[^b]
 [^a]: This is the first note[^a].
[^b]: this is the second note.[^a]
`,
	`<p>testing footnotes.<sup class="footnote-ref" id="fnref:a"><a href="#fn:a">1</a></sup>
 test footnotes the second.<sup class="footnote-ref" id="fnref:b"><a href="#fn:b">2</a></sup></p>

<div class="footnotes">

<hr />

<ol>
<li id="fn:a">This is the first note<sup class="footnote-ref" id="fnref:a-2"><a href="#fn:a">1</a></sup>.</li>

<li id="fn:b">this is the second note.<sup class="footnote-ref" id="fnref:a-3"><a href="#fn:a">1</a></sup></li>
</ol>

</div>
`,

	// A footnote referenced twice gets a suffixed id for the second
	// reference, so the document does not repeat an id.
	"one[^x] two[^x] three[^y]\n\n[^x]: note x\n[^y]: note y\n",
	`<p>one<sup class="footnote-ref" id="fnref:x"><a href="#fn:x">1</a></sup> two<sup class="footnote-ref" id="fnref:x-2"><a href="#fn:x">1</a></sup> three<sup class="footnote-ref" id="fnref:y"><a href="#fn:y">2</a></sup></p>

<div class="footnotes">

<hr />

<ol>
<li id="fn:x">note x</li>

<li id="fn:y">note y</li>
</ol>

</div>
`,

	// Two inline notes with the same text are two notes, not one.
	"one^[same] two^[same]\n",
	`<p>one<sup class="footnote-ref" id="fnref:same"><a href="#fn:same">1</a></sup> two<sup class="footnote-ref" id="fnref:same-2"><a href="#fn:same-2">2</a></sup></p>

<div class="footnotes">

<hr />

<ol>
<li id="fn:same">same</li>

<li id="fn:same-2">same</li>
</ol>

</div>
`,

	// A footnote whose fragment an inline note took gets its own.
	"a^[x] b[^x]\n\n[^x]: deferred x\n",
	`<p>a<sup class="footnote-ref" id="fnref:x"><a href="#fn:x">1</a></sup> b<sup class="footnote-ref" id="fnref:x-2"><a href="#fn:x-2">2</a></sup></p>

<div class="footnotes">

<hr />

<ol>
<li id="fn:x">x</li>

<li id="fn:x-2">deferred x</li>
</ol>

</div>
`,

	// So does one whose label is the suffixed fragment of an inline note.
	"a^[same] b^[same] c[^same-2]\n\n[^same-2]: deferred\n",
	`<p>a<sup class="footnote-ref" id="fnref:same"><a href="#fn:same">1</a></sup> b<sup class="footnote-ref" id="fnref:same-2"><a href="#fn:same-2">2</a></sup> c<sup class="footnote-ref" id="fnref:same-2-2"><a href="#fn:same-2-2">3</a></sup></p>

<div class="footnotes">

<hr />

<ol>
<li id="fn:same">same</li>

<li id="fn:same-2">same</li>

<li id="fn:same-2-2">deferred</li>
</ol>

</div>
`,

	// Labels with the same slug are two notes.
	"a[^a b] b[^a-b] c[^a b]\n\n[^a b]: AB\n[^a-b]: A-B\n",
	`<p>a<sup class="footnote-ref" id="fnref:a-b"><a href="#fn:a-b">1</a></sup> b<sup class="footnote-ref" id="fnref:a-b-2"><a href="#fn:a-b-2">2</a></sup> c<sup class="footnote-ref" id="fnref:a-b-3"><a href="#fn:a-b">1</a></sup></p>

<div class="footnotes">

<hr />

<ol>
<li id="fn:a-b">AB</li>

<li id="fn:a-b-2">A-B</li>
</ol>

</div>
`,

	// A footnote marker before a destination is a link, and keeps its text,
	// as in CommonMark and GitHub: the link is there whether or not the
	// footnote is defined.
	"[^1](c) w\n",
	"<p><a href=\"c\">^1</a> w</p>\n",

	"[^1](c) w\n\n[^1]: note\n",
	"<p><a href=\"c\">^1</a> w</p>\n",

	"^[x](c) w\n",
	"<p>^<a href=\"c\">x</a> w</p>\n",

	// A footnote marker followed by whitespace, or by a destination that is
	// not valid, is the footnote, and the text after it is text. An undefined
	// footnote is literal text.
	"fact[^1] (see) w\n\n[^1]: note\n",
	"<p>fact<sup class=\"footnote-ref\" id=\"fnref:1\"><a href=\"#fn:1\">1</a></sup> (see) w</p>\n\n<div class=\"footnotes\">\n\n<hr />\n\n<ol>\n<li id=\"fn:1\">note</li>\n</ol>\n\n</div>\n",

	"fact[^1]\n(see) w\n\n[^1]: note\n",
	"<p>fact<sup class=\"footnote-ref\" id=\"fnref:1\"><a href=\"#fn:1\">1</a></sup>\n(see) w</p>\n\n<div class=\"footnotes\">\n\n<hr />\n\n<ol>\n<li id=\"fn:1\">note</li>\n</ol>\n\n</div>\n",

	"fact[^1](see below) w\n\n[^1]: note\n",
	"<p>fact<sup class=\"footnote-ref\" id=\"fnref:1\"><a href=\"#fn:1\">1</a></sup>(see below) w</p>\n\n<div class=\"footnotes\">\n\n<hr />\n\n<ol>\n<li id=\"fn:1\">note</li>\n</ol>\n\n</div>\n",

	"fact[^1] (see) w\n",
	"<p>fact[^1] (see) w</p>\n",

	"fact^[note] (see) w\n",
	"<p>fact<sup class=\"footnote-ref\" id=\"fnref:note\"><a href=\"#fn:note\">1</a></sup> (see) w</p>\n\n<div class=\"footnotes\">\n\n<hr />\n\n<ol>\n<li id=\"fn:note\">note</li>\n</ol>\n\n</div>\n",

	"fact^[note](see below) w\n",
	"<p>fact<sup class=\"footnote-ref\" id=\"fnref:note\"><a href=\"#fn:note\">1</a></sup>(see below) w</p>\n\n<div class=\"footnotes\">\n\n<hr />\n\n<ol>\n<li id=\"fn:note\">note</li>\n</ol>\n\n</div>\n",

	"fact^[note](unclosed\n",
	"<p>fact<sup class=\"footnote-ref\" id=\"fnref:note\"><a href=\"#fn:note\">1</a></sup>(unclosed</p>\n\n<div class=\"footnotes\">\n\n<hr />\n\n<ol>\n<li id=\"fn:note\">note</li>\n</ol>\n\n</div>\n",

	"fact^[note] [a]\n\n[a]: /u\n",
	"<p>fact<sup class=\"footnote-ref\" id=\"fnref:note\"><a href=\"#fn:note\">1</a></sup> <a href=\"/u\">a</a></p>\n\n<div class=\"footnotes\">\n\n<hr />\n\n<ol>\n<li id=\"fn:note\">note</li>\n</ol>\n\n</div>\n",
}

// A footnote from ReferenceOverride is a new reference for each use, and
// all of them are the one note.
func TestFootnoteReferenceOverrideUsedTwice(t *testing.T) {
	p := parser.NewWithExtensions(parser.CommonExtensions | parser.Footnotes)
	p.ReferenceOverride = func(ref string) (*parser.Reference, bool) {
		if ref == "o" {
			return &parser.Reference{Link: "o", Title: "over"}, true
		}
		return nil, false
	}
	got := string(ToHTML([]byte("a[^o] b[^o]\n"), p, nil))
	exp := `<p>a<sup class="footnote-ref" id="fnref:o"><a href="#fn:o">1</a></sup> b<sup class="footnote-ref" id="fnref:o-2"><a href="#fn:o">1</a></sup></p>`
	if !strings.HasPrefix(got, exp) || strings.Count(got, "<li ") != 1 {
		t.Errorf("got %q", got)
	}
}

// When a repeated footnote claims another footnote's natural fnref id (fnref:x-2),
// the second footnote's return link must point at its own suffixed ref (fnref:x-2-2).
func TestFootnoteReturnLinkCollision(t *testing.T) {
	p := parser.NewWithExtensions(parser.CommonExtensions | parser.Footnotes)
	r := html.NewRenderer(html.RendererOptions{Flags: html.FootnoteReturnLinks})
	got := string(ToHTML([]byte("a[^x] b[^x] c[^x-2]\n\n[^x]: first\n[^x-2]: second\n"), p, r))
	for _, want := range []string{
		`id="fnref:x"`,
		`id="fnref:x-2"`,
		`id="fnref:x-2-2"`,
		`<li id="fn:x">first <a class="footnote-return" href="#fnref:x">`,
		`<li id="fn:x-2">second <a class="footnote-return" href="#fnref:x-2-2">`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("got %q, want it to contain %q", got, want)
		}
	}
}

func TestFootnotes(t *testing.T) {
	doTestsInlineParam(t, footnoteTests, TestParams{
		extensions: parser.Footnotes,
	})
}

func TestFootnotesWithParameters(t *testing.T) {
	tests := make([]string, len(footnoteTests))

	prefix := "testPrefix"
	returnText := "ret"
	re := regexp.MustCompile(`(?ms)<li id="fn:(\S+?)">(.*?)</li>`)

	// Transform the test expectations to match the parameters we're using.
	for i, test := range footnoteTests {
		if i%2 == 1 {
			test = strings.Replace(test, "fn:", "fn:"+prefix, -1)
			test = strings.Replace(test, "fnref:", "fnref:"+prefix, -1)
			test = re.ReplaceAllString(test, `<li id="fn:$1">$2 <a class="footnote-return" href="#fnref:$1">ret</a></li>`)
		}
		tests[i] = test
	}

	params := html.RendererOptions{
		FootnoteAnchorPrefix:       prefix,
		FootnoteReturnLinkContents: returnText,
	}

	doTestsInlineParam(t, tests, TestParams{
		extensions:      parser.Footnotes,
		Flags:           html.FootnoteReturnLinks,
		RendererOptions: params,
	})
}

func TestNestedFootnotes(t *testing.T) {
	var tests = []string{
		`Paragraph.[^fn1]

[^fn1]:
  Asterisk[^fn2]

[^fn2]:
  Obelisk`,
		`<p>Paragraph.<sup class="footnote-ref" id="fnref:fn1"><a href="#fn:fn1">1</a></sup></p>

<div class="footnotes">

<hr />

<ol>
<li id="fn:fn1">Asterisk<sup class="footnote-ref" id="fnref:fn2"><a href="#fn:fn2">2</a></sup></li>

<li id="fn:fn2">Obelisk</li>
</ol>

</div>
`,
		`This uses footnote A.[^A]

This uses footnote C.[^C]

[^A]:
  A note. use itself.[^A]
[^B]:
  B note, uses A to test duplicate.[^A]
[^C]:
  C note, uses B.[^B]
`,

		`<p>This uses footnote A.<sup class="footnote-ref" id="fnref:A"><a href="#fn:A">1</a></sup></p>

<p>This uses footnote C.<sup class="footnote-ref" id="fnref:C"><a href="#fn:C">2</a></sup></p>

<div class="footnotes">

<hr />

<ol>
<li id="fn:A">A note. use itself.<sup class="footnote-ref" id="fnref:A-2"><a href="#fn:A">1</a></sup></li>

<li id="fn:C">C note, uses B.<sup class="footnote-ref" id="fnref:B"><a href="#fn:B">3</a></sup></li>

<li id="fn:B">B note, uses A to test duplicate.<sup class="footnote-ref" id="fnref:A-3"><a href="#fn:A">1</a></sup></li>
</ol>

</div>
`,
	}
	doTestsInlineParam(t, tests, TestParams{extensions: parser.Footnotes})
}

// A footnote with more than one block can have a table and refer to other
// footnotes, as the rest of the document can.
func TestFootnoteBlocks(t *testing.T) {
	doTestsInlineParam(t, []string{
		`Prices.[^1]

[^1]: Per month:

    | Plan | Price |
    | ---- | ----- |
    | Pro  | *10*  |
`,
		`<p>Prices.<sup class="footnote-ref" id="fnref:1"><a href="#fn:1">1</a></sup></p>

<div class="footnotes">

<hr />

<ol>
<li id="fn:1"><p>Per month:</p>

<table>
<thead>
<tr>
<th>Plan</th>
<th>Price</th>
</tr>
</thead>

<tbody>
<tr>
<td>Pro</td>
<td><em>10</em></td>
</tr>
</tbody>
</table>
</li>
</ol>

</div>
`,

		`One[^1] and two.[^2]

[^1]: First

    See also.[^a]

[^2]: Second.[^b]

[^a]: Note a

    - item[^c]

[^b]: Note b

[^c]: Note c
`,
		`<p>One<sup class="footnote-ref" id="fnref:1"><a href="#fn:1">1</a></sup> and two.<sup class="footnote-ref" id="fnref:2"><a href="#fn:2">2</a></sup></p>

<div class="footnotes">

<hr />

<ol>
<li id="fn:1"><p>First</p>

<p>See also.<sup class="footnote-ref" id="fnref:a"><a href="#fn:a">3</a></sup></p></li>

<li id="fn:2">Second.<sup class="footnote-ref" id="fnref:b"><a href="#fn:b">4</a></sup></li>

<li id="fn:a"><p>Note a</p>

<ul>
<li>item<sup class="footnote-ref" id="fnref:c"><a href="#fn:c">5</a></sup></li>
</ul></li>

<li id="fn:b">Note b</li>

<li id="fn:c">Note c</li>
</ol>

</div>
`,

		// a link that is defined in a later footnote
		`One[^1] and two.[^2]

[^1]: First

    See [docs].

[^2]: Second

    [docs]: http://example.com/
`,
		`<p>One<sup class="footnote-ref" id="fnref:1"><a href="#fn:1">1</a></sup> and two.<sup class="footnote-ref" id="fnref:2"><a href="#fn:2">2</a></sup></p>

<div class="footnotes">

<hr />

<ol>
<li id="fn:1"><p>First</p>

<p>See <a href="http://example.com/">docs</a>.</p></li>

<li id="fn:2"><p>Second</p>
</li>
</ol>

</div>
`,
	}, TestParams{extensions: parser.Footnotes | parser.Tables})
}

func TestInlineComments(t *testing.T) {
	var tests = []string{
		"Hello <!-- there ->\n",
		"<p>Hello &lt;!&mdash; there &ndash;&gt;</p>\n",

		"Hello <!-- there -->\n",
		"<p>Hello <!-- there --></p>\n",

		"Hello <!-- there -->",
		"<p>Hello <!-- there --></p>\n",

		"Hello <!---->\n",
		"<p>Hello <!----></p>\n",

		"Hello <!-- there -->\na",
		"<p>Hello <!-- there -->\na</p>\n",

		"* list <!-- item -->\n",
		"<ul>\n<li>list <!-- item --></li>\n</ul>\n",

		"<!-- Front --> comment\n",
		"<p><!-- Front --> comment</p>\n",

		"blahblah\n<!--- foo -->\nrhubarb\n",
		"<p>blahblah\n<!--- foo -->\nrhubarb</p>\n",
	}
	doTestsInlineParam(t, tests, TestParams{Flags: html.Smartypants | html.SmartypantsDashes})
}

// An autolink's text is the URL itself, so smartypants must not rewrite
// (c), -- or ... inside it, while ordinary link text still gets them.
func TestSmartypantsLeavesAutolinkTextAlone(t *testing.T) {
	var tests = []string{
		"https://example.com/a_(c)\n",
		"<p><a href=\"https://example.com/a_(c)\">https://example.com/a_(c)</a></p>\n",

		"<https://example.com/a--b>\n",
		"<p><a href=\"https://example.com/a--b\">https://example.com/a--b</a></p>\n",

		"<foo--bar@example.com>\n",
		"<p><a href=\"mailto:foo--bar@example.com\">foo--bar@example.com</a></p>\n",

		"[(c) -- text](https://example.com)\n",
		"<p><a href=\"https://example.com\">&copy; &mdash; text</a></p>\n",
	}
	doTestsInlineParam(t, tests, TestParams{extensions: parser.CommonExtensions, Flags: html.Smartypants | html.SmartypantsDashes})
}

func TestSmartDoubleQuotes(t *testing.T) {
	var tests = []string{
		"this should be normal \"quoted\" text.\n",
		"<p>this should be normal &ldquo;quoted&rdquo; text.</p>\n",
		"this \" single double\n",
		"<p>this &ldquo; single double</p>\n",
		"two pair of \"some\" quoted \"text\".\n",
		"<p>two pair of &ldquo;some&rdquo; quoted &ldquo;text&rdquo;.</p>\n"}

	doTestsInlineParam(t, tests, TestParams{Flags: html.Smartypants})
}

// The renderer sees one text node at a time, so a quote at the edge of a node
// has to be told apart from one at the edge of the text.
func TestSmartQuotesAtTextNodeEdges(t *testing.T) {
	var tests = []string{
		"\"@scope/pkg\": patch\n",
		"<p>&ldquo;@scope/pkg&rdquo;: patch</p>\n",
		"'@scope/pkg': patch\n",
		"<p>&lsquo;@scope/pkg&rsquo;: patch</p>\n",
		"Click **\"...\"** or [\".js\"](u)\n",
		"<p>Click <strong>&ldquo;&hellip;&rdquo;</strong> or <a href=\"u\">&ldquo;.js&rdquo;</a></p>\n",
		"this License (\"*License*\"), [\"`a`\"] and ('**b**')\n",
		"<p>this License (&ldquo;<em>License</em>&rdquo;), [&ldquo;<code>a</code>&rdquo;] and (&lsquo;<strong>b</strong>&rsquo;)</p>\n",
		// These close, as they did.
		"\"*a*\", \"**b**\". \"[c](u)\" and *d*'s\n",
		"<p>&ldquo;<em>a</em>&rdquo;, &ldquo;<strong>b</strong>&rdquo;. &ldquo;<a href=\"u\">c</a>&rdquo; and <em>d</em>&rsquo;s</p>\n",
		// These open, as they come after a sign that isn't the end of a text.
		"--level=\"*debug*\"|\"*info*\", {\"a\":\"`b`\",\"[c](u)\"}, x:'**d**'—\"*e*\"\n",
		"<p>--level=&ldquo;<em>debug</em>&rdquo;|&ldquo;<em>info</em>&rdquo;, {&ldquo;a&rdquo;:&ldquo;<code>b</code>&rdquo;,&ldquo;<a href=\"u\">c</a>&rdquo;}, x:&lsquo;<strong>d</strong>&rsquo;—&ldquo;<em>e</em>&rdquo;</p>\n",
		// These close, although no quote is open for the last one.
		"\"a,\"  \n*b* 'the boys' idea,'  \nhe said\n",
		"<p>&ldquo;a,&rdquo;<br />\n<em>b</em> &lsquo;the boys&rsquo; idea,&rsquo;<br />\nhe said</p>\n",
		// These close, also with markup right after them.
		"\"a,\"*b* and \"c.\"[1](u) and {i}'*d* \"e:\"\n",
		"<p>&ldquo;a,&rdquo;<em>b</em> and &ldquo;c.&rdquo;<a href=\"u\">1</a> and {i}&rsquo;<em>d</em> &ldquo;e:&rdquo;</p>\n",
		// After a hard break or an entity that leaves a leading empty text node.
		"Hello  \n\"@scope/pkg\": patch\n",
		"<p>Hello<br />\n&ldquo;@scope/pkg&rdquo;: patch</p>\n",
		"&quot;@scope/pkg&quot;: patch\n",
		"<p>&ldquo;@scope/pkg&rdquo;: patch</p>\n",
	}
	doTestsInlineParam(t, tests, TestParams{Flags: html.Smartypants})
	doTestsInlineParam(t, []string{
		"Hello\\ \"@scope/pkg\": patch\n",
		"<p>Hello&nbsp;&ldquo;@scope/pkg&rdquo;: patch</p>\n",
	}, TestParams{extensions: parser.NonBlockingSpace, Flags: html.Smartypants})

	// A footnote mark comes after the quote.
	doTestsInlineParam(t, []string{
		"'the boys' idea,'[^1] x:\"*b*\"\n\n[^1]: note\n",
		"<p>&lsquo;the boys&rsquo; idea,&rsquo;<sup class=\"footnote-ref\" id=\"fnref:1\"><a href=\"#fn:1\">1</a></sup> x:&ldquo;<em>b</em>&rdquo;</p>\n\n<div class=\"footnotes\">\n\n<hr />\n\n<ol>\n<li id=\"fn:1\">note</li>\n</ol>\n\n</div>\n",
	}, TestParams{extensions: parser.Footnotes, Flags: html.Smartypants})

	// CompletePage <title> opens quotes before punctuation too.
	r := html.NewRenderer(html.RendererOptions{
		Title: `"@scope/pkg"`,
		Flags: html.CompletePage | html.Smartypants,
	})
	got := string(ToHTML([]byte("hi\n"), nil, r))
	if want := "<title>&ldquo;@scope/pkg&rdquo;</title>"; !strings.Contains(got, want) {
		t.Errorf("got %q, want it to contain %q", got, want)
	}
}

// A quote next to a dash character opens and closes as next to "--".
func TestSmartQuotesNextToDash(t *testing.T) {
	doTestsInlineParam(t, []string{
		"He paused—\"No,\" he said.\n",
		"<p>He paused—&ldquo;No,&rdquo; he said.</p>\n",
		"\"Stop!\"—he ran–'why?'–and \"fell—\"\n",
		"<p>&ldquo;Stop!&rdquo;—he ran–&lsquo;why?&rsquo;–and &ldquo;fell—&rdquo;</p>\n",
		"\"a\"—\"b\" and \"—c\"\n",
		"<p>&ldquo;a&rdquo;—&ldquo;b&rdquo; and &ldquo;—c&rdquo;</p>\n",
		"5/12–5/20\n",
		"<p>5/12–5/20</p>\n",
	}, TestParams{Flags: html.CommonFlags})
}

// The same for a no-break space, as in French, and for opening punctuation.
func TestSmartQuotesNextToUnicode(t *testing.T) {
	doTestsInlineParam(t, []string{
		"Il dit\u00a0: \"Oui\u202f!\"\u00a0et\u00a0\"Non\".\n",
		"<p>Il dit\u00a0: &ldquo;Oui\u202f!&rdquo;\u00a0et\u00a0&ldquo;Non&rdquo;.</p>\n",
		"«\"a!\"» ¿\"b\"? ¡'c'! “'no.'”\n",
		"<p>«&ldquo;a!&rdquo;» ¿&ldquo;b&rdquo;? ¡&lsquo;c&rsquo;! “&lsquo;no.&rsquo;”</p>\n",
		"\"¿Qué?\" \"…y\" \"«x»\" \"é\"\n",
		"<p>&ldquo;¿Qué?&rdquo; &ldquo;…y&rdquo; &ldquo;«x»&rdquo; &ldquo;é&rdquo;</p>\n",
		"他说 \"你好。\"然后\n",
		"<p>他说 &ldquo;你好。&rdquo;然后</p>\n",
	}, TestParams{Flags: html.CommonFlags})
}

// An apostrophe before a decade abbreviation ('80s) is an apostrophe, as
// SmartyPants has it: "apostrophe-digit-digit-s".
func TestSmartDecadeApostrophe(t *testing.T) {
	var tests = []string{
		"the '90s music\n",
		"<p>the &rsquo;90s music</p>\n",
		"'80s and '00s\n",
		"<p>&rsquo;80s and &rsquo;00s</p>\n",
		"the '60s.\n",
		"<p>the &rsquo;60s.</p>\n",
		// Not a decade: a quote stays a quote.
		"'1990s\n",
		"<p>&lsquo;1990s</p>\n",
		"'9s\n",
		"<p>&lsquo;9s</p>\n",
		"'90sx\n",
		"<p>&lsquo;90sx</p>\n",
	}
	doTestsInlineParam(t, tests, TestParams{Flags: html.Smartypants})
}

func TestSmartDoubleQuotesNBSP(t *testing.T) {
	var tests = []string{
		"this should be normal \"quoted\" text.\n",
		"<p>this should be normal &ldquo;&nbsp;quoted&nbsp;&rdquo; text.</p>\n",
		"this \" single double\n",
		"<p>this &ldquo;&nbsp; single double</p>\n",
		"two pair of \"some\" quoted \"text\".\n",
		"<p>two pair of &ldquo;&nbsp;some&nbsp;&rdquo; quoted &ldquo;&nbsp;text&nbsp;&rdquo;.</p>\n"}

	doTestsInlineParam(t, tests, TestParams{Flags: html.Smartypants | html.SmartypantsQuotesNBSP})
}

func TestSmartAngledDoubleQuotes(t *testing.T) {
	var tests = []string{
		"this should be angled \"quoted\" text.\n",
		"<p>this should be angled &laquo;quoted&raquo; text.</p>\n",
		"this \" single double\n",
		"<p>this &laquo; single double</p>\n",
		"two pair of \"some\" quoted \"text\".\n",
		"<p>two pair of &laquo;some&raquo; quoted &laquo;text&raquo;.</p>\n"}

	doTestsInlineParam(t, tests, TestParams{Flags: html.Smartypants | html.SmartypantsAngledQuotes})
}

func TestSmartAngledDoubleQuotesNBSP(t *testing.T) {
	var tests = []string{
		"this should be angled \"quoted\" text.\n",
		"<p>this should be angled &laquo;&nbsp;quoted&nbsp;&raquo; text.</p>\n",
		"this \" single double\n",
		"<p>this &laquo;&nbsp; single double</p>\n",
		"two pair of \"some\" quoted \"text\".\n",
		"<p>two pair of &laquo;&nbsp;some&nbsp;&raquo; quoted &laquo;&nbsp;text&nbsp;&raquo;.</p>\n"}

	doTestsInlineParam(t, tests, TestParams{Flags: html.Smartypants | html.SmartypantsAngledQuotes | html.SmartypantsQuotesNBSP})
}

func TestSmartFractions(t *testing.T) {
	var tests = []string{
		"1\u00a01/2 cup, 3/4\u202fkg, 1/2–3/4\n",
		"<p>1\u00a0&frac12; cup, &frac34;\u202fkg, 1/2–3/4</p>\n",
		"1/2, 1/4 and 3/4; 1/4th and 3/4ths\n",
		"<p>&frac12;, &frac14; and &frac34;; &frac14;th and &frac34;ths</p>\n",
		"1/2/2015, 1/4/2015, 3/4/2015; 2015/1/2, 2015/1/4, 2015/3/4.\n",
		"<p>1/2/2015, 1/4/2015, 3/4/2015; 2015/1/2, 2015/1/4, 2015/3/4.</p>\n"}

	doTestsInlineParam(t, tests, TestParams{Flags: html.Smartypants})

	tests = []string{
		"1\u202f2/3\u00a0cup, 11⁄16\u2009in, 5/12–5/20\n",
		"<p>1\u202f<sup>2</sup>&frasl;<sub>3</sub>\u00a0cup, <sup>11</sup>&frasl;<sub>16</sub>\u2009in, 5/12–5/20</p>\n",
		"1/2, 2/3, 81/100 and 1000000/1048576.\n",
		"<p><sup>1</sup>&frasl;<sub>2</sub>, <sup>2</sup>&frasl;<sub>3</sub>, <sup>81</sup>&frasl;<sub>100</sub> and <sup>1000000</sup>&frasl;<sub>1048576</sub>.</p>\n",
		"1/2/2015, 1/4/2015, 3/4/2015; 2015/1/2, 2015/1/4, 2015/3/4.\n",
		"<p>1/2/2015, 1/4/2015, 3/4/2015; 2015/1/2, 2015/1/4, 2015/3/4.</p>\n"}

	doTestsInlineParam(t, tests, TestParams{Flags: html.Smartypants | html.SmartypantsFractions})
}

func TestDisableSmartDashes(t *testing.T) {
	doTestsInlineParam(t, []string{
		"foo - bar\n",
		"<p>foo - bar</p>\n",
		"foo -- bar\n",
		"<p>foo -- bar</p>\n",
		"foo --- bar\n",
		"<p>foo --- bar</p>\n",
	}, TestParams{})
	doTestsInlineParam(t, []string{
		"foo - bar\n",
		"<p>foo &ndash; bar</p>\n",
		"foo -- bar\n",
		"<p>foo &mdash; bar</p>\n",
		"foo --- bar\n",
		"<p>foo &mdash;&ndash; bar</p>\n",
	}, TestParams{Flags: html.Smartypants | html.SmartypantsDashes})
	doTestsInlineParam(t, []string{
		"foo - bar\n",
		"<p>foo - bar</p>\n",
		"foo -- bar\n",
		"<p>foo &ndash; bar</p>\n",
		"foo --- bar\n",
		"<p>foo &mdash; bar</p>\n",
	}, TestParams{Flags: html.Smartypants | html.SmartypantsLatexDashes | html.SmartypantsDashes})
	doTestsInlineParam(t, []string{
		"foo - bar\n",
		"<p>foo - bar</p>\n",
		"foo -- bar\n",
		"<p>foo -- bar</p>\n",
		"foo --- bar\n",
		"<p>foo --- bar</p>\n",
	}, TestParams{Flags: html.Smartypants | html.SmartypantsLatexDashes})
}

func TestInlineAttributes(t *testing.T) {
	doTestsInlineParam(t, []string{
		`[text](url){:target="_blank"}`,
		"<p><a href=\"url\" target=\"_blank\">text</a></p>\n",

		`[text](url){:.btn}`,
		"<p><a href=\"url\" class=\"btn\">text</a></p>\n",

		`![alt](/img.png){:align="left"}`,
		"<p><img align=\"left\" src=\"/img.png\" alt=\"alt\" /></p>\n",
	}, TestParams{extensions: parser.InlineAttributes})
}

// A '}' inside a quoted value doesn't end the attribute list.
func TestAttributesQuotedClosingBrace(t *testing.T) {
	doTestsParam(t, []string{
		"{title=\"set {1, 2}\"}\nSample text.\n",
		"<p title=\"set {1, 2}\">Sample text.</p>\n",

		"[x](y){title=\"a}b\"} tail\n",
		"<p><a href=\"y\" title=\"a}b\">x</a> tail</p>\n",
	}, TestParams{extensions: parser.CommonExtensions | parser.Attributes | parser.InlineAttributes})
}

func TestInlineAttributesOff(t *testing.T) {
	doTestsInlineParam(t, []string{
		`[text](url){:target="_blank"}`,
		"<p><a href=\"url\">text</a>{:target=&quot;_blank&quot;}</p>\n",
	}, TestParams{})
}

// A block attribute before a paragraph stays on the <p> even when the
// paragraph starts with an image (issue #363). Use the InlineAttributes
// syntax `![alt](x){:.cls}` to put attributes on the <img> itself.
func TestBlockAttributeStaysOnParagraphWithImage(t *testing.T) {
	doTestsParam(t, []string{
		"{.the-class}\n![alt](/img.png)\n",
		"<p class=\"the-class\"><img src=\"/img.png\" alt=\"alt\"></p>\n",

		"{align=\"left\"}\n![alt](/img.png)Having\n",
		"<p align=\"left\"><img src=\"/img.png\" alt=\"alt\">Having</p>\n",

		"{.the-class}\nSample text.\n",
		"<p class=\"the-class\">Sample text.</p>\n",
	}, TestParams{extensions: parser.CommonExtensions | parser.Attributes})

	doTestsParam(t, []string{
		"{.the-class}\n![alt](/img.png){:.img-class}\n",
		"<p class=\"the-class\"><img class=\"img-class\" src=\"/img.png\" alt=\"alt\"></p>\n",
	}, TestParams{extensions: parser.CommonExtensions | parser.Attributes | parser.InlineAttributes})
}

func TestSkipLinks(t *testing.T) {
	doTestsInlineParam(t, []string{
		"[foo](gopher://foo.bar)",
		"<p><tt>foo</tt></p>\n",

		"[foo](mailto:bar/)\n",
		"<p><tt>foo</tt></p>\n",
	}, TestParams{
		Flags: html.SkipLinks,
	})
}

func TestSkipImages(t *testing.T) {
	doTestsInlineParam(t, []string{
		"![foo](/bar/)\n",
		"<p></p>\n",
	}, TestParams{
		Flags: html.SkipImages,
	})
}

func TestLazyLoadImages(t *testing.T) {
	doTestsInlineParam(t, []string{
		"![foo](/bar/)\n",
		"<p><img loading=\"lazy\" src=\"/bar/\" alt=\"foo\" /></p>\n",
	}, TestParams{
		Flags: html.LazyLoadImages,
	})
}

func TestUseXHTML(t *testing.T) {
	doTestsParam(t, []string{
		"---",
		"<hr>\n",
	}, TestParams{})
	doTestsParam(t, []string{
		"---",
		"<hr />\n",
	}, TestParams{Flags: html.UseXHTML})
}

func TestSkipHTML(t *testing.T) {
	doTestsParam(t, []string{
		"<div class=\"foo\"></div>\n\ntext\n\n<form>the form</form>",
		"<p>text</p>\n",

		"text <em>inline html</em> more text",
		"<p>text inline html more text</p>\n",
	}, TestParams{Flags: html.SkipHTML})
}

func TestTagLengthUnclosedAngle(t *testing.T) {
	// Unclosed angle brackets with short tag names should not lose content
	doTestsParam(t, []string{
		"click <a href content",
		"<p>click &lt;a href content</p>\n",
	}, TestParams{Flags: html.SkipHTML})
}

func TestInlineMath(t *testing.T) {
	doTestsParam(t, []string{
		"$a_b$",
		`<p><span class="math inline">\(a_b\)</span></p>
`,

		// an escaped dollar sign is a part of the formula
		`$x = \$5$ and $y$`,
		`<p><span class="math inline">\(x = \$5\)</span> and <span class="math inline">\(y\)</span></p>
`,

		// the second backslash is escaped, not the dollar sign
		`$a\\$ b`,
		`<p><span class="math inline">\(a\\\)</span> b</p>
`,

		`cost $5 or \$6`,
		`<p>cost $5 or $6</p>
`,

		// prices, not math
		`from $5 to $10, not $20`,
		`<p>from $5 to $10, not $20</p>
`,

		`$2$ and $x$, $5`,
		`<p><span class="math inline">\(2\)</span> and <span class="math inline">\(x\)</span>, $5</p>
`,

		// variables, not math
		"add $HOME/bin to $PATH, or ${HOME} to ${PATH}",
		`<p>add $HOME/bin to $PATH, or ${HOME} to ${PATH}</p>
`,

		`$5 for $x$`,
		`<p>$5 for <span class="math inline">\(x\)</span></p>
`,

		`$ x $ and $y $.`,
		`<p><span class="math inline">\( x \)</span> and <span class="math inline">\(y \)</span>.</p>
`,

		// display math that does not start the paragraph
		"The energy is\n$$\nE = m * c^2 * \\gamma\n$$\nwhere *m* is the mass.",
		`<p>The energy is
<span class="math display">\[
E = m * c^2 * \gamma
\]</span>
where <em>m</em> is the mass.</p>
`,

		`so $$x_1$$ and $$y_1 = \$$$ and $z$`,
		`<p>so <span class="math display">\[x_1\]</span> and <span class="math display">\[y_1 = \$\]</span> and <span class="math inline">\(z\)</span></p>
`,

		`- $$a_1$b_1$$`,
		`<ul>
<li><span class="math display">\[a_1$b_1\]</span></li>
</ul>
`,

		// no formula, or no end
		`a $$$$ b $$ c`,
		`<p>a $$$$ b $$ c</p>
`,

		`a $$foo$bar$`,
		`<p>a $$foo<span class="math inline">\(bar\)</span></p>
`,

		`a $$x $y$`,
		`<p>a $$x <span class="math inline">\(y\)</span></p>
`,

		`echo $$HOME and $$PATH, or $$5 and $$10`,
		`<p>echo $$HOME and $$PATH, or $$5 and $$10</p>
`,
	}, TestParams{Flags: html.SkipHTML, extensions: parser.CommonExtensions})
}

func TestBug327(t *testing.T) {
	doTestsParam(t, []string{
		`[site](https://somesite.com/?"s"(b)h)`,
		`<p><a href="https://somesite.com/?&quot;s&quot;(b)h">site</a></p>
`,
	}, TestParams{extensions: parser.CommonExtensions})
}

func TestSubSuper(t *testing.T) {
	var tests = []string{
		"H~2~O is a liquid, 2^10^ is 1024\n",
		"<p>H<sub>2</sub>O is a liquid, 2<sup>10</sup> is 1024</p>\n",
		"2^10^ is 1024, H~2~O is a liquid\n",
		"<p>2<sup>10</sup> is 1024, H<sub>2</sub>O is a liquid</p>\n",
		"2\\^10 is 2^10^ is 1024\n",
		"<p>2^10 is 2<sup>10</sup> is 1024</p>\n",
		// an opener with no closer before the end of the block is literal
		"# x^2\n",
		"<h1>x^2</h1>\n",
		"x^2\n",
		"<p>x^2</p>\n",
		"a^\n",
		"<p>a^</p>\n",
		"# H~2O\n",
		"<h1>H~2O</h1>\n",
		"H~2O\n",
		"<p>H~2O</p>\n",
		"[x^2](u)\n",
		"<p><a href=\"u\">x^2</a></p>\n",
	}
	doTestsInlineParam(t, tests, TestParams{extensions: parser.SuperSubscript})
}

func BenchmarkSmartDoubleQuotes(b *testing.B) {
	params := TestParams{Flags: html.Smartypants}
	params.extensions |= parser.Autolink | parser.Strikethrough
	params.Flags |= html.UseXHTML

	for i := 0; i < b.N; i++ {
		runMarkdown("this should be normal \"quoted\" text.\n", params)
	}
}

func TestEntityNullByte(t *testing.T) {
	// &#0; should produce U+FFFD per CommonMark spec section 6.2
	doTestsInlineParam(t, []string{
		"&#0;",
		"<p>\uFFFD</p>\n",
	}, TestParams{})
}

func TestEntityNumericOnly(t *testing.T) {
	doTestsInlineParam(t, []string{
		// only &#...; is a numeric reference; an unknown name is literal
		// text, which the HTML renderer then escapes
		"&z1234;\n",
		"<p>&amp;z1234;</p>\n",
		"&a41;\n",
		"<p>&amp;a41;</p>\n",
		"&#65; &#x41;\n",
		"<p>A A</p>\n",
		// values past the Unicode range are invalid even when they would
		// wrap to a valid rune
		"&#4294967361;\n",
		"<p>�</p>\n",
		"&#x100000041;\n",
		"<p>�</p>\n",
		"&#x110000;\n",
		"<p>�</p>\n",
	}, TestParams{})
}

func TestEmphasisAfterEscapedBackslash(t *testing.T) {
	// "\\" is an escaped backslash, so the delimiter after it is live
	doTestsInlineParam(t, []string{
		"*foo\\\\*\n",
		"<p><em>foo\\</em></p>\n",
		"**foo\\\\**\n",
		"<p><strong>foo\\</strong></p>\n",
		"_foo\\\\_\n",
		"<p><em>foo\\</em></p>\n",
		// a single backslash still escapes the delimiter
		"*foo\\*\n",
		"<p>*foo*</p>\n",
		"*foo\\* bar*\n",
		"<p><em>foo* bar</em></p>\n",
	}, TestParams{})
}

func TestLinkAfterEscapedBackslash(t *testing.T) {
	doTestsInlineParam(t, []string{
		// "\\" is an escaped backslash, so the bracket after it opens a link
		"\\\\[foo](http://x)\n",
		"<p>\\<a href=\"http://x\">foo</a></p>\n",
		"\\\\![foo](http://x)\n",
		"<p>\\<img src=\"http://x\" alt=\"foo\" /></p>\n",
		// a single backslash still escapes the bracket
		"\\[foo](http://x)\n",
		"<p>[foo](<a href=\"http://x\">http://x</a>)</p>\n",
		// an escaped closing bracket does not end the link text
		"[a\\]b](http://x)\n",
		"<p><a href=\"http://x\">a]b</a></p>\n",
	}, TestParams{})
}

func TestNamedEntities(t *testing.T) {
	// A known named entity becomes its character, which the renderer then
	// escapes if it has to; it is never double-escaped.
	doTestsInlineParam(t, []string{
		"&hellip;\n",
		"<p>…</p>\n",
		"&copy; 2004\n",
		"<p>© 2004</p>\n",
		"AT&amp;T\n",
		"<p>AT&amp;T</p>\n",
		"&lt;b&gt; &quot;x&quot;\n",
		"<p>&lt;b&gt; &quot;x&quot;</p>\n",
		"a&nbsp;b\n",
		"<p>a b</p>\n",
		// names are case sensitive in the HTML5 table
		"&Hellip;\n",
		"<p>&amp;Hellip;</p>\n",
		// inside a code span the reference is literal
		"`&hellip;`\n",
		"<p><code>&amp;hellip;</code></p>\n",
	}, TestParams{})
}

func TestTrailingBackslash(t *testing.T) {
	// A backslash at the end of a block escapes nothing and stays literal.
	doTestsInlineParam(t, []string{
		"foo\\\n",
		"<p>foo\\</p>\n",
		"# foo\\\n",
		"<h1>foo\\</h1>\n",
		"C:\\dir\\\n",
		"<p>C:\\dir\\</p>\n",
		"foo\\\\\n",
		"<p>foo\\</p>\n",
	}, TestParams{})
}

// An inline note is named after the start of its text, or numbered if the text
// has no ASCII letters or digits.
func TestInlineFootnoteFragment(t *testing.T) {
	for _, test := range []struct {
		source string
		want   []string
	}{
		{"a^[Hello, world.]", []string{"Hello-world"}},
		{"a^[A long note, with more text]", []string{"A-long-note-with"}},
		{"a^[abcdefghijklmno pqr]", []string{"abcdefghijklmno"}},
		{"a^[日本] b^[中文] c[^2]\n\n[^2]: two\n", []string{"footnote-1", "footnote-2", "2"}},
		{"a^[日本] b[^footnote-1]\n\n[^footnote-1]: x\n", []string{"footnote-1", "footnote-1-2"}},
	} {
		doc := Parse([]byte(test.source), parser.NewWithExtensions(parser.CommonExtensions|parser.Footnotes))
		var got []string
		ast.WalkFunc(doc, func(node ast.Node, entering bool) ast.WalkStatus {
			if link, ok := node.(*ast.Link); ok && entering && link.NoteID != 0 {
				got = append(got, string(link.Destination))
			}
			return ast.GoToNext
		})
		if !slices.Equal(got, test.want) {
			t.Errorf("%q: got %q, want %q", test.source, got, test.want)
		}
	}
}

// A '<' that starts no tag is text.
func TestSmartypantsProcessUnclosedAngle(t *testing.T) {
	smarty := html.NewSmartypantsRenderer(html.Smartypants)
	for source, want := range map[string]string{
		`a < b and "c"`:      "a < b and &ldquo;c&rdquo;",
		`<b>"a"</b> < "b"`:   "<b>&ldquo;a&rdquo;</b> < &ldquo;b&rdquo;",
		`<a title="x">"y" <`: `<a title="x">&ldquo;y&rdquo; <`,
	} {
		var out bytes.Buffer
		smarty.Process(&out, []byte(source))
		if got := out.String(); got != want {
			t.Errorf("%q: got %q, want %q", source, got, want)
		}
	}
}
