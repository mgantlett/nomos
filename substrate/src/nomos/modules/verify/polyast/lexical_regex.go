package polyast

import "strings"

// StepQuoteByte advances single-line string quote and backslash-escape state by one byte.
func StepQuoteByte(ch, quote byte) (byte, bool) {
	if ch == '\\' {
		return quote, true
	}
	if ch == quote {
		return 0, false
	}
	return quote, false
}

// SplitSlashLineComment splits rawLine into code and trailing // comment outside quotes.
func SplitSlashLineComment(rawLine string) (string, string) {
	quote, escaped := byte(0), false
	for i := 0; i < len(rawLine); i++ {
		if escaped {
			escaped = false
			continue
		}
		ch := rawLine[i]
		if quote != 0 {
			quote, escaped = StepQuoteByte(ch, quote)
			continue
		}
		if ch == '"' || ch == '\'' || ch == '`' {
			quote = ch
		} else if ch == '/' && i+1 < len(rawLine) && rawLine[i+1] == '/' {
			return rawLine[:i], rawLine[i:]
		}
	}
	return rawLine, ""
}

// StripSlashLineComment returns the code portion of rawLine prior to any unquoted // comment.
func StripSlashLineComment(rawLine string) string {
	code, cmt := SplitSlashLineComment(rawLine)
	if cmt != "" {
		return code
	}
	return rawLine
}

// ExtractBalancedParenSpan returns the balanced (...) inner substring, closing index, and validity.
func ExtractBalancedParenSpan(text string, openParen int) (string, int, bool) {
	if openParen < 0 || openParen >= len(text) || text[openParen] != '(' {
		return "", -1, false
	}
	depth, quote, escaped := 0, byte(0), false
	for i := openParen; i < len(text); i++ {
		if escaped {
			escaped = false
			continue
		}
		ch := text[i]
		if quote != 0 {
			quote, escaped = StepQuoteByte(ch, quote)
		} else if shouldStartQuote(text, i) {
			quote = ch
		} else if ch == '(' {
			depth++
		} else if ch == ')' {
			depth--
			if depth == 0 {
				return text[openParen+1 : i], i, true
			}
		}
	}
	return "", -1, false
}

// SplitTopLevelComma splits comma-separated items outside quotes and nested (), [], {}, <> delimiters.
func SplitTopLevelComma(s string) []string {
	var parts []string
	start, depth, quote, escaped := 0, 0, byte(0), false
	for i := 0; i < len(s); i++ {
		if escaped {
			escaped = false
			continue
		}
		ch := s[i]
		if quote != 0 {
			quote, escaped = StepQuoteByte(ch, quote)
		} else if shouldStartQuote(s, i) {
			quote = ch
		} else {
			prev := byte(0)
			if i > 0 {
				prev = s[i-1]
			}
			depth = stepNestedCommaDepth(depth, ch, prev)
			if ch == ',' && depth == 0 {
				parts, start = append(parts, s[start:i]), i+1
			}
		}
	}
	return append(parts, s[start:])
}

func stepNestedCommaDepth(depth int, ch, prev byte) int {
	switch ch {
	case '(', '<', '[', '{':
		return depth + 1
	case ')', ']', '}':
		return max(depth-1, 0)
	case '>':
		if depth > 0 && prev != '=' && prev != '-' {
			return depth - 1
		}
	}
	return depth
}

// ExtractHashComments returns per-line # comment suffixes outside quotes and triple-quoted docstrings.
func ExtractHashComments(text string) []string {
	lines := strings.Split(text, "\n")
	out := make([]string, len(lines))
	docDelim := ""
	for idx, line := range lines {
		out[idx], docDelim = scanHashLineComment(line, docDelim)
	}
	return out
}

func scanHashLineComment(line, docDelim string) (string, string) {
	quote, escaped := byte(0), false
	for i := 0; i < len(line); i++ {
		if docDelim != "" {
			if strings.HasPrefix(line[i:], docDelim) {
				docDelim = ""
				i += 2
			}
			continue
		}
		if escaped {
			escaped = false
			continue
		}
		ch := line[i]
		if quote != 0 {
			quote, escaped = StepQuoteByte(ch, quote)
			continue
		}
		if strings.HasPrefix(line[i:], `"""`) || strings.HasPrefix(line[i:], `'''`) {
			docDelim = line[i : i+3]
			i += 2
		} else if ch == '\'' || ch == '"' {
			quote = ch
		} else if ch == '#' {
			return line[i:], docDelim
		}
	}
	return "", docDelim
}

// ExtractSlashComments returns per-line // and /*...*/ comment text outside string literals.
func ExtractSlashComments(text string) []string {
	lines := strings.Split(text, "\n")
	out := make([]string, len(lines))
	inBlock := false
	for idx, line := range lines {
		out[idx], inBlock = scanSlashLineComment(line, inBlock)
	}
	return out
}

