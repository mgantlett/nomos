package polyast

import (
	"path/filepath"
	"regexp"
	"strings"
)

var (
	rustFuncRegex       = regexp.MustCompile(`(?m)^\s*(?:pub(?:\([^)]+\))?\s+)?(?:async\s+)?(?:unsafe\s+)?fn\s+([a-zA-Z_][a-zA-Z0-9_]*)\s*(?:<[^>]*>)?\s*\(`)
	rattleFuncRegex     = regexp.MustCompile(`(?m)^\s*(?:pub(?:\([^)]+\))?\s+)?(?:const\s+)?(?:async\s+)?(?:unsafe\s+)?(?:extern(?:\s+"[^"]*")?\s+)?fn\s+([a-zA-Z_][a-zA-Z0-9_]*)\s*(?:<[^>]*>)?\s*\(`)
	bloodFuncRegex      = regexp.MustCompile(`(?m)^\s*(?:(?:pub(?:\([^)]+\))?|priv|pkg|internal|async|unsafe|const|inline|comptime|extern(?:\s+"[^"]*")?)\s+)*fn\s+([a-zA-Z_][a-zA-Z0-9_]*)\s*(?:<[^>]*>)?\s*\(`)
	cFuncRegex          = regexp.MustCompile(`(?m)^\s*(?:[a-zA-Z_][a-zA-Z0-9_*\s]+)\s+([a-zA-Z_][a-zA-Z0-9_]*)\s*\([^)]*\)\s*\{`)
	kotlinFuncRegex     = regexp.MustCompile(`(?m)^\s*(?:(?:public|private|protected|internal|override|suspend|inline|open)\s+)*fun\s+(?:<[^>]+>\s*)?([a-zA-Z_][a-zA-Z0-9_]*)\s*\(`)
	javaMethodRegex     = regexp.MustCompile(`(?m)^\s*(?:(?:public|private|protected|static|final|synchronized|abstract|default)\s+)+(?:<[^>]+>\s*)?[a-zA-Z_][a-zA-Z0-9_<>,\[\]\s?]*\s+([a-zA-Z_][a-zA-Z0-9_]*)\s*\([^)]*\)\s*(?:throws\s+[a-zA-Z0-9_.,\s]+)?\{`)
	csharpMethodRe      = regexp.MustCompile(`(?m)^\s*(?:(?:public|private|protected|internal|static|virtual|override|async|sealed|new)\s+)+(?:[a-zA-Z_][a-zA-Z0-9_.<>,\[\]?]*(?:\s*<[^>{}]+>)?\s+)+([a-zA-Z_][a-zA-Z0-9_]*)\s*(?:<[^>]+>)?\s*\([^)]*\)(?:\s+where\s+[^{]+)?\s*\{`)
	sharedCBranchTokens = []string{"if (", "if(", "for (", "for(", "while (", "while(", "case ", "catch (", "catch(", "&&", "||", "??", " ? "}
)

func extendBranchTokens(extra ...string) []string {
	out := make([]string, 0, len(sharedCBranchTokens)+len(extra))
	out = append(out, sharedCBranchTokens...)
	return append(out, extra...)
}

type braceScanSpec struct {
	langName    string
	funcRegex   *regexp.Regexp
	funcHint    string
	docPrefixes []string
	branchToks  []string
	shimMarkers []string
}

func scanBraceLanguage(filePath string, content []byte, spec braceScanSpec) ([]FunctionMetric, error) {
	cleaned := StripCLikeLiterals(string(content), !isRustLikeCharLang(spec.langName))
	if spec.langName == langRust || spec.langName == langRattle {
		cleaned = blankRustMacroRules(cleaned)
	}
	if err := validateCleanedBraceSyntax(spec.langName, filePath, cleaned); err != nil {
		return nil, err
	}
	origLines, cleanLines := strings.Split(string(content), "\n"), strings.Split(cleaned, "\n")
	spans := collectBraceFuncSpans(cleanLines, spec.funcRegex, spec.langName)
	metrics := make([]FunctionMetric, 0, len(spans))
	for _, sp := range spans {
		metrics = append(metrics, buildBraceFuncMetric(spec, filePath, origLines, cleanLines, spans, sp))
	}
	return metrics, nil
}

