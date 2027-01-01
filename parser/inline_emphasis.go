package parser

import (
	"bytes"
	"unicode/utf8"

	"github.com/gomarkdown/markdown/ast"
	"github.com/gomarkdown/markdown/internal/textutil"
)

// single and double emphasis parsing
func emphasis(p *Parser, data []byte, offset int) (int, ast.Node) {
	// Registering '~' for subscript must not enable double-tilde syntax or
	// reinterpret the suffix of a double-tilde opener as a single opener.
	if data[offset] == '~' && p.extensions&Strikethrough == 0 {
		if textutil.ByteAt(data, offset+1, '~') ||
			offset > 0 && data[offset-1] == '~' && !isEscape(data, offset-1) {
			return 0, nil
		}
	}
	inWord := !atWordBoundary(data[:offset])
	if data[offset] == '_' && p.extensions&NoIntraEmphasis != 0 {
		// A longer run doesn't open emphasis here. Return before looking for
		// its start, which would walk over the run for each of its characters.
		if bytes.HasPrefix(data[offset:], []byte("____")) {
			return 0, nil
		}
		start := offset
		for start > 0 && data[start-1] == '_' && !isEscape(data, start-1) {
			start--
		}
		// find_all('dt', class_='sig'), mcp__server__tool
		if !atWordBoundary(data[:start]) {
			return 0, nil
		}
	}
	data = data[offset:]
	c := data[0]

	n := len(data)
	if n > 2 && data[1] != c {
		// whitespace cannot follow an opening emphasis;
		// strikethrough only takes two characters '~~'
		if IsSpace(data[1]) {
			return 0, nil
		}
		if p.extensions&SuperSubscript != 0 && c == '~' {
			// potential subscript: no spaces, except when escaped. helperEmphasis does
			// not check that for us, so walk the bytes and check.
			ret := skipUntilUnescapedChar(data[1:], 0, c)
			if ret == 0 || ret >= len(data)-1 {
				// empty, or no closing '~'
				return 0, nil
			}
			ret++ // we started with data[1:] above.
			if hasUnescapedSpace(data, 1, ret) {
				return 0, nil
			}
			sub := &ast.Subscript{Leaf: ast.Leaf{Literal: data[1:ret]}}
			return ret + 1, sub
		}
		if c == '~' {
			return 0, nil
		}
		// int*, char*
		if inWord && p.extensions&NoIntraEmphasis != 0 && IsPunctuation(data[1]) {
			return 0, nil
		}
		ret, node := helperEmphasis(p, data[1:], c, inWord)
		if ret == 0 {
			return 0, nil
		}

		return ret + 1, node
	}

	if n > 3 && data[1] == c && data[2] != c {
		if IsSpace(data[2]) {
			return 0, nil
		}
		ret, node := helperDoubleEmphasis(p, data[2:], c)
		if ret == 0 {
			return 0, nil
		}

		return ret + 2, node
	}

	if n > 4 && data[1] == c && data[2] == c && data[3] != c {
		if c == '~' || IsSpace(data[3]) {
			return 0, nil
		}
		ret, node := helperTripleEmphasis(p, data, 3, c, inWord)
		if ret == 0 {
			return 0, nil
		}

		return ret + 3, node
	}

	return 0, nil
}

// linkDestinationEnd returns the index after a link destination (a) at data[i],
// or 0 if there isn't one or it isn't a single word. Parentheses in it must be
// balanced.
func linkDestinationEnd(p *Parser, data []byte, i int) int {
	if data[i] != '(' {
		return 0
	}
	limit := min(len(data), i+65)
	depth := 1
	for j := i + 1; j < limit; j++ {
		b := data[j]
		if IsSpace(b) || b == '[' {
			return 0
		}
		switch b {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return j + 1
			}
		}
	}
	if limit == len(data) {
		return 0
	}
	closeAt, _, found := lookupDelimiter(&p.plainParens, data, i, '(', ')')
	if !found || p.brackets.hasDestStop(data, i+1, closeAt) {
		return 0
	}
	return closeAt + 1
}

func helperFindEmphChar(p *Parser, data []byte, c byte) int {
	// data is always a suffix of the buffer for the current Inline call.
	// bracketTable indexes that whole buffer, so translate local offsets before
	// looking up a closing bracket.
	base := len(p.brackets.data) - len(data)
	at := findEmphChar(p, data, base, c)
	if at < 0 {
		return 0
	}
	return at - base
}

