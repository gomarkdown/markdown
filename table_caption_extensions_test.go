package markdown

import (
	"strings"
	"testing"

	"github.com/gomarkdown/markdown/ast"
	"github.com/gomarkdown/markdown/parser"
)

func TestTableCaptionRequiresMmark(t *testing.T) {
	const tableInput = "a | b\n--- | ---\nx | y\n"
	const tableHTML = "<table>\n<thead>\n<tr>\n<th>a</th>\n<th>b</th>\n</tr>\n</thead>\n\n<tbody>\n<tr>\n<td>x</td>\n<td>y</td>\n</tr>\n</tbody>\n</table>\n"
	configs := []struct {
		name       string
		extensions parser.Extensions
	}{
		{"tables", parser.Tables},
		{"common", parser.CommonExtensions},
		{"tables with heading IDs", parser.Tables | parser.HeadingIDs},
	}
	cases := []struct {
		name, caption, plain, special string
	}{
		{"text", "Table: caption\n", "<p>Table: caption</p>\n", "<figure>\n" + tableHTML + "<figcaption>caption</figcaption>\n</figure>\n"},
		{"ID and inline markup", "Table: *caption* {#table-id}\n", "<p>Table: <em>caption</em> {#table-id}</p>\n", "<figure id=\"table-id\">\n" + tableHTML + "<figcaption><em>caption</em></figcaption>\n</figure>\n"},
	}
	for _, config := range configs {
		t.Run(config.name, func(t *testing.T) {
			for _, tc := range cases {
				for _, mmark := range []bool{false, true} {
					name := tc.name + "/disabled"
					extensions := config.extensions
					want := tableHTML + tc.plain
					if mmark {
						name = tc.name + "/enabled"
						extensions |= parser.Mmark
						want = tc.special
					}
					t.Run(name, func(t *testing.T) {
						input := tableInput + tc.caption + "\nAfter\n"
						want += "\n<p>After</p>\n"
						got := runMarkdown(input, TestParams{extensions: extensions})
						if got != want {
							t.Errorf("input %q: got %q, want %q", input, got, want)
						}
					})
				}
			}
		})
	}
}

func TestCaptionedTableParents(t *testing.T) {
	doc := parser.NewWithExtensions(parser.CommonExtensions | parser.Mmark).Parse([]byte("| a |\n|---|\n| 1 |\nTable: one\n"))
	ast.WalkFunc(doc, func(node ast.Node, entering bool) ast.WalkStatus {
		for _, child := range node.GetChildren() {
			if entering && child.GetParent() != node {
				t.Errorf("wrong parent of %T", child)
			}
		}
		return ast.GoToNext
	})
}

func TestCaptionHardLineBreak(t *testing.T) {
	for _, tc := range []struct{ input, caption string }{
		{"| a |\n|---|\n| 1 |\nTable: one\ntwo\n\nAfter\n", "one<br>\ntwo"},
		{"| a |\n|---|\n| 1 |\nTable: one {#id}\n\nAfter\n", "one"},
		{"```\nx\n```\nFigure: one\n\nAfter\n", "one"},
		{"> x\n\nQuote: one\n\nAfter\n", "one"},
		{"!---\nx\n!---\nFigure: one\n\nAfter\n", "one"},
	} {
		got := runMarkdown(tc.input, TestParams{extensions: parser.CommonExtensions | parser.Mmark | parser.HardLineBreak})
		if want := "<figcaption>" + tc.caption + "</figcaption>"; !strings.Contains(got, want) {
			t.Errorf("input %q: got %q, want it to contain %q", tc.input, got, want)
		}
	}
}

// References are defined after the caption that uses them.
func TestCaptionReferences(t *testing.T) {
	for _, block := range []string{
		"| a |\n|---|\n| 1 |\nTable: ",
		"```\nx\n```\nFigure: ",
		"> x\n\nQuote: ",
		"!---\nx\n!---\nFigure: ",
	} {
		input := block + "see [docs][d][^n]\n\n[d]: /docs\n[^n]: note\n"
		got := runMarkdown(input, TestParams{extensions: parser.CommonExtensions | parser.Mmark | parser.Footnotes})
		want := `<figcaption>see <a href="/docs">docs</a><sup class="footnote-ref" id="fnref:n"><a href="#fn:n">1</a></sup></figcaption>`
		if !strings.Contains(got, want) {
			t.Errorf("input %q: got %q, want it to contain %q", input, got, want)
		}
	}
}