func blankRustMacroRules(cleaned string) string {
	const needle = "macro_rules!"
	if !strings.Contains(cleaned, needle) {
		return cleaned
	}
	buf := []byte(cleaned)
	for pos := 0; pos < len(buf); {
		idx := strings.Index(string(buf[pos:]), needle)
		if idx < 0 {
			break
		}
		openIdx := findRustMacroOpenDelim(buf, pos+idx+len(needle))
		if openIdx < 0 {
			break
		}
		endIdx := blankBalancedMacroSpan(buf, openIdx)
		pos = max(pos+idx+len(needle), endIdx)
	}
	return string(buf)
}

func findRustMacroOpenDelim(buf []byte, start int) int {
	for i := start; i < len(buf) && buf[i] != ';'; i++ {
		if buf[i] == '{' || buf[i] == '(' || buf[i] == '[' {
			return i
		}
	}
	return -1
}

func blankBalancedMacroSpan(buf []byte, openIdx int) int {
	openCh := buf[openIdx]
	closeCh := map[byte]byte{'{': '}', '(': ')', '[': ']'}[openCh]
	for i, depth := openIdx, 0; i < len(buf); i++ {
		ch := buf[i]
		if ch == openCh {
			depth++
		} else if ch == closeCh {
			depth--
		}
		if ch != '\n' {
			buf[i] = ' '
		}
		if depth == 0 && ch == closeCh {
			return i + 1
		}
	}
	return len(buf)
}

func buildBraceFuncMetric(spec braceScanSpec, filePath string, origLines, cleanLines []string, spans []funcSpan, sp funcSpan) FunctionMetric {
	masked := maskBodyLines(cleanLines, sp, spans)
	skipContracts := spec.langName == langBlood || spec.langName == langRattle
	origBody := extractOrigBodySliceForLang(origLines, sp.startIdx, sp.endIdx, false, skipContracts)
	header := strings.Join(cleanLines[sp.startIdx:sp.headerEnd+1], " ")
	empty := isBraceEmpty(origBody, spec.shimMarkers...)
	if empty && (isBenignEmptyDecl(spec.langName, filePath, sp.name, header) || (spec.langName == langJava && isJavaPolymorphicGuardStub(cleanLines, header, origBody))) {
		empty = false
	}
	if !empty && (spec.langName == langJava || spec.langName == langCSharp) {
		empty = isManagedConstantReturnStub(spec.langName, filePath, header, cleanLines[sp.startIdx:sp.endIdx+1], origBody)
	}
	loc := sp.endIdx - sp.startIdx + 1
	deep := computePolyglotDeepMetrics(spec.langName, sp.name, header, masked, loc)
	return deep.toFunctionMetric(filePath, sp.startIdx+1, sp.name, calculateBranchCount(masked, spec.branchToks), loc, checkPrecedingDoc(origLines, sp.startIdx, spec.docPrefixes...), empty)
}

func braceFuncHint(funcRegex *regexp.Regexp) string {
	if funcRegex == rustFuncRegex || funcRegex == rattleFuncRegex || funcRegex == bloodFuncRegex {
		return "fn"
	}
	if funcRegex == kotlinFuncRegex {
		return "fun"
	}
	return ""
}

func collectBraceFuncSpans(cleanLines []string, funcRegex *regexp.Regexp, langName string) []funcSpan {
	funcHint, skipContracts := braceFuncHint(funcRegex), langName == langBlood || langName == langRattle
	var spans []funcSpan
	skipUntilHeader := -1
	for i := 0; i < len(cleanLines); i++ {
		if i <= skipUntilHeader || strings.IndexByte(cleanLines[i], '(') < 0 {
			continue
		}
		header, headerEnd := collapseHeaderLines(cleanLines, i)
		if funcHint != "" && !strings.Contains(header, funcHint) {
			continue
		}
		m := funcRegex.FindStringSubmatch(header)
		if len(m) < 2 || tsControlKeywords[m[1]] {
			continue
		}
		if funcRegex == kotlinFuncRegex && isKotlinSingleLineExprFunc(header) {
			skipUntilHeader = headerEnd
			spans = append(spans, newFuncSpan(m[1], i, headerEnd, headerEnd, headerEnd, 0, false))
			continue
		}
		if bounds := locateBraceFuncBody(cleanLines, i, skipContracts); bounds.found {
			skipUntilHeader = max(headerEnd, bounds.bodyLine)
			spans = append(spans, newFuncSpan(m[1], i, headerEnd, bounds.endIdx, bounds.bodyLine, bounds.bodyCol, false))
		}
	}
	return spans
}

