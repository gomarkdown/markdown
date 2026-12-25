package parser

import (
	"github.com/gomarkdown/markdown/internal/textutil"
)

// bracketTable maps each '[' in one Inline() buffer to its matching ']'.
// Built once per buffer so a run of unmatched '[' is O(n) (GHSA-85vw-wvf9-r522).
type bracketTable struct {
	data  []byte
	pairs delimiterTable
	// emphFails records positions from which a search for the closer of
	// emphasis is known to fail. The search only depends on where it is, so
	// a later search that gets there stops instead of scanning on.
	emphFails map[emphSearch]struct{}
	// emphFinds records the result of findEmphChar from places its search
	// went on from, as the result only depends on that place.
	emphFinds map[emphFind]int
	// codeSpans is for the searches for emphasis, which look ahead of the
	// inline cursor that Parser.codeSpans follows.
	codeSpans codeSpanIndex
}

type emphFind struct {
	pos int
	c   byte
}

type emphSearch struct {
	pos    int
	c      byte
	double bool
}

func (t *bracketTable) emphFailed(s emphSearch) bool {
	_, failed := t.emphFails[s]
	return failed
}

func (t *bracketTable) markEmphFailed(searches []emphSearch) {
	for _, s := range searches {
		textutil.MapSet(&t.emphFails, s, struct{}{})
	}
}

func (t *bracketTable) lookup(open int) (closeAt int, nested, ok bool) {
	t.ensure()
	return t.pairs.lookup(open)
}

func (t *bracketTable) ensure() {
	if t.pairs.closeAt != nil {
		return
	}
	t.pairs = delimiterTable{
		data: t.data, open: '[', close: ']',
		honorEscapes: true, trackNested: true,
	}
	t.pairs.ensure()
}
