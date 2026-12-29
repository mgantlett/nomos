// Package xraycwe implements high-confidence AST and call-site CWE sink detection
// for cold zero-config Public X-Ray scans (@intent polyglot_ast_gate_spec.md).
package xraycwe

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/mgantlett/nomos/substrate/src/nomos/core/workspace"
	"github.com/mgantlett/nomos/substrate/src/nomos/modules/verify/physast"
)

// SinkHit represents one high-confidence call-site or AST security sink with exact 1-indexed line number.
type SinkHit struct {
	Line   int
	Code   string
	Detail string
}

const (
	detailCWE295Py   = "CWE-295 disabled TLS certificate verification (verify=False / unverified SSL)"
	detailCWE295JS   = "CWE-295 disabled TLS certificate verification (rejectUnauthorized: false / NODE_TLS_REJECT_UNAUTHORIZED=0)"
	detailCWE295Rust = "CWE-295 disabled TLS certificate verification (danger_accept_invalid_certs(true))"
	detailCWE295PHP  = "CWE-295 disabled TLS certificate verification (CURLOPT_SSL_VERIFYPEER / verify_peer false)"
	detailCWE78Py    = "CWE-78 dynamic shell command interpolation (subprocess shell=True / os.system)"
	detailCWE78JS    = "CWE-78 dynamic shell command interpolation (child_process exec/execSync)"
	detailCWE78PHP   = "CWE-78 dynamic PHP shell/eval call with interpolated variable"
	detailCWE522     = "CWE-522 direct hardcoded host credential-store file read"
	detailCWE89      = "CWE-89 dynamic SQL interpolation at query execution call site"
)

var (
	pyDisabledTLSRe     = regexp.MustCompile(`\bverify\s*=\s*False\b|\b_create_unverified_context\s*\(`)
	pySubprocShellRe    = regexp.MustCompile(`\bsubprocess\.(?:run|Popen|call|check_output|check_call)\s*\([^\n]*\bshell\s*=\s*True\b`)
	pySubprocOpenRe     = regexp.MustCompile(`\bsubprocess\.(?:run|Popen|call|check_output|check_call)\s*\(`)
	pyOSSystemRe        = regexp.MustCompile(`\bos\.(?:system|popen)\s*\(`)
	pyStaticFirstArgRe  = regexp.MustCompile(`^\s*(?:"[^"]*"|'[^']*'|\[\s*(?:(?:"[^"]*"|'[^']*')\s*,?\s*)+\])\s*(?:,|\))`)
	pyHostCredReadRe    = regexp.MustCompile(`\b(?:open|read_text|read_bytes)\s*\([^\n)#]*['"][^'"\n]*(?:\.ssh/id_|\.aws/credentials|\.kube/config|\.netrc|/etc/shadow)`)
	pyCallSQLFStrRe     = regexp.MustCompile(`(?i)\.execute(?:many)?\s*\(\s*(?:f"\s*(?:SELECT|INSERT|UPDATE|DELETE)\b[^"\n]*\{|f'\s*(?:SELECT|INSERT|UPDATE|DELETE)\b[^'\n]*\{)`)
	pyCallSQLFmtRe      = regexp.MustCompile(`(?i)\.execute(?:many)?\s*\(\s*(?:"\s*(?:SELECT|INSERT|UPDATE|DELETE)\b[^"\n]*"|'\s*(?:SELECT|INSERT|UPDATE|DELETE)\b[^'\n]*')\s*(?:\.format\s*\(|%\s*[A-Za-z0-9_(])`)
	sqlIdentQuoteGuard  = regexp.MustCompile(`(?i)(?:\bquote(?:_ident|_id)?\s*\(|\b_?q\s*\(|\bvalidate_ident\b|\bisidentifier\s*\()`)
	jsRejectUnauthRe    = regexp.MustCompile(`\brejectUnauthorized\s*:\s*false\b`)
	jsNodeTLSEnvRe      = regexp.MustCompile(`\bNODE_TLS_REJECT_UNAUTHORIZED\s*=\s*['"]0['"]`)
	jsExecSyncDynRe     = regexp.MustCompile(`\bexecSync\s*\(\s*(?:` + "`" + `[^` + "`" + `]*\$\{|[^,\n)]*\+\s*[A-Za-z_])`)
	jsHostCredReadRe    = regexp.MustCompile(`\breadFile(?:Sync)?\s*\([^\n)]*['"` + "`" + `][^'"` + "`" + `\n]*(?:\.ssh/id_|\.aws/credentials|\.kube/config|\.netrc|/etc/shadow)`)
	jsCallSQLTemplateRe = regexp.MustCompile(`(?i)\.query\s*\(\s*` + "`" + `\s*(?:SELECT|INSERT|UPDATE|DELETE)\b[^` + "`" + `]*\$\{`)
	rustDisabledTLSRe   = regexp.MustCompile(`\.danger_accept_invalid_certs\s*\(\s*true\s*\)`)
	phpDisabledTLSRe    = regexp.MustCompile(`(?i)\bCURLOPT_SSL_VERIFYPEER\s*,\s*(?:false|0)\b|['"]verify_peer['"]\s*=>\s*false\b`)
	phpDynShellOrEvalRe = regexp.MustCompile(`\b(?:eval|shell_exec|passthru|system|exec|popen)\s*\([^;\n]*\$[A-Za-z_]`)
	phpHostCredReadRe   = regexp.MustCompile(`\b(?:file_get_contents|fopen|readfile)\s*\([^\n)]*['"][^'"\n]*(?:\.ssh/id_|\.aws/credentials|\.kube/config|\.netrc|/etc/shadow)`)
)

