package polyast

import (
	"regexp"
	"strings"
)

var (
	pyOneShotForRe = regexp.MustCompile(`^\s*(?:async\s+)?for\b.+\bin\b.*:\s*$`)
	goRangeForRe   = regexp.MustCompile(`^\s*for\b.*\brange\b`)
	rustForInRe    = regexp.MustCompile(`^\s*for\b.+\bin\b`)
	jsForOfInRe    = regexp.MustCompile(`^\s*for\s*(?:await\s*)?\(\s*(?:const|let|var)\b.+\b(?:of|in)\b`)
	jvmForEachRe   = regexp.MustCompile(`^\s*(?:foreach\s*\(|for\s*\([^;]+:[^;]+\))`)
)

type funcSpan struct {
	name                                           string
	startIdx, headerEnd, endIdx, bodyLine, bodyCol int
	isExprBody                                     bool
}

func stepLoopScope(lang, rawLine, trimmed string, stack []int, braceDepth int) ([]int, int) {
	if lang == langPython {
		return stepPythonLoopScope(rawLine, trimmed, stack), braceDepth
	}
	if lang == langRuby {
		if trimmed == "end" && len(stack) > 0 {
			stack = stack[:len(stack)-1]
		}
		if loopHeaderRubyRe.MatchString(trimmed) {
			stack = append(stack, len(stack)+1)
		}
		return stack, braceDepth
	}
	return stepBraceLoopScope(trimmed, stack, braceDepth)
}

func stepPythonLoopScope(rawLine, trimmed string, stack []int) []int {
	indent := CountIndent(rawLine)
	for len(stack) > 0 && indent <= stack[len(stack)-1] {
		stack = stack[:len(stack)-1]
	}
	if loopHeaderPyRe.MatchString(trimmed) && !strings.HasPrefix(trimmed, "[") && !fixedLitLoopRe.MatchString(trimmed) {
		return append(stack, indent)
	}
	return stack
}

func stepBraceLoopScope(trimmed string, stack []int, braceDepth int) ([]int, int) {
	opens, closes := strings.Count(trimmed, "{"), strings.Count(trimmed, "}")
	if loopHeaderBraceRe.MatchString(trimmed) && opens > 0 && !fixedLitLoopRe.MatchString(trimmed) && !daemonOrRetryLoopRe.MatchString(trimmed) {
		stack = append(stack, braceDepth+1)
	}
	braceDepth = max(0, braceDepth+opens-closes)
	for len(stack) > 0 && braceDepth < stack[len(stack)-1] {
		stack = stack[:len(stack)-1]
	}
	return stack, braceDepth
}

func isOneShotIterableLoopHeader(lang, trimmed string) bool {
	if len(trimmed) < 6 || (!strings.HasPrefix(trimmed, "for") && !strings.HasPrefix(trimmed, "async ")) ||
		(strings.IndexByte(trimmed, '{') >= 0 && strings.TrimSpace(trimmed[strings.IndexByte(trimmed, '{')+1:]) != "") {
		return false
	}
	if lang == langPython {
		return pyOneShotForRe.MatchString(trimmed)
	}
	switch lang {
	case "go":
		return goRangeForRe.MatchString(trimmed)
	case langRust, "kotlin":
		return rustForInRe.MatchString(trimmed)
	case langTypeScript, langJavaScript, "svelte":
		return jsForOfInRe.MatchString(trimmed)
	case langJava, langCSharp, "c", "cpp", langPHP:
		return jvmForEachRe.MatchString(trimmed)
	}
	return false
}

func maskNestedLines(lines []string, outerStart, outerEnd int, spans []funcSpan) []string {
	if outerStart > outerEnd || outerStart >= len(lines) {
		return nil
	}
	outerEnd = min(outerEnd, len(lines)-1)
	out := make([]string, outerEnd-outerStart+1)
	copy(out, lines[outerStart:outerEnd+1])
	for _, sp := range spans {
		for idx := max(sp.startIdx, outerStart+1); sp.startIdx > outerStart && idx <= min(sp.endIdx, outerEnd); idx++ {
			out[idx-outerStart] = ""
		}
	}
	return out
}

func effectiveFuncLOC(outer funcSpan, spans []funcSpan) int {
	total := outer.endIdx - outer.startIdx + 1
	if total <= 1 {
		return total
	}
	covered, nested := make([]bool, total), 0
	for _, sp := range spans {
		for idx := max(sp.startIdx, outer.startIdx+1); sp.startIdx > outer.startIdx && idx <= min(sp.endIdx, outer.endIdx); idx++ {
			if off := idx - outer.startIdx; !covered[off] {
				covered[off], nested = true, nested+1
			}
		}
	}
	return max(1, total-nested)
}

func isCommentOrBlankHeaderLine(t string) bool {
	return t == "" || strings.HasPrefix(t, "//") || strings.HasPrefix(t, "#") || strings.HasPrefix(t, "/*") || strings.HasPrefix(t, "*")
}

func collapseHeaderLines(cleanLines []string, startIdx int) (string, int) {
	if startIdx < 0 || startIdx >= len(cleanLines) {
		return "", startIdx
	}
	first := cleanLines[startIdx]
	if isCommentOrBlankHeaderLine(strings.TrimSpace(first)) || !strings.Contains(first, "(") {
		return first, startIdx
	}
	return collectWrappedHeaderSpan(cleanLines, startIdx, 12)
}

func collectWrappedHeaderSpan(cleanLines []string, startIdx, maxJoin int) (string, int) {
	var b strings.Builder
	parenBalance, limit := 0, min(startIdx+maxJoin, len(cleanLines))
	for i := startIdx; i < limit; i++ {
		if i > startIdx {
			b.WriteByte(' ')
		}
		b.WriteString(cleanLines[i])
		parenBalance += strings.Count(cleanLines[i], "(") - strings.Count(cleanLines[i], ")")
		if parenBalance < 0 {
			return cleanLines[startIdx], startIdx
		}
		if parenBalance != 0 {
			continue
		}
		if strings.HasSuffix(strings.TrimSpace(cleanLines[i]), ";") {
			return cleanLines[startIdx], startIdx
		}
		if hasSignatureTerminatorAfterParams(b.String()) || (i+1 < limit && strings.HasPrefix(strings.TrimSpace(cleanLines[i+1]), "{")) {
			return b.String(), i
		}
		if i+1 >= limit || !isLegalPostParamContinuation(cleanLines[i], cleanLines[i+1]) {
			return cleanLines[startIdx], startIdx
		}
	}
	return cleanLines[startIdx], startIdx
}
