// @intent polyglot_ast_gate_spec.md
package sensorsummary

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/mgantlett/nomos/substrate/src/nomos/modules/verify/polyast"
)

var (
	mdLinkTargetRe   = regexp.MustCompile(`\[[^\]\n]+\]\(([^)\s]+)\)`)
	inlineBacktickRe = regexp.MustCompile("`([^`\\n]{2,120})`")
	mdcGlobPrefixRe  = regexp.MustCompile(`^\s*globs:\s*(.+)$`)
	codeSymbolDeclRe = regexp.MustCompile(`\b(?:func|type|const|var|class|interface|enum|def|fn|struct|trait)\s+([A-Za-z_][A-Za-z0-9_]*)`)
	knownPathExts    = map[string]bool{
		".go": true, ".ts": true, ".tsx": true, ".js": true, ".jsx": true, ".svelte": true,
		".py": true, ".rs": true, ".rb": true, ".java": true, ".kt": true, ".cs": true,
		".md": true, ".mdc": true, ".yaml": true, ".yml": true, ".json": true, ".toml": true, ".sh": true, ".scm": true,
	}
	builtInNpmCmds = map[string]bool{"test": true, "start": true, "stop": true, "restart": true}
	makeFlagTokens = map[string]bool{"all": true, "clean": true}
)

func scanSingleInstructionFile(relFile, body string, ctx *repoDriftContext) []InstructionDriftFinding {
	var out []InstructionDriftFinding
	inFence, fenceShell := false, false
	baseDir := filepath.ToSlash(filepath.Dir(relFile))
	isMDC := strings.HasSuffix(strings.ToLower(relFile), ".mdc")
	for idx, line := range strings.Split(body, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") {
			if !inFence {
				fenceShell = isShellFenceLang(strings.ToLower(strings.TrimSpace(strings.TrimPrefix(trimmed, "```"))))
			}
			inFence = !inFence
			continue
		}
		lineNo := idx + 1
		if isMDC {
			out = append(out, checkMDCGlobLine(relFile, lineNo, line, ctx)...)
		}
		if inFence {
			if fenceShell && !isNegatedScriptWarningLine(line) {
				out = append(out, checkCodeSpanScriptCommands(relFile, lineNo, trimmed, ctx)...)
			}
			continue
		}
		out = append(out, checkMarkdownLinksOnLine(relFile, baseDir, lineNo, line, ctx)...)
		out = append(out, checkBacktickRefsOnLine(relFile, baseDir, lineNo, line, ctx)...)
	}
	return out
}

func isShellFenceLang(lang string) bool {
	if fields := strings.Fields(lang); len(fields) > 0 {
		lang = fields[0]
	}
	return lang == "" || lang == "sh" || lang == "bash" || lang == "zsh" || lang == "shell" || lang == "console"
}

func resolveConfinedRepoPath(rootDir, relSlash string) (string, error) {
	absBase, err := filepath.Abs(rootDir)
	if err != nil {
		return "", err
	}
	absTarget, tErr := filepath.Abs(filepath.Join(absBase, filepath.FromSlash(relSlash)))
	if tErr != nil {
		return "", tErr
	}
	relOut, rErr := filepath.Rel(absBase, absTarget)
	if rErr != nil || strings.HasPrefix(relOut, "..") {
		return "", os.ErrPermission
	}
	return absTarget, nil
}

func checkMDCGlobLine(relFile string, lineNo int, line string, ctx *repoDriftContext) []InstructionDriftFinding {
	m := mdcGlobPrefixRe.FindStringSubmatch(line)
	if len(m) != 2 {
		return nil
	}
	var out []InstructionDriftFinding
	for _, rawPart := range strings.Split(m[1], ",") {
		glob := strings.Trim(strings.TrimSpace(rawPart), `"'[]`)
		prefix := extractStaticGlobDirPrefix(glob)
		if prefix == "" || isIgnoredTransientRef(prefix) {
			continue
		}
		safeTarget, pErr := resolveConfinedRepoPath(ctx.rootDir, prefix)
		if pErr != nil {
			continue
		}
		if _, err := os.Stat(safeTarget); err != nil {
			out = append(out, InstructionDriftFinding{File: relFile, Line: lineNo, Kind: "dead_path", Target: glob, Detail: "glob directory prefix absent from repository"})
		}
	}
	return out
}

