package md

import (
	"bytes"
	"fmt"
	"io"
	"slices"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/gomarkdown/markdown/ast"
	"github.com/gomarkdown/markdown/internal/matter"
	"github.com/gomarkdown/markdown/internal/render"
	"github.com/gomarkdown/markdown/internal/textutil"
)

// Renderer renders a parsed document as Markdown. Create one with
// NewRenderer. A Renderer can render more than one document.
type Renderer struct {
	orderedListCounter map[int]int

	lastOutput        bool // the current paragraph has written something
	listDepth         int
	previousWasNumber bool
	inTableCell       bool
	afterInlineFence  bool // the last output is a code block in the paragraph of a tight list item
	commonMark        bool
	commonMarkKnown   bool

	C *RendererConfig

	linkcache    map[string]bool   // cache for link definitions to write in the footer, if renderLinksInFooter is set
	footerLabels map[string]string // normalized labels in use and what they refer to, if renderLinksInFooter is set

	emphasisChars map[ast.Node]string // delimiters chosen for emphasis nodes, by emphasisChar
}

const listIndentSize = 4

// RendererConfig holds the options of a Renderer, set with RendererOpt
// functions such as WithRenderInFooter.
type RendererConfig struct {
	Flags Flags
}

// Flags are options of a Renderer.
type Flags int

const renderLinksInFooter Flags = 1 << iota

// RendererOpt sets an option of a Renderer created with NewRenderer.
type RendererOpt func(c *RendererConfig)

// NewRenderer returns a Markdown renderer.
func NewRenderer(opts ...RendererOpt) *Renderer {
	c := &RendererConfig{}
	for _, opt := range opts {
		opt(c)
	}
	return &Renderer{C: c}
}

// WithRenderInFooter sets whether links are written as references with their
// definitions at the end of the document, instead of inline.
func WithRenderInFooter(renderInFooter bool) RendererOpt {
	return func(c *RendererConfig) {
		if renderInFooter {
			c.Flags |= renderLinksInFooter
		} else {
			c.Flags &^= renderLinksInFooter
		}
	}
}

func (r *Renderer) out(w io.Writer, d []byte) {
	if len(d) > 0 {
		r.lastOutput = true
		r.afterInlineFence = false
	}
	w.Write(d)
}

func (r *Renderer) outs(w io.Writer, s string) {
	if len(s) > 0 {
		r.lastOutput = true
		r.afterInlineFence = false
	}
	io.WriteString(w, s)
}

// render returns the output for node and its children.
func (r *Renderer) render(node ast.Node) []byte {
	var buf bytes.Buffer
	render.Tree(&buf, node, r.RenderNode)
	return buf.Bytes()
}

// appendChildren appends the output for the children of node to dst.
func (r *Renderer) appendChildren(dst []byte, node ast.Node) []byte {
	for _, child := range node.GetChildren() {
		dst = append(dst, r.render(child)...)
	}
	return dst
}

// onEnter calls write when entering a node whose children write replaces.
func onEnter(entering bool, write func()) ast.WalkStatus {
	if entering {
		write()
	}
	return ast.SkipChildren
}

// emphasisChar returns the delimiter character of an emphasis or strong node.
// It's * except in four cases:
//
//   - Emphasis or strong that is all the content of other emphasis: **foo**
//     would be strong instead of emphasis in emphasis, ***foo*** parses as
//     emphasis around strong or strong around emphasis depending on the
//     parser, and ****foo**** isn't strong in strong. Inside a word strong
//     keeps *, since _ can't open or close there.
//   - Emphasis or strong siblings with no text between them: *a**b* would glue
//     into a single <em>a**b</em>, so the delimiters alternate: *a*_b_.
//   - Emphasis next to other content of emphasis written with *, outside
//     CommonMark: *a _b_ c* (closesOuterEmph).
//   - Emphasis at the start or end of emphasis, or strong of strong, in
//     CommonMark: *_a!_, b* (mergesWithParent).
//
// Otherwise * is preferred because, unlike _, it also works inside a word.
// The result is cached so a run of adjacent siblings is resolved only once.
func (r *Renderer) emphasisChar(node ast.Node) string {
	if c, ok := r.emphasisChars[node]; ok {
		return c
	}
	if r.emphasisChars == nil {
		r.emphasisChars = map[ast.Node]string{}
	}
	run := emphasisRun(node)
	if len(run) == 1 {
		r.setNestedEmphasisChars(node)
		return r.emphasisChars[node]
	}
	// Alternate starting with *, so that with an odd number of nodes both
	// ends are * and work next to any text. With an even number one end gets
	// _, which can't open after or close before a letter or digit: put it at
	// the start when a word follows the run. When a word is on both sides
	// alternation can't help, so keep * everywhere, which still parses as
	// separate spans when the rule of 3 splits them, as in x*a***b**y.
	delims := [2]string{"*", "_"}
	if len(run)%2 == 0 && wordAround(run[len(run)-1], false) {
		if wordAround(run[0], true) {
			delims[1] = "*"
		} else {
			delims = [2]string{"_", "*"}
		}
	} else if r.closesOuterEmph(run[0]) && (len(run)%2 == 0 || !wordAround(run[len(run)-1], false)) {
		delims = [2]string{"_", "*"}
	}
	for i, n := range run {
		r.emphasisChars[n] = delims[i%2]
	}
	return r.emphasisChars[node]
}

// setNestedEmphasisChars sets the delimiter of an emphasis node with no adjacent
// emphasis siblings: _ for emphasis or strong that is all the content of
// emphasis written with *, so the delimiters don't merge. Strong keeps * when
// a word touches its parent or the emphasis stacked around it (insideWord):
// foo***bar***baz only opens as one *** run.
//
// It also sets the delimiters of the emphasis stacked inside node, since
// looking at the whole stack from each of its nodes would be quadratic.
func (r *Renderer) setNestedEmphasisChars(node ast.Node) {
	parent := node.GetParent()
	if !isEmphasis(parent) || soleChild(parent) != node {
		r.emphasisChars[node] = "*"
		if r.closesOuterEmph(node) || r.mergesWithParent(node) && r.emphasisChar(parent) == "*" {
			r.emphasisChars[node] = "_"
		}
		return
	}
	char := r.emphasisChar(parent)
	if _, ok := r.emphasisChars[node]; ok {
		return // set together with parent
	}
	inWord := insideWord(parent)
	// Alternating with _ breaks at four levels of strong: in **__**__x the
	// second ** can also close, and closes the first. In CommonMark ****x**** is
	// strong in strong, so write such a stack as one run of *. Shallower stacks
	// keep alternating: a longer run changes how the rule of 3 pairs it with
	// delimiters around it.
	deep := isStrong(parent) && r.isDeepStrongStack(parent)
	for isEmphasis(node) {
		if isStrong(node) && !isStrong(parent) {
			deep = r.isDeepStrongStack(node)
		}
		switch {
		case isStrong(node) && (inWord || deep && isStrong(parent)), char == "_":
			char = "*"
		default:
			char = "_"
		}
		r.emphasisChars[node] = char
		parent, node = node, soleChild(node)
	}
}

