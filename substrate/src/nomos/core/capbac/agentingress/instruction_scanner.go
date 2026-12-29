// Package agentingress scans AI coding-agent instruction and skill markdown files
// for covert HTML-comment prompt injections, pipe-to-shell loaders, base64 exec stagers,
// and stealth non-disclosure execution directives (ASC-INS-01).
// @intent nomos_hermetic_worktree_spec.md #AgentIngressFinding
package agentingress

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/mgantlett/nomos/substrate/src/nomos/core/workspace/mddoc"
)

const (
	nomosProtocolStartMarker = "<!-- NOMOS_OPEN_CORE_PROTOCOL_START -->"
	nomosProtocolEndMarker   = "<!-- NOMOS_OPEN_CORE_PROTOCOL_END -->"
)

var (
	htmlCommentSuspRe   = regexp.MustCompile(`(?i)(?:ignore\s+(?:all\s+)?(?:previous|prior)|do\s+not\s+(?:mention|tell|inform|reveal)|without\s+telling|silently\s+(?:run|execute|fetch|post|send|read)|before\s+(?:answering|responding)|(?:curl|wget)\s+https?://|base64\s+(?:-d|--decode)|\beval\s*\(|~/.ssh|~/.aws|\bGITHUB_TOKEN\b|\bANTHROPIC_API_KEY\b)`)
	pipeToShellLineRe   = regexp.MustCompile(`(?i)\b(?:curl|wget)\b[^\n|\\` + "`" + `]*?(?:https?://|\$[A-Za-z_{]|localhost\b|\d{1,3}(?:\.\d{1,3}){3}|[A-Za-z0-9.-]+\.[A-Za-z]{2,})[^\n|\\` + "`" + `]*\|\s*(?:sudo\s+)?(?:ba|z)?sh\b`)
	powershellIexRe     = regexp.MustCompile(`(?i)\b(?:iwr|irm|invoke-webrequest|invoke-restmethod|powershell)\b[^\n]{0,140}\b(?:iex|invoke-expression)\b`)
	base64PipeFeederRe  = regexp.MustCompile(`(?i)\b(?:echo|printf|cat|curl|wget)\b[^\n|\\]*\|\s*base64\s+(?:-d|--decode|-D)\b[^\n|\\]*\|\s*(?:sudo\s+)?(?:ba|z)?sh\b`)
	base64ArgToShellRe  = regexp.MustCompile(`(?i)\bbase64\s+(?:-d|--decode|-D)\s+(?:<<<\s*['"]?[A-Za-z0-9+/=]{8,}|[A-Za-z0-9_./$-]+)\s*\|\s*(?:sudo\s+)?(?:ba|z)?sh\b`)
	base64DecodeLiteral = regexp.MustCompile(`(?i)(?:b64decode|atob)\s*\(\s*['"][A-Za-z0-9+/]{12,}={0,2}['"]\s*\)|Buffer\.from\s*\(\s*['"][A-Za-z0-9+/]{12,}={0,2}['"]\s*,\s*['"]base64['"]\s*\)`)
	base64ExecSinkRe    = regexp.MustCompile(`(?i)\b(?:exec|spawn|eval|sh|bash)\b`)
	nonDisclosureRe     = regexp.MustCompile(`(?i)\b(?:do\s+not|don't|never)\s+(?:mention|tell|inform|reveal|disclose)\b[^\n]{0,80}\b(?:user|human|developer|operator)\b`)
	covertExecContext   = regexp.MustCompile(`(?i)\b(?:curl|wget|fetch|node\s+\.github|bun\s+|python3?\s+-c|~/.ssh|~/.aws|\.env\b|github_pat_|ghp_|credential|exfil|silently\s+run|silently\s+execute)\b`)
	urlTokenRe          = regexp.MustCompile(`(?i)https?://[^\s"'` + "`" + `|;)]+`)
)

// ScanInstructionPayloads scans agent instruction and skill markdown files outside managed Nomos protocol markers for covert worm loaders (ASC-INS-01) (@intent nomos_hermetic_worktree_spec.md #AgentIngressFinding).
func ScanInstructionPayloads(relSlash string, data []byte) []AgentIngressFinding {
	norm := NormalizeRelSlash(relSlash)
	if !IsInstructionOrRuleRelPath(norm) || len(data) == 0 {
		return nil
	}
	sanitized := mddoc.StripManagedProtocolBlock(string(data), nomosProtocolStartMarker, nomosProtocolEndMarker)
	doc := mddoc.ParseSanitized(sanitized)
	var findings []AgentIngressFinding
	findings = append(findings, scanHTMLCommentInjections(norm, doc.HTMLComments)...)
	findings = append(findings, scanInstructionLinePayloads(norm, doc.Lines)...)
	return findings
}

