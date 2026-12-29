package parser

import (
	"sort"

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
	// emphChars indexes bytes that findEmphChar stops on so long runs without
	// any special byte can be skipped in O(log n).
	emphChars byteIndex
	// destStops indexes whitespace and '[' positions in data for O(log n)
	// linkDestinationEnd checks.
	destStops      []int
	destStopsReady bool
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
	inWord bool
}

// nextEmphSpecial returns the index in data >= start of the next byte that is
// c, '`', '[', or '<', or len(data) if none exists. It scans up to 64 bytes
// inline and falls back to the Inline-scoped byteIndex for longer runs.
func (t *bracketTable) nextEmphSpecial(data []byte, start int, c byte) int {
	limit := min(len(data), start+64)
	for i := start; i < limit; i++ {
		b := data[i]
		if b == c || b == '`' || b == '[' || b == '<' {
			return i
		}
	}
	if limit == len(data) {
		return len(data)
	}
	if t.emphChars.data == nil {
		t.emphChars = byteIndex{data: t.data, chars: "*_~`[<("}
	}
	best := len(data)
	for _, ch := range [4]byte{c, '`', '[', '<'} {
		if pos, ok := t.emphChars.next(data, limit, ch); ok && pos < best {
			best = pos
		}
	}
	return best
}

// nextEmphOrByte returns the index in data >= start of the next byte that is
// a or b, or len(data) if none exists. Both bytes must be in emphChars.
func (t *bracketTable) nextEmphOrByte(data []byte, start int, a, b byte) int {
	limit := min(len(data), start+64)
	for i := start; i < limit; i++ {
		if data[i] == a || data[i] == b {
			return i
		}
	}
	if limit == len(data) {
		return len(data)
	}
	if t.emphChars.data == nil {
		t.emphChars = byteIndex{data: t.data, chars: "*_~`[<("}
	}
	best := len(data)
	if pos, ok := t.emphChars.next(data, limit, a); ok && pos < best {
		best = pos
	}
	if pos, ok := t.emphChars.next(data, limit, b); ok && pos < best {
		best = pos
	}
	return best
}

// hasDestStop reports whether data[start:end] contains any byte that cannot
// appear in a single-word link destination (whitespace or '[').
func (t *bracketTable) hasDestStop(data []byte, start, end int) bool {
	base, ok := sliceOffset(t.data, data)
	if !ok {
		for i := start; i < end; i++ {
			if IsSpace(data[i]) || data[i] == '[' {
				return true
			}
		}
		return false
	}
	if !t.destStopsReady {
		t.destStopsReady = true
		for i, b := range t.data {
			if IsSpace(b) || b == '[' {
				t.destStops = append(t.destStops, i)
			}
		}
	}
	idx := sort.SearchInts(t.destStops, base+start)
	return idx < len(t.destStops) && t.destStops[idx] < base+end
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
