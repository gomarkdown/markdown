package parser

import (
	"bytes"
	"math/rand"
	"strings"
	"testing"
	"time"

	"github.com/gomarkdown/markdown/internal/textutil"
)

// nestedItemPrefixesNaive is the straightforward per-marker isHRule scan.
// nestedItemPrefixes must return the exact same result up to maxNesting.
func nestedItemPrefixesNaive(data []byte, startCol int) (rest []byte, totalCols, firstCols int) {
	col := startCol
	rest = data
	for depth := 0; depth < maxNesting && len(rest) > 0; depth++ {
		n := itemPrefix(rest)
		if n == 0 || isHRule(rest) {
			break
		}
		n = textutil.SkipChar(rest, n, ' ')
		for _, c := range rest[:n] {
			if c == '\t' {
				col += 4 - col%4
			} else {
				col++
			}
		}
		if firstCols == 0 {
			firstCols = col - startCol
		}
		rest = rest[n:]
	}
	return rest, col - startCol, firstCols
}

func TestNestedItemPrefixesMatchesNaive(t *testing.T) {
	cases := []string{
		"",
		"\n",
		"   ",
		"   \n",
		"- - -\n",
		"- - -   \n",
		"- - -   ",
		"- - - a\n",
		"- - - \x00\n",
		"- - * * *\n",
		"- - * *\n",
		"+ - - -\n",
		"+    - - -\n",
		"-\t- - -\n",
		"- -\t-\n",
		"1. - - * * *\n",
		"- - a\n- - -\n",
		"    - - -\n",
		"-    - - -\n",
		"* * * * * * * a\n",
	}
	check := func(data []byte, startCol int) {
		t.Helper()
		gotRest, gotTotal, gotFirst := nestedItemPrefixes(data, startCol)
		wantRest, wantTotal, wantFirst := nestedItemPrefixesNaive(data, startCol)
		if !bytes.Equal(gotRest, wantRest) || gotTotal != wantTotal || gotFirst != wantFirst {
			t.Fatalf("nestedItemPrefixes(%q, %d) = (%q, %d, %d), want (%q, %d, %d)",
				data, startCol, gotRest, gotTotal, gotFirst, wantRest, wantTotal, wantFirst)
		}
	}
	for _, tc := range cases {
		check([]byte(tc), 0)
		check([]byte(tc), 2)
	}

	alphabet := []byte("-*+_1. \t\na\x00")
	rng := rand.New(rand.NewSource(1))
	for range 100000 {
		data := make([]byte, 1+rng.Intn(28))
		for i := range data {
			data[i] = alphabet[rng.Intn(len(alphabet))]
		}
		check(data, rng.Intn(4))
	}
}

// buildListHeavyDoc builds many top-level lists with nested sublists. It guards
// the complete list parser against accidental super-linear tree walks.
func buildListHeavyDoc(nList int) []byte {
	var b strings.Builder
	for i := 0; i < nList; i++ {
		b.WriteString("- a\n  - a1\n  - a2\n- b\n- c\n\n")
		b.WriteString("paragraph\n\n")
	}
	return []byte(b.String())
}

func TestListHeavyDocumentScaling(t *testing.T) {
	doc := buildListHeavyDoc(800)
	start := time.Now()
	New().Parse(doc)
	elapsed := time.Since(start)
	if elapsed > 2*time.Second {
		t.Fatalf("parsing list-heavy document took %s; possible O(N²) tree walk", elapsed)
	}
}

func BenchmarkListHeavyDocument(b *testing.B) {
	doc := buildListHeavyDoc(800)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		New().Parse(doc)
	}
}