func extractStaticGlobDirPrefix(glob string) string {
	clean := strings.TrimPrefix(filepath.ToSlash(glob), "./")
	wildIdx := strings.IndexAny(clean, "*?[")
	if wildIdx < 0 {
		if knownPathExts[strings.ToLower(filepath.Ext(clean))] {
			return clean
		}
		return ""
	}
	prefix := strings.TrimSuffix(clean[:wildIdx], "/")
	if strings.Contains(prefix, "/") || prefix != "" {
		return prefix
	}
	return ""
}

func checkMarkdownLinksOnLine(relFile, baseDir string, lineNo int, line string, ctx *repoDriftContext) []InstructionDriftFinding {
	var out []InstructionDriftFinding
	for _, m := range mdLinkTargetRe.FindAllStringSubmatch(line, -1) {
		rawTarget := strings.TrimSpace(m[1])
		if isExternalOrPlaceholderRef(rawTarget) {
			continue
		}
		pathPart, symPart := splitFileAndFragment(rawTarget)
		if pathPart == "" {
			continue
		}
		resolved := resolveDocRelativePath(baseDir, pathPart)
		if f := verifyDocOrRootLink(relFile, baseDir, lineNo, pathPart, resolved, symPart, ctx); f != nil {
			out = append(out, *f)
		}
	}
	return out
}

func verifyDocOrRootLink(
	relFile string,
	baseDir string,
	lineNo int,
	pathPart string,
	resolved string,
	symPart string,
	ctx *repoDriftContext,
) *InstructionDriftFinding {
	f := verifyTargetPathAndSymbol(relFile, lineNo, resolved, symPart, "linked file absent from repository", ctx)
	if f == nil || f.Kind != "dead_path" || baseDir == "." || baseDir == "" {
		return f
	}
	if strings.HasPrefix(pathPart, ".") || strings.HasPrefix(pathPart, "/") {
		return f
	}
	rootClean := filepath.ToSlash(filepath.Clean(pathPart))
	if verifyTargetPathAndSymbol(relFile, lineNo, rootClean, symPart, "linked file absent from repository", ctx) == nil {
		return nil
	}
	if ctx.subpkgPaths[rootClean] {
		return nil
	}
	return f
}

func checkBacktickRefsOnLine(
	relFile string,
	baseDir string,
	lineNo int,
	line string,
	ctx *repoDriftContext,
) []InstructionDriftFinding {
	var out []InstructionDriftFinding
	negated := isNegatedScriptWarningLine(line)
	for _, m := range inlineBacktickRe.FindAllStringSubmatch(line, -1) {
		tok := strings.TrimSpace(m[1])
		if !negated {
			out = append(out, checkCodeSpanScriptCommands(relFile, lineNo, tok, ctx)...)
		}
		if isExternalOrPlaceholderRef(tok) || strings.ContainsAny(tok, " \t$*<>|{}()") {
			continue
		}
		pathPart, symPart := splitFileAndFragment(tok)
		clean := strings.TrimPrefix(pathPart, "./")
		if !isAnchoredRepoFilePath(clean, ctx.topLevelDirs) {
			continue
		}
		if ctx.subpkgPaths[clean] {
			continue
		}
		f := verifyTargetPathAndSymbol(relFile, lineNo, clean, symPart, "referenced path absent from repository", ctx)
		if f != nil && f.Kind == "dead_path" && baseDir != "." && baseDir != "" {
			docRel := filepath.ToSlash(filepath.Clean(filepath.Join(baseDir, clean)))
			if verifyTargetPathAndSymbol(relFile, lineNo, docRel, symPart, "referenced path absent from repository", ctx) == nil {
				continue
			}
		}
		if f != nil {
			out = append(out, *f)
		}
	}
	return out
}

