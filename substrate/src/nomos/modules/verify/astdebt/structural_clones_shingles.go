package astdebt

import (
	"fmt"
	"go/ast"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/mgantlett/nomos/substrate/src/nomos/modules/verify/polyast"
)

var (
	polyglotStringLitRe = regexp.MustCompile(`(?:"[^"\\]*(?:\\.[^"\\]*)*"|'[^'\\]*(?:\\.[^'\\]*)*')`)
	polyglotNumberLitRe = regexp.MustCompile(`\b\d+(?:\.\d+)?\b`)
	polyglotSelfCallRe  = regexp.MustCompile(`\b(?:self|this)\.[A-Za-z_][A-Za-z0-9_]*\(`)
	polyglotSpaceRe     = regexp.MustCompile(`\s+`)
	polyglotCloneLangs  = makeWordSet("javascript typescript svelte python ruby rust rattle blood c cpp java kotlin csharp php")
	maxShingleCandsLang = 1500
)

func collectGoStmtShapeTokens(body *ast.BlockStmt) []string {
	var stmts []string
	ast.Inspect(body, func(n ast.Node) bool {
		if s, ok := n.(ast.Stmt); ok {
			if tok := encodeGoStmtShape(s); tok != "" {
				stmts = append(stmts, tok)
			}
		}
		return true
	})
	return stmts
}

func encodeGoStmtShape(s ast.Stmt) string {
	switch x := s.(type) {
	case *ast.IfStmt:
		return "IF:" + encodeGoExprShape(x.Cond)
	case *ast.ForStmt:
		return "FOR:" + encodeGoExprShape(x.Cond)
	case *ast.RangeStmt:
		return "RANGE:" + x.Tok.String()
	case *ast.SwitchStmt, *ast.TypeSwitchStmt:
		return "SWITCH"
	case *ast.CaseClause:
		return fmt.Sprintf("CASE:%d", len(x.List))
	case *ast.ReturnStmt:
		return "RET:" + encodeGoExprSlice(x.Results)
	case *ast.AssignStmt:
		return "ASN:" + x.Tok.String() + ":" + encodeGoExprSlice(x.Rhs)
	case *ast.ExprStmt:
		return "EXPR:" + encodeGoExprShape(x.X)
	case *ast.DeclStmt:
		return "DECL"
	case *ast.IncDecStmt:
		return "INC:" + x.Tok.String()
	case *ast.BranchStmt:
		return "BR:" + x.Tok.String()
	default:
		return ""
	}
}

func encodeGoExprSlice(exprs []ast.Expr) string {
	parts := make([]string, len(exprs))
	for i, e := range exprs {
		parts[i] = encodeGoExprShape(e)
	}
	return strings.Join(parts, ",")
}

func encodeGoExprShape(e ast.Expr) string {
	switch x := e.(type) {
	case nil:
		return ""
	case *ast.CallExpr:
		return formatGoCallTag(x)
	case *ast.BinaryExpr:
		return "B:" + x.Op.String()
	case *ast.UnaryExpr:
		return "U:" + x.Op.String()
	case *ast.CompositeLit:
		return fmt.Sprintf("C:%d", len(x.Elts))
	case *ast.BasicLit:
		return "L"
	case *ast.Ident:
		if x.Name == "nil" || x.Name == "true" || x.Name == "false" {
			return x.Name
		}
		return "V"
	default:
		return "E"
	}
}