func newFuncSpan(name string, startIdx, headerEnd, endIdx, bodyLine, bodyCol int, isExprBody bool) funcSpan {
	return funcSpan{name, startIdx, headerEnd, endIdx, bodyLine, bodyCol, isExprBody}
}

func isKotlinSingleLineExprFunc(header string) bool {
	openIdx := strings.IndexByte(header, '(')
	if openIdx < 0 || strings.Contains(header, "{") {
		return false
	}
	_, closeIdx, ok := ExtractBalancedParenSpan(header, openIdx)
	return ok && closeIdx+1 < len(header) && strings.Contains(header[closeIdx+1:], "=")
}

func isBenignEmptyDecl(langName, filePath, name, header string) bool {
	if langName == "c/c++" {
		return isCppBenignEmptyDef(filePath, name, header)
	}
	if langName == langJava || langName == "kotlin" || langName == langCSharp {
		base := strings.TrimSuffix(filepath.Base(filePath), filepath.Ext(filePath))
		if name == base && !strings.Contains(header, "void ") {
			return true
		}
		trimmed := strings.TrimSpace(header)
		if strings.HasPrefix(trimmed, "abstract ") || strings.Contains(trimmed, " abstract ") {
			return true
		}
	}
	return false
}

func isCppBenignEmptyDef(filePath, name, header string) bool {
	if strings.Contains(header, ") :") || strings.Contains(header, "):") || strings.HasPrefix(name, "~") || strings.Contains(header, "~"+name) {
		return true
	}
	lower := strings.ToLower(filePath)
	return (strings.HasSuffix(lower, ".h") || strings.HasSuffix(lower, ".hpp") || strings.HasSuffix(lower, ".hxx")) && strings.Contains(header, "void ")
}

func (d deepFuncMetrics) toFunctionMetric(
	filePath string, line int, name string, complexity, loc int, documented, empty bool,
) FunctionMetric {
	return FunctionMetric{
		File:           filePath,
		Line:           line,
		Name:           name,
		Complexity:     complexity,
		Cognitive:      d.Cognitive,
		MaxNesting:     d.MaxNesting,
		NPath:          d.NPath,
		Exits:          d.Exits,
		TrivialWrapper: d.TrivialWrapper,
		LOC:            loc,
		Documented:     documented,
		EmptyBlock:     empty,
	}
}

func scanRust(filePath string, content []byte) ([]FunctionMetric, error) {
	return scanBraceLanguage(filePath, content, braceScanSpec{langRust, rustFuncRegex, "fn", []string{"///", "//", "/**"}, []string{"if ", "match ", "for ", "while ", "loop ", "?", "&&", "||"}, []string{"todo!()", "unimplemented!()"}})
}

func scanRattle(filePath string, content []byte) ([]FunctionMetric, error) {
	return scanBraceLanguage(filePath, content, braceScanSpec{langRattle, rattleFuncRegex, "fn", []string{"///", "//", "/**"}, []string{"if ", "match ", "for ", "while ", "loop ", "?", "&&", "||"}, []string{"todo!()", "unimplemented!()"}})
}

func scanBlood(filePath string, content []byte) ([]FunctionMetric, error) {
	return scanBraceLanguage(filePath, content, braceScanSpec{langBlood, bloodFuncRegex, "fn", []string{"///", "//", "/**"}, []string{"if ", "match ", "for ", "while ", "loop ", "catch ", "?", "??", "&&", "||"}, []string{"todo", "unimplemented"}})
}

func scanC(filePath string, content []byte) ([]FunctionMetric, error) {
	return scanBraceLanguage(filePath, content, braceScanSpec{"c/c++", cFuncRegex, "", []string{"/**", "/*", "//"}, []string{"if (", "if(", "for (", "for(", "while (", "while(", "case ", "switch (", "&&", "||"}, nil})
}

func scanJava(filePath string, content []byte) ([]FunctionMetric, error) {
	return scanBraceLanguage(filePath, content, braceScanSpec{langJava, javaMethodRegex, "", []string{"/**", "/*", "//"}, []string{"if (", "if(", "for (", "for(", "while (", "while(", "case ", "catch (", "catch(", "&&", "||", " ? "}, []string{"throw new UnsupportedOperationException"}})
}