func verifyTargetPathAndSymbol(relFile string, lineNo int, cleanPath, symPart, missingMsg string, ctx *repoDriftContext) *InstructionDriftFinding {
	if isIgnoredTransientRef(cleanPath) {
		return nil
	}
	safeTarget, pErr := resolveConfinedRepoPath(ctx.rootDir, cleanPath)
	if pErr != nil {
		return nil
	}
	if _, err := os.Stat(safeTarget); err != nil {
		return &InstructionDriftFinding{File: relFile, Line: lineNo, Kind: "dead_path", Target: cleanPath, Detail: missingMsg}
	}
	return verifyCodeSymbolFragment(relFile, lineNo, cleanPath, symPart, ctx)
}

func isAnchoredRepoFilePath(clean string, topDirs map[string]bool) bool {
	slashIdx := strings.IndexByte(clean, '/')
	if slashIdx <= 0 || !topDirs[clean[:slashIdx]] {
		return false
	}
	return knownPathExts[strings.ToLower(filepath.Ext(clean))]
}

func verifyCodeSymbolFragment(relFile string, lineNo int, targetFile, sym string, ctx *repoDriftContext) *InstructionDriftFinding {
	if sym == "" || isLineNumberFragment(sym) || !isScannableCodeExt(strings.ToLower(filepath.Ext(targetFile))) {
		return nil
	}
	syms := loadFileSymbolsCached(targetFile, ctx)
	if len(syms) > 0 && !syms[sym] {
		return &InstructionDriftFinding{
			File:   relFile,
			Line:   lineNo,
			Kind:   "dead_symbol",
			Target: targetFile + "#" + sym,
			Detail: "symbol absent from target source file",
		}
	}
	return nil
}

func loadFileSymbolsCached(relFile string, ctx *repoDriftContext) map[string]bool {
	if cached, ok := ctx.symbolCache[relFile]; ok {
		return cached
	}
	syms := make(map[string]bool)
	absBase, bErr := filepath.Abs(ctx.rootDir)
	absTarget, tErr := filepath.Abs(filepath.Join(absBase, filepath.FromSlash(relFile)))
	relOut, rErr := filepath.Rel(absBase, absTarget)
	if bErr != nil || tErr != nil || rErr != nil || strings.HasPrefix(relOut, "..") {
		ctx.symbolCache[relFile] = syms
		return syms
	}
	raw, err := os.ReadFile(absTarget)
	if err != nil {
		ctx.symbolCache[relFile] = syms
		return syms
	}
	if lang := polyast.DetectLanguage(relFile); lang != "" {
		if funcs, fErr := polyast.ExtractFunctions(lang, relFile, raw); fErr == nil {
			for _, fn := range funcs {
				syms[fn.Name] = true
			}
		}
	}
	for _, m := range codeSymbolDeclRe.FindAllStringSubmatch(string(raw), -1) {
		syms[m[1]] = true
	}
	ctx.symbolCache[relFile] = syms
	return syms
}

func checkCodeSpanScriptCommands(
	relFile string,
	lineNo int,
	span string,
	ctx *repoDriftContext,
) []InstructionDriftFinding {
	trimmed := strings.TrimSpace(span)
	if trimmed == "" || strings.HasPrefix(trimmed, "#") {
		return nil
	}
	var out []InstructionDriftFinding
	segs := strings.Split(strings.NewReplacer("&&", "\n", "||", "\n", ";", "\n", "|", "\n").Replace(trimmed), "\n")
	for _, seg := range segs {
		toks := strings.Fields(seg)
		for len(toks) > 0 && (toks[0] == "sudo" || toks[0] == "$" || (strings.Contains(toks[0], "=") && toks[0][0] != '-')) {
			toks = toks[1:]
		}
		if len(toks) >= 2 {
			if f := checkArgvPkgOrMake(relFile, lineNo, toks, ctx); f != nil {
				out = append(out, *f)
			}
		}
	}
	return out
}