func buildSortedStmtTrigrams(stmts []string) []string {
	if len(stmts) < 3 {
		return nil
	}
	seen := make(map[string]struct{}, len(stmts)-2)
	for i := 0; i+2 < len(stmts); i++ {
		seen[stmts[i]+"|"+stmts[i+1]+"|"+stmts[i+2]] = struct{}{}
	}
	out := make([]string, 0, len(seen))
	for k := range seen {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func countSortedIntersection(a, b []string) int {
	i, j, hits := 0, 0, 0
	for i < len(a) && j < len(b) {
		if a[i] == b[j] {
			hits++
			i++
			j++
		} else if a[i] < b[j] {
			i++
		} else {
			j++
		}
	}
	return hits
}

func extractPolyglotCloneCandidates(lang, relPath string, src []byte, minLines int) []cloneBlockCandidate {
	funcs, err := polyast.ExtractFunctions(lang, relPath, src)
	if err != nil || len(funcs) == 0 {
		return nil
	}
	crossMin, siblingEnabled := minLines, false
	if lang != "svelte" && minLines == DefaultMinCloneLines {
		crossMin, siblingEnabled = 8, true
	}
	lines := strings.Split(string(src), "\n")
	var out []cloneBlockCandidate
	for _, fn := range funcs {
		if cand, ok := buildPolyglotFuncCloneCandidate(lang, relPath, fn, lines, crossMin, siblingEnabled); ok {
			out = append(out, cand)
		}
	}
	return out
}

func buildPolyglotFuncCloneCandidate(lang, relPath string, fn polyast.FunctionMetric, lines []string, crossMin int, siblingEnabled bool) (cloneBlockCandidate, bool) {
	startIdx, endIdx := fn.Line-1, fn.Line-1+fn.LOC
	if startIdx < 0 || endIdx > len(lines) {
		return cloneBlockCandidate{}, false
	}
	canonRel := filepath.ToSlash(relPath)
	if fn.LOC >= crossMin {
		if skel, count := normalizePolyglotLines(lines[startIdx:endIdx], false); count > 0 && len(skel) >= 36 {
			return cloneBlockCandidate{file: canonRel, startLine: fn.Line, endLine: fn.Line + fn.LOC - 1, loc: fn.LOC, hash: hashSkeleton(lang + ":" + skel)}, true
		}
	}
	if siblingEnabled && fn.LOC >= 5 {
		if skel, count := normalizePolyglotLines(lines[startIdx:endIdx], true); count >= 4 && len(skel) >= 26 {
			return cloneBlockCandidate{file: canonRel, startLine: fn.Line, endLine: fn.Line + fn.LOC - 1, loc: fn.LOC, hash: hashSkeleton("intra:" + lang + ":" + canonRel + ":" + skel)}, true
		}
	}
	return cloneBlockCandidate{}, false
}

func normalizePolyglotLines(lines []string, normSelf bool) (string, int) {
	if len(lines) <= 1 {
		return "", 0
	}
	var cleaned []string
	inDoc := ""
	for _, line := range lines[1:] {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || trimmed == "{" || trimmed == "}" || strings.HasPrefix(trimmed, "//") {
			continue
		}
		if skip, nextDoc := polyast.StepPyDocDelim(trimmed, inDoc, nil); skip {
			inDoc = nextDoc
			continue
		}
		norm := polyglotNumberLitRe.ReplaceAllString(polyglotStringLitRe.ReplaceAllString(trimmed, "$STR"), "$NUM")
		if normSelf {
			norm = polyglotSelfCallRe.ReplaceAllString(norm, "$SELF.(")
		}
		cleaned = append(cleaned, polyglotSpaceRe.ReplaceAllString(norm, " "))
	}
	return strings.Join(cleaned, "|"), len(cleaned)
}

func extractPolyglotShingleCandidates(lang, relPath string, src []byte) []goShingleCandidate {
	if lang == "" || lang == "svelte" || len(src) == 0 {
		return nil
	}
	funcs, err := polyast.ExtractFunctions(lang, relPath, src)
	if err != nil || len(funcs) == 0 {
		return nil
	}
	lines := strings.Split(string(src), "\n")
	canon := filepath.ToSlash(relPath)
	var out []goShingleCandidate
	for _, fn := range funcs {
		if cand, ok := buildPolyglotShingleCandidate(lang, canon, fn, lines); ok {
			out = append(out, cand)
		}
	}
	return out
}

func buildPolyglotShingleCandidate(
	lang, canon string,
	fn polyast.FunctionMetric,
	lines []string,
) (goShingleCandidate, bool) {
	startIdx, endIdx := fn.Line-1, fn.Line-1+fn.LOC
	if fn.LOC < minNearCloneLines || startIdx < 0 || endIdx > len(lines) {
		return goShingleCandidate{}, false
	}
	skel, stmtCount := normalizePolyglotLines(lines[startIdx:endIdx], false)
	if stmtCount < minNearCloneStmtCount || len(skel) < 36 {
		return goShingleCandidate{}, false
	}
	shingles := buildSortedStmtTrigrams(strings.Split(skel, "|"))
	if len(shingles) < minNearCloneShared {
		return goShingleCandidate{}, false
	}
	return goShingleCandidate{
		lang: lang, file: canon, funcName: fn.Name,
		startLine: fn.Line, endLine: fn.Line + fn.LOC - 1, loc: fn.LOC,
		exactHash: hashSkeleton(lang + ":" + skel), shingles: shingles,
	}, true
}

func sortAndCompareShingleCandidates(cands []goShingleCandidate, exactBuckets map[string][]cloneBlockCandidate) []CloneGroup {
	sort.Slice(cands, func(i, j int) bool {
		if cands[i].lang != cands[j].lang {
			return cands[i].lang < cands[j].lang
		}
		if len(cands[i].shingles) != len(cands[j].shingles) {
			return len(cands[i].shingles) < len(cands[j].shingles)
		}
		return cands[i].file < cands[j].file || (cands[i].file == cands[j].file && cands[i].startLine < cands[j].startLine)
	})
	var groups []CloneGroup
	for i := 0; i < len(cands); i++ {
		minLen := float64(len(cands[i].shingles))
		for j := i + 1; j < len(cands); j++ {
			if cands[j].lang != cands[i].lang || minLen/float64(len(cands[j].shingles)) < minNearCloneJaccard {
				break
			}
			if cg, ok := compareGoShinglePair(cands[i], cands[j], exactBuckets); ok {
				groups = append(groups, cg)
			}
		}
	}
	sort.Slice(groups, func(i, j int) bool { return groups[i].Hash < groups[j].Hash })
	return groups
}

func extractFileShingleCandidates(rel string, src []byte) []goShingleCandidate {
	if strings.HasSuffix(rel, ExtGo) {
		return extractGoShingleCandidates(rel, src)
	}
	if lang := polyast.DetectLanguage(rel); polyglotCloneLangs[lang] && lang != "svelte" {
		return extractPolyglotShingleCandidates(lang, rel, src)
	}
	return nil
}