func scanKotlin(filePath string, content []byte) ([]FunctionMetric, error) {
	return scanBraceLanguage(filePath, content, braceScanSpec{"kotlin", kotlinFuncRegex, "fun", []string{"/**", "/*", "//"}, []string{"if (", "if(", "when (", "when(", "for (", "for(", "while (", "while(", "catch (", "&&", "||", "?:"}, []string{"TODO(", "TODO()", "throw UnsupportedOperationException"}})
}

func scanCSharp(filePath string, content []byte) ([]FunctionMetric, error) {
	return scanBraceLanguage(filePath, content, braceScanSpec{langCSharp, csharpMethodRe, "", []string{"///", "/**", "/*", "//"}, []string{"if (", "if(", "for (", "for(", "foreach (", "foreach(", "while (", "while(", "case ", "catch (", "&&", "||", "??"}, []string{"throw new NotImplementedException"}})
}

func extractBraceBody(cleanLines []string, startLine int) ([]string, int) {
	open := linePos{line: -1}
	for j := startLine; j < len(cleanLines) && open.line < 0; j++ {
		if col := strings.IndexByte(cleanLines[j], '{'); col >= 0 {
			open = linePos{line: j, col: col}
		}
	}
	if open.line < 0 {
		return cleanLines[startLine : startLine+1], startLine
	}
	if endPos, ok := walkBalancedPair(cleanLines, open, '{', '}'); ok {
		return cleanLines[startLine : endPos.line+1], endPos.line
	}
	return cleanLines[startLine:], len(cleanLines) - 1
}

func calculateBranchCount(bodyLines []string, tokens []string) int {
	comp := 1
	joined := strings.Join(bodyLines, "\n")
	for _, tok := range tokens {
		comp += strings.Count(joined, tok)
	}
	return comp
}

func checkPrecedingDoc(lines []string, startIdx int, docPrefixes ...string) bool {
	idx := startIdx - 1
	for idx >= 0 {
		t := strings.TrimSpace(lines[idx])
		if !strings.HasPrefix(t, "@") && !strings.HasPrefix(t, "#[") && !(strings.HasPrefix(t, "[") && strings.HasSuffix(t, "]")) {
			break
		}
		idx--
	}
	if idx < 0 {
		return false
	}
	prev := strings.TrimSpace(lines[idx])
	for _, p := range docPrefixes {
		if strings.HasPrefix(prev, p) || strings.HasSuffix(prev, "*/") {
			return true
		}
	}
	return false
}

func isJavaPolymorphicGuardStub(cleanLines []string, header string, origBody []string) bool {
	if !strings.Contains(header, "default ") && !strings.Contains(strings.Join(cleanLines, "\n"), "abstract class ") && !strings.Contains(strings.Join(cleanLines, "\n"), "interface ") {
		return false
	}
	joined := strings.Join(origBody, " ")
	first, last := strings.IndexByte(joined, '{'), strings.LastIndexByte(joined, '}')
	return first >= 0 && last > first && strings.HasPrefix(strings.TrimSpace(joined[first+1:last]), "throw new UnsupportedOperationException")
}

func isBraceEmpty(bodyLines []string, shims ...string) bool {
	joined := strings.Join(bodyLines, " ")
	firstBrace, lastBrace := strings.Index(joined, "{"), strings.LastIndex(joined, "}")
	if firstBrace >= 0 && lastBrace > firstBrace {
		inner := strings.TrimSpace(joined[firstBrace+1 : lastBrace])
		if inner == "" || inner == "return;" || inner == "return" {
			return true
		}
		for _, s := range shims {
			if strings.HasPrefix(inner, s) {
				return true
			}
		}
	}
	return false
}

func scanMarkdown(_ string, content []byte) ([]int, bool) {
	var headingLevels []int
	for _, line := range strings.Split(string(content), "\n") {
		if lvl := markdownHeadingLevel(strings.TrimSpace(line)); lvl > 0 {
			headingLevels = append(headingLevels, lvl)
		}
	}
	return headingLevels, len(headingLevels) > 0
}

func markdownHeadingLevel(trimmed string) int {
	level := len(trimmed) - len(strings.TrimLeft(trimmed, "#"))
	if level >= 1 && level <= 6 && len(trimmed) > level && trimmed[level] == ' ' {
		return level
	}
	return 0
}
