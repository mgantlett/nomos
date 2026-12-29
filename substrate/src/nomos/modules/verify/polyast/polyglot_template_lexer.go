package polyast

import "strings"

// advanceUntilTemplateClose finds the closing backtick of a JS/TS template literal,
// skipping nested ${ ... } interpolation expressions and nested backticks.
func advanceUntilTemplateClose(src string, i int) int {
	for j := i + 1; j < len(src); j++ {
		if src[j] == '\\' {
			j++
			continue
		}
		if src[j] == '`' {
			return j
		}
		if j+1 < len(src) && src[j] == '$' && src[j+1] == '{' {
			if j = skipTemplateInterpolation(src, j+2); j >= len(src) {
				return len(src)
			}
		}
	}
	return len(src)
}

func skipTemplateInterpolation(src string, start int) int {
	depth := 1
	for j := start; j < len(src); j++ {
		if next, ok := skipNonCodeToken(src, j); ok {
			j = next
			continue
		}
		if src[j] == '{' {
			depth++
		} else if src[j] == '}' {
			depth--
			if depth == 0 {
				return j
			}
		}
	}
	return len(src)
}

func skipNonCodeToken(src string, j int) (int, bool) {
	switch src[j] {
	case '"', '\'':
		return advanceUntilQuoteClose(src, j, src[j]), true
	case '`':
		return advanceUntilTemplateClose(src, j), true
	case '/':
		var discard strings.Builder
		return skipCLikeComment(src, j, &discard)
	}
	return j, false
}

var (
	postParamPrevSuffixes = []string{":", "->", "=>", ","}
	postParamNextPrefixes = []string{"{", "=>", ":", "->", "where ", "throws "}
)

func isLegalPostParamContinuation(prevLine, nextLine string) bool {
	nextTrim := strings.TrimSpace(nextLine)
	if nextTrim == "" || isCommentOrBlankHeaderLine(nextTrim) || strings.HasPrefix(nextTrim, "}") {
		return false
	}
	return matchesAnyAffix(strings.TrimSpace(prevLine), postParamPrevSuffixes, false) ||
		matchesAnyAffix(nextTrim, postParamNextPrefixes, true)
}

func hasSignatureTerminatorAfterParams(header string) bool {
	openIdx := strings.IndexByte(header, '(')
	if openIdx < 0 {
		return strings.Contains(header, "{") || strings.Contains(header, "=>")
	}
	_, closeIdx, ok := ExtractBalancedParenSpan(header, openIdx)
	if !ok {
		return false
	}
	tail := header[closeIdx+1:]
	return strings.Contains(tail, "{") || strings.Contains(tail, "=>") || strings.Contains(tail, ":")
}

// extractOrigBodySlice extracts original source strictly inside the function's own { ... } body,
// skipping parameter defaults like options = {} and return-type object literals.
func extractOrigBodySlice(origLines []string, startIdx, endIdx int, isTS bool) []string {
	return extractOrigBodySliceForLang(origLines, startIdx, endIdx, isTS, false)
}

func extractOrigBodySliceForLang(
	origLines []string,
	startIdx, endIdx int,
	isTS, skipContracts bool,
) []string {
	if startIdx < 0 || endIdx < startIdx || endIdx >= len(origLines) {
		return nil
	}
	cLines := strings.Split(StripCLikeLiterals(strings.Join(origLines[startIdx:endIdx+1], "\n"), isTS), "\n")
	var pos linePos
	var found bool
	if isTS {
		var isExpr bool
		pos, isExpr, found = findTSBodyStart(cLines, 0)
		found = found && !isExpr
	} else {
		pos, found = findBraceBodyStart(cLines, 0, skipContracts)
	}
	if !found || pos.line >= endIdx-startIdx+1 {
		return origLines[startIdx : endIdx+1]
	}
	slice := make([]string, endIdx-(startIdx+pos.line)+1)
	copy(slice, origLines[startIdx+pos.line:endIdx+1])
	if idx := findNthOrigBrace(slice[0], strings.Count(cLines[pos.line][:pos.col], "{")); idx >= 0 {
		slice[0] = slice[0][idx:]
	}
	return slice
}

func findNthOrigBrace(origLine string, ordinal int) int {
	seen := 0
	for i := 0; i < len(origLine); i++ {
		if next, ok := skipNonCodeToken(origLine, i); ok {
			i = next
			continue
		}
		if origLine[i] == '{' {
			if seen == ordinal {
				return i
			}
			seen++
		}
	}
	return -1
}

func maskBodyLines(cleanLines []string, sp funcSpan, spans []funcSpan) []string {
	start := sp.startIdx
	if sp.bodyLine >= sp.startIdx && sp.bodyLine <= sp.endIdx {
		start = sp.bodyLine
	}
	masked := maskNestedLines(cleanLines, start, sp.endIdx, spans)
	if len(masked) > 0 && sp.bodyLine == start && sp.bodyCol > 0 && sp.bodyCol <= len(masked[0]) {
		masked[0] = masked[0][sp.bodyCol:]
	}
	return masked
}

func matchesAnyAffix(s string, list []string, isPrefix bool) bool {
	for _, tok := range list {
		if (isPrefix && strings.HasPrefix(s, tok)) || (!isPrefix && strings.HasSuffix(s, tok)) {
			return true
		}
	}
	return false
}

func isHorizontalSpace(ch byte) bool { return ch == ' ' || ch == '\t' || ch == '\r' }

func isArrowAt(line string, c int) bool { return c+1 < len(line) && line[c] == '=' && line[c+1] == '>' }

func isSimpleAssignAt(line string, c int) bool {
	if line[c] != '=' {
		return false
	}
	if c+1 < len(line) && (line[c+1] == '=' || line[c+1] == '>') {
		return false
	}
	return c == 0 || !strings.ContainsRune("=!<>", rune(line[c-1]))
}
