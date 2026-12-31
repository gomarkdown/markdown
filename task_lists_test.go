package markdown

import (
	"strings"
	"testing"

	"github.com/gomarkdown/markdown/ast"
	"github.com/gomarkdown/markdown/html"
	"github.com/gomarkdown/markdown/md"
	"github.com/gomarkdown/markdown/parser"
)

const (
	todoBox = `<input disabled="" type="checkbox"> `
	doneBox = `<input checked="" disabled="" type="checkbox"> `
)

var taskListParsers = map[string]func(parser.Extensions) *parser.Parser{
	"legacy":     parser.NewWithExtensions,
	"commonmark": parser.NewCommonMarkWithExtensions,
}

func TestTaskLists(t *testing.T) {
	// The input is the text of a list item, and want its HTML without
	// line breaks between the tags.
	tests := []struct{ input, want string }{
		{"- [ ] a", todoBox + "a"},
		{"- [x] a", doneBox + "a"},
		{"- [X] a", doneBox + "a"},
		{"* [x] a", doneBox + "a"},
		{"+ [ ] a", todoBox + "a"},
		{"1. [x] a", doneBox + "a"},
		{"-   [ ] a", todoBox + "a"},
		{"- [ ]   a", todoBox + "a"},
		{"- [x]\ta", doneBox + "a"},
		{"- [ ] **a** `b`", todoBox + "<strong>a</strong> <code>b</code>"},
		{"- [ ] [x] a", todoBox + "[x] a"},
		{"- [ ] a\n  b", todoBox + "a\nb"},
		{"- [ ] a\n\n  [ ] b", "<p>" + todoBox + "a</p><p>[ ] b</p>"},
		// not a checkbox
		{"- [ ]", "[ ]"},
		{"- [ ]\n  a", "[ ]\na"},
		{"- [x]a", "[x]a"},
		{"- [] a", "[] a"},
		{"- [  ] a", "[  ] a"},
		{"- [y] a", "[y] a"},
		{"- a [ ] b", "a [ ] b"},
		{`- \[ ] a`, "[ ] a"},
		{"- [x](/u) a", `<a href="/u">x</a> a`},
		{"- [x] a\n\n[x]: /u", `<a href="/u">x</a> a`},
		{"- [X] a\n\n[x]: /u", `<a href="/u">X</a> a`},
		{"- [ ] a\n\n[x]: /u", todoBox + "a"},
	}
	for name, newParser := range taskListParsers {
		for _, test := range tests {
			got := string(ToHTML([]byte(test.input+"\n"), newParser(parser.TaskLists), html.NewRenderer(html.RendererOptions{})))
			got = strings.ReplaceAll(strings.ReplaceAll(got, ">\n\n<", "><"), ">\n<", "><")
			tag := "ul"
			if test.input[0] == '1' {
				tag = "ol"
			}
			if want := "<" + tag + "><li>" + test.want + "</li></" + tag + ">\n"; got != want {
				t.Errorf("%s: %q\nwant: %q\ngot:  %q", name, test.input, want, got)
			}
		}
	}
}

func TestTaskListsOutsideOfListItems(t *testing.T) {
	for name, newParser := range taskListParsers {
		for _, input := range []string{"[ ] a\n", "- # [ ] a\n", "- > [ ] a\n", "a\n: [ ] b\n", "a[^1]\n\n[^1]: [ ] b\n"} {
			extensions := parser.TaskLists | parser.DefinitionLists | parser.Footnotes
			if got := string(ToHTML([]byte(input), newParser(extensions), nil)); strings.Contains(got, "<input") {
				t.Errorf("%s: %q\ngot: %q", name, input, got)
			}
		}
	}
}

