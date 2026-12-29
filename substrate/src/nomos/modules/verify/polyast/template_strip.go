// @intent polyglot_ast_gate_spec.md #PolyglotASTEngine
package polyast

import (
	"bytes"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	embeddedTmplMapping = map[string][2]string{
		".ts.tmpl":  {langTypeScript, ".ts"},
		".tsx.tmpl": {langTypeScript, ".tsx"},
		".js.tmpl":  {langTypeScript, ".js"},
		".jsx.tmpl": {langTypeScript, ".jsx"},
		".mjs.tmpl": {langTypeScript, ".mjs"},
		".cjs.tmpl": {langTypeScript, ".cjs"},
		".py.tmpl":  {langPython, ".py"},
		".sh.tmpl":  {"shell", ".sh"},
	}
	goTemplateTagRe = regexp.MustCompile(`\{\{-?[\s\S]*?-?\}\}`)
)

// ResolveEmbeddedTemplateLanguage resolves target language and virtual extension for supported scaffold templates (@intent polyglot_ast_gate_spec.md #PolyglotASTEngine).
func ResolveEmbeddedTemplateLanguage(filePath string) (string, string, bool) {
	lower := strings.ToLower(strings.TrimSpace(filePath))
	for suffix, spec := range embeddedTmplMapping {
		if strings.HasSuffix(lower, suffix) {
			return spec[0], spec[1], true
		}
	}
	return "", "", false
}

// ResolveTargetExt returns the underlying target source extension for embedded templates or the lowercase file extension otherwise.
func ResolveTargetExt(filePath string) string {
	if _, virtualExt, ok := ResolveEmbeddedTemplateLanguage(filePath); ok {
		return virtualExt
	}
	return strings.ToLower(filepath.Ext(filePath))
}

// StripGoTemplatePlaceholders replaces Go template actions while preserving exact newline counts for target-language AST and LOC gates (@intent polyglot_ast_gate_spec.md #PolyglotASTEngine).
func StripGoTemplatePlaceholders(content []byte, virtualExt string) []byte {
	if len(content) == 0 || !bytes.Contains(content, []byte("{{")) {
		return content
	}
	return goTemplateTagRe.ReplaceAllFunc(content, func(match []byte) []byte {
		if nlCount := bytes.Count(match, []byte{'\n'}); nlCount > 0 {
			return bytes.Repeat([]byte{'\n'}, nlCount)
		}
		return []byte("0")
	})
}

var (
	tsTypedStringVarRe     = regexp.MustCompile(`\b([A-Za-z_$][A-Za-z0-9_$]*)\??\s*:\s*(?:string|&?(?:mut\s+)?(?:String|str)|Buffer|Uint8Array|bytes)(?:\s*(?:[;,)=\n]|$))`)
	goTypedStringVarRe     = regexp.MustCompile(`\b([A-Za-z_][A-Za-z0-9_]*)\s+(?:string|\[\]byte|net\.IP|netip\.Addr)(?:\s*(?:[;,)=\n]|$))`)
	goParsedIPVarRe        = regexp.MustCompile(`\b([A-Za-z_][A-Za-z0-9_]*)\s*:?=\s*(?:net\.ParseIP|netip\.ParseAddr|parseOperatorProbeIP)\s*\(`)
	cStyleStringVarRe      = regexp.MustCompile(`\b(?:string|String|std::string)\s+([A-Za-z_][A-Za-z0-9_]*)\b`)
	jsStringInitVarRe      = regexp.MustCompile(`\b(?:const|let|var)\s+([A-Za-z_$][A-Za-z0-9_$]*)\s*=\s*(?:String\s*\(|Buffer\.from\s*\(|['"\x60]|[^;\n]*\.(?:toLowerCase|toUpperCase|trim|trimStart|trimEnd|toString|replace|replaceAll|slice|substring|substr|subarray|join|normalize)\s*\()`)
	jsSplitLoopVarRe       = regexp.MustCompile(`\bfor\s*\(\s*(?:const|let|var)\s+([A-Za-z_$][A-Za-z0-9_$]*)\s+of\s+[^)\n]*\.split\s*\(`)
	setCollectionVarRe     = regexp.MustCompile(`\b(?:let\s+(?:mut\s+)?|const\s+|var\s+)([A-Za-z_$][A-Za-z0-9_$]*)\s*(?::\s*(?:[A-Za-z0-9_]*::)*(?:Hash|BTree|Index|FxHash|AHash)?Set\b|=\s*(?:new\s+Set|(?:[A-Za-z0-9_]*::)*(?:Hash|BTree|Index|FxHash|AHash)?Set::(?:new|from|from_iter|with_capacity|default)|set)\s*\()`)
	stringIterFindRe       = regexp.MustCompile(`\.(?:match_indices|rmatch_indices|matches|rmatches|chars|char_indices|bytes|lines|split|rsplit|split_whitespace|split_ascii_whitespace)\s*\([^)]*\)\s*\.\s*find\s*\(`)
	bareFetchLoopRe        = regexp.MustCompile(`(?:^|[^.\w:>])fetch\s*\(`)
	inlineArrayLitLookupRe = regexp.MustCompile(`((?:^|[^A-Za-z0-9_$)\]]))\[[^\[\]]*\]\s*\.\s*(?:contains|includes|indexOf)\s*\([^)]*\)`)
	rustIterChainRe        = regexp.MustCompile(`(?:\.(?:iter|iter_mut|into_iter|chars|char_indices|bytes|lines|split\w*|rsplit\w*|matches|rmatches|match_indices|rmatch_indices|drain|windows|chunks\w*|rchunks\w*|keys|values|values_mut|chain|zip|enumerate|peekable|take\w*|skip\w*|rev|cycle|cloned|copied|fuse|flatten|flat_map|filter_map)\s*\(|\.\.=?)`)
	linearCallWithRecvRe   = regexp.MustCompile(`([A-Za-z0-9_$]+|\))\s*\.\s*(includes|indexOf|contains|Contains)\s*\(\s*([^,)]*)`)
	nonStringLinearCallRe  = regexp.MustCompile(`\.find\s*\(|\bin_array\s*\(|\bslices\.(?:Contains|Index)\s*\(|\.include\?\s*\(`)
	chainedStringRecvRe    = regexp.MustCompile(`(?:\.(?:toLowerCase|toUpperCase|trim|trimStart|trimEnd|toString|replace|replaceAll|slice|substring|substr|subarray|join|normalize)\s*\([^)]*\)|String\s*\([^)]*\))\s*\.\s*(?:includes|indexOf|contains|Contains)\s*\(`)
	goStmtLaunchRe         = regexp.MustCompile(`^\s*go\s+(?:func\b|[A-Za-z_])`)
	promiseFanoutRe        = regexp.MustCompile(`\bPromise\.(?:all|allSettled|any|race)\s*\(`)
)

