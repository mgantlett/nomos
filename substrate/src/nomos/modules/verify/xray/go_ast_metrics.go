// Package xray implements Go AST skip and anti-shim helpers for zero-init scanning.
package xray

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path"
	"regexp"
	"strings"

	"github.com/mgantlett/nomos/substrate/src/nomos/core/workspace"
	"github.com/mgantlett/nomos/substrate/src/nomos/modules/verify"
	"github.com/mgantlett/nomos/substrate/src/nomos/modules/verify/polyast"
	"github.com/mgantlett/nomos/substrate/src/nomos/modules/verify/sensorsummary"
)

var explicitCSharpStubRe = regexp.MustCompile(`=>\s*throw\s+new\s+NotImplementedException\b`)

func countExplicitStubsOutsideSpans(lang string, data []byte, funcs []polyast.FunctionMetric) int {
	if lang == "go" {
		return countMatchingGoFuncs(data, func(fn *ast.FuncDecl) bool {
			dto := verify.ScanFunctionAntiShim(fn)
			return dto.IsPanicShim || dto.IsTrivialPassShim
		})
	}
	if lang == "python" {
		return countPythonExplicitStubsOutside(data, funcs)
	}
	var re *regexp.Regexp
	switch lang {
	case "rust":
		re = explicitRustStubRe
	case "typescript", "javascript", "svelte":
		re = explicitTSStubRe
	case "csharp":
		re = explicitCSharpStubRe
	default:
		return 0
	}
	return countRegexMatchesOutsideEmptyFuncs(re, data, funcs)
}

func isLineInEmptyFuncSpan(line int, funcs []polyast.FunctionMetric) bool {
	for _, fn := range funcs {
		if !fn.EmptyBlock || fn.Line <= 0 {
			continue
		}
		end := fn.Line + max(fn.LOC-1, 0)
		if line >= fn.Line && line <= end {
			return true
		}
	}
	return false
}

func countRegexMatchesOutsideEmptyFuncs(re *regexp.Regexp, data []byte, funcs []polyast.FunctionMetric) int {
	lines := strings.Split(string(data), "\n")
	count := 0
	for i, line := range lines {
		if isLineInEmptyFuncSpan(i+1, funcs) || !re.MatchString(line) {
			continue
		}
		count++
	}
	return count
}

func countSkippedTests(lang string, data []byte) int {
	if lang != "go" {
		return len(polyast.DetectSkippedTests(lang, data))
	}
	return countMatchingGoFuncs(data, isUnconditionalGoSkipFunc)
}

func countMatchingGoFuncs(data []byte, match func(*ast.FuncDecl) bool) int {
	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, "scan.go", data, 0)
	if err != nil {
		return 0
	}
	count := 0
	for _, decl := range node.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if ok && fn.Body != nil && match(fn) {
			count++
		}
	}
	return count
}

func isUnconditionalGoSkipFunc(fn *ast.FuncDecl) bool {
	if fn.Name == nil || !strings.HasPrefix(fn.Name.Name, "Test") || len(fn.Body.List) == 0 {
		return false
	}
	exprStmt, ok := fn.Body.List[0].(*ast.ExprStmt)
	if !ok {
		return false
	}
	call, ok := exprStmt.X.(*ast.CallExpr)
	if !ok {
		return false
	}
	sel, isSel := call.Fun.(*ast.SelectorExpr)
	if !isSel || sel.Sel == nil {
		return false
	}
	return sel.Sel.Name == "Skip" || sel.Sel.Name == "Skipf" || sel.Sel.Name == "SkipNow"
}

// ScanInstructionDrift audits agent instruction and skill files in rootDir using high-confidence structural rules (@intent polyglot_ast_gate_spec.md #XrayInstructionDrift).
func ScanInstructionDrift(rootDir string, _ []string, _ map[string]map[string]bool) *XrayInstructionDrift {
	sum := sensorsummary.ScanHighConfidenceRepoInstructionDrift(rootDir)
	if sum == nil {
		return nil
	}
	items := make([]XrayDriftItem, 0, len(sum.Findings))
	for _, f := range sum.Findings {
		items = append(items, XrayDriftItem{
			File: f.File, Line: f.Line, Kind: f.Kind, Target: f.Target, Detail: f.Detail,
		})
	}
	return &XrayInstructionDrift{
		FilesChecked: sum.FilesChecked,
		DeadPaths:    sum.DeadPaths,
		DeadScripts:  sum.DeadScripts,
		DeadSymbols:  sum.DeadSymbols,
		TotalDrifted: sum.TotalDrifted,
		Items:        items,
	}
}

func buildThreeStepRamp(rep *XrayReport) []string {
	if rep == nil {
		return nil
	}
	step1 := fmt.Sprintf("1. Read-Only X-Ray (Done): %d/100 Grade %s across %d files (0 repo writes)", rep.HangoverScore, rep.Grade, rep.FilesScanned)
	if rep.Grade == "N/A" {
		step1 = fmt.Sprintf("1. Read-Only X-Ray (Done): Ungraded (%d%% language coverage across %d supported files; 0 repo writes)", rep.CoveragePct, rep.FilesScanned)
	}
	if rep.Initialized {
		return []string{
			step1,
			"2. Solo Tonight Guard (Active): nomos verify --all enforces protected tests, anti-shim AST checks, and baseline ratchets",
			"3. Scale by Blast Radius: nomos init --ci for PR mutation proofs or nomos init --worktrees for parallel agent isolation",
		}
	}
	return []string{
		step1,
		"2. Solo Tonight Guard (30s): nomos init (or --local) locks existing debt and blocks test edits, stubs, and stripped workarounds on feat/*",
		"3. Scale by Blast Radius: nomos init --ci for PR mutation proofs or nomos init --worktrees for parallel agent isolation",
	}
}

func intPtr(v int) *int {
	val := v
	return &val
}

func instructionDriftTotal(d *XrayInstructionDrift) int {
	if d == nil {
		return 0
	}
	return d.TotalDrifted
}

func isExampleOrTypingStubExempt(relSlash, lang string) bool {
	if workspace.IsAuxiliaryNonProdFile(relSlash) {
		return true
	}
	if lang == "python" {
		base := path.Base(strings.ToLower(relSlash))
		if base == "_types.py" || base == "types.py" {
			return true
		}
	}
	return false
}

func countPythonExplicitStubsOutside(data []byte, funcs []polyast.FunctionMetric) int {
	lines := strings.Split(string(data), "\n")
	count := 0
	for i, line := range lines {
		if !explicitPyStubRe.MatchString(line) || isLineInEmptyFuncSpan(i+1, funcs) {
			continue
		}
		if isPythonAbstractOrPragmaStub(lines, i) {
			continue
		}
		count++
	}
	return count
}

func isPythonAbstractOrPragmaStub(lines []string, idx int) bool {
	end := min(len(lines), idx+4)
	for j := idx; j < end; j++ {
		if strings.Contains(strings.ToLower(lines[j]), "pragma: no cover") {
			return true
		}
		if j > idx && strings.Contains(lines[j], ")") {
			break
		}
	}
	start := max(0, idx-4)
	exempt := []string{"@abstractmethod", "@abc.abstractmethod", "@overload", "@typing.overload", "@hookspec", "@pluggy.hookspec"}
	for j := idx - 1; j >= start; j-- {
		trimmed := strings.TrimSpace(lines[j])
		for _, dec := range exempt {
			if strings.HasPrefix(trimmed, dec) {
				return true
			}
		}
	}
	return false
}