func TestTaskListsAreOff(t *testing.T) {
	want := "<ul>\n<li>[ ] a</li>\n</ul>\n"
	// extensions don't apply with only the flag
	commonMarkFlag := parser.NewWithExtensions(parser.TaskLists)
	commonMarkFlag.Opts.Flags |= parser.CommonMark
	for name, p := range map[string]*parser.Parser{
		"New":                         parser.New(),
		"NewCommonMark":               parser.NewCommonMark(),
		"NewCommonMarkWithExtensions": parser.NewCommonMarkWithExtensions(parser.CommonExtensions),
		"CommonMark flag":             commonMarkFlag,
	} {
		if got := string(ToHTML([]byte("- [ ] a\n"), p, nil)); got != want {
			t.Errorf("%s\nwant: %q\ngot:  %q", name, want, got)
		}
	}
}

func TestTaskListRendering(t *testing.T) {
	newDoc := func(input string) ast.Node {
		return parser.NewWithExtensions(parser.TaskLists).Parse([]byte(input))
	}
	xhtml := html.NewRenderer(html.RendererOptions{Flags: html.UseXHTML | html.Smartypants})
	got := string(Render(newDoc("- [x] \"a\"\n"), xhtml))
	want := "<ul>\n<li><input checked=\"\" disabled=\"\" type=\"checkbox\" /> &ldquo;a&rdquo;</li>\n</ul>\n"
	if got != want {
		t.Errorf("want: %q\ngot:  %q", want, got)
	}

	got = ast.ToString(newDoc("- [x] a\n- [ ] b\n"))
	want = "List 'tight flags=start'\n  ListItem 'flags=start'\n    Paragraph\n      Checkbox 'checked'\n      Text 'a'\n" +
		"  ListItem\n    Paragraph\n      Checkbox\n      Text 'b'\n"
	if got != want {
		t.Errorf("want:\n%s\ngot:\n%s", want, got)
	}
}

func TestTaskListsRoundTrip(t *testing.T) {
	tests := []struct{ input, want string }{
		{"- [ ] a\n- [X] b\n", "- [ ] a\n- [x] b\n"},
		{"1. [x] a\n2. [ ] b\n", "1. [x] a\n2. [ ] b\n"},
		{"- [ ] # a\n- [x] - b\n", ""},
		{"- [x] a\n    - [ ] b\n\n      c\n", ""},
		// text that looks like a checkbox stays text
		{"- \\[ ] a\n", ""},
		{"- [ ] [ ] a\n", ""},
		{"- [x][] a\n\n[x]: /u\n", ""},
		{"- [ ] \\\n  a\n", ""},
	}
	for name, newParser := range taskListParsers {
		for _, test := range tests {
			extensions := parser.TaskLists | parser.BackslashLineBreak
			toHTML := func(input []byte) string { return string(ToHTML(input, newParser(extensions), nil)) }
			got := Render(newParser(extensions).Parse([]byte(test.input)), md.NewRenderer())
			if want := toHTML([]byte(test.input)); toHTML(got) != want {
				t.Errorf("%s: %q was written as %q\nwant: %q\ngot:  %q", name, test.input, got, want, toHTML(got))
			}
			if test.want != "" && strings.TrimRight(string(got), "\n") != strings.TrimRight(test.want, "\n") {
				t.Errorf("%s: %q\nwant: %q\ngot:  %q", name, test.input, test.want, got)
			}
		}
	}
}

func TestTaskListsWithLinksInFooter(t *testing.T) {
	for name, newParser := range taskListParsers {
		toHTML := func(input []byte) string { return string(ToHTML(input, newParser(parser.TaskLists), nil)) }
		for _, input := range []string{
			"- [x] [x](/a)\n",
			"[X](/a)\n\n- [x] done\n",
		} {
			got := Render(newParser(parser.TaskLists).Parse([]byte(input)), md.NewRenderer(md.WithRenderInFooter(true)))
			if want := toHTML([]byte(input)); toHTML(got) != want {
				t.Errorf("%s: %q was written as %q\nwant: %q\ngot:  %q", name, input, got, want, toHTML(got))
			}
		}
	}
}