func isMissingNpmScript(script string, ctx *repoDriftContext) bool {
	if !ctx.hasPkgJSON || script == "" || builtInNpmCmds[script] {
		return false
	}
	return !ctx.npmScripts[script] && !isPlaceholderScriptName(script)
}

func isMissingMakeTarget(target string, ctx *repoDriftContext) bool {
	if !ctx.hasMakefile || target == "" || makeFlagTokens[target] {
		return false
	}
	return !ctx.makeTargets[target] && !isPlaceholderScriptName(target)
}

func checkArgvPkgOrMake(
	relFile string,
	lineNo int,
	toks []string,
	ctx *repoDriftContext,
) *InstructionDriftFinding {
	if toks[0] == "make" {
		if t := extractMakeTargetArg(toks[1:]); isMissingMakeTarget(t, ctx) {
			return &InstructionDriftFinding{
				File: relFile, Line: lineNo, Kind: "dead_script",
				Target: "make " + t, Detail: "target missing from Makefile",
			}
		}
		return nil
	}
	if toks[0] == "npm" || toks[0] == "pnpm" || toks[0] == "yarn" || toks[0] == "bun" {
		if s := extractPkgRunScriptArg(toks[1:]); isMissingNpmScript(s, ctx) {
			return &InstructionDriftFinding{
				File: relFile, Line: lineNo, Kind: "dead_script",
				Target: "npm run " + s, Detail: "script missing from package.json",
			}
		}
	}
	return nil
}

func isNegatedScriptWarningLine(line string) bool {
	low := strings.ToLower(line)
	for _, cue := range []string{
		"there is no", "do not run", "don't run", "do not use", "don't use",
		"was renamed", "replaced with", "instead of", "never run",
	} {
		if strings.Contains(low, cue) {
			return true
		}
	}
	return false
}

func isPlaceholderScriptName(name string) bool {
	low := strings.ToLower(name)
	return low == "script" || low == "target" || strings.HasPrefix(low, "your-") || strings.HasPrefix(low, "example")
}

func isExternalOrPlaceholderRef(raw string) bool {
	low := strings.ToLower(strings.TrimSpace(raw))
	if low == "url" || low == "link" || low == "href" || low == "path" {
		return true
	}
	for _, pfx := range []string{"http://", "https://", "mailto:", "file://", "conversation://", "ui://", "#", "/api/", "/dl/", "/docs/", "/xray"} {
		if strings.HasPrefix(low, pfx) {
			return true
		}
	}
	return strings.Contains(low, "path/to/") || strings.Contains(low, "your-") || strings.Contains(low, "example") ||
		strings.ContainsAny(low, "<>") || strings.Contains(low, "...")
}

func isIgnoredTransientRef(relSlash string) bool {
	low := strings.ToLower(relSlash)
	for _, seg := range []string{".tmp/", "worktrees/", "node_modules/", "dist/", "build/", "webdist/", "target/", "testdata/"} {
		if strings.HasPrefix(low, seg) || strings.Contains(low, "/"+seg) {
			return true
		}
	}
	return false
}

func splitFileAndFragment(raw string) (string, string) {
	idx := strings.IndexByte(raw, '#')
	if idx < 0 {
		return raw, ""
	}
	return raw[:idx], raw[idx+1:]
}

func resolveDocRelativePath(baseDir, relTarget string) string {
	if strings.HasPrefix(relTarget, "/") || baseDir == "." || baseDir == "" {
		return filepath.ToSlash(filepath.Clean(strings.TrimPrefix(strings.TrimPrefix(relTarget, "/"), "./")))
	}
	return filepath.ToSlash(filepath.Clean(filepath.Join(baseDir, relTarget)))
}

func isLineNumberFragment(sym string) bool {
	return len(sym) >= 2 && (sym[0] == 'L' || sym[0] == 'l') && sym[1] >= '0' && sym[1] <= '9'
}
