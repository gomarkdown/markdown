package parser

import "bytes"

// delimiterTable maps opening delimiters to their matching closing delimiter
// in one input buffer. Matching is nested and can ignore escaped delimiters.
type delimiterTable struct {
	data           []byte
	open, close    byte
	honorEscapes   bool
	escapePrevious bool
	trackNested    bool
	built          bool
	// closeAt has the distance from each matched opening delimiter to its
	// closing delimiter, with the top bit set if a pair is nested inside.
	// It is 0 for all other positions. closeAtWide is used instead if the
	// distance can need more than 31 bits.
	closeAt     []uint32
	closeAtWide []uint64
}

func (t *delimiterTable) lookup(open int) (closeAt int, nested, ok bool) {
	t.ensure()
	if open < 0 || open >= len(t.data) {
		return 0, false, false
	}
	if t.closeAtWide != nil {
		return delimiterAt(t.closeAtWide, open)
	}
	return delimiterAt(t.closeAt, open)
}

func delimiterAt[T uint32 | uint64](closeAt []T, open int) (int, bool, bool) {
	if len(closeAt) == 0 {
		return 0, false, false
	}
	v := closeAt[open]
	nestedBit := ^(^T(0) >> 1)
	if v&^nestedBit == 0 {
		return 0, false, false
	}
	return open + int(v&^nestedBit), v&nestedBit != 0, true
}

func (t *delimiterTable) ensure() {
	if t.built {
		return
	}
	t.built = true
	if bytes.IndexByte(t.data, t.close) < 0 {
		return
	}
	if uint64(len(t.data)) < 1<<31 {
		t.closeAt = make([]uint32, len(t.data))
		fillDelimiters(t, t.closeAt)
	} else {
		t.closeAtWide = make([]uint64, len(t.data))
		fillDelimiters(t, t.closeAtWide)
	}
}

func fillDelimiters[T uint32 | uint64](t *delimiterTable, closeAt []T) {
	nestedBit := ^(^T(0) >> 1)
	stack := make([]int, 0, 16)
	backslashes := 0
	for i, c := range t.data {
		if t.escapePrevious && i > 0 && t.data[i-1] == '\\' {
			continue
		}
		if t.honorEscapes && c == '\\' {
			backslashes++
			continue
		}
		escaped := t.honorEscapes && backslashes%2 != 0
		backslashes = 0
		if escaped {
			continue
		}
		switch c {
		case t.open:
			stack = append(stack, i)
		case t.close:
			if len(stack) == 0 {
				continue
			}
			opening := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			closeAt[opening] |= T(i - opening)
			if t.trackNested && len(stack) > 0 {
				closeAt[stack[len(stack)-1]] |= nestedBit
			}
		}
	}
}

// lookupDelimiter uses the Inline-scoped table when data is one of its
// suffixes. Direct helper calls fall back to a temporary table over data.
func lookupDelimiter(t *delimiterTable, data []byte, offset int, open, close byte) (int, bool, bool) {
	if base, ok := sliceOffset(t.data, data); ok && t.open == open && t.close == close {
		closeAt, nested, found := t.lookup(base + offset)
		if !found {
			return 0, false, false
		}
		return closeAt - base, nested, found
	}
	tmp := delimiterTable{
		data: data, open: open, close: close,
		honorEscapes: t.honorEscapes, escapePrevious: t.escapePrevious,
		trackNested: t.trackNested,
	}
	return tmp.lookup(offset)
}
