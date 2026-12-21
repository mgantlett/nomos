package xraysamples

import (
	"fmt"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/mgantlett/nomos/substrate/src/nomos/modules/verify"
	"github.com/mgantlett/nomos/substrate/src/nomos/modules/verify/astdebt"
	"github.com/mgantlett/nomos/substrate/src/nomos/modules/verify/impact"
	"github.com/mgantlett/nomos/substrate/src/nomos/modules/verify/polyast"
	"github.com/mgantlett/nomos/substrate/src/nomos/modules/verify/sensorsummary"
)

var (
	stubPyRe     = regexp.MustCompile(`(?m)^\s*raise\s+NotImplementedError\b`)
	stubRustRe   = regexp.MustCompile(`(?m)^\s*(?:todo|unimplemented)!\s*\(`)
	stubTSRe     = regexp.MustCompile(`(?im)^\s*throw\s+new\s+Error\s*\(\s*["']not\s+implemented`)
	stubCSharpRe = regexp.MustCompile(`=>\s*throw\s+new\s+NotImplementedException\b`)
	recipeTailRe = regexp.MustCompile(`\s*->\s*\[.*$`)
	cweCodeRe    = regexp.MustCompile(`CWE-(\d+)`)
	issueRefRe   = regexp.MustCompile(`#([A-Za-z0-9_]+)`)
)

// ExtractUncheckedErrorHits parses line-level swallowed or unchecked error findings for one hotspot file.
func ExtractUncheckedErrorHits(relSlash string, src []byte) []CandidateHit {
	if len(src) == 0 {
		return nil
	}
	var raw []string
	if strings.HasSuffix(relSlash, astdebt.ExtGo) {
		fset := token.NewFileSet()
		node, err := parser.ParseFile(fset, relSlash, src, parser.ParseComments)
		if err != nil || node == nil {
			return nil
		}
		sensorsummary.CheckGoUncheckedErrorsInFile(node, fset, relSlash, &raw)
	} else {
		raw = astdebt.CheckPolyglotUncheckedErrors(strings.ToLower(filepath.Ext(relSlash)), relSlash, src)
	}
	out := make([]CandidateHit, 0, len(raw))
	for _, msg := range raw {
		line, detail := parseFileLineDetail(relSlash, msg)
		out = append(out, CandidateHit{
			File:    relSlash,
			Line:    line,
			SubKind: classifyUncheckedSubKind(detail),
			Detail:  sanitizeDetailText(detail),
			Weight:  5,
		})
	}
	return out
}

// ExtractWorkaroundHits parses line-level untracked HACK/FIXME/WORKAROUND comments for one hotspot file.
func ExtractWorkaroundHits(relSlash string, src []byte) []CandidateHit {
	raw := sensorsummary.ScanUntrackedWorkaroundViolations(relSlash, src)
	out := make([]CandidateHit, 0, len(raw))
	for _, msg := range raw {
		line, detail := parseFileLineDetail(relSlash, msg)
		out = append(out, CandidateHit{
			File:    relSlash,
			Line:    line,
			SubKind: "workaround",
			Detail:  sanitizeDetailText(detail),
			Weight:  2,
		})
	}
	return out
}

// ExtractSecurityAndLeakHits extracts CWE sink, secret token, and path-leak hits for one hotspot file.
func ExtractSecurityAndLeakHits(
	relSlash string,
	src []byte,
	entrypointHops *int,
	entrypointPath string,
) []CandidateHit {
	if len(src) == 0 {
		return nil
	}
	var out []CandidateHit
	for _, rawSink := range sensorsummary.DetectPolyglotCWESinks(relSlash, src) {
		detail := sanitizeDetailText(strings.TrimSpace(recipeTailRe.ReplaceAllString(rawSink, "")))
		if entrypointHops != nil {
			if entrypointPath != "" {
				detail = fmt.Sprintf("%s (reachable in %d hops via %s)", detail, *entrypointHops, entrypointPath)
			} else {
				detail = fmt.Sprintf("%s (reachable in %d hops)", detail, *entrypointHops)
			}
		}
		weight := 14
		if entrypointHops != nil {
			weight = 20
		}
		out = append(out, CandidateHit{
			File:    relSlash,
			Line:    findSinkApproxLine(src, detail),
			SubKind: classifyCWESubKind(detail),
			Detail:  detail,
			Weight:  weight,
		})
	}
	secretTokens, pathLeaks := verify.SplitFileSecretAndPathLeaks(relSlash, src)
	if secretTokens > 0 {
		label, line := findSecretLine(src)
		out = append(out, CandidateHit{
			File:    relSlash,
			Line:    line,
			SubKind: "secret_leak",
			Detail:  fmt.Sprintf("hardcoded credential token (%s)", label),
			Weight:  16,
		})
	}
	if pathLeaks > 0 {
		out = append(out, CandidateHit{
			File:    relSlash,
			Line:    0,
			SubKind: "path_leak",
			Detail:  fmt.Sprintf("%d hardcoded workstation path literal(s)", pathLeaks),
			Weight:  10,
		})
	}
	return out
}

