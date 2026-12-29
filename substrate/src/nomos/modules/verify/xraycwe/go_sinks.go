package xraycwe

import (
	"go/ast"
	"go/parser"
	"go/token"
	"regexp"
	"strconv"
	"strings"

	"github.com/mgantlett/nomos/substrate/src/nomos/modules/verify/sensorsummary"
)

const (
	detailCWE295Go = "CWE-295 disabled TLS certificate verification (InsecureSkipVerify: true)"
	detailCWE78Go  = "CWE-78 dynamic shell command interpolation at exec.Command"
)

var (
	sqlVerbPrefixRe  = regexp.MustCompile(`(?is)^\s*(?:SELECT|INSERT|UPDATE|DELETE)\b`)
	sqlPlaceholderRe = regexp.MustCompile(`(?:\?|\$\d+|(?:=\s*|,\s*|\(\s*)[:@][A-Za-z_][A-Za-z0-9_]*\b)`)
)

func scanGoASTSinks(data []byte) []SinkHit {
	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, "", data, 0)
	if err != nil || node == nil {
		return nil
	}
	var hits []SinkHit
	ast.Inspect(node, func(n ast.Node) bool {
		if n == nil {
			return false
		}
		if sensorsummary.IsGoDisabledTLSNode(n) {
			hits = append(hits, makeSinkHit(fset.Position(n.Pos()).Line, "CWE-295", detailCWE295Go))
		}
		if call, ok := n.(*ast.CallExpr); ok {
			hits = appendGoCallSinks(hits, fset.Position(call.Pos()).Line, call)
		}
		return true
	})
	return hits
}

func appendGoCallSinks(hits []SinkHit, ln int, call *ast.CallExpr) []SinkHit {
	if sensorsummary.IsGoDynamicShellExecCall(call) {
		hits = append(hits, makeSinkHit(ln, "CWE-78", detailCWE78Go))
	}
	if sensorsummary.IsGoHostCredReadCall(call) {
		hits = append(hits, makeSinkHit(ln, "CWE-522", detailCWE522))
	}
	if isGoDynamicSQLCall(call) {
		hits = append(hits, makeSinkHit(ln, "CWE-89", detailCWE89))
	}
	return hits
}

func isGoDynamicSQLCall(call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	sqlArgIdx := goSQLArgIndex(sel.Sel.Name)
	if sqlArgIdx < 0 || len(call.Args) != sqlArgIdx+1 {
		return false
	}
	expr := resolveLocalIdentExpr(call.Args[sqlArgIdx])
	return isGoSQLSprintfExpr(expr) || isGoSQLDynamicConcatExpr(expr)
}

func goSQLArgIndex(methodName string) int {
	switch methodName {
	case "Exec", "Query", "QueryRow":
		return 0
	case "ExecContext", "QueryContext", "QueryRowContext":
		return 1
	default:
		return -1
	}
}

func resolveLocalIdentExpr(expr ast.Expr) ast.Expr {
	ident, ok := expr.(*ast.Ident)
	if !ok || ident.Obj == nil {
		return expr
	}
	switch decl := ident.Obj.Decl.(type) {
	case *ast.AssignStmt:
		if len(decl.Rhs) == 1 {
			return decl.Rhs[0]
		}
	case *ast.ValueSpec:
		if len(decl.Values) == 1 {
			return decl.Values[0]
		}
	}
	return expr
}

func isGoSQLSprintfExpr(expr ast.Expr) bool {
	call, ok := expr.(*ast.CallExpr)
	if !ok || len(call.Args) < 2 {
		return false
	}
	sel, sOK := call.Fun.(*ast.SelectorExpr)
	if !sOK || sel.Sel.Name != "Sprintf" {
		return false
	}
	pkgIdent, pOK := sel.X.(*ast.Ident)
	if !pOK || pkgIdent.Name != "fmt" {
		return false
	}
	fmtStr, fOK := unquoteGoStringLit(call.Args[0])
	if !fOK || !sqlVerbPrefixRe.MatchString(fmtStr) {
		return false
	}
	return strings.Contains(fmtStr, "%s") || strings.Contains(fmtStr, "%v") || strings.Contains(fmtStr, "%q")
}

type sqlConcatFacts struct {
	hasSQLVerb      bool
	hasPlaceholder  bool
	hasDynamic      bool
	hasQuotedConcat bool
}

func (f *sqlConcatFacts) inspect(e ast.Expr) {
	switch node := e.(type) {
	case *ast.BinaryExpr:
		if node.Op != token.ADD {
			f.hasDynamic = true
			return
		}
		f.checkQuotedBoundary(node.X, node.Y)
		f.inspect(node.X)
		f.inspect(node.Y)
	case *ast.BasicLit:
		f.inspectLit(node)
	case *ast.Ident:
		if node.Obj == nil || node.Obj.Kind != ast.Con {
			f.hasDynamic = true
		}
	default:
		f.hasDynamic = true
	}
}

func (f *sqlConcatFacts) checkQuotedBoundary(x, y ast.Expr) {
	if s, ok := unquoteGoStringLit(x); ok && strings.HasSuffix(strings.TrimSpace(s), "'") {
		f.hasQuotedConcat = true
	}
	if s, ok := unquoteGoStringLit(y); ok && strings.HasPrefix(strings.TrimSpace(s), "'") {
		f.hasQuotedConcat = true
	}
}

func (f *sqlConcatFacts) inspectLit(lit *ast.BasicLit) {
	s, ok := unquoteGoStringLit(lit)
	if !ok {
		return
	}
	f.hasSQLVerb = f.hasSQLVerb || sqlVerbPrefixRe.MatchString(s)
	f.hasPlaceholder = f.hasPlaceholder || sqlPlaceholderRe.MatchString(s)
}

func isGoSQLDynamicConcatExpr(expr ast.Expr) bool {
	bin, ok := expr.(*ast.BinaryExpr)
	if !ok || bin.Op != token.ADD {
		return false
	}
	var facts sqlConcatFacts
	facts.inspect(bin)
	return facts.hasSQLVerb && facts.hasDynamic && (facts.hasQuotedConcat || !facts.hasPlaceholder)
}

func unquoteGoStringLit(expr ast.Expr) (string, bool) {
	lit, ok := expr.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	val, err := strconv.Unquote(lit.Value)
	return val, err == nil
}
