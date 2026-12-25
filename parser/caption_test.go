package parser

import (
	"strings"
	"testing"
	"time"
)

// Moving a table into its caption figure used to visit all the blocks before
// it, which is quadratic for a document with many of them.
func TestTableCaptionScaling(t *testing.T) {
	doc := []byte(strings.Repeat("a\n\n", 100000) +
		strings.Repeat("| a | b |\n|---|---|\n| c | d |\nTable: caption\n\n", 4000))
	start := time.Now()
	NewWithExtensions(CommonExtensions | Mmark).Parse(doc)
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("parsing many tables with captions took %s; possible O(n^2) removal", elapsed)
	}
}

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
