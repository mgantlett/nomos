package polyast

import "strings"

type funcSpan struct {
	name                                           string
	startIdx, headerEnd, endIdx, bodyLine, bodyCol int
	isExprBody                                     bool
}

func maskNestedLines(lines []string, outerStart, outerEnd int, spans []funcSpan) []string {
	if outerStart > outerEnd || outerStart >= len(lines) {
		return nil
	}
	outerEnd = min(outerEnd, len(lines)-1)
	out := make([]string, outerEnd-outerStart+1)
	copy(out, lines[outerStart:outerEnd+1])
	for _, sp := range spans {
		if sp.startIdx > outerStart && sp.startIdx <= outerEnd {
			for idx, end := sp.startIdx, min(sp.endIdx, outerEnd); idx <= end; idx++ {
				out[idx-outerStart] = ""
			}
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
		if sp.startIdx > outer.startIdx && sp.startIdx <= outer.endIdx {
			for idx, end := sp.startIdx, min(sp.endIdx, outer.endIdx); idx <= end; idx++ {
				if off := idx - outer.startIdx; !covered[off] {
					covered[off], nested = true, nested+1
				}
			}
		}
	}
	return max(1, total-nested)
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

func isCommentOrBlankHeaderLine(trimmed string) bool {
	return trimmed == "" || strings.HasPrefix(trimmed, "//") ||
		strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "/*") || strings.HasPrefix(trimmed, "*")
}

func collectWrappedHeaderSpan(cleanLines []string, startIdx, maxJoin int) (string, int) {
	var b strings.Builder
	parenBalance := 0
	limit := min(startIdx+maxJoin, len(cleanLines))
	for i := startIdx; i < limit; i++ {
		if i > startIdx {
			b.WriteByte(' ')
		}
		b.WriteString(cleanLines[i])
		parenBalance += strings.Count(cleanLines[i], "(") - strings.Count(cleanLines[i], ")")
		if parenBalance < 0 {
			return cleanLines[startIdx], startIdx
		}
		if parenBalance == 0 {
			if strings.HasSuffix(strings.TrimSpace(cleanLines[i]), ";") {
				return cleanLines[startIdx], startIdx
			}
			if hasSignatureTerminatorAfterParams(b.String()) ||
				(i+1 < limit && strings.HasPrefix(strings.TrimSpace(cleanLines[i+1]), "{")) {
				return b.String(), i
			}
			if i+1 >= limit || !isLegalPostParamContinuation(cleanLines[i], cleanLines[i+1]) {
				return cleanLines[startIdx], startIdx
			}
		}
	}
	return cleanLines[startIdx], startIdx
}
