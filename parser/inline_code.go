package parser

import (
	"bytes"

	"github.com/gomarkdown/markdown/ast"
	"github.com/gomarkdown/markdown/internal/textutil"
)

// codeSpanEnd returns the index just past the code span that opens with the
// backtick run at data[0], or 0 when that run has no closing delimiter. The
// closing delimiter is the first later run of exactly as many backticks, so a
// code span can contain shorter and longer runs.
// It is the reference form of the search that codeSpanIndex does.
func codeSpanEnd(data []byte) int {
	nb := textutil.SkipChar(data, 0, '`')
	return backtickRunEnd(data, nb, nb)
}

// backtickRunEnd returns the index just past the first run of exactly n
// backticks at or after data[i], or 0 when there is none. data[i-1] is not a
// backtick of the same run as data[i].
func backtickRunEnd(data []byte, i, n int) int {
	for i < len(data) {
		if data[i] != '`' {
			i++
			continue
		}
		end := textutil.SkipChar(data, i, '`')
		if end-i == n {
			return end
		}
		i = end
	}
	return 0
}

// codeSpanIndex finds the closing delimiters of code spans in a buffer. When a
// run has no closing delimiter, all of it is text. Inline then advances one
// byte and calls codeSpan on the rest of the run, so the index remembers the
// run. After the first search that fails it also remembers where the last run
// of each length is, so that no other search fails after a scan of the rest of
// the input. A search that succeeds is not repeated, because the parser
// continues after the code span.
type codeSpanIndex struct {
	buf      bufferID // the slice the entries index into
	runStart int      // the run under the cursor is data[runStart:runEnd]
	runEnd   int
	from     int         // lastRun has the runs that start after data[from]
	lastRun  map[int]int // start of the last run of a length, or nil before a search failed
}

// closer returns the length of the backtick run at data[offset] and the index
// just past the code span that it opens, or 0 when there is none. That is also
// the case inside of the run it remembers, whose first backtick was tried.
func (c *codeSpanIndex) closer(data []byte, offset int) (nb, end int) {
	if !c.buf.covers(data, offset, c.runStart, c.runEnd) {
		if c.buf != idOf(data) || offset < c.from {
			*c = codeSpanIndex{buf: idOf(data)}
		}
		c.runStart, c.runEnd = offset, textutil.SkipChar(data, offset, '`')
	}
	nb = c.runEnd - offset
	if offset > c.runStart {
		return nb, 0
	}
	if c.lastRun != nil && c.lastRun[nb] < c.runEnd {
		return nb, 0
	}
	if end := backtickRunEnd(data, c.runEnd, nb); end > 0 {
		return nb, end
	}
	c.from = c.runStart
	c.lastRun = map[int]int{}
	for i := c.runEnd; i < len(data); i++ {
		if data[i] == '`' {
			start := i
			i = textutil.SkipChar(data, i, '`')
			c.lastRun[i-start] = start
		}
	}
	return nb, 0
}

func codeSpan(p *Parser, data []byte, offset int) (int, ast.Node) {
	nb, end := p.codeSpans.closer(data, offset)
	if end == 0 {
		return 0, nil
	}
	data = data[offset:]
	end -= offset
	hasLFBeforeDelimiter := bytes.IndexByte(data[nb:end], '\n') >= 0

	// If there are non-space chars after the ending delimiter and before a '\n',
	// flag that this is not a well formed fenced code block.
	hasCharsAfterDelimiter := false
	for j := end; j < len(data); j++ {
		if data[j] == '\n' {
			break
		}
		if !IsSpace(data[j]) {
			hasCharsAfterDelimiter = true
			break
		}
	}

	// trim outside whitespace
	fBegin := nb
	for fBegin < end && data[fBegin] == ' ' {
		fBegin++
	}

	fEnd := fBegin + len(bytes.TrimRight(data[fBegin:end-nb], " "))

	if fBegin == fEnd {
		return end, nil
	}

	// With 3 backticks, a '\n' before the end marker and only spaces after
	// it, this is a code block, unless the first line can't open one. Read the info string only then: the search
	// for its end can run to the end of the line, which for every code span
	// on a long line is quadratic. In a code block it ends at the '\n'.
	if nb == 3 && hasLFBeforeDelimiter && !hasCharsAfterDelimiter && !hasBacktickRunOnLine(data, nb, nb) {
		i := fBegin
		syntaxStart, syntaxLen := syntaxRange(data, &i)
		codeblock := &ast.CodeBlock{
			IsFenced:    true,
			Info:        unescapeString(data[syntaxStart : syntaxStart+syntaxLen]),
			FenceChar:   '`',
			FenceLength: nb,
		}
		// the code starts on the line after the opening fence
		if eol := skipHSpace(data, i); textutil.ByteAt(data, eol, '\n') {
			i = eol + 1
		}
		codeblock.Literal = data[i:fEnd]
		return end, codeblock
	}

	// render the code span
	code := &ast.Code{}
	code.Literal = data[fBegin:fEnd]
	return end, code
}
