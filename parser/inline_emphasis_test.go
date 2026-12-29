package parser

import (
	"math/rand"
	"strings"
	"testing"
)

func TestHelperFindEmphCharUsesBracketTable(t *testing.T) {
	buf := []byte("prefix [text*] tail*")
	p := &Parser{brackets: bracketTable{data: buf}}
	data := buf[len("prefix "):]

	if got := helperFindEmphChar(p, data, '*'); got != len("[text") {
		t.Fatalf("matched bracket: got %d, want %d", got, len("[text"))
	}

	buf = []byte("prefix [text*")
	p.brackets = bracketTable{data: buf}
	data = buf[len("prefix "):]
	if got := helperFindEmphChar(p, data, '*'); got != len("[text") {
		t.Fatalf("unmatched bracket: got %d, want %d", got, len("[text"))
	}
}

func linkDestinationEndNaive(data []byte, i int) int {
	if data[i] != '(' {
		return 0
	}
	depth := 1
	for i++; i < len(data) && !IsSpace(data[i]); i++ {
		switch data[i] {
		case '[':
			return 0
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i + 1
			}
		}
	}
	return 0
}

func TestLinkDestinationEndMatchesNaive(t *testing.T) {
	longWord := strings.Repeat("a", 80)
	cases := []string{
		"(a)",
		"(a(b)c)",
		"(a b)",
		"(a[b)",
		"(" + longWord + ")",
		"(" + longWord + "(x)" + longWord + ")",
		"(" + longWord + " " + longWord + ")",
		"(" + longWord + "\t" + longWord + ")",
		"(" + longWord + "[" + longWord + ")",
		"(" + longWord,
		"(" + longWord + "(" + longWord + ")",
		"x(" + longWord + ")",
	}
	check := func(buf []byte, off int) {
		t.Helper()
		p := &Parser{
			brackets:    bracketTable{data: buf},
			plainParens: delimiterTable{data: buf, open: '(', close: ')'},
		}
		data := buf[off:]
		for i := range data {
			got := linkDestinationEnd(p, data, i)
			want := linkDestinationEndNaive(data, i)
			if got != want {
				t.Fatalf("linkDestinationEnd(%q, %d) = %d, want %d", data, i, got, want)
			}
		}
	}
	for _, tc := range cases {
		check([]byte(tc), 0)
		check([]byte("prefix "+tc), 7)
	}

	alphabet := []byte("()[]a \t\n\\")
	rng := rand.New(rand.NewSource(1))
	for range 2000 {
		buf := make([]byte, 1+rng.Intn(140))
		for i := range buf {
			buf[i] = alphabet[rng.Intn(len(alphabet))]
		}
		check(buf, rng.Intn(len(buf)))
	}
}