// findEmphChar returns the index in the buffer of the Inline call of the
// delimiter that helperFindEmphChar looks for, or -1 if there is none. data
// starts at base in that buffer.
//
// Where the search goes on from depends only on where it is, so the result
// is remembered for each place the search goes on from. A later search that
// gets there takes it instead of walking on: without that, every opener
// inside link text walked over all the links after it. A search that ends
// before going on from a second place only got to the next special byte,
// so it isn't remembered, which keeps the common case cheap.
func findEmphChar(p *Parser, data []byte, base int, c byte) int {
	memo := sliceOffsetOK(p.brackets.data, data, base)
	var visited []int
	done := func(at int) int {
		if memo && len(visited) > 1 {
			for _, pos := range visited {
				textutil.MapSet(&p.brackets.emphFinds, emphFind{pos, c}, at)
			}
		}
		return at
	}
	foundAt := func(i int) int { return done(base + i) }
	i := 0
	for i < len(data) {
		if memo {
			if at, ok := p.brackets.emphFinds[emphFind{base + i, c}]; ok {
				return done(at)
			}
			visited = append(visited, base+i)
		}
		i = p.brackets.nextEmphSpecial(data, i, c)
		if i >= len(data) {
			return done(-1)
		}
		// do not count escaped chars; an even run of backslashes escapes
		// itself, not the delimiter
		if isEscape(data, i) {
			i++
			continue
		}
		if data[i] == c {
			return foundAt(i)
		}

		if data[i] == '<' {
			// skip an autolink, which leftAngle turns into a link, so that
			// emphasis doesn't end inside its URL. Look only up to the next
			// '<', so that many '<' without a '>' don't each scan to the end
			// of the buffer. That misses an autolink with a '<' in it, which
			// CommonMark doesn't allow anyway.
			limit := len(data)
			if k := bytes.IndexByte(data[i+1:], '<'); k >= 0 {
				limit = i + 1 + k
			}
			if altype, end := tagLength(data[i:limit]); altype != notAutolink && end > 0 {
				i += end
			} else {
				i++
			}
		} else if data[i] == '`' {
			// skip a code span; without a closing run the backtick is text.
			// Searches from different places meet here, so this place is
			// remembered too.
			buf, offset := data, i
			if memo {
				buf, offset = p.brackets.data, base+i
				if at, ok := p.brackets.emphFinds[emphFind{offset, c}]; ok {
					return done(at)
				}
				visited = append(visited, offset)
			}
			if _, end := p.brackets.codeSpans.closer(buf, offset); end > 0 {
				i += end - offset
			} else {
				i++
			}
		} else if data[i] == '[' {
			// skip a link. If it isn't one, the search goes on after the '['.
			open := i
			closeAt, _, found := p.brackets.lookup(base + open)
			if !found {
				i = open + 1
				continue
			}
			i = closeAt - base + 1
			for i < len(data) && (data[i] == ' ' || data[i] == '\n') {
				i++
			}
			if i >= len(data) || data[i] != '[' && data[i] != '(' {
				i = open + 1
				continue
			}
			if end := linkDestinationEnd(p, data, i); end > 0 {
				i = end
				continue
			}
			cc := data[i]
			i = p.brackets.nextEmphOrByte(data, i+1, c, cc)
			if i >= len(data) {
				i = open + 1
				continue
			}
			if data[i] == c {
				return foundAt(i)
			}
			i++
		}
	}
	return done(-1)
}

// atWordBoundary returns true if what comes after data is not inside a word:
// data is empty or ends with a space, punctuation or a symbol.
func atWordBoundary(data []byte) bool {
	if len(data) == 0 || IsSpace(data[len(data)-1]) {
		return true
	}
	_, size := utf8.DecodeLastRune(data)
	last := data[len(data)-size:]
	return IsPunctuation2(last) || startsWithSymbol(last)
}

// endOfRunInWord returns the index after the run of underscores at data[i] if
// the run is inside a word and NoIntraEmphasis makes it text, or 0 otherwise.
func (p *Parser) endOfRunInWord(data []byte, i int) int {
	if data[i] != '_' || p.extensions&NoIntraEmphasis == 0 || atWordBoundary(data[:i]) {
		return 0
	}
	end := textutil.SkipChar(data, i, '_')
	rest := data[end:]
	if len(rest) == 0 || IsSpace(rest[0]) || IsPunctuation2(rest) || startsWithSymbol(rest) {
		return 0
	}
	return end
}

// helperEmphasis parses single emphasis, data starts after its opener. inWord
// is true if the opener is inside a word.
func helperEmphasis(p *Parser, data []byte, c byte, inWord bool) (int, ast.Node) {
	i := 0

	// skip two symbols if coming from emph3, as it detected a double emphasis case
	if len(data) > 1 && data[0] == c && data[1] == c {
		i = 2
	}

	searches := p.emphSearches(data, c, false, inWord)
	defer searches.done()
	for i < len(data) {
		if searches.failedAt(i) {
			return 0, nil
		}
		length := helperFindEmphChar(p, data[i:], c)
		i += length
		if i >= len(data) {
			return 0, nil
		}
		// helperFindEmphChar returns 0 both for a delimiter at data[i] and for
		// no delimiter at all
		if length == 0 && data[i] != c {
			return 0, nil
		}

		if i+1 < len(data) && data[i+1] == c {
			i += 2
			continue
		}

		if data[i] == c && !IsSpace(data[i-1]) {
			if p.extensions&NoIntraEmphasis != 0 {
				rest := data[i+1:]
				// a symbol doesn't close an opener inside a word: 5*€3 and 4*€2
				if !(len(rest) == 0 || IsSpace(rest[0]) || IsPunctuation2(rest) || !inWord && startsWithSymbol(rest)) {
					// After punctuation it can open emphasis, so what is before
					// it is not closed: _a (_b_. Inside a word it is text, but
					// an opener that is inside a word too doesn't get past it.
					if inWord || atWordBoundary(data[:i]) {
						return 0, nil
					}
					i++
					continue
				}
			}

			searches.found()
			emph := &ast.Emph{}
			p.Inline(emph, data[:i])
			return i + 1, emph
		}

		// We have to check this at the end, otherwise the scenario where we find repeated c's will get skipped
		if length == 0 {
			return 0, nil
		}
	}

	return 0, nil
}

