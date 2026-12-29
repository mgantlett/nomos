// Package noopcb classifies intentional polymorphic override and Rust trait unit no-op callbacks so anti-shim checks flag only genuine hollow stubs.
package noopcb

import "strings"

// IsJavaPolymorphicGuardStub reports whether a Java interface/abstract default method explicitly throws UnsupportedOperationException (@intent polyglot_ast_gate_spec.md).
func IsJavaPolymorphicGuardStub(cleanLines []string, header string, origBody []string) bool {
	if !strings.Contains(header, "default ") && !strings.Contains(strings.Join(cleanLines, "\n"), "abstract class ") && !strings.Contains(strings.Join(cleanLines, "\n"), "interface ") {
		return false
	}
	joined := strings.Join(origBody, " ")
	first, last := strings.IndexByte(joined, '{'), strings.LastIndexByte(joined, '}')
	return first >= 0 && last > first && strings.HasPrefix(strings.TrimSpace(joined[first+1:last]), "throw new UnsupportedOperationException")
}

// IsPolymorphicNoOpCallback reports whether an empty brace body is an intentional void/Unit override or Rust trait unit callback (@intent polyglot_ast_gate_spec.md).
func IsPolymorphicNoOpCallback(
	lang string,
	header string,
	origLines []string,
	cleanLines []string,
	startIdx int,
	endIdx int,
	origBody []string,
) bool {
	if !isPureEmptyBraces(origBody) {
		return false
	}
	switch lang {
	case "kotlin":
		return hasWordToken(header, "override") && isUnitReturnAfterParen(header, ":", "Unit")
	case "java":
		return hasPrecedingJavaOverride(origLines, startIdx) && strings.Contains(header, " void ")
	case "csharp":
		return hasWordToken(header, "override") && strings.Contains(header, " void ")
	case "rust":
		return isUnitReturnAfterParen(header, "->", "") && hasEnclosingRustTraitImpl(cleanLines, startIdx, endIdx)
	default:
		return false
	}
}

func isPureEmptyBraces(bodyLines []string) bool {
	joined := strings.Join(bodyLines, " ")
	f, l := strings.IndexByte(joined, '{'), strings.LastIndexByte(joined, '}')
	return f >= 0 && l > f && strings.TrimSpace(joined[f+1:l]) == ""
}

func hasWordToken(s, word string) bool {
	for _, f := range strings.Fields(s) {
		if f == word {
			return true
		}
	}
	return false
}

func isUnitReturnAfterParen(header, sep, unitName string) bool {
	openIdx := strings.IndexByte(header, '(')
	if openIdx < 0 {
		return false
	}
	closeIdx := findMatchingParen(header, openIdx)
	if closeIdx < 0 {
		return false
	}
	tail := header[closeIdx+1:]
	if b := strings.IndexByte(tail, '{'); b >= 0 {
		tail = tail[:b]
	}
	if !strings.Contains(tail, sep) {
		return true
	}
	return unitName != "" && strings.TrimSpace(strings.SplitN(tail, sep, 2)[1]) == unitName
}

func findMatchingParen(s string, openIdx int) int {
	depth := 0
	for i := openIdx; i < len(s); i++ {
		if s[i] == '(' {
			depth++
		} else if s[i] == ')' {
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func hasPrecedingJavaOverride(origLines []string, startIdx int) bool {
	for idx := startIdx - 1; idx >= 0; idx-- {
		tr := strings.TrimSpace(origLines[idx])
		if tr == "" || strings.HasPrefix(tr, "@") {
			if strings.HasPrefix(tr, "@Override") {
				return true
			}
			continue
		}
		break
	}
	return false
}

func hasEnclosingRustTraitImpl(cleanLines []string, startIdx, endIdx int) bool {
	for idx := startIdx - 1; idx >= 0; idx-- {
		tr := strings.TrimSpace(cleanLines[idx])
		if strings.HasPrefix(tr, "impl ") || strings.HasPrefix(tr, "impl<") {
			if !strings.Contains(tr, " for ") {
				return false
			}
			return findClosingBraceLine(cleanLines, idx) >= endIdx
		}
	}
	return false
}

func findClosingBraceLine(cleanLines []string, startLine int) int {
	depth, found := 0, false
	for j := startLine; j < len(cleanLines); j++ {
		for _, ch := range cleanLines[j] {
			if ch == '{' {
				depth++
				found = true
			} else if ch == '}' {
				depth--
			}
		}
		if found && depth <= 0 {
			return j
		}
	}
	return -1
}

// IsEmptyFuncNoOp reports whether a parsed empty-block function at 1-based startLine/loc is an intentional polymorphic no-op callback.
func IsEmptyFuncNoOp(lang string, src []byte, startLine, fnLOC int) bool {
	if startLine <= 0 || fnLOC <= 0 || (lang != "kotlin" && lang != "java" && lang != "csharp" && lang != "rust") {
		return false
	}
	lines := strings.Split(string(src), "\n")
	startIdx := startLine - 1
	endIdx := min(len(lines)-1, startIdx+fnLOC-1)
	if startIdx >= len(lines) || endIdx < startIdx {
		return false
	}
	body := lines[startIdx : endIdx+1]
	header := strings.Join(body[:min(len(body), 8)], " ")
	if b := strings.IndexByte(header, '{'); b >= 0 {
		header = header[:b+1]
	}
	return IsPolymorphicNoOpCallback(lang, header, lines, lines, startIdx, endIdx, body)
}