func scanSlashLineComment(rawLine string, inBlock bool) (string, bool) {
	var buf strings.Builder
	quote, escaped := byte(0), false
	for i := 0; i < len(rawLine); i++ {
		if inBlock {
			if strings.HasPrefix(rawLine[i:], "*/") {
				inBlock = false
				i++
			} else {
				buf.WriteByte(rawLine[i])
			}
			continue
		}
		if escaped {
			escaped = false
			continue
		}
		ch := rawLine[i]
		if quote != 0 {
			quote, escaped = StepQuoteByte(ch, quote)
		} else if ch == '"' || ch == '\'' || ch == '`' {
			quote = ch
		} else if strings.HasPrefix(rawLine[i:], "//") {
			buf.WriteString(rawLine[i:])
			break
		} else if strings.HasPrefix(rawLine[i:], "/*") {
			inBlock = true
			i++
		}
	}
	return buf.String(), inBlock
}

func skipRegexLiteralSpan(src string, i int, prevCleaned string) (int, bool) {
	if i+1 >= len(src) || src[i] != '/' || src[i+1] == '/' || src[i+1] == '*' || !canPrecedeRegexLiteral(prevCleaned) {
		return i, false
	}
	closeIdx := findRegexLiteralClose(src, i+1)
	if closeIdx < 0 {
		return i, false
	}
	end := closeIdx + 1
	for end < len(src) && isRegexFlagByte(src[end]) {
		end++
	}
	return end - 1, true
}

func findRegexLiteralClose(src string, start int) int {
	inCharClass := false
	for j := start; j < len(src); j++ {
		ch := src[j]
		if ch == '\n' || ch == '\r' {
			return -1
		}
		if ch == '\\' {
			j++
		} else if ch == '/' && !inCharClass {
			return j
		} else if ch == '[' {
			inCharClass = true
		} else if ch == ']' {
			inCharClass = false
		}
	}
	return -1
}

func canPrecedeRegexLiteral(prev string) bool {
	trimmed := strings.TrimRight(prev, " \t\r\n")
	if len(trimmed) == 0 || strings.IndexByte("(,=:[!&|?{};+-*%~^<>", trimmed[len(trimmed)-1]) >= 0 {
		return true
	}
	for _, kw := range []string{"return", "case", "typeof", "void", "delete", "throw"} {
		if strings.HasSuffix(trimmed, kw) && (len(trimmed) == len(kw) || !isIdentContByte(trimmed[len(trimmed)-len(kw)-1])) {
			return true
		}
	}
	return false
}

func isRegexFlagByte(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func shouldStartQuote(s string, i int) bool {
	return s[i] == '"' || s[i] == '`' || (s[i] == '\'' && !isLifetimeApostrophe(s, i))
}

func isLifetimeApostrophe(s string, i int) bool {
	if i+1 >= len(s) || (!isRegexFlagByte(s[i+1]) && s[i+1] != '_') {
		return false
	}
	end := i + 2
	for end < len(s) && isIdentContByte(s[end]) {
		end++
	}
	if end < len(s) && s[end] == '\'' {
		return false
	}
	if (i > 0 && (s[i-1] == '&' || s[i-1] == '<')) || (end < len(s) && s[end] == '>') {
		return true
	}
	nl := strings.IndexByte(s[end:], '\n')
	rest := s[end:]
	if nl >= 0 {
		rest = rest[:nl]
	}
	return !strings.ContainsRune(rest, '\'')
}

func isIdentContByte(b byte) bool {
	return isRegexFlagByte(b) || (b >= '0' && b <= '9') || b == '_' || b == '$'
}

func skipRustRawStringSpan(src string, i int, out *strings.Builder) (int, bool) {
	p := i
	if src[p] == 'b' && p+1 < len(src) && src[p+1] == 'r' {
		p++
	}
	if src[p] != 'r' {
		return i, false
	}
	start, closeSeq, ok := matchRustRawStringHeader(src, p)
	if !ok {
		return i, false
	}
	end := strings.Index(src[start:], closeSeq)
	if end < 0 {
		out.WriteString(strings.Repeat("\n", strings.Count(src[start:], "\n")))
		return len(src), true
	}
	out.WriteString(strings.Repeat("\n", strings.Count(src[start:start+end], "\n")))
	return start + end + len(closeSeq) - 1, true
}

func matchRustRawStringHeader(src string, p int) (int, string, bool) {
	h := 0
	for p+1+h < len(src) && src[p+1+h] == '#' {
		h++
	}
	if p+1+h >= len(src) || src[p+1+h] != '"' {
		return 0, "", false
	}
	return p + 2 + h, `"` + strings.Repeat("#", h), true
}

func skipRustCharLiteral(src string, i int) (int, bool) {
	if i+2 < len(src) && src[i+1] != '\\' && src[i+2] == '\'' {
		return i + 2, true
	}
	if i+1 >= len(src) || src[i+1] != '\\' {
		return i, false
	}
	return skipRustEscapedChar(src, i)
}

func skipRustEscapedChar(src string, i int) (int, bool) {
	if i+3 < len(src) && src[i+3] == '\'' {
		return i + 3, true
	}
	if i+4 < len(src) && src[i+2] == 'x' && src[i+4] == '\'' {
		return i + 4, true
	}
	if i+4 < len(src) && src[i+2] == 'u' && src[i+3] == '{' {
		if end := strings.IndexByte(src[i+4:], '}'); end >= 0 && i+5+end < len(src) && src[i+5+end] == '\'' {
			return i + 5 + end, true
		}
	}
	return i, false
}