func extractStringLikeVars(bodyLines []string) map[string]bool {
	vars := make(map[string]bool)
	for _, raw := range bodyLines {
		for _, re := range []*regexp.Regexp{tsTypedStringVarRe, goTypedStringVarRe, goParsedIPVarRe, cStyleStringVarRe, jsStringInitVarRe, jsSplitLoopVarRe, setCollectionVarRe} {
			for _, m := range re.FindAllStringSubmatch(raw, -1) {
				if len(m) > 1 && m[1] != "" {
					vars[m[1]] = true
				}
			}
		}
	}
	return vars
}

func isStringOrBufferLinearLine(trimmed string, stringVars map[string]bool) bool {
	if strings.Contains(trimmed, "].") && inlineArrayLitLookupRe.MatchString(trimmed) {
		trimmed = inlineArrayLitLookupRe.ReplaceAllString(trimmed, "$1")
		if !linearLookupRe.MatchString(trimmed) && !nonStringLinearCallRe.MatchString(trimmed) {
			return true
		}
	}
	if nonStringLinearCallRe.MatchString(trimmed) {
		return false
	}
	matches := linearCallWithRecvRe.FindAllStringSubmatch(trimmed, -1)
	if len(matches) == 0 {
		return false
	}
	chained := chainedStringRecvRe.MatchString(trimmed)
	for _, m := range matches {
		recv, method, firstArg := m[1], m[2], strings.TrimSpace(m[3])
		if !isSingleStringOrBufferCall(recv, method, firstArg, chained, stringVars) {
			return false
		}
	}
	return true
}

func isFuncLoopCall(lang, line string) bool {
	if !funcLoopCallRe.MatchString(line) || (lang == "rust" && !rustIterChainRe.MatchString(line)) {
		return false
	}
	if c := strings.Index(line, "]."); c > 1 {
		if o := strings.LastIndexByte(line[:c], '['); o >= 0 {
			return strings.Contains(line[o+1:c], "...") || strings.Count(line[o+1:c], ",") > 3
		}
	}
	return true
}

func joinChainedDotLine(bodyLines []string, idx int, trimmed string) string {
	if idx > 0 && strings.HasPrefix(trimmed, ".") {
		return strings.TrimSpace(bodyLines[idx-1]) + trimmed
	}
	return trimmed
}

func isSingleStringOrBufferCall(recv, method, firstArg string, chained bool, stringVars map[string]bool) bool {
	if firstArg == "" {
		return method == "contains" || method == "includes" || method == "indexOf" || method == "Contains"
	}
	if strings.IndexByte("\"'`", firstArg[0]) >= 0 ||
		stringVars[recv] ||
		(recv == ")" && chained) ||
		(method == "Contains" && stringVars[firstArg]) {
		return true
	}
	return method == "indexOf" && firstArg == "0" && isBufferLikeName(recv)
}

func isBufferLikeName(name string) bool {
	lo := strings.ToLower(name)
	return strings.Contains(lo, "buf") || lo == "data" || lo == "chunk" || lo == "bytes" || lo == "raw"
}

type asyncFanoutState struct {
	goStack, promiseStack []int
	parenDepth            int
}

func (s *asyncFanoutState) step(lang, trimmed string, prevBrace, curBrace int) bool {
	isGoLaunch := lang == "go" && goStmtLaunchRe.MatchString(trimmed)
	if isGoLaunch && strings.Count(trimmed, "{") > strings.Count(trimmed, "}") {
		s.goStack = append(s.goStack, prevBrace+1)
	}
	for len(s.goStack) > 0 && curBrace < s.goStack[len(s.goStack)-1] {
		s.goStack = s.goStack[:len(s.goStack)-1]
	}
	isPromise := promiseFanoutRe.MatchString(trimmed)
	pOpens, pCloses := strings.Count(trimmed, "("), strings.Count(trimmed, ")")
	if isPromise && pOpens > pCloses {
		s.promiseStack = append(s.promiseStack, s.parenDepth+1)
	}
	s.parenDepth = max(0, s.parenDepth+pOpens-pCloses)
	for len(s.promiseStack) > 0 && s.parenDepth < s.promiseStack[len(s.promiseStack)-1] {
		s.promiseStack = s.promiseStack[:len(s.promiseStack)-1]
	}
	return isGoLaunch || isPromise || len(s.goStack) > 0 || len(s.promiseStack) > 0
}