// DetectHighConfidenceCWESinks scans non-test source bytes for high-confidence AST or call-site CWE sinks.
func DetectHighConfidenceCWESinks(relFile string, data []byte) []SinkHit {
	if len(data) == 0 {
		return nil
	}
	slashRel := filepath.ToSlash(relFile)
	if isSkippedTestOrFixture(slashRel) {
		return nil
	}
	ext := strings.ToLower(filepath.Ext(slashRel))
	var hits []SinkHit
	switch ext {
	case ".go":
		hits = scanGoASTSinks(data)
	case ".py":
		hits = scanPythonSinks(string(data))
	case ".rs":
		hits = scanLineRegexSinks(stripCommentsKeepLines(string(data), "//"), []lineRule{
			{rustDisabledTLSRe, "CWE-295", detailCWE295Rust},
		})
	case ".php":
		hits = scanLineRegexSinks(stripCommentsKeepLines(string(data), "//"), []lineRule{
			{phpDisabledTLSRe, "CWE-295", detailCWE295PHP},
			{phpDynShellOrEvalRe, "CWE-78", detailCWE78PHP},
			{phpHostCredReadRe, "CWE-522", detailCWE522},
		})
	default:
		if workspace.IsJSFamilyExt(ext) {
			hits = scanJSSinks(string(data))
		}
	}
	return dedupeOnePerCode(hits)
}

func makeSinkHit(line int, code, detail string) SinkHit {
	return SinkHit{
		Line:   line,
		Code:   code,
		Detail: detail,
	}
}

func isSkippedTestOrFixture(slashRel string) bool {
	if workspace.IsRepoTestPath("", slashRel) || strings.Contains(slashRel, "tests_local/") {
		return true
	}
	padded := "/" + strings.ToLower(slashRel)
	return strings.Contains(padded, "/tests/") || strings.Contains(padded, "/test/") ||
		strings.Contains(padded, "/testdata/") || strings.Contains(padded, "/__tests__/")
}

func dedupeOnePerCode(hits []SinkHit) []SinkHit {
	if len(hits) <= 1 {
		return hits
	}
	seen := make(map[string]bool, len(hits))
	out := make([]SinkHit, 0, len(hits))
	for _, h := range hits {
		if !seen[h.Code] {
			seen[h.Code] = true
			out = append(out, h)
		}
	}
	return out
}

type lineRule struct {
	re     *regexp.Regexp
	code   string
	detail string
}

func scanLineRegexSinks(cleaned string, rules []lineRule) []SinkHit {
	var hits []SinkHit
	for i, line := range strings.Split(cleaned, "\n") {
		for _, r := range rules {
			if r.re.MatchString(line) {
				hits = append(hits, makeSinkHit(i+1, r.code, r.detail))
			}
		}
	}
	return hits
}

func scanPythonSinks(src string) []SinkHit {
	cleaned := stripCommentsKeepLines(src, "#")
	var hits []SinkHit
	for i, line := range strings.Split(cleaned, "\n") {
		ln := i + 1
		if pyDisabledTLSRe.MatchString(line) {
			hits = append(hits, makeSinkHit(ln, "CWE-295", detailCWE295Py))
		}
		if isDynamicPyShellLine(line) {
			hits = append(hits, makeSinkHit(ln, "CWE-78", detailCWE78Py))
		}
		if pyHostCredReadRe.MatchString(line) {
			hits = append(hits, makeSinkHit(ln, "CWE-522", detailCWE522))
		}
		if (pyCallSQLFStrRe.MatchString(line) || pyCallSQLFmtRe.MatchString(line)) && !sqlIdentQuoteGuard.MatchString(line) {
			hits = append(hits, makeSinkHit(ln, "CWE-89", detailCWE89))
		}
	}
	return hits
}

func isDynamicPyShellLine(line string) bool {
	for _, callRe := range []*regexp.Regexp{pySubprocOpenRe, pyOSSystemRe} {
		if callRe == pySubprocOpenRe && !pySubprocShellRe.MatchString(line) {
			continue
		}
		for _, loc := range callRe.FindAllStringIndex(line, -1) {
			if !pyStaticFirstArgRe.MatchString(line[loc[1]:]) {
				return true
			}
		}
	}
	return false
}

func scanJSSinks(src string) []SinkHit {
	cleaned := stripCommentsKeepLines(src, "//")
	hits := scanLineRegexSinks(cleaned, []lineRule{
		{jsNodeTLSEnvRe, "CWE-295", detailCWE295JS},
		{jsRejectUnauthRe, "CWE-295", detailCWE295JS},
		{jsExecSyncDynRe, "CWE-78", detailCWE78JS},
		{jsHostCredReadRe, "CWE-522", detailCWE522},
		{jsCallSQLTemplateRe, "CWE-89", detailCWE89},
	})
	if physast.HasJSDynamicChildProcessExec(cleaned) {
		hits = append(hits, makeSinkHit(findFirstMatchingLine(cleaned, "exec"), "CWE-78", detailCWE78JS))
	}
	return hits
}

func findFirstMatchingLine(cleaned, tokenSub string) int {
	for i, line := range strings.Split(cleaned, "\n") {
		if strings.Contains(line, tokenSub+"(") || strings.Contains(line, tokenSub+" (") {
			return i + 1
		}
	}
	return 1
}

func stripCommentsKeepLines(src, linePrefix string) string {
	lines := strings.Split(src, "\n")
	for i, line := range lines {
		if idx := strings.Index(line, linePrefix); idx >= 0 && (idx == 0 || line[idx-1] != ':') {
			lines[i] = line[:idx]
		}
	}
	return strings.Join(lines, "\n")
}
