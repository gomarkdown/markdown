package md

import (
	"bytes"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gomarkdown/markdown/ast"
	"github.com/gomarkdown/markdown/internal/textutil"
)

// backslashEscape returns text with a backslash before each byte for which
// needsEscape returns true.
func backslashEscape(text []byte, needsEscape func(i int, c byte) bool) []byte {
	var out []byte
	for i, c := range text {
		if needsEscape(i, c) {
			if out == nil {
				out = append(make([]byte, 0, len(text)+8), text[:i]...)
			}
			out = append(out, '\\')
		}
		if out != nil {
			out = append(out, c)
		}
	}
	if out == nil {
		return text
	}
	return out
}

// hasBalancedParens returns true if the parentheses in text are balanced, which
// is when a link destination can have them unescaped.
func hasBalancedParens(text []byte) bool {
	depth := 0
	for _, c := range text {
		switch c {
		case '(':
			depth++
		case ')':
			depth--
			if depth < 0 {
				return false
			}
		}
	}
	return depth == 0
}

// hasSpaceParenTitle reports whether dest ends with a parenthesized group
// preceded by whitespace, which the legacy parser reads as a title in
// parentheses when the link has no title.
func hasSpaceParenTitle(dest []byte) bool {
	end := len(bytes.TrimRight(dest, " \t\n\r\f\v"))
	if end < 3 || dest[end-1] != ')' {
		return false
	}
	for i := end - 2; i > 0; i-- {
		if dest[i] == '(' {
			return dest[i-1] <= ' '
		}
		if dest[i] == ')' {
			return false
		}
	}
	return false
}

// linkTarget returns the destination and title of a link as written after the
// label. Both parsers unescape destinations and decode entities. CommonMark
// needs <> around a destination that is empty or has spaces or control
// characters; the legacy parser needs them around one with spaces, which
// would otherwise end the destination (or read as a title). escapePipe
// backslash-escapes | in the destination and in the title so a table cell is
// not split.
func linkTarget(dest, title []byte, commonMark, escapePipe bool) string {
	hasSpace := bytes.ContainsFunc(dest, func(c rune) bool { return c <= ' ' || c == 0x7f })
	// The legacy parser sees a quote after whitespace as a title delimiter,
	// even inside <...>. Match the whitespace accepted by parseInlineLink.
	titleQuote := func(i int, c byte) bool {
		return !commonMark && (c == '\'' || c == '"') && i > 0 && strings.IndexByte(" \t\n\r\f\v", dest[i-1]) >= 0
	}
	var target string
	if len(dest) == 0 && (commonMark || len(title) > 0) {
		// Without <>, the legacy parser reads the title as the destination.
		target = "<>"
	} else if (commonMark && hasSpace) || bytes.ContainsAny(dest, " \t") {
		// Legacy inline link parsing still pairs parentheses inside <...>.
		parens := !commonMark && !hasBalancedParens(dest)
		target = "<" + string(backslashEscape(dest, func(i int, c byte) bool {
			return c == '\\' || c == '&' || c == '<' || c == '>' || ((c == '(' || c == ')') && parens) || titleQuote(i, c)
		})) + ">"
	} else {
		parens := !hasBalancedParens(dest) || (!commonMark && len(title) == 0 && hasSpaceParenTitle(dest))
		target = string(backslashEscape(dest, func(i int, c byte) bool {
			// the legacy parser decodes an entity, so a literal one must be
			// escaped, but ?a=1&b=2 can stay as it is
			return c == '\\' || (c == '&' && (commonMark || startsWithEntity(dest[i:]))) || c == '<' || c == '>' ||
				((c == '(' || c == ')') && parens) || titleQuote(i, c)
		}))
	}
	if !commonMark && hasSpace {
		// A literal CR would be normalized to LF before the link is parsed.
		target = strings.ReplaceAll(target, "\r", "&#13;")
	}
	// A table cell ends at an unescaped |, and the destination was unescaped
	// when it was parsed.
	if escapePipe {
		target = strings.ReplaceAll(target, "|", `\|`)
	}
	// CommonMark keeps an empty title, which the HTML renderer writes as title="".
	if len(title) != 0 || (commonMark && title != nil) {
		target += " " + quoteTitle(title, true, commonMark, escapePipe)
	}
	return target
}