func helperDoubleEmphasis(p *Parser, data []byte, c byte) (int, ast.Node) {
	i := 0

	// skip one symbol if coming from emph3, as it detected a single emphasis case
	if len(data) > 0 && data[0] == c {
		i = 1
	}

	searches := p.emphSearches(data, c, true, false)
	defer searches.done()
	for i < len(data) {
		if searches.failedAt(i) {
			return 0, nil
		}
		length := helperFindEmphChar(p, data[i:], c)
		if length == 0 {
			return 0, nil
		}
		i += length

		if i+1 < len(data) && data[i] == c && data[i+1] == c && i > 0 && !IsSpace(data[i-1]) {
			if end := p.endOfRunInWord(data, i); end > 0 {
				i = end
				continue
			}

			// A triple closer may close an inner single emphasis before the
			// strong emphasis (for example, **bold *ital***).
			contentEnd := i
			if i+2 < len(data) && data[i+2] == c && c != '~' {
				if hasTrailingEmphOpener(data[:i], c) {
					contentEnd = i + 1
				}
			}

			searches.found()
			var node ast.Node = &ast.Strong{}
			if c == '~' {
				node = &ast.Del{}
			}
			p.Inline(node, data[:contentEnd])
			return contentEnd + 2, node
		}
		i++
	}
	return 0, nil
}

// emphSearchLog records where a search for the closer of emphasis has been,
// so that if it fails, later searches that get to the same places stop there.
type emphSearchLog struct {
	table   *bracketTable
	base    int
	c       byte
	double  bool
	inWord  bool
	visited []emphSearch
	success bool
}

// emphSearches starts a search in data, which must be a suffix of the buffer
// of the current Inline call for failures to be remembered.
func (p *Parser) emphSearches(data []byte, c byte, double, inWord bool) *emphSearchLog {
	log := &emphSearchLog{c: c, double: double, inWord: inWord}
	if base, ok := sliceOffset(p.brackets.data, data); ok {
		log.table, log.base = &p.brackets, base
	}
	return log
}

// failedAt reports whether a search from data[i] is known to fail, and
// otherwise records that the search got there.
func (l *emphSearchLog) failedAt(i int) bool {
	if l.table == nil {
		return false
	}
	s := emphSearch{pos: l.base + i, c: l.c, double: l.double, inWord: l.inWord}
	if l.table.emphFailed(s) {
		return true
	}
	l.visited = append(l.visited, s)
	return false
}

func (l *emphSearchLog) found() { l.success = true }

func (l *emphSearchLog) done() {
	if l.table != nil && !l.success {
		l.table.markEmphFailed(l.visited)
	}
}

// hasTrailingEmphOpener reports whether the final c is preceded by a boundary
// and followed by text, making it an unmatched opener.
func hasTrailingEmphOpener(data []byte, c byte) bool {
	last := bytes.LastIndexByte(data, c)
	if last < 0 {
		return false
	}
	return (last == 0 || IsSpace(data[last-1])) &&
		last+1 < len(data) && !IsSpace(data[last+1])
}

func helperTripleEmphasis(p *Parser, data []byte, offset int, c byte, inWord bool) (int, ast.Node) {
	i := 0
	origData := data
	data = data[offset:]

	for i < len(data) {
		length := helperFindEmphChar(p, data[i:], c)
		if length == 0 {
			return 0, nil
		}
		i += length

		// skip symbols preceded by whitespace
		if data[i] != c || IsSpace(data[i-1]) {
			continue
		}

		if end := p.endOfRunInWord(data, i); end > 0 {
			i = end
			continue
		}

		switch {
		case i+2 < len(data) && data[i+1] == c && data[i+2] == c:
			// triple symbol found
			strong := &ast.Strong{}
			em := &ast.Emph{}
			ast.AppendChild(strong, em)
			p.Inline(em, data[:i])
			return i + 3, strong
		case i+1 < len(data) && data[i+1] == c:
			// double symbol found, hand over to emph1
			length, node := helperEmphasis(p, origData[offset-2:], c, inWord)
			if length == 0 {
				return 0, nil
			}
			return length - 2, node
		default:
			// single symbol found, hand over to emph2
			length, node := helperDoubleEmphasis(p, origData[offset-1:], c)
			if length == 0 {
				return 0, nil
			}
			return length - 1, node
		}
	}
	return 0, nil
}
