// Package mddoc parses Markdown documents into typed structural blocks, HTML comments,
// inline code spans, Markdown links, and prose-only lines with exact 1-based line numbers.
// @intent polyglot_ast_gate_spec.md
package mddoc

import (
	"regexp"
	"strings"
)

// BlockKind classifies the structural Markdown block owning a line.
type BlockKind string

const (
	// BlockFrontmatter marks leading YAML frontmatter lines delimited by ---.
	BlockFrontmatter BlockKind = "frontmatter"
	// BlockHeading marks ATX heading lines starting with #.
	BlockHeading BlockKind = "heading"
	// BlockFencedCode marks lines inside ``` or ~~~ fenced code blocks.
	BlockFencedCode BlockKind = "fenced_code"
	// BlockTableDivider marks Markdown table separator rows (|---|---|).
	BlockTableDivider BlockKind = "table_divider"
	// BlockTableRow marks Markdown table data or header rows.
	BlockTableRow BlockKind = "table_row"
	// BlockBlockquote marks lines beginning with >.
	BlockBlockquote BlockKind = "blockquote"
	// BlockList marks unordered or ordered list items.
	BlockList BlockKind = "list"
	// BlockParagraph marks ordinary prose or blank lines.
	BlockParagraph BlockKind = "paragraph"
)

// CodeSpan captures one inline backtick code span extracted from a Markdown line.
type CodeSpan struct {
	Text string
}

// LinkSpan captures one inline Markdown link [label](target) outside code spans.
type LinkSpan struct {
	Label  string
	Target string
}

// CommentSpan captures one HTML comment block <!-- ... --> with its 1-based start line.
type CommentSpan struct {
	Line int
	Body string
}

// LineNode holds parsed structural metadata for a single 1-indexed Markdown line.
type LineNode struct {
	Line      int
	Kind      BlockKind
	Raw       string
	Trimmed   string
	FenceLang string
	ProseOnly string
	CodeSpans []CodeSpan
	Links     []LinkSpan
}

// Document holds parsed structural lines and extracted HTML comments for a Markdown file.
type Document struct {
	Lines        []LineNode
	HTMLComments []CommentSpan
}

var (
	htmlCommentRe         = regexp.MustCompile(`(?s)<!--(.*?)-->`)
	tableDividerRe        = regexp.MustCompile(`^\s*\|[\s:-]+\|`)
	listPrefixRe          = regexp.MustCompile(`^\s*(?:[-*+]\s+|\d+\.\s+)`)
	mdLinkRe              = regexp.MustCompile(`\[([^\]\n]+)\]\(([^)\s]+)\)`)
	targetAuthoringVerbRe = regexp.MustCompile(`(?i)\b(?:write|create|author|generate|save|output|produce|emit|scaffold|draft)\b`)
)

// IsTargetAuthoringDirective reports whether a non-quoted, non-fenced Markdown line instructs creating an output file.
func IsTargetAuthoringDirective(ln LineNode) bool {
	if ln.Kind == BlockFencedCode || ln.Kind == BlockBlockquote {
		return false
	}
	return targetAuthoringVerbRe.MatchString(ln.ProseOnly)
}

// StripManagedProtocolBlock blanks content between startMarker and endMarker while preserving newline counts.
func StripManagedProtocolBlock(text, startMarker, endMarker string) string {
	startIdx := strings.Index(text, startMarker)
	if startIdx < 0 {
		return text
	}
	endIdx := strings.Index(text[startIdx:], endMarker)
	if endIdx < 0 {
		return text
	}
	absEnd := startIdx + endIdx + len(endMarker)
	newlines := strings.Repeat("\n", strings.Count(text[startIdx:absEnd], "\n"))
	return text[:startIdx] + newlines + text[absEnd:]
}

// Parse parses raw Markdown bytes into a structural Document with exact 1-based line numbers.
func Parse(raw []byte) Document {
	return ParseSanitized(string(raw))
}

func newBlockLine(lineNo int, kind BlockKind, raw, trimmed, fenceLang string) LineNode {
	return LineNode{
		Line:      lineNo,
		Kind:      kind,
		Raw:       raw,
		Trimmed:   trimmed,
		FenceLang: fenceLang,
	}
}

type parseState struct {
	inFrontmatter bool
	inFence       bool
	fenceChar     byte
	fenceLen      int
	fenceLang     string
}

func (s *parseState) stepLine(i int, raw string) LineNode {
	lineNo := i + 1
	trimmed := strings.TrimSpace(raw)
	if i == 0 && trimmed == "---" {
		s.inFrontmatter = true
		return newBlockLine(lineNo, BlockFrontmatter, raw, trimmed, "")
	}
	if s.inFrontmatter {
		if trimmed == "---" || trimmed == "..." {
			s.inFrontmatter = false
		}
		return newBlockLine(lineNo, BlockFrontmatter, raw, trimmed, "")
	}
	if ch, n, lang, ok := matchFenceMarker(trimmed); ok {
		return s.stepFenceLine(lineNo, raw, trimmed, ch, n, lang)
	}
	if s.inFence {
		return newBlockLine(lineNo, BlockFencedCode, raw, trimmed, s.fenceLang)
	}
	proseOnly, codeSpans := extractInlineCodeSpans(raw)
	return LineNode{
		Line:      lineNo,
		Kind:      classifyProseLineKind(raw, trimmed),
		Raw:       raw,
		Trimmed:   trimmed,
		ProseOnly: proseOnly,
		CodeSpans: codeSpans,
		Links:     extractInlineLinks(proseOnly),
	}
}