// refTarget returns the destination and title of a reference definition. The
// legacy parser keeps them in source form.
func refTarget(ref *ast.ReferenceDefinition, commonMark bool) string {
	if commonMark {
		return linkTarget(ref.Destination, ref.Title, true, false)
	}
	target := string(ref.Destination)
	if target == "" {
		// written as nothing, the title or the next line would be taken as
		// the destination
		target = "<>"
	} else if bytes.ContainsAny(ref.Destination, " \t") {
		// a bare space would end the destination; the brackets delimit it
		target = "<" + target + ">"
	}
	if len(ref.Title) != 0 {
		target += " " + quoteTitle(ref.Title, false, false, false)
	}
	return target
}

// quoteTitle returns a link title with its delimiters. The title of a link has
// decoded escapes and entities, so it is escaped again, and escapePipe escapes
// | as well. CommonMark escapes every '&', the legacy parser one that starts an
// entity. The title of a legacy reference definition is in source form
// (decoded false), where a quote may already be escaped.
func quoteTitle(title []byte, decoded, commonMark, escapePipe bool) string {
	if decoded {
		src := title
		title = backslashEscape(src, func(i int, c byte) bool {
			return c == '\\' || c == '&' && (commonMark || startsWithEntity(src[i:])) || (c == '|' && escapePipe)
		})
	}
	// isBare returns true if title[i] is quote and not already escaped.
	isBare := func(i int, quote byte) bool {
		return title[i] == quote && (decoded || (i-textutil.BackChar(title, i, '\\'))%2 == 0)
	}
	for _, quote := range [...]byte{'"', '\''} {
		hasBare := false
		for i := range title {
			hasBare = hasBare || isBare(i, quote)
		}
		if !hasBare {
			return string(quote) + string(title) + string(quote)
		}
	}
	return `"` + string(backslashEscape(title, func(i int, _ byte) bool { return isBare(i, '"') })) + `"`
}

func (r *Renderer) image(w io.Writer, node *ast.Image, entering bool) {
	if entering {
		r.outs(w, "![")
		return
	}
	r.outs(w, "](")
	r.outs(w, linkTarget(node.Destination, node.Title, r.isCommonMark(node), r.inTableCell))
	r.outs(w, ")")
	r.writeAttribute(w, node, false)
}

func linkPlainText(node *ast.Link) []byte {
	var text []byte
	for _, child := range node.GetChildren() {
		literal, ok := child.(*ast.Text)
		if !ok {
			return nil
		}
		text = append(text, literal.Literal...)
	}
	return text
}

// footerLinkLabel returns the label for the definition of a link with the given
// rendered text. A label can be the text unless it has something that isn't
// valid in a label in all parsers.
func footerLinkLabel(text []byte) string {
	if len(text) == 0 || text[0] == '^' || bytes.ContainsAny(text, "[]\\\n") {
		return "link"
	}
	return string(text)
}

// normalizeLabel returns the form in which labels are compared by parsers.
func normalizeLabel(label string, commonMark bool) string {
	if commonMark {
		return textutil.CommonMarkLabel(label)
	}
	return textutil.LegacyLabel(label)
}

// reserveDefinedLabels records the definitions that the parser will use.
// CommonMark takes the first definition of a label, the legacy parser the last.
func (r *Renderer) reserveDefinedLabels(doc ast.Node) {
	r.footerLabels = map[string]string{}
	commonMark := r.isCommonMark(doc)
	var hasCheckedBox bool
	ast.WalkFunc(doc, func(node ast.Node, entering bool) ast.WalkStatus {
		if box, ok := node.(*ast.Checkbox); ok && box.Checked {
			hasCheckedBox = true
		}
		if item, ok := node.(*ast.ListItem); ok && entering && len(item.RefLink) > 0 {
			// The legacy parser stores [^id] and [id] under the same key.
			r.footerLabels[normalizeLabel(string(item.RefLink), commonMark)] = ""
		}
		if ref, ok := node.(*ast.ReferenceDefinition); ok && entering {
			key := normalizeLabel(string(ref.Label), commonMark)
			if _, exists := r.footerLabels[key]; !commonMark || !exists {
				r.footerLabels[key] = refTarget(ref, commonMark)
			}
		}
		return ast.GoToNext
	})
	if hasCheckedBox {
		// A definition for [x] would turn a checked task into a link.
		// An empty destination is written as <>, so no footer target is "".
		r.footerLabels[normalizeLabel("x", commonMark)] = ""
	}
}