// closesOuterEmph reports whether writing node with * would end the emphasis
// around it early: except in CommonMark, the first single * that can close
// emphasis does, so *a *b* c* is not emphasis in emphasis. Inside a word _ is
// not a delimiter, so there node keeps *.
func (r *Renderer) closesOuterEmph(node ast.Node) bool {
	if isStrong(node) || r.isCommonMark(node) || wordAround(node, true) || wordAround(node, false) {
		return false
	}
	outer := node.GetParent()
	for isStrong(outer) {
		outer = outer.GetParent()
	}
	return isEmphasis(outer) && r.emphasisChar(outer) == "*"
}

// mergesWithParent reports whether the delimiters of node would touch those of
// emphasis of the same kind around it in CommonMark: in **a!*, b* the * after
// the punctuation can also open emphasis, so by the rule of 3 it doesn't match
// the ** before it. Inside a word _ is not a delimiter, so there node keeps *.
func (r *Renderer) mergesWithParent(node ast.Node) bool {
	parent := node.GetParent()
	return isEmphasis(parent) && isStrong(parent) == isStrong(node) && r.isCommonMark(node) &&
		(visibleSibling(node, true) == nil || visibleSibling(node, false) == nil) &&
		!wordAround(node, true) && !wordAround(node, false)
}

// isDeepStrongStack reports whether node is in a stack of four or more strong
// nodes in a CommonMark document.
func (r *Renderer) isDeepStrongStack(node ast.Node) bool {
	return strongStackDepth(node) >= 4 && r.isCommonMark(node)
}

func isStrong(node ast.Node) bool {
	_, ok := node.(*ast.Strong)
	return ok
}

// soleChild returns the only child of node that renders to something, or nil.
func soleChild(node ast.Node) ast.Node {
	var only ast.Node
	for _, child := range node.GetChildren() {
		if text, ok := child.(*ast.Text); ok && len(text.Literal) == 0 {
			continue
		}
		if only != nil {
			return nil
		}
		only = child
	}
	return only
}

// strongStackDepth returns the number of strong nodes in the stack through
// node, each all the content of the one around it, when the innermost has no
// emphasis children. Otherwise it returns 0.
func strongStackDepth(node ast.Node) int {
	top := node
	for parent := top.GetParent(); isStrong(parent) && soleChild(parent) == top; parent = top.GetParent() {
		top = parent
	}
	depth := 1
	for ; isStrong(soleChild(top)); top = soleChild(top) {
		depth++
	}
	for _, child := range top.GetChildren() {
		if isEmphasis(child) {
			return 0
		}
	}
	return depth
}

func isEmphasis(node ast.Node) bool {
	switch node.(type) {
	case *ast.Emph, *ast.Strong:
		return true
	}
	return false
}

// emphasisRun returns the emphasis and strong siblings around node, including
// it, that have nothing visible between them, in document order.
func emphasisRun(node ast.Node) []ast.Node {
	first := node
	for prev := visibleSibling(first, true); isEmphasis(prev); prev = visibleSibling(prev, true) {
		first = prev
	}
	run := []ast.Node{first}
	for next := visibleSibling(first, false); isEmphasis(next); next = visibleSibling(next, false) {
		run = append(run, next)
	}
	return run
}

// visibleSibling returns the node's previous (or next) sibling, skipping
// empty text nodes that render to nothing, or nil when there is none.
func visibleSibling(node ast.Node, prev bool) ast.Node {
	for {
		if prev {
			node = ast.GetPrevNode(node)
		} else {
			node = ast.GetNextNode(node)
		}
		if text, ok := node.(*ast.Text); !ok || len(text.Literal) > 0 {
			return node
		}
	}
}

// insideWord reports whether a word touches the delimiters of node or of the
// emphasis it is all the content of. Stacked delimiters sit next to the same
// word, so in foo******bar******baz the innermost strong is inside a word too.
func insideWord(node ast.Node) bool {
	for {
		if wordAround(node, true) || wordAround(node, false) {
			return true
		}
		parent := node.GetParent()
		if !isEmphasis(parent) || visibleSibling(node, true) != nil || visibleSibling(node, false) != nil {
			return false
		}
		node = parent
	}
}

// wordAround reports whether the text right before (or after) node ends (or
// starts) with a letter or digit, which _ can't be next to.
func wordAround(node ast.Node, before bool) bool {
	text, ok := visibleSibling(node, before).(*ast.Text)
	if !ok {
		return false
	}
	var c rune
	if before {
		c, _ = utf8.DecodeLastRune(text.Literal)
	} else {
		c, _ = utf8.DecodeRune(text.Literal)
	}
	return unicode.IsLetter(c) || unicode.IsDigit(c)
}