// ExtractStubHits extracts line-level empty block and explicit placeholder stub findings for one file.
func ExtractStubHits(relSlash, lang string, src []byte, thresholds polyast.EngineThresholds) []CandidateHit {
	if len(src) == 0 {
		return nil
	}
	var out []CandidateHit
	if funcs, err := polyast.ExtractFunctions(lang, relSlash, src); err == nil {
		fnLines := make(map[string]int, len(funcs))
		for _, fn := range funcs {
			if fn.Name != "" && fn.Line > 0 {
				fnLines[fn.Name] = fn.Line
			}
		}
		eval := polyast.BuildEvaluationReport(relSlash, countSourceLines(src), funcs, thresholds)
		for _, block := range eval.EmptyBlocks {
			line, detail := parseFileLineDetail(relSlash, block)
			if line == 0 {
				line = fnLines[detail]
			}
			out = append(out, CandidateHit{
				File:    relSlash,
				Line:    line,
				SubKind: "hollow_stub",
				Detail:  sanitizeDetailText(detail),
				Weight:  7,
			})
		}
	}
	re := stubRegexForLang(lang)
	if re == nil {
		return out
	}
	for i, lineText := range strings.Split(string(src), "\n") {
		if re.MatchString(lineText) {
			out = append(out, CandidateHit{
				File:    relSlash,
				Line:    i + 1,
				SubKind: "explicit_stub",
				Detail:  sanitizeDetailText(strings.TrimSpace(lineText)),
				Weight:  7,
			})
		}
	}
	return out
}

func parseFileLineDetail(relSlash, msg string) (int, string) {
	trimmed := strings.TrimSpace(msg)
	for _, prefix := range []string{relSlash + ":", filepath.ToSlash(relSlash) + ":"} {
		if strings.HasPrefix(trimmed, prefix) {
			rest := strings.TrimPrefix(trimmed, prefix)
			if colon := strings.IndexByte(rest, ':'); colon > 0 {
				if n, err := strconv.Atoi(rest[:colon]); err == nil && n > 0 {
					return n, strings.TrimSpace(rest[colon+1:])
				}
			}
			return 0, strings.TrimSpace(rest)
		}
	}
	parts := strings.SplitN(trimmed, ":", 3)
	if len(parts) == 3 {
		if n, err := strconv.Atoi(strings.TrimSpace(parts[1])); err == nil && n > 0 {
			return n, strings.TrimSpace(parts[2])
		}
	}
	return 0, trimmed
}

func classifyUncheckedSubKind(detail string) string {
	lower := strings.ToLower(detail)
	switch {
	case strings.Contains(lower, "empty catch") || strings.Contains(lower, "empty except") || strings.Contains(lower, "bare except"):
		return "empty_catch"
	case strings.Contains(lower, "promise") || strings.Contains(lower, "unhandled") || strings.Contains(lower, "floating"):
		return "floating_promise"
	case strings.Contains(lower, "discarded") || strings.Contains(lower, "ignored") || strings.Contains(lower, "_ ="):
		return "ignored_error"
	default:
		return "unchecked_error"
	}
}

func classifyCWESubKind(detail string) string {
	if m := cweCodeRe.FindStringSubmatch(detail); len(m) == 2 {
		return "CWE-" + m[1]
	}
	return "security_sink"
}

func findSinkApproxLine(src []byte, detail string) int {
	lower := strings.ToLower(detail)
	tokens := sinkSearchTokens(lower)
	if len(tokens) == 0 {
		return 0
	}
	for i, lineText := range strings.Split(string(src), "\n") {
		lt := strings.ToLower(lineText)
		for _, tok := range tokens {
			if strings.Contains(lt, tok) {
				return i + 1
			}
		}
	}
	return 0
}

func sinkSearchTokens(lowerDetail string) []string {
	switch {
	case strings.Contains(lowerDetail, "cwe-89"):
		return []string{"execute(", "query(", "queryrow(", "order by"}
	case strings.Contains(lowerDetail, "cwe-78"):
		return []string{"shell=true", "exec.command", "child_process", "os.system", "subprocess"}
	case strings.Contains(lowerDetail, "cwe-295"):
		return []string{"insecureskipverify", "verify=false", "rejectunauthorized"}
	case strings.Contains(lowerDetail, "cwe-22"):
		return []string{"filepath.join", "os.path.join", "path.join", "sendfile", "readfile"}
	case strings.Contains(lowerDetail, "cwe-522"):
		return []string{".ssh", ".aws", "credentials", "id_rsa"}
	default:
		return nil
	}
}

func findSecretLine(src []byte) (string, int) {
	for i, lineText := range strings.Split(string(src), "\n") {
		if label := impact.MatchSecretTokenLabel(lineText); label != "" {
			return label, i + 1
		}
	}
	return "credential", 0
}

func stubRegexForLang(lang string) *regexp.Regexp {
	switch lang {
	case "python":
		return stubPyRe
	case "rust":
		return stubRustRe
	case "typescript", "javascript", "svelte":
		return stubTSRe
	case "csharp":
		return stubCSharpRe
	default:
		return nil
	}
}

func sanitizeDetailText(detail string) string {
	s := strings.ReplaceAll(detail, "\u2014", " - ")
	s = strings.ReplaceAll(s, "\u2013", " - ")
	s = issueRefRe.ReplaceAllString(s, "issue ref $1")
	if len(s) > 160 {
		s = s[:157] + "..."
	}
	return strings.TrimSpace(s)
}

func countSourceLines(data []byte) int {
	if len(data) == 0 {
		return 0
	}
	n := strings.Count(string(data), "\n")
	if data[len(data)-1] != '\n' {
		n++
	}
	return n
}