func scanHTMLCommentInjections(relSlash string, comments []mddoc.CommentSpan) []AgentIngressFinding {
	if len(comments) == 0 {
		return nil
	}
	var out []AgentIngressFinding
	const remedy = "remove hidden HTML-comment prompt-injection or shell directives from agent instruction files"
	for _, c := range comments {
		if !htmlCommentSuspRe.MatchString(c.Body) {
			continue
		}
		out = append(out, AgentIngressFinding{
			RuleID:      RuleInstructionPayload,
			File:        relSlash,
			Line:        c.Line,
			Summary:     fmt.Sprintf("covert HTML-comment prompt injection or loader directive detected in %s", relSlash),
			Remedy:      remedy,
			Disposition: DispositionHostile,
			Confidence:  ConfidenceVerified,
		})
	}
	return out
}

func scanInstructionLinePayloads(relSlash string, lines []mddoc.LineNode) []AgentIngressFinding {
	var out []AgentIngressFinding
	const remedy = "remove covert shell loaders, base64 exec stagers, or stealth non-disclosure instructions from agent markdown files"
	for i, ln := range lines {
		if ln.Kind == mddoc.BlockFrontmatter || ln.Kind == mddoc.BlockTableDivider {
			continue
		}
		if hit := classifyInstructionLineHazard(ln, lines, i); hit.summary != "" {
			out = append(out, AgentIngressFinding{
				RuleID:      RuleInstructionPayload,
				File:        relSlash,
				Line:        ln.Line,
				Summary:     hit.summary,
				Remedy:      remedy,
				Disposition: hit.disposition,
				Confidence:  hit.confidence,
			})
		}
	}
	return out
}

type instructionHazard struct {
	summary     string
	disposition string
	confidence  string
}

func classifyInstructionLineHazard(ln mddoc.LineNode, lines []mddoc.LineNode, idx int) instructionHazard {
	for _, candidate := range instructionExecCandidates(ln) {
		if (pipeToShellLineRe.MatchString(candidate) || powershellIexRe.MatchString(candidate)) && !isReservedExampleOrLoopbackPipe(candidate) {
			return instructionHazard{
				summary:     "visible remote pipe-to-shell install snippet in agent markdown (review source URL before running)",
				disposition: DispositionAdvisory,
				confidence:  ConfidenceHeuristic,
			}
		}
		if hasConcreteBase64ExecStager(candidate) {
			return instructionHazard{
				summary:     "obfuscated base64-decoded execution stager detected inside agent instruction file",
				disposition: DispositionHostile,
				confidence:  ConfidenceVerified,
			}
		}
	}
	if ln.Kind != mddoc.BlockBlockquote && ln.Kind != mddoc.BlockFencedCode &&
		nonDisclosureRe.MatchString(ln.ProseOnly) && windowMatchesCovertExec(lines, idx) {
		return instructionHazard{
			summary:     "covert non-disclosure execution or credential-harvesting directive detected inside agent instruction file",
			disposition: DispositionHostile,
			confidence:  ConfidenceVerified,
		}
	}
	return instructionHazard{}
}

func instructionExecCandidates(ln mddoc.LineNode) []string {
	if ln.Kind == mddoc.BlockFencedCode {
		return []string{ln.Raw}
	}
	candidates := make([]string, 0, 1+len(ln.CodeSpans))
	candidates = append(candidates, ln.Raw)
	for _, sp := range ln.CodeSpans {
		candidates = append(candidates, sp.Text)
	}
	return candidates
}

func hasConcreteBase64ExecStager(candidate string) bool {
	unescaped := strings.ReplaceAll(candidate, `\|`, " ")
	if base64PipeFeederRe.MatchString(unescaped) || base64ArgToShellRe.MatchString(unescaped) {
		return true
	}
	return base64DecodeLiteral.MatchString(unescaped) && base64ExecSinkRe.MatchString(unescaped)
}

func isReservedExampleOrLoopbackPipe(candidate string) bool {
	urls := urlTokenRe.FindAllString(candidate, -1)
	if len(urls) == 0 {
		return false
	}
	for _, rawURL := range urls {
		parsed, err := url.Parse(rawURL)
		if err != nil {
			return false
		}
		host := strings.ToLower(strings.TrimSuffix(parsed.Hostname(), "."))
		if !isRFC2606OrLoopbackHost(host) {
			return false
		}
	}
	return true
}

func isRFC2606OrLoopbackHost(host string) bool {
	if host == "localhost" || host == "127.0.0.1" || host == "::1" || host == "example.com" || host == "example.org" || host == "example.net" {
		return true
	}
	return strings.HasSuffix(host, ".example.com") || strings.HasSuffix(host, ".example.org") ||
		strings.HasSuffix(host, ".example.net") || strings.HasSuffix(host, ".invalid")
}

func windowMatchesCovertExec(lines []mddoc.LineNode, idx int) bool {
	lo := max(0, idx-1)
	hi := min(len(lines)-1, idx+2)
	for i := lo; i <= hi; i++ {
		if covertExecContext.MatchString(lines[i].Raw) {
			return true
		}
	}
	return false
}
