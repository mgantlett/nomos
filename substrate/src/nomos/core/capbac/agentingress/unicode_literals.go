// Package agentingress provides offset-preserving literal, regex, and comment blanking
// so ASC-UNI-01 ignores zero-width/BOM runes inside application literals while failing closed on live code tokens.
// @intent nomos_hermetic_worktree_spec.md #AgentIngressFinding
package agentingress

import (
	"unicode/utf8"

	"github.com/mgantlett/nomos/substrate/src/nomos/core/workspace"
)

type literalScanState struct {
	lang         string
	src          []byte
	out          []byte
	i            int
	prevNonSpace byte
	prevWord     string
	tmplBraces   []int
}

func blankApplicationLiteralsAndComments(norm string, data []byte) []byte {
	st := literalScanState{
		lang: workspace.LanguageByExt(norm),
		src:  data,
		out:  append([]byte(nil), data...),
	}
	for st.i < len(st.src) {
		if !st.tryBlankComment() && !st.tryBlankStringOrRegex() {
			st.stepCodeByte()
		}
	}
	return st.out
}

func (st *literalScanState) isJS() bool {
	return st.lang == "javascript" || st.lang == "typescript"
}

func (st *literalScanState) blankAndMark(end int, marker byte) {
	for k := st.i; k < end && k < len(st.out); k++ {
		if st.out[k] != '\n' {
			st.out[k] = ' '
		}
	}
	st.i, st.prevNonSpace, st.prevWord = end, marker, ""
}

func (st *literalScanState) tryBlankComment() bool {
	c := st.src[st.i]
	if c == '#' && (st.lang == "python" || st.lang == "ruby" || st.lang == "php") {
		end := scanToNewline(st.src, st.i)
		st.blankAndMark(end, st.prevNonSpace)
		return true
	}
	if c != '/' || st.i+1 >= len(st.src) || st.lang == "python" || st.lang == "ruby" {
		return false
	}
	if st.src[st.i+1] == '/' {
		end := scanToNewline(st.src, st.i)
		st.blankAndMark(end, st.prevNonSpace)
		return true
	}
	if st.src[st.i+1] == '*' {
		end := scanBlockCommentEnd(st.src, st.i+2)
		st.blankAndMark(end, st.prevNonSpace)
		return true
	}
	return false
}

func (st *literalScanState) tryBlankStringOrRegex() bool {
	if st.tryBlankSpecialString() {
		return true
	}
	switch st.src[st.i] {
	case '"':
		end := findQuotedEnd(st.src, st.i, '"', st.lang != "php" && st.lang != "ruby")
		st.blankAndMark(end, '"')
		return true
	case '\'':
		return st.blankSingleQuoted()
	case '`':
		if st.lang == "go" {
			st.blankAndMark(findGoRawStringEnd(st.src, st.i), '`')
			return true
		}
		if st.isJS() {
			st.consumeJSTemplateSegment()
			return true
		}
	case '/':
		return st.isJS() && st.tryBlankJSRegex()
	}
	return false
}

func (st *literalScanState) tryBlankSpecialString() bool {
	if st.lang == "python" {
		if end := findPyTripleQuoteEnd(st.src, st.i); end > st.i {
			st.blankAndMark(end, '"')
			return true
		}
	}
	if st.lang == "rust" && !isASCIIWordByte(st.prevNonSpace) {
		if end := findRustRawStringEnd(st.src, st.i); end > st.i {
			st.blankAndMark(end, '"')
			return true
		}
	}
	return false
}

func (st *literalScanState) blankSingleQuoted() bool {
	if st.lang == "rust" {
		if end := findRustCharLiteralEnd(st.src, st.i); end > st.i {
			st.blankAndMark(end, '\'')
			return true
		}
		return false
	}
	end := findQuotedEndOnLine(st.src, st.i, '\'')
	if end <= st.i {
		return false
	}
	st.blankAndMark(end, '\'')
	return true
}

func (st *literalScanState) consumeJSTemplateSegment() {
	end, enterExpr := scanJSTemplateSegment(st.src, st.i+1)
	if enterExpr {
		st.blankAndMark(end, '{')
		st.tmplBraces = append(st.tmplBraces, 0)
		return
	}
	st.blankAndMark(end, '`')
}

func (st *literalScanState) tryBlankJSRegex() bool {
	if st.i+1 >= len(st.src) || st.src[st.i+1] == '>' || st.prevNonSpace == '<' {
		return false
	}
	if !canStartJSRegex(st.prevNonSpace, st.prevWord) {
		return false
	}
	if end := findJSRegexEndOnLine(st.src, st.i); end > st.i {
		st.blankAndMark(end, '/')
		return true
	}
	return false
}

func (st *literalScanState) stepCodeByte() {
	b := st.src[st.i]
	if st.handleTemplateBrace(b) {
		return
	}
	if isASCIIWordByte(b) {
		start := st.i
		for st.i < len(st.src) && isASCIIWordByte(st.src[st.i]) {
			st.i++
		}
		st.prevWord, st.prevNonSpace = string(st.src[start:st.i]), st.src[st.i-1]
		return
	}
	st.i++
	if b != ' ' && b != '\t' && b != '\r' && b != '\n' {
		st.prevNonSpace, st.prevWord = b, ""
	}
}

