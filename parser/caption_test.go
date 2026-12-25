package parser

import (
	"strings"
	"testing"
)

func TestLinesUntilEmpty(t *testing.T) {
	data := `Figure: foo bar bar foo
foo bar

first text after empty line`

	l := LinesUntilEmpty([]byte(data))
	if l != 33 {
		t.Errorf("want %d, got %d", 33, l)
	}

	data = `Figure: foo bar bar foo
foo bar
`
	l = LinesUntilEmpty([]byte(data))
	if l != 32 {
		t.Errorf("want %d, got %d", 33, l)
	}
}

func TestCaptionID(t *testing.T) {
	data := `Figure: foo bar bar foo
first text {#no-heading} after empty line`

	if id, _ := captionID([]byte(data)); id != "" {
		t.Errorf("want nothing, got %s", id)
	}

	data = `Figure: foo bar bar foo
foo bar {#heading-id}
`
	if id, _ := captionID([]byte(data)); id == "" {
		t.Errorf("want %s, got nothing", "heading-id")
	}
}

func TestCaptionIDAfterBraceInText(t *testing.T) {
	data := "Figure: use {#name} for ids {#fig-id}\n"
	id, start := captionID([]byte(data))
	if id != "fig-id" {
		t.Errorf("want %q, got %q", "fig-id", id)
	}
	if want := strings.LastIndex(data, "{#"); start != want {
		t.Errorf("want start %d, got %d", want, start)
	}
	// an unclosed "{#" at the end is not an id
	if id, _ := captionID([]byte("Figure: text {#unclosed")); id != "" {
		t.Errorf("unclosed id: want empty, got %q", id)
	}
}