// ParseSanitized parses a Markdown string into a structural Document with HTML comments extracted and blanked from line text.
func ParseSanitized(text string) Document {
	comments, blanked := extractAndBlankHTMLComments(text)
	rawLines := strings.Split(blanked, "\n")
	lines := make([]LineNode, len(rawLines))
	var st parseState
	for i, raw := range rawLines {
		lines[i] = st.stepLine(i, raw)
	}
	return Document{Lines: lines, HTMLComments: comments}
}

// IsShellFenceLang reports whether a normalized Markdown fence language denotes a shell command block.
func IsShellFenceLang(lang string) bool {
	if fields := strings.Fields(strings.ToLower(strings.TrimSpace(lang))); len(fields) > 0 {
		lang = fields[0]
	}
	switch lang {
	case "", "sh", "bash", "zsh", "shell", "console", "powershell", "ps1", "pwsh":
		return true
	default:
		return false
	}
}

func extractAndBlankHTMLComments(text string) ([]CommentSpan, string) {
	matches := htmlCommentRe.FindAllStringSubmatchIndex(text, -1)
	if len(matches) == 0 {
		return nil, text
	}
	comments := make([]CommentSpan, 0, len(matches))
	var b strings.Builder
	b.Grow(len(text))
	last := 0
	for _, loc := range matches {
		b.WriteString(text[last:loc[0]])
		comments = append(comments, CommentSpan{
			Line: 1 + strings.Count(text[:loc[0]], "\n"),
			Body: text[loc[2]:loc[3]],
		})
		b.WriteString(strings.Repeat("\n", strings.Count(text[loc[0]:loc[1]], "\n")))
		last = loc[1]
	}
	b.WriteString(text[last:])
	return comments, b.String()
}

func matchFenceMarker(trimmed string) (byte, int, string, bool) {
	if len(trimmed) < 3 {
		return 0, 0, "", false
	}
	ch := trimmed[0]
	if ch != '`' && ch != '~' {
		return 0, 0, "", false
	}
	n := 0
	for n < len(trimmed) && trimmed[n] == ch {
		n++
	}
	if n < 3 {
		return 0, 0, "", false
	}
	rest := strings.TrimSpace(trimmed[n:])
	if fields := strings.Fields(strings.ToLower(rest)); len(fields) > 0 {
		return ch, n, fields[0], true
	}
	return ch, n, "", true
}

func (s *parseState) stepFenceLine(lineNo int, raw, trimmed string, ch byte, n int, lang string) LineNode {
	if !s.inFence {
		s.inFence, s.fenceChar, s.fenceLen, s.fenceLang = true, ch, n, lang
		return newBlockLine(lineNo, BlockFencedCode, raw, trimmed, lang)
	}
	prevLang := s.fenceLang
	if ch == s.fenceChar && n >= s.fenceLen && lang == "" {
		s.inFence, s.fenceChar, s.fenceLen, s.fenceLang = false, 0, 0, ""
	}
	return newBlockLine(lineNo, BlockFencedCode, raw, trimmed, prevLang)
}

func classifyProseLineKind(raw, trimmed string) BlockKind {
	if strings.HasPrefix(trimmed, "#") {
		return BlockHeading
	}
	if tableDividerRe.MatchString(trimmed) {
		return BlockTableDivider
	}
	if strings.HasPrefix(trimmed, "|") && strings.Contains(trimmed[1:], "|") {
		return BlockTableRow
	}
	if strings.HasPrefix(trimmed, ">") {
		return BlockBlockquote
	}
	if listPrefixRe.MatchString(raw) {
		return BlockList
	}
	return BlockParagraph
}

func extractInlineCodeSpans(line string) (string, []CodeSpan) {
	var prose strings.Builder
	var spans []CodeSpan
	prose.Grow(len(line))
	for i := 0; i < len(line); {
		if line[i] != '`' {
			prose.WriteByte(line[i])
			i++
			continue
		}
		tickLen := countRunByte(line, i, '`')
		closeIdx := findMatchingTicks(line, i+tickLen, tickLen)
		if closeIdx < 0 {
			prose.WriteString(line[i : i+tickLen])
			i += tickLen
			continue
		}
		spans = append(spans, CodeSpan{Text: line[i+tickLen : closeIdx]})
		prose.WriteByte(' ')
		i = closeIdx + tickLen
	}
	return prose.String(), spans
}

func countRunByte(s string, start int, target byte) int {
	n := 0
	for start+n < len(s) && s[start+n] == target {
		n++
	}
	return n
}

func findMatchingTicks(s string, start, tickLen int) int {
	for i := start; i < len(s); {
		if s[i] != '`' {
			i++
			continue
		}
		run := countRunByte(s, i, '`')
		if run == tickLen {
			return i
		}
		i += run
	}
	return -1
}

func extractInlineLinks(proseOnly string) []LinkSpan {
	matches := mdLinkRe.FindAllStringSubmatch(proseOnly, -1)
	if len(matches) == 0 {
		return nil
	}
	links := make([]LinkSpan, 0, len(matches))
	for _, m := range matches {
		links = append(links, LinkSpan{Label: m[1], Target: m[2]})
	}
	return links
}
