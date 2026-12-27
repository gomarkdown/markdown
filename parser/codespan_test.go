package parser

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/gomarkdown/markdown/internal/textutil"
)

// TestCodeSpanIndexMatchesReference walks random inputs the way Inline
// does, one byte at a time, and also in random order to defeat the index,
// checking that it agrees with codeSpanEnd at the start of each run and finds
// nothing inside of a run after that.
func TestCodeSpanIndexMatchesReference(t *testing.T) {
	alphabet := []byte("```` a\n")
	rng := rand.New(rand.NewSource(1))
	check := func(p *Parser, data []byte, off int) {
		if data[off] != '`' {
			return
		}
		nb, got := p.codeSpans.closer(data, off)
		if wantNb := textutil.SkipChar(data, off, '`') - off; nb != wantNb {
			t.Fatalf("%q at %d: got run length %d, want %d", data, off, nb, wantNb)
		}
		want := 0
		if off == 0 || data[off-1] != '`' {
			want = codeSpanEnd(data[off:])
		}
		if want != 0 {
			want += off
		}
		if got != want {
			t.Fatalf("%q at %d: got closer %d, want %d", data, off, got, want)
		}
	}
	for n := 0; n < 100000; n++ {
		data := make([]byte, 1+rng.Intn(24))
		for i := range data {
			data[i] = alphabet[rng.Intn(len(alphabet))]
		}
		p := New()
		for off := range data {
			check(p, data, off)
		}
		for i := 0; i < len(data); i++ {
			off := rng.Intn(len(data))
			for off > 0 && data[off-1] == '`' {
				off--
			}
			check(p, data, off)
		}
	}
}

// Runs of different lengths that never close must not each cause a scan of
// the rest of the input.
func BenchmarkInlineBacktickRunsWithoutCloser(b *testing.B) {
	var input strings.Builder
	for n := 1; n < 500; n++ {
		input.WriteString(strings.Repeat("`", n) + " a ")
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		New().Parse([]byte(input.String()))
	}
}

func BenchmarkInlineBacktickRun(b *testing.B) {
	// A run of unmatched backticks followed by text: the inline loop
	// asks for a code span at each of its bytes.
	input := []byte(strings.Repeat("`", 4000) + strings.Repeat("a", 4000) + "\n")
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		p := New()
		p.Parse(input)
	}
}