func (st *literalScanState) handleTemplateBrace(b byte) bool {
	if len(st.tmplBraces) == 0 {
		return false
	}
	top := len(st.tmplBraces) - 1
	if b == '{' {
		st.tmplBraces[top]++
		return false
	}
	if b != '}' {
		return false
	}
	if st.tmplBraces[top] == 0 {
		st.tmplBraces = st.tmplBraces[:top]
		st.consumeJSTemplateSegment()
		return true
	}
	st.tmplBraces[top]--
	return false
}

func isASCIIWordByte(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_' || b == '$'
}

func scanToNewline(src []byte, start int) int {
	for i := start; i < len(src); i++ {
		if src[i] == '\n' {
			return i
		}
	}
	return len(src)
}

func scanBlockCommentEnd(src []byte, start int) int {
	for i := start; i+1 < len(src); i++ {
		if src[i] == '*' && src[i+1] == '/' {
			return i + 2
		}
	}
	return len(src)
}

func findQuotedEnd(src []byte, start int, quote byte, stopAtNL bool) int {
	for i := start + 1; i < len(src); i++ {
		if src[i] == '\\' && i+1 < len(src) {
			i++
			continue
		}
		if stopAtNL && src[i] == '\n' {
			return i
		}
		if src[i] == quote {
			return i + 1
		}
	}
	return len(src)
}

func findQuotedEndOnLine(src []byte, start int, quote byte) int {
	for i := start + 1; i < len(src); i++ {
		c := src[i]
		if c == '\n' || c == '\r' {
			return -1
		}
		if c == '\\' && i+1 < len(src) {
			i++
			continue
		}
		if c == quote {
			return i + 1
		}
	}
	return -1
}

// findRustCharLiteralEnd matches only valid Rust char literals ('x' or '\escape') so lifetimes ('a) never blank code.
func findRustCharLiteralEnd(src []byte, start int) int {
	pos := start + 1
	if pos >= len(src) || src[pos] == '\n' || src[pos] == '\r' || src[pos] == '\'' {
		return -1
	}
	if src[pos] == '\\' {
		return findRustEscapedCharEnd(src, pos+1, start+12)
	}
	_, sz := utf8.DecodeRune(src[pos:])
	if pos+sz < len(src) && src[pos+sz] == '\'' {
		return pos + sz + 1
	}
	return -1
}

func findRustEscapedCharEnd(src []byte, pos, limit int) int {
	for pos < len(src) && pos < limit {
		c := src[pos]
		if c == '\'' {
			return pos + 1
		}
		if c == '\n' || c == '\r' || c == ' ' {
			return -1
		}
		pos++
	}
	return -1
}

func findGoRawStringEnd(src []byte, start int) int {
	for i := start + 1; i < len(src); i++ {
		if src[i] == '`' {
			return i + 1
		}
	}
	return len(src)
}

func scanJSTemplateSegment(src []byte, start int) (int, bool) {
	for i := start; i < len(src); i++ {
		c := src[i]
		if c == '\\' && i+1 < len(src) {
			i++
			continue
		}
		if c == '`' {
			return i + 1, false
		}
		if c == '$' && i+1 < len(src) && src[i+1] == '{' {
			return i + 2, true
		}
	}
	return len(src), false
}

func findPyTripleQuoteEnd(src []byte, start int) int {
	if start+3 > len(src) {
		return -1
	}
	q := src[start]
	if (q != '"' && q != '\'') || !hasTripleQuoteAt(src, start, q) {
		return -1
	}
	for i := start + 3; i+2 < len(src); i++ {
		if src[i] == '\\' && i+1 < len(src) {
			i++
			continue
		}
		if hasTripleQuoteAt(src, i, q) {
			return i + 3
		}
	}
	return len(src)
}

func hasTripleQuoteAt(src []byte, pos int, q byte) bool {
	return pos+3 <= len(src) && src[pos] == q && src[pos+1] == q && src[pos+2] == q
}

func findRustRawStringEnd(src []byte, start int) int {
	pos := start
	if pos < len(src) && src[pos] == 'b' {
		pos++
	}
	if pos >= len(src) || src[pos] != 'r' {
		return -1
	}
	pos++
	hashes := 0
	for pos < len(src) && src[pos] == '#' {
		hashes, pos = hashes+1, pos+1
	}
	if pos >= len(src) || src[pos] != '"' {
		return -1
	}
	return scanRustRawClose(src, pos+1, hashes)
}

func scanRustRawClose(src []byte, start, hashes int) int {
	for i := start; i < len(src); i++ {
		if src[i] != '"' || i+hashes >= len(src) {
			continue
		}
		matched := true
		for h := 1; h <= hashes && matched; h++ {
			matched = src[i+h] == '#'
		}
		if matched {
			return i + hashes + 1
		}
	}
	return len(src)
}

func canStartJSRegex(prev byte, prevWord string) bool {
	if prev == 0 {
		return true
	}
	switch prev {
	case '(', ',', '=', ':', '[', '!', '&', '|', '?', '{', '}', ';', '~', '^', '+', '-', '*', '%':
		return true
	}
	switch prevWord {
	case "return", "throw", "case", "yield", "await", "typeof", "void", "delete", "else", "do", "in", "of", "instanceof", "new":
		return true
	default:
		return false
	}
}

func findJSRegexEndOnLine(src []byte, start int) int {
	inClass := false
	for i := start + 1; i < len(src); i++ {
		c := src[i]
		if c == '\n' || c == '\r' {
			return -1
		}
		if c == '\\' && i+1 < len(src) {
			i++
			continue
		}
		if c == '[' {
			inClass = true
		} else if c == ']' {
			inClass = false
		} else if c == '/' && !inClass {
			return i + 1
		}
	}
	return -1
}