// uniqueFooterLabel returns a label based on label that refers to target, adding
// a definition to the footer unless there already is one.
func (r *Renderer) uniqueFooterLabel(label, target string, commonMark bool) string {
	unique := label
	for i := 2; ; i++ {
		key := normalizeLabel(unique, commonMark)
		// Neither parser accepts a blank label. CommonMark limits labels
		// to 999 characters, including any suffix added for a collision.
		if key == "" || (commonMark && len(unique) > 999 && utf8.RuneCountInString(unique) > 999) {
			return r.uniqueFooterLabel("link", target, commonMark)
		}
		existing, ok := r.footerLabels[key]
		if ok && existing == target {
			return unique
		}
		if !ok {
			break
		}
		unique = label + "-" + strconv.Itoa(i)
	}
	textutil.MapSet(&r.footerLabels, normalizeLabel(unique, commonMark), target)
	textutil.MapSet(&r.linkcache, "["+unique+"]: "+target, true)
	return unique
}

// footerLink renders a link whose destination goes to the footer.
func (r *Renderer) footerLink(w io.Writer, node *ast.Link) {
	commonMark := r.isCommonMark(node)
	text := r.appendChildren(nil, node)
	target := linkTarget(node.Destination, node.Title, commonMark, false)
	label := r.uniqueFooterLabel(footerLinkLabel(text), target, commonMark)

	r.outs(w, "[")
	r.out(w, text)
	r.outs(w, "]")
	if label != string(text) {
		r.outs(w, "["+label+"]")
	} else if shortcutNeedsBrackets(node, commonMark) {
		r.outs(w, "[]")
	}
	r.writeAttribute(w, node, false)
}

// shortcutNeedsBrackets returns true if a shortcut reference [a] needs to be
// written as [a][] because of what follows: ( would make it an inline link, : a
// definition, and the legacy parser takes a following (b) as its destination or
// [b] as its label even after a space.
func shortcutNeedsBrackets(node *ast.Link, commonMark bool) bool {
	legacy := !commonMark
	next := nextNonEmptyNode(node)
	if text, ok := next.(*ast.Text); ok && (text.Literal[0] == '(' || text.Literal[0] == ':') {
		return true
	}
	for {
		switch n := next.(type) {
		case *ast.Text:
			if rest := bytes.TrimSpace(n.Literal); len(rest) > 0 {
				return legacy && rest[0] == '('
			}
		case *ast.Hardbreak, *ast.Softbreak:
			if !legacy {
				return false
			}
		case *ast.Link, *ast.Citation, *ast.CrossReference, *ast.Index:
			return true
		default:
			return false
		}
		next = nextNonEmptyNode(next)
	}
}

// canBeInFooter reports whether a link can be written as a reference.
// The legacy parser requires a nonempty destination and cannot read a
// destination or title that spans multiple lines in a definition.
func canBeInFooter(node *ast.Link, commonMark bool) bool {
	return commonMark || (len(node.Destination) != 0 &&
		!bytes.ContainsAny(node.Destination, "\r\n") && !bytes.ContainsAny(node.Title, "\r\n"))
}

func (r *Renderer) link(w io.Writer, node *ast.Link, entering bool) ast.WalkStatus {
	if node.NoteID != 0 {
		return onEnter(entering, func() { r.outs(w, "[^"+string(node.Destination)+"]") })
	}
	commonMark := r.isCommonMark(node)
	if r.C != nil && r.C.Flags&renderLinksInFooter != 0 && canBeInFooter(node, commonMark) {
		return onEnter(entering, func() { r.footerLink(w, node) })
	}
	if entering {
		r.outs(w, "[")
		return ast.GoToNext
	}
	if len(node.DeferredID) > 0 {
		if bytes.EqualFold(linkPlainText(node), node.DeferredID) {
			r.outs(w, "]")
			if shortcutNeedsBrackets(node, commonMark) {
				r.outs(w, "[]")
			}
		} else {
			// the legacy parser keeps the label in source form
			r.outs(w, "]["+string(node.DeferredID)+"]")
		}
		r.writeAttribute(w, node, false)
		return ast.GoToNext
	}

	r.outs(w, "](")
	r.outs(w, linkTarget(node.Destination, node.Title, commonMark, r.inTableCell))
	r.outs(w, ")")
	r.writeAttribute(w, node, false)
	return ast.GoToNext
}