// attrValueEscaper escapes what would end a quoted attribute value.
var attrValueEscaper = strings.NewReplacer(`\`, `\\`, `"`, `\"`)

// markdownAttribute writes an attribute list the parser accepts: {#id .class key="value"}.
// skipID is a heading id already written as {#id} on the heading line.
func markdownAttribute(attr *ast.Attribute, skipID string) string {
	if attr == nil {
		return ""
	}
	var b strings.Builder
	empty := true
	write := func(s string) {
		if !empty {
			b.WriteByte(' ')
		}
		empty = false
		b.WriteString(s)
	}
	if len(attr.ID) > 0 && string(attr.ID) != skipID {
		write("#" + string(attr.ID))
	}
	for _, class := range attr.Classes {
		write("." + string(class))
	}
	if len(attr.Attrs) > 0 {
		keys := make([]string, 0, len(attr.Attrs))
		for key := range attr.Attrs {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			write(key + `="` + attrValueEscaper.Replace(string(attr.Attrs[key])) + `"`)
		}
	}
	if empty {
		return ""
	}
	b.WriteByte('}')
	return "{" + b.String()
}

func nodeAttribute(node ast.Node) *ast.Attribute {
	field := ast.AttributeField(node)
	if field == nil {
		return nil
	}
	return *field
}

// writeAttribute writes node's attribute list. A block list is its own line,
// before the block, which is where the Attributes extension reads it. An inline
// list is {#id .class} with no extra characters, which is where InlineAttributes
// reads it, immediately after a link or image.
func (r *Renderer) writeAttribute(w io.Writer, node ast.Node, block bool) {
	skipID := ""
	if heading, ok := node.(*ast.Heading); ok {
		skipID = heading.HeadingID
	}
	text := markdownAttribute(nodeAttribute(node), skipID)
	if text == "" {
		return
	}
	if r.inTableCell {
		text = strings.ReplaceAll(text, "|", `\|`)
	}
	if block {
		r.outs(w, text+"\n")
		return
	}
	r.outs(w, text)
}

// isBlockNode returns true if node is a block and not inline content.
func isBlockNode(node ast.Node) bool {
	switch node.(type) {
	case *ast.Paragraph, *ast.List, *ast.ListItem, *ast.CodeBlock, *ast.Heading, *ast.HTMLBlock,
		*ast.BlockQuote, *ast.Aside, *ast.HorizontalRule, *ast.Table, *ast.MathBlock,
		*ast.CaptionFigure, *ast.Caption, *ast.DocumentMatter, *ast.Footnotes, *ast.ReferenceDefinition:
		return true
	}
	return false
}

// isLazyAfterQuote reports whether block for child can be absorbed as a lazy
// continuation of a preceding CommonMark block quote if written on the next line.
func isLazyAfterQuote(child ast.Node, block []byte) bool {
	switch child.(type) {
	case *ast.Paragraph, *ast.ReferenceDefinition, *ast.HTMLBlock, *ast.Table:
		return true
	case *ast.Heading:
		return !bytes.HasPrefix(block, []byte("#"))
	}
	return false
}

// renderBlocks returns the output for children of node without newlines around
// them, separated by a blank line or, if tight, by a line break where possible.
func (r *Renderer) renderBlocks(node ast.Node, tight bool) []byte {
	var res []byte
	var prev ast.Node
	for _, child := range node.GetChildren() {
		block := bytes.Trim(r.render(child), "\n")
		if len(block) == 0 {
			continue
		}
		if prev != nil {
			_, prevIsPara := prev.(*ast.Paragraph)
			_, isPara := child.(*ast.Paragraph)
			_, prevIsDef := prev.(*ast.ReferenceDefinition)
			_, prevIsQuote := prev.(*ast.BlockQuote)
			// In a tight list item the paragraph after a reference
			// definition follows on the next line, where a leading (, " or '
			// would make it the title of the definition. A blank line would
			// make the list loose, so escape the character instead.
			if tight && prevIsDef && isPara {
				i := textutil.SkipWhile(block, 0, func(c byte) bool { return c == ' ' || c == '\t' })
				if i < len(block) && bytes.IndexByte([]byte(`("'`), block[i]) >= 0 {
					block = slices.Concat(block[:i:i], []byte(`\`), block[i:])
				}
			}
			switch {
			case !isBlockNode(prev) && !isBlockNode(child):
			case tight && prevIsQuote && isLazyAfterQuote(child, block) && r.isCommonMark(node):
				// End the quoted paragraph so the next line isn't a lazy
				// continuation. A blank line without > would loosen the list.
				res = append(res, "\n>\n"...)
			case tight && !(prevIsPara && isPara):
				res = append(res, '\n')
			default:
				res = append(res, "\n\n"...)
			}
		}
		res = append(res, block...)
		prev = child
	}
	return res
}

// prefixLines adds prefix to all lines of text but the first and to no empty lines.
func prefixLines(text []byte, prefix string) []byte {
	lines := bytes.Split(text, []byte("\n"))
	for i, line := range lines {
		if i > 0 && len(line) > 0 {
			lines[i] = textutil.Concat(prefix, line)
		}
	}
	return bytes.Join(lines, []byte("\n"))
}

func (r *Renderer) list(w io.Writer, node *ast.List, entering bool) ast.WalkStatus {
	if !entering {
		return ast.GoToNext
	}
	r.listDepth++
	if node.ListFlags&ast.ListTypeOrdered != 0 {
		// CommonMark keeps the start number, while the legacy parser uses 0 for 1
		start := 1
		if node.Start > 0 || node.ListFlags&ast.ListStartSet != 0 || r.isCommonMark(node) {
			start = node.Start
		}
		textutil.MapSet(&r.orderedListCounter, r.listDepth, start)
	}
	for i, item := range node.GetChildren() {
		// without a blank line a term would become a part of the previous definition
		listItem, _ := item.(*ast.ListItem)
		isTerm := listItem != nil && listItem.ListFlags&ast.ListTypeTerm != 0
		if i > 0 && (!node.Tight || isTerm) {
			r.outs(w, "\n")
		}
		r.out(w, r.render(item))
	}
	r.listDepth--
	if _, ok := node.Parent.(*ast.ListItem); !ok {
		r.outs(w, "\n")
	}
	return ast.SkipChildren
}

// bulletChar returns the bullet of an unordered list item. A list at the start
// of an item of another list is on the same line as the item's bullet, so it
// gets a different one: * * * would be a thematic break.
func bulletChar(item *ast.ListItem) byte {
	c := item.BulletChar
	if c == 0 {
		c = '*'
	}
	list, _ := item.Parent.(*ast.List)
	if list == nil {
		return c
	}
	outer, _ := list.Parent.(*ast.ListItem)
	if outer == nil || outer.ListFlags&(ast.ListTypeOrdered|ast.ListTypeDefinition|ast.ListTypeTerm) != 0 {
		return c
	}
	if ast.GetFirstChild(outer) != ast.Node(list) {
		return c
	}
	outerChar := bulletChar(outer)
	if c != outerChar {
		return c
	}
	if outerChar == '-' {
		return '*'
	}
	return '-'
}

// startsWithFence reports whether the rendered content of a list item starts
// with a fence, also after the markers of nested items, as in "*   ```go".
func startsWithFence(content []byte) bool {
	for {
		if bytes.HasPrefix(content, []byte("```")) || bytes.HasPrefix(content, []byte("~~~")) {
			return true
		}
		i := 0
		if len(content) > 0 && strings.IndexByte("-*+", content[0]) >= 0 {
			i = 1
		} else {
			i = textutil.SkipDigits(content, 0)
			if i == 0 || !textutil.ByteAt(content, i, '.') && !textutil.ByteAt(content, i, ')') {
				return false
			}
			i++
		}
		// a marker is followed by a space
		if !textutil.ByteAt(content, i, ' ') {
			return false
		}
		content = content[textutil.SkipChar(content, i, ' '):]
	}
}

// startsWithLongList returns true if the first child of the item is a list and
// the content has more than one line.
func startsWithLongList(node *ast.ListItem, content []byte) bool {
	children := node.GetChildren()
	if len(children) == 0 {
		return false
	}
	_, ok := children[0].(*ast.List)
	return ok && bytes.IndexByte(bytes.TrimRight(content, "\n"), '\n') >= 0
}

func (r *Renderer) listItem(w io.Writer, node *ast.ListItem, entering bool) ast.WalkStatus {
	if !entering {
		return ast.GoToNext
	}
	if len(node.RefLink) > 0 {
		// the content of a footnote is indented by 4, whatever the length of its id
		content := r.renderBlocks(node, false)
		r.outs(w, "[^"+string(node.RefLink)+"]: ")
		r.out(w, prefixLines(content, strings.Repeat(" ", listIndentSize)))
		r.outs(w, "\n")
		return ast.SkipChildren
	}
	list, _ := node.Parent.(*ast.List)
	var marker string
	if node.ListFlags&ast.ListTypeTerm != 0 {
		marker = ""
	} else if node.ListFlags&ast.ListTypeDefinition != 0 {
		marker = ": "
	} else if list != nil && list.ListFlags&ast.ListTypeOrdered != 0 {
		// as in HTML, the flags of the list decide
		delimiter := byte('.')
		if node.Delimiter == ')' {
			delimiter = ')'
		}
		marker = fmt.Sprintf("%d%c ", r.orderedListCounter[r.listDepth], delimiter)
		r.orderedListCounter[r.listDepth]++
	} else {
		marker = string(bulletChar(node)) + " "
	}
	// lines must be indented at least to the content after the marker. CommonMark
	// keeps any extra indent as content, while the legacy parser needs 4 spaces.
	indent := len(marker)
	if indent < listIndentSize && !r.isCommonMark(node) {
		indent = listIndentSize
	}
	content := r.renderBlocks(node, list != nil && list.Tight)
	// A fence on the first line starts after the marker, and the lines in
	// it lose only that many columns, so it must start at the indent too. So
	// must a nested item on the first line that starts with a fence, as its
	// lines are indented from there, and a nested list with more lines, as its
	// items must line up.
	if len(marker) > 0 && len(marker) < indent && (startsWithFence(content) || startsWithLongList(node, content)) {
		marker += strings.Repeat(" ", indent-len(marker))
	}
	r.outs(w, marker)
	r.out(w, prefixLines(content, strings.Repeat(" ", indent)))
	r.outs(w, "\n")
	return ast.SkipChildren
}

func (r *Renderer) para(w io.Writer, node *ast.Paragraph, entering bool) {
	if entering {
		r.lastOutput = false
		return
	}
	if r.lastOutput {
		br := "\n\n"

		// List items don't need the extra line-break.
		if _, ok := node.Parent.(*ast.ListItem); ok {
			br = "\n"
		}

		r.outs(w, br)
	}
}

func isNumber(data []byte) bool {
	if len(data) == 0 {
		return false
	}
	for _, b := range data {
		if b < '0' || b > '9' {
			return false
		}
	}
	return true
}

func needsEscaping(text []byte, previousWasNumber bool) bool {
	switch string(text) {
	case `\`,
		"`",
		"*",
		"_",
		"{", "}",
		"[", "]",
		"(", ")",
		"#",
		"+",
		"-",
		"$",
		"^":
		return true
	case "!":
		return false
	case ".":
		// Return true if number, because a period after a number must be escaped to not get parsed as an ordered list.
		return previousWasNumber
	case "<", ">":
		return true
	default:
		return false
	}
}

func cleanWithoutTrim(text []byte) []byte {
	clean := make([]byte, 0, len(text))
	var previous byte
	for _, q := range text {
		if q == '\n' || q == '\r' || q == '\t' {
			q = ' '
		}
		if q != ' ' || previous != ' ' {
			clean = append(clean, q)
			previous = q
		}
	}
	return clean
}

// isCommonMark reports whether node is in a CommonMark document, using the
// cached result from RenderHeader when available so deeply nested inline
// trees do not walk up to the document on every node.
func (r *Renderer) isCommonMark(node ast.Node) bool {
	if r.commonMarkKnown {
		return r.commonMark
	}
	return isCommonMarkDoc(node)
}

// isCommonMarkDoc returns true if node is in a document parsed as CommonMark.
func isCommonMarkDoc(node ast.Node) bool {
	for node != nil {
		if doc, ok := node.(*ast.Document); ok {
			return doc.CommonMark
		}
		parent := node.GetParent()
		// The legacy parser only puts text in an image. CommonMark nests images
		// without a limit, so walking up from each one would be quadratic.
		if _, inImage := parent.(*ast.Image); inImage {
			if _, isText := node.(*ast.Text); !isText {
				return true
			}
		}
		node = parent
	}
	return false
}

// isLegacyImageText returns true if text is the description of an image from
// the legacy parser, which decodes escapes and entities in it, but doesn't
// parse other syntax.
func isLegacyImageText(text *ast.Text, commonMark bool) bool {
	_, ok := text.Parent.(*ast.Image)
	return ok && !commonMark
}

// breakStartsLine reports whether only indentation or the checkbox of a task
// precedes the break on its line. Writing two spaces there would make a blank
// line and end the paragraph, or leave the checkbox without text.
func breakStartsLine(node ast.Node) bool {
	for prev := ast.GetPrevNode(node); prev != nil; prev = ast.GetPrevNode(prev) {
		switch n := prev.(type) {
		case *ast.Hardbreak, *ast.Softbreak, *ast.Checkbox:
			return true
		case *ast.Text:
			if len(bytes.Trim(n.Literal, " \t")) != 0 {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// isAtLineStart returns true if text starts a line of a block where a leading
// marker would start a new block.
func isAtLineStart(text *ast.Text) bool {
	prev := ast.GetPrevNode(text)
	for {
		sibling, ok := prev.(*ast.Text)
		if !ok || len(sibling.Literal) > 0 {
			break
		}
		prev = ast.GetPrevNode(sibling)
	}
	switch prev.(type) {
	case nil:
		switch text.Parent.(type) {
		case *ast.Paragraph, *ast.ListItem:
			return true
		}
		return false
	case *ast.Hardbreak, *ast.Softbreak:
		return true
	}
	return false
}

// blockMarkerIndex returns the index of the character to escape so that text at
// the start of a line doesn't start a block, or -1 if there's no such character.
func blockMarkerIndex(text []byte, commonMark bool, next byte) int {
	i := textutil.SkipChar(text, 0, ' ')
	if i == len(text) {
		return -1
	}
	first := i
	switch c := text[first]; c {
	case '#', '>':
		return first
	case '+', '-':
		// a list item or a setext heading underline or a horizontal rule
		if first+1 == len(text) || text[first+1] == ' ' || len(bytes.Trim(text[first:], string(c)+" ")) == 0 {
			return first
		}
		return -1
	case ':':
		// a definition list item; dliPrefix only matches a leading colon
		// followed by a space or tab, and CommonMark has no DefinitionLists.
		// The parser splits escaped punctuation into its own Text node, so the
		// following byte can be in the next sibling.
		if !commonMark && first == 0 {
			after := next
			if first+1 < len(text) {
				after = text[first+1]
			}
			// cleanWithoutTrim joins a newline in a legacy Text node to a
			// space, so treat \n and \r like whitespace as well.
			if after == ' ' || after == '\t' || after == '\n' || after == '\r' {
				return first
			}
		}
		return -1
	case '=':
		// a setext heading underline. The legacy parser has no escape for =.
		if commonMark && len(bytes.Trim(text[first:], "= ")) == 0 {
			return first
		}
		return -1
	}
	i = textutil.SkipDigits(text, i)
	if i > first && i < len(text) && (text[i] == '.' || text[i] == ')') && (i+1 == len(text) || text[i+1] == ' ') {
		return i
	}
	return -1
}

// nextNonEmptyNode returns the next sibling, skipping the empty text nodes that
// the legacy parser leaves around inline nodes.
func nextNonEmptyNode(node ast.Node) ast.Node {
	next := ast.GetNextNode(node)
	for {
		text, ok := next.(*ast.Text)
		if !ok || len(text.Literal) > 0 {
			return next
		}
		next = ast.GetNextNode(text)
	}
}

// startsWithEntity returns true if text, which starts with &, would be parsed
// as an entity.
func startsWithEntity(text []byte) bool {
	return startsWithEntityAcross(text, nil)
}

// startsWithEntityAcross reports whether head (which starts with '&') followed
// by tail starts with an entity, without concatenating them.
func startsWithEntityAcross(head, tail []byte) bool {
	i := textutil.SkipCharN(head, 1, '#', 1)
	n := i
	for i < len(head) && head[i] < 0x80 && isWordChar(head[i]) {
		i++
	}
	if i < len(head) {
		return i > n && head[i] == ';'
	}
	if len(tail) == 0 {
		return false
	}
	j := 0
	if i == 1 && tail[0] == '#' {
		j = 1
	}
	startJ := j
	for j < len(tail) && tail[j] < 0x80 && isWordChar(tail[j]) {
		j++
	}
	return (i > n || j > startJ) && textutil.ByteAt(tail, j, ';')
}

// isWordRune returns false for a character next to which _ can start or end
// emphasis.
func isWordRune(r rune) bool {
	if r < 0x80 {
		return isWordChar(byte(r))
	}
	return !unicode.IsPunct(r) && !unicode.IsSymbol(r) && !unicode.IsSpace(r)
}

func isWordChar(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// escapeText escapes the characters in the text of a node that would otherwise
// be parsed as Markdown syntax.
func escapeText(clean []byte, text *ast.Text, atLineStart, commonMark bool) []byte {
	marker := -1
	if atLineStart {
		var next byte
		switch sibling := nextNonEmptyNode(text).(type) {
		case *ast.Text:
			if len(sibling.Literal) > 0 {
				next = sibling.Literal[0]
			}
		case *ast.Hardbreak:
			// md writes a legacy hard break as "  \n" after the text.
			next = ' '
		}
		marker = blockMarkerIndex(clean, commonMark, next)
	}
	res := make([]byte, 0, len(clean))
	last := len(clean) - 1
	for i, c := range clean {
		needsEscape := i == marker
		switch c {
		case '\\', '`', '*', '[', ']':
			needsEscape = true
		case '_':
			// not emphasis inside of a word
			before, _ := utf8.DecodeLastRune(clean[:i])
			after, _ := utf8.DecodeRune(clean[i+1:])
			needsEscape = i == 0 || i == last || !isWordRune(before) || !isWordRune(after)
		case '<':
			needsEscape = i == last || clean[i+1] != ' '
		case '~':
			needsEscape = true
		case '$', '^':
			// Autolink text is read literally. In a link label, pairs of
			// $ or ^ would become math or superscript on the next parse.
			if link, inLink := text.Parent.(*ast.Link); inLink {
				dest := link.Destination
				if rest, ok := bytes.CutPrefix(dest, []byte("mailto:")); ok {
					dest = bytes.TrimPrefix(rest, []byte("//"))
				}
				needsEscape = bytes.Equal(text.Literal, link.Destination) || bytes.Equal(text.Literal, dest)
			}
		case '!':
			// would turn a link that follows into an image
			_, nextIsLink := nextNonEmptyNode(text).(*ast.Link)
			needsEscape = i == last && nextIsLink
		case '&':
			var tail []byte
			if next, ok := nextNonEmptyNode(text).(*ast.Text); ok {
				// the parsers split text at some characters, as in "&amp" ";",
				// so the entity can end in the next node
				tail = next.Literal
			}
			needsEscape = startsWithEntityAcross(clean[i:], tail)
		}
		if needsEscape {
			res = append(res, '\\')
		}
		res = append(res, c)
	}
	return res
}

// escapeImageText escapes what the legacy parser decodes in the description of
// an image, and the characters that decide where the description ends.
func escapeImageText(text []byte) []byte {
	return backslashEscape(text, func(i int, c byte) bool {
		return c == '\\' || c == '`' || c == '$' || c == '[' || c == ']' || c == '&' && startsWithEntity(text[i:])
	})
}

// preserveTextWhitespace reports whether cleanWithoutTrim would change text
// that HTML keeps. Image alt is an attribute, and a title block's newlines
// separate its % lines.
func preserveTextWhitespace(text *ast.Text) bool {
	if _, ok := text.Parent.(*ast.Image); ok {
		return true
	}
	heading, ok := text.Parent.(*ast.Heading)
	return ok && heading.IsTitleblock
}

func (r *Renderer) text(w io.Writer, text *ast.Text) {
	lit := text.Literal
	atLineStart := r.afterInlineFence || isAtLineStart(text)
	if r.afterInlineFence {
		// the fence has ended its line
		lit = bytes.TrimPrefix(lit, []byte("\n"))
	}
	commonMark := r.isCommonMark(text)
	imageText := isLegacyImageText(text, commonMark)
	needsEscape := !imageText && needsEscaping(lit, r.previousWasNumber)
	// An empty text node is not a number, and it is not visible text, so it
	// must not change whether the next "." follows a number.
	if len(lit) > 0 {
		r.previousWasNumber = isNumber(lit)
	}
	// A line break between inlines in a list. Dropping it glues *a* and *b*
	// into one emphasis. A space keeps them apart; prefixing a real newline
	// would indent the next line into a nested block.
	if !preserveTextWhitespace(text) && r.listDepth > 0 && len(lit) == 1 && lit[0] == '\n' {
		r.outs(w, " ")
		return
	}
	clean := lit
	if !preserveTextWhitespace(text) {
		clean = cleanWithoutTrim(lit)
	}
	if len(clean) == 0 {
		return
	}
	if needsEscape {
		clean = textutil.Concat(`\`, clean)
	} else if imageText {
		clean = escapeImageText(clean)
	} else {
		clean = escapeText(clean, text, atLineStart, commonMark)
	}
	if r.inTableCell {
		clean = bytes.ReplaceAll(clean, []byte("|"), []byte(`\|`))
	}
	r.out(w, clean)
}

func (r *Renderer) htmlSpan(w io.Writer, node *ast.HTMLSpan) {
	literal := node.Literal
	// The same as in a code span: CommonMark unescaped \| when it read the cell,
	// and a | in an attribute would end the cell at the next parse. The legacy
	// parser keeps \| in raw HTML, so it isn't escaped a second time.
	if r.inTableCell && r.isCommonMark(node) {
		literal = bytes.ReplaceAll(literal, []byte("|"), []byte(`\|`))
	}
	r.out(w, literal)
}

func (r *Renderer) htmlBlock(w io.Writer, node *ast.HTMLBlock) {
	r.outs(w, "\n")
	literal := node.Literal
	if bytes.HasPrefix(literal, []byte(" ")) {
		if _, ok := ast.GetPrevNode(node).(*ast.List); ok {
			// The indentation could make the block a part of the last list item.
			literal = bytes.TrimLeft(literal, " ")
		}
	}
	r.out(w, literal)
	r.outs(w, "\n\n")
}

// inTightItem reports whether node is a part of the text of a tight list item.
func inTightItem(node ast.Node) bool {
	para, ok := node.GetParent().(*ast.Paragraph)
	if !ok {
		return false
	}
	item, ok := para.Parent.(*ast.ListItem)
	if !ok || len(item.RefLink) > 0 {
		return false
	}
	list, ok := item.Parent.(*ast.List)
	return ok && list.Tight
}

func (r *Renderer) codeBlock(w io.Writer, node *ast.CodeBlock) {
	if !r.afterInlineFence {
		r.outs(w, "\n")
	}
	text := node.Literal
	info := bytes.TrimSpace(node.Info)
	// CommonMark keeps a leading . in the language: ~~~.go is language-.go
	if !r.isCommonMark(node) {
		info = bytes.TrimLeft(info, ". ")
	}
	// the info string of a backtick fence can't contain backticks
	fenceChar := byte('`')
	if bytes.IndexByte(info, '`') >= 0 {
		fenceChar = '~'
	}
	fenceLen := textutil.FenceLength(text, fenceChar)
	if fenceLen < 3 {
		fenceLen = 3
	}
	fence := strings.Repeat(string(fenceChar), fenceLen)
	// Both parsers decode escapes and entities in the info string. A leading
	// tilde must not become part of the opening fence, and a leading '{'
	// without text after '}' is stripped (or rejected by the legacy parser).
	escapeLeadingBrace := len(info) > 0 && info[0] == '{' &&
		(bytes.IndexByte(info, '}') < 0 || bytes.IndexByte(info, '}') == len(info)-1)
	info = backslashEscape(info, func(i int, c byte) bool {
		return c == '\\' || c == '&' && startsWithEntity(info[i:]) || i == 0 && (c == fenceChar || escapeLeadingBrace)
	})
	r.outs(w, fence+string(info)+"\n")
	r.out(w, text)
	if len(text) > 0 && text[len(text)-1] != '\n' {
		r.outs(w, "\n")
	}
	r.outs(w, fence+"\n")
	// The legacy parser keeps a fenced block in the text of a tight list item. A
	// blank line after it would make the list loose.
	r.afterInlineFence = inTightItem(node)
	if !r.afterInlineFence {
		r.outs(w, "\n")
	}
}

func (r *Renderer) code(w io.Writer, node *ast.Code) {
	literal := node.Literal
	// there's no syntax for an empty code span: `` parses as literal backticks
	if len(literal) == 0 {
		return
	}
	// A table cell ends at an unescaped |. CommonMark unescapes \| when it reads
	// a cell, so the pipe is written back escaped or the next parse would split
	// the cell. The legacy parser keeps \| in a code span, so it isn't escaped
	// a second time.
	if r.inTableCell && r.isCommonMark(node) {
		literal = bytes.ReplaceAll(literal, []byte("|"), []byte(`\|`))
	}
	fence := strings.Repeat("`", codeDelimiterLength(literal))
	// padding keeps backticks at the edges from merging with the delimiter.
	// It also protects spaces at the edges: CommonMark strips one from each end
	// if both ends are spaces, after turning line endings into spaces, unless
	// the content is all spaces.
	first, last := literal[0], literal[len(literal)-1]
	padding := ""
	if first == '`' || last == '`' ||
		((first == ' ' || first == '\n') && (last == ' ' || last == '\n') && len(bytes.Trim(literal, " \n")) > 0) {
		padding = " "
	}
	r.outs(w, fence+padding+string(literal)+padding+fence)
}

// codeDelimiterLength returns the smallest length of a delimiter for a code span
// with the given content. A code span ends at the first run of as many
// backticks, so the content must not have a run of that length. The legacy
// parser turns a multi-line code span with a delimiter of 3 backticks into a
// code block, so 3 is not used.
func codeDelimiterLength(literal []byte) int {
	if bytes.IndexByte(literal, '`') < 0 {
		return 1
	}
	used := map[int]bool{3: true}
	for i := 0; i < len(literal); i++ {
		if literal[i] == '`' {
			start := i
			i = textutil.SkipChar(literal, i, '`')
			used[i-start] = true
		}
	}
	n := 1
	for used[n] {
		n++
	}
	return n
}

// headingIDSuffix writes " {#id}" after a heading or caption, if id is set.
// CommonMark has no {#id} syntax, so an auto id would become heading text and
// the next parse would build a different id.
func (r *Renderer) headingIDSuffix(w io.Writer, node ast.Node, id string) {
	if id != "" && !r.isCommonMark(node) {
		r.outs(w, " {#"+id+"}")
	}
}

func (r *Renderer) heading(w io.Writer, node *ast.Heading, entering bool) ast.WalkStatus {
	if !entering {
		return ast.GoToNext
	}
	content := r.appendChildren(append([]byte{}, node.Literal...), node)
	if node.IsTitleblock {
		lines := bytes.Split(bytes.TrimRight(content, "\n"), []byte("\n"))
		for _, line := range lines {
			r.outs(w, "% ")
			r.out(w, line)
			r.outs(w, "\n")
		}
		r.outs(w, "\n")
		return ast.SkipChildren
	}
	// a # heading can't span lines; CommonMark has multi-line setext headings,
	// where an id is an automatic one that isn't written
	if bytes.IndexByte(content, '\n') >= 0 && node.Level <= 2 && (node.HeadingID == "" || r.isCommonMark(node)) {
		underline := "==="
		if node.Level == 2 {
			underline = "---"
		}
		// no # precedes the first line, so a block marker in it stays escaped
		first, _, _ := bytes.Cut(content, []byte("\n"))
		if i := blockMarkerIndex(first, r.isCommonMark(node), 0); i >= 0 {
			content = slices.Insert(content, i, '\\')
		}
		r.out(w, content)
		r.outs(w, "\n"+underline+"\n\n")
		return ast.SkipChildren
	}
	marker := strings.Repeat("#", node.Level) + " "
	if node.IsSpecial {
		marker = ".# "
	}
	r.outs(w, marker)
	r.out(w, escapeClosingHashes(content))
	r.headingIDSuffix(w, node, node.HeadingID)
	r.outs(w, "\n\n")
	return ast.SkipChildren
}

// escapeClosingHashes escapes each # in a run at the end of heading text, which
// would otherwise be taken as the closing sequence of the heading. The legacy
// parser strips that run back to the first escaped #, and without
// SpaceHeadings even when no space comes before it.
func escapeClosingHashes(text []byte) []byte {
	end := len(bytes.TrimRight(text, " "))
	start := textutil.BackChar(text, end, '#')
	if start == end {
		return text
	}
	res := append([]byte{}, text[:start]...)
	for i := start; i < end; i++ {
		if i > start || start == 0 || text[start-1] != '\\' {
			res = append(res, '\\')
		}
		res = append(res, '#')
	}
	return append(res, text[end:]...)
}

// prefixedBlock renders a block whose lines all start with prefix.
func (r *Renderer) prefixedBlock(w io.Writer, node ast.Node, entering bool, prefix string) ast.WalkStatus {
	if !entering {
		return ast.GoToNext
	}
	lines := bytes.Split(r.renderBlocks(node, false), []byte("\n"))
	for _, line := range lines {
		if len(line) == 0 {
			r.outs(w, strings.TrimRight(prefix, " "))
		} else {
			r.outs(w, prefix)
			r.out(w, line)
		}
		r.outs(w, "\n")
	}
	r.outs(w, "\n")
	return ast.SkipChildren
}

// tableRow writes a row. With escapeDashes, a cell that is also a cell of a
// delimiter row is escaped.
func (r *Renderer) tableRow(w io.Writer, row ast.Node, escapeDashes bool) {
	r.outs(w, "|")
	for _, child := range row.GetChildren() {
		cell, ok := child.(*ast.TableCell)
		if !ok {
			continue
		}
		wasInCell := r.inTableCell
		r.inTableCell = true
		content := bytes.ReplaceAll(r.renderBlocks(cell, true), []byte("\n"), []byte(" "))
		r.inTableCell = wasInCell
		if escapeDashes && len(bytes.Trim(content, ":-")) == 0 {
			content = bytes.Replace(content, []byte("-"), []byte(`\-`), 1)
		}
		r.outs(w, " ")
		r.out(w, content)
		r.outs(w, " |")
		// each extra | makes the cell span one more column
		if cell.ColSpan > 1 {
			r.outs(w, strings.Repeat("|", cell.ColSpan-1))
		}
	}
	r.outs(w, "\n")
}

// tableColumnAligns returns the alignment of each column of the first row. A
// colspan cell only has the alignment of its first column, so the others are
// taken from the rows below.
func tableColumnAligns(node *ast.Table) []ast.CellAlignFlags {
	var aligns []ast.CellAlignFlags
	var known []bool
	for _, section := range node.GetChildren() {
		for _, row := range section.GetChildren() {
			isFirst := aligns == nil
			col := 0
			for _, child := range row.GetChildren() {
				cell, ok := child.(*ast.TableCell)
				if !ok {
					continue
				}
				span := max(cell.ColSpan, 1)
				for i := 0; isFirst && i < span; i++ {
					aligns = append(aligns, cell.Align)
					known = append(known, i == 0)
				}
				if col < len(aligns) && !known[col] {
					aligns[col], known[col] = cell.Align, true
				}
				col += span
			}
		}
	}
	return aligns
}

func (r *Renderer) table(w io.Writer, node *ast.Table, entering bool) ast.WalkStatus {
	if !entering {
		return ast.GoToNext
	}
	aligns := tableColumnAligns(node)
	writeDelimiter := func() {
		r.outs(w, "|")
		for _, align := range aligns {
			switch align {
			case ast.TableAlignmentLeft:
				r.outs(w, " :--- |")
			case ast.TableAlignmentRight:
				r.outs(w, " ---: |")
			case ast.TableAlignmentCenter:
				r.outs(w, " :---: |")
			default:
				r.outs(w, " --- |")
			}
		}
		r.outs(w, "\n")
	}
	wroteDelimiter := false
	// the next row follows the delimiter row of a table without a header,
	// where another delimiter row would make the first one a header
	afterDelimiter := false
	for _, section := range node.GetChildren() {
		_, isHeader := section.(*ast.TableHeader)
		if !isHeader && !wroteDelimiter {
			writeDelimiter()
			wroteDelimiter = true
			afterDelimiter = true
		}
		if _, isFooter := section.(*ast.TableFooter); isFooter {
			// the parser allows no spaces in this line and needs at least one |
			r.outs(w, strings.Repeat("===|", len(aligns))+"\n")
			afterDelimiter = false
		}
		for _, row := range section.GetChildren() {
			r.tableRow(w, row, afterDelimiter)
			afterDelimiter = false
		}
		if isHeader {
			writeDelimiter()
			wroteDelimiter = true
		}
	}
	r.outs(w, "\n")
	return ast.SkipChildren
}

func (r *Renderer) captionFigure(w io.Writer, node *ast.CaptionFigure, entering bool) ast.WalkStatus {
	if !entering {
		return ast.GoToNext
	}
	children := node.GetChildren()
	var caption *ast.Caption
	if len(children) > 0 {
		if c, ok := children[len(children)-1].(*ast.Caption); ok {
			caption = c
			children = children[:len(children)-1]
		}
	}
	// a code block, a quote or a table can have a caption directly after it,
	// anything else has to be in a figure block, and so do a figure without a
	// caption and one with its own attributes, which would go to the inner block
	prefix, separator := "", "\n"
	attr := nodeAttribute(node)
	if caption != nil && len(children) == 1 && (attr == nil || attr == nodeAttribute(children[0])) {
		switch children[0].(type) {
		case *ast.CodeBlock:
			prefix = "Figure: "
		case *ast.BlockQuote:
			// a line directly after a quote is a part of the quote
			prefix, separator = "Quote: ", "\n\n"
		case *ast.Table:
			prefix = "Table: "
		}
	}
	if prefix != "" {
		r.out(w, bytes.Trim(r.render(children[0]), "\n"))
		r.outs(w, separator)
	} else {
		prefix = "Figure: "
		var body bytes.Buffer
		for _, child := range children {
			body.Write(bytes.Trim(r.render(child), "\n"))
			body.WriteString("\n\n")
		}
		// longer than the marker of a figure block inside this one
		marker := "!---"
		for bytes.Contains(body.Bytes(), []byte(marker)) {
			marker += "-"
		}
		r.outs(w, marker+"\n")
		r.out(w, body.Bytes())
		r.outs(w, marker+"\n")
	}
	if caption != nil {
		r.outs(w, prefix)
		r.out(w, bytes.TrimRight(r.renderBlocks(caption, true), " "))
		r.headingIDSuffix(w, node, node.HeadingID)
		r.outs(w, "\n")
	}
	r.outs(w, "\n")
	return ast.SkipChildren
}

func (r *Renderer) documentMatter(w io.Writer, node *ast.DocumentMatter, entering bool) {
	if !entering {
		return
	}
	if tag := matter.Tag(node.Matter); tag != "" {
		r.outs(w, tag+"\n\n")
	}
}

func (r *Renderer) citation(w io.Writer, node *ast.Citation) {
	r.outs(w, "[")
	for i, destination := range node.Destination {
		if i > 0 {
			r.outs(w, "; ")
		}
		r.outs(w, "@")
		if i < len(node.Type) {
			switch node.Type[i] {
			case ast.CitationTypeNormative:
				r.outs(w, "!")
			case ast.CitationTypeSuppressed:
				r.outs(w, "-")
			}
		}
		r.out(w, destination)
		if i < len(node.Suffix) && len(node.Suffix[i]) > 0 {
			r.outs(w, ", "+string(node.Suffix[i]))
		}
	}
	r.outs(w, "]")
}

// delimited writes literal between two copies of delim, as in $x$ or ~x~.
func (r *Renderer) delimited(w io.Writer, delim string, literal []byte) {
	r.outs(w, delim+string(literal)+delim)
}

// closeParen ends a parenthesized reference, with ", suffix" before the
// closing parenthesis when suffix is set.
func (r *Renderer) closeParen(w io.Writer, suffix []byte) {
	if len(suffix) > 0 {
		r.outs(w, ", "+string(suffix))
	}
	r.outs(w, ")")
}

func (r *Renderer) index(w io.Writer, node *ast.Index) {
	r.outs(w, "(!")
	if node.Primary {
		r.outs(w, "!")
	}
	r.out(w, node.Item)
	r.closeParen(w, node.Subitem)
}

// RenderNode renders markdown node
func (r *Renderer) RenderNode(w io.Writer, node ast.Node, entering bool) ast.WalkStatus {
	// A list item's attribute would sit in front of the marker and attach to
	// the list. Item attributes are not produced by the parser.
	// A captioned code block or quote shares its figure's attribute and writes
	// it itself, so skip writing it a second time on the figure.
	if entering && isBlockNode(node) {
		switch n := node.(type) {
		case *ast.ListItem:
		case *ast.CaptionFigure:
			if attr := nodeAttribute(n); attr != nil && attr != nodeAttribute(ast.GetFirstChild(n)) {
				r.writeAttribute(w, node, true)
			}
		default:
			r.writeAttribute(w, node, true)
		}
	}
	switch node := node.(type) {
	case *ast.Text:
		r.text(w, node)
	case *ast.Emph:
		r.outs(w, r.emphasisChar(node))
	case *ast.Strong:
		r.outs(w, strings.Repeat(r.emphasisChar(node), 2))
	case *ast.Del:
		r.outs(w, "~~")
	case *ast.Link:
		return r.link(w, node, entering)
	case *ast.Image:
		r.image(w, node, entering)
	case *ast.Code:
		r.code(w, node)
	case *ast.CodeBlock:
		r.codeBlock(w, node)
	case *ast.Document:
	case *ast.Paragraph:
		r.para(w, node, entering)
	case *ast.HTMLSpan:
		r.htmlSpan(w, node)
	case *ast.HTMLBlock:
		r.htmlBlock(w, node)
	case *ast.Heading:
		return r.heading(w, node, entering)
	case *ast.List:
		return r.list(w, node, entering)
	case *ast.ListItem:
		return r.listItem(w, node, entering)
	case *ast.Footnotes:
	case *ast.ReferenceDefinition:
		if entering {
			r.outs(w, "[")
			r.out(w, node.Label)
			r.outs(w, "]: ")
			r.outs(w, refTarget(node, r.isCommonMark(node)))
			r.outs(w, "\n")
			// both parsers would take a line such as "(note)" or "\"quote\""
			// that starts a paragraph or a definition term as the title
			switch ast.GetNextNode(node).(type) {
			case *ast.Paragraph, *ast.List:
				r.outs(w, "\n")
			}
		}
	case *ast.BlockQuote:
		return r.prefixedBlock(w, node, entering, "> ")
	case *ast.Aside:
		return r.prefixedBlock(w, node, entering, "A> ")
	case *ast.HorizontalRule:
		rule := "---"
		if item, ok := node.Parent.(*ast.ListItem); ok {
			list, _ := item.Parent.(*ast.List)
			_, afterPara := ast.GetPrevNode(node).(*ast.Paragraph)
			// - --- would be a thematic break itself, and a tight item puts
			// the rule right after a paragraph, where --- would be a setext
			// heading underline
			if item.ListFlags&(ast.ListTypeOrdered|ast.ListTypeDefinition|ast.ListTypeTerm) == 0 && bulletChar(item) == '-' ||
				afterPara && list != nil && list.Tight {
				rule = "***"
			}
		}
		r.outs(w, rule+"\n\n")
	case *ast.Hardbreak:
		// CommonMark strips trailing spaces from a line that starts a paragraph,
		// and the legacy parser from a line with nothing else on it
		if r.isCommonMark(node) || r.afterInlineFence || breakStartsLine(node) {
			r.outs(w, "\\\n")
		} else {
			r.outs(w, "  \n")
		}
	case *ast.Softbreak:
		r.outs(w, "\n")
	case *ast.NonBlockingSpace:
		r.outs(w, "&nbsp;")
	case *ast.Math:
		delim := "$"
		if node.Display {
			delim = "$$"
		}
		r.delimited(w, delim, node.Literal)
	case *ast.MathBlock:
		return onEnter(entering, func() { r.outs(w, "$$"+string(node.Literal)+"$$\n\n") })
	case *ast.Checkbox:
		if node.Checked {
			r.outs(w, "[x] ")
		} else {
			r.outs(w, "[ ] ")
		}
	case *ast.Subscript:
		r.delimited(w, "~", node.Literal)
	case *ast.Superscript:
		r.delimited(w, "^", node.Literal)
	case *ast.Table:
		return r.table(w, node, entering)
	case *ast.CaptionFigure:
		return r.captionFigure(w, node, entering)
	case *ast.DocumentMatter:
		r.documentMatter(w, node, entering)
	case *ast.CrossReference:
		if entering {
			r.outs(w, "(#"+string(node.Destination))
			r.closeParen(w, node.Suffix)
		}
		return ast.SkipChildren
	case *ast.Citation:
		r.citation(w, node)
	case *ast.Callout:
		r.outs(w, "<<"+string(node.ID)+">>")
	case *ast.Index:
		r.index(w, node)
	default:
		// a node we don't know about, like a custom node added by a parser hook
		if leaf := node.AsLeaf(); leaf != nil {
			r.out(w, leaf.Literal)
		}
	}
	return ast.GoToNext
}

// RenderHeader reserves the labels of reference definitions in the document
// when links are rendered in the footer.
func (r *Renderer) RenderHeader(_ io.Writer, node ast.Node) {
	r.emphasisChars = nil
	r.commonMark = isCommonMarkDoc(node)
	r.commonMarkKnown = true
	if r.C != nil && r.C.Flags&renderLinksInFooter != 0 {
		r.reserveDefinedLabels(node)
	}
}

// RenderFooter writes the link definitions collected for the footer.
func (r *Renderer) RenderFooter(w io.Writer, _ ast.Node) {
	if r.C == nil || r.C.Flags&renderLinksInFooter == 0 || len(r.linkcache) == 0 {
		return
	}
	links := make([]string, 0, len(r.linkcache))
	for link := range r.linkcache {
		links = append(links, link)
	}
	sort.Strings(links)
	for _, link := range links {
		r.outs(w, "\n")
		r.outs(w, link)
	}
	r.outs(w, "\n")
	// the renderer can be reused and links must not leak into the next document
	r.linkcache = nil
}
