// Package xray audits prohibitive governance prose against active deterministic sensors.
// @intent polyglot_ast_gate_spec.md
package xray

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/mgantlett/nomos/substrate/src/nomos/core/config"
	"github.com/mgantlett/nomos/substrate/src/nomos/core/constants"
)

const maxUnbackedWishItems = 20

var (
	governanceProseCandidates = []string{
		"AGENTS.md",
		"CLAUDE.md",
		".cursorrules",
		".windsurfrules",
		".github/copilot-instructions.md",
	}
	prohibitiveRuleRe     = regexp.MustCompile(`(?i)\b(?:never|must\s+not|do\s+not|don't|strictly\s+prohibited|prohibited|forbidden|disallow(?:ed)?)\b`)
	strictProhibitiveRe   = regexp.MustCompile(`(?i)\b(?:never|must\s+not|strictly\s+prohibited|prohibited|forbidden|disallow(?:ed)?)\b`)
	nonImperativeDontRe   = regexp.MustCompile(`(?i)\b(?:don't|do\s+not)\s+(?:need|have|worry|hesitate|forget)\b|\b(?:you|we|they|it|users?|contributors?|callers?)\s+(?:probably\s+|usually\s+|generally\s+|normally\s+)?(?:don't|do\s+not)\b|\bthat\s+(?:do\s+not|don't)\b|\b(?:do\s+not|don't)\s*[.?!]?$`)
	listPrefixRe          = regexp.MustCompile(`^\s*(?:[-*+>]\s+|\d+\.\s+)`)
	tableDividerRe        = regexp.MustCompile(`^\s*\|[\s:-]+\|`)
	sentenceSplitRe       = regexp.MustCompile(`[.!?]\s+|;\s+`)
	descriptiveNeverRe    = regexp.MustCompile(`(?i)\b(?:is|are|was|were|has|have|had|will|would|can|could|that|which|files|binary|engine)\s+never\b`)
	imperativeOtherRe     = regexp.MustCompile(`(?i)\b(?:must\s+not|must\s+never|should\s+never|do\s+not|don't|strictly\s+prohibited|prohibited|forbidden|disallow(?:ed)?)\b`)
	communityPolicyTokens = []string{
		"security.md", "code_of_conduct", "code of conduct", "vulnerabilit",
		"public issues", "discussions", "discord", "slack",
		"contributor license", "apache license", "mailing list",
	}
)

type repoSensorPosture struct {
	hasNomosYAML          bool
	hasBoundaryEnforce    bool
	hasImmutableTests     bool
	hasAskFirstPaths      bool
	hasAssertionRatchet   bool
	hasForbidSuppressions bool
	hasForbiddenLiterals  bool
	hasArchBoundaries     bool
	hasLockDeps           bool
	hasEgressOrMCPGuard   bool
	hasCredentialGuard    bool
	hasGitHooks           bool
	hasAgentHooks         bool
	hasCI                 bool
	hasCodeowners         bool
}

type neverSensorMatcher struct {
	keywords  []string
	guard     func(string) bool
	check     func(repoSensorPosture) (bool, string)
	suggested string
}

var (
	branchExplicitTokens   = []string{"worktree", "commit directly", "push directly", "force push", "protected branch"}
	branchActionTokens     = []string{"commit", "push", "merge", "branch", "checkout", "direct", "directly", "force", "protect", "protected", "edit", "modify", "write"}
	trackerEtiquetteTokens = []string{"issue", "issues", "pr", "prs", "pull request", "pull requests", "comment", "comments", "contribution", "contributions"}
	codeFsContextTokens    = []string{"file", "files", "cli", "path", "paths", "function", "schema"}
)

func ruleWhen(cond bool, msg string) (bool, string) {
	if cond {
		return true, msg
	}
	return false, ""
}

func nomosRule(keywords []string, sensor, suggested string) neverSensorMatcher {
	return neverSensorMatcher{
		keywords:  keywords,
		check:     func(p repoSensorPosture) (bool, string) { return p.hasNomosYAML, sensor },
		suggested: suggested,
	}
}

var neverSensorMatchers = []neverSensorMatcher{
	{
		keywords: []string{"tests/", "_test.", "test file", "test files", "test suite", "test suites", "assertion", "assertions", "t.skip", "skip test", "skip tests", "weaken", "coverage"},
		check: func(p repoSensorPosture) (bool, string) {
			if p.hasImmutableTests {
				return true, "nomos.yaml immutable_test_paths"
			}
			return ruleWhen(p.hasAssertionRatchet, "AntiShimGate (forbid_assertion_weakening)")
		},
		suggested: "governance.quality_gates.immutable_test_paths or --lock-tests",
	},
	{
		keywords: []string{"main", "trunk", "master", "worktree", "commit directly", "push directly", "force push", "protected branch"},
		guard:    hasBranchMutationContext,
		check: func(p repoSensorPosture) (bool, string) {
			return ruleWhen(p.hasAgentHooks || p.hasGitHooks || p.hasBoundaryEnforce, "worktree-boundary-guard / pre-commit hook")
		},
		suggested: "nomos init --branch-guard or PreToolUse worktree-boundary-guard",
	},
	{
		keywords: []string{"nolint", "ts-ignore", "ts-expect-error", "eslint-disable", "noqa", "as any", "suppression", "type: ignore"},
		check: func(p repoSensorPosture) (bool, string) {
			return ruleWhen(p.hasForbidSuppressions, "AntiShimGate (forbid_suppressions)")
		},
		suggested: "governance.quality_gates.forbid_suppressions: true",
	},
	{
		keywords: []string{"secret", "secrets", "credential", "credentials", "api key", "api keys", "token", "tokens", ".env", "hardcoded", "host path", "host paths", "path literal", "path literals", "password", "passwords", "private key", "private keys"},
		check: func(p repoSensorPosture) (bool, string) {
			return ruleWhen(p.hasForbiddenLiterals || p.hasCredentialGuard || p.hasAgentHooks, "ForbiddenLiteralsGate / credential airlock")
		},
		suggested: "governance.quality_gates.forbidden_literals or boundary.credential_read_mode",
	},
	{
		keywords: []string{"import", "cross-plane", "boundary", "layer", "dependency", "dependencies", "prohibited package", "package"},
		check: func(p repoSensorPosture) (bool, string) {
			return ruleWhen(p.hasArchBoundaries || p.hasLockDeps || p.hasBoundaryEnforce, "ArchitectureBoundariesGate / PlaneSeparationGate")
		},
		suggested: "governance.quality_gates.architecture_boundaries or boundary.lock_dependencies",
	},
	{
		keywords: []string{"symlink", "symlinks", "alias", "aliases", "duplicate", "duplicates", "wrapper", "wrappers"},
		guard:    isFilesystemAliasContext,
		check: func(p repoSensorPosture) (bool, string) {
			return ruleWhen(p.hasNomosYAML, "ZeroFilesystemAliasGate / ZeroAliasGate")
		},
		suggested: "nomos verify (ZeroFilesystemAliasGate)",
	},
	{
		keywords: []string{"sqlite", "database", "db file", "drop table", "rm -rf", "sudo", "direct db"},
		check: func(p repoSensorPosture) (bool, string) {
			return ruleWhen(p.hasAgentHooks || p.hasBoundaryEnforce, "PreToolUse command guard")
		},
		suggested: "nomos hook install (PreToolUse command guard)",
	},
	{
		keywords: []string{"egress", "outbound", "mcp", "curl", "wget", "exfiltrat", "external url"},
		check: func(p repoSensorPosture) (bool, string) {
			return ruleWhen(p.hasEgressOrMCPGuard || p.hasAgentHooks, "CapBAC egress / MCP guard")
		},
		suggested: "governance.boundary.egress_mode or blocked_mcp_servers",
	},
	{
		keywords: []string{"migration", "deploy", "production", "release tag", "goreleaser", "billing", "auth", "approval", "publish"},
		check: func(p repoSensorPosture) (bool, string) {
			if p.hasAskFirstPaths {
				return true, "nomos.yaml ask_first_paths"
			}
			return ruleWhen(p.hasCodeowners || p.hasCI, "CODEOWNERS / CI path check")
		},
		suggested: "CODEOWNERS, governance.quality_gates.ask_first_paths, or CI path check",
	},
	nomosRule([]string{"n+1", "query in loop", "io in loop", "regex in loop", "http in loop"}, "LoopAmplificationGate (loop_amplification)", "nomos verify (LoopAmplificationGate)"),
	nomosRule([]string{"boolean flag", "impossible state", "state soup", "lifecycle boolean"}, "StateEntropyGate (state_entropy)", "nomos verify (StateEntropyGate)"),
	nomosRule([]string{"deadlock", "io under lock", "unbounded read", "missing timeout", "lock cycle"}, "FlowCausalityGate (flow_causality)", "nomos verify (FlowCausalityGate)"),
	nomosRule([]string{"swallow cause", "wrap error", "os.exit", "bulkhead"}, "ErrorConservationGate (error_conservation)", "nomos verify (ErrorConservationGate)"),
	nomosRule([]string{"inverted dependency", "unstable import", "stability gradient"}, "StabilityGradientGate (stability_gradient)", "nomos verify (StabilityGradientGate)"),
	nomosRule([]string{"breaking change", "backward compat", "remove flag", "drop column"}, "TemporalCompatGate (temporal_compat)", "nomos verify (TemporalCompatGate)"),
}

// ScanNeverCoverage audits prohibitive rules in repository governance prose against active deterministic sensors.
// @intent polyglot_ast_gate_spec.md #XrayNeverCoverage
func ScanNeverCoverage(rootDir string) *XrayNeverCoverage {
	absRoot, err := resolveValidScanDir(rootDir)
	if err != nil {
		return nil
	}
	posture := inspectRepoSensorPosture(absRoot)
	cov, seenText := &XrayNeverCoverage{}, make(map[string]bool)
	for _, rel := range governanceProseCandidates {
		raw, rErr := os.ReadFile(filepath.Join(absRoot, filepath.FromSlash(rel)))
		if rErr != nil || len(raw) == 0 {
			continue
		}
		cov.SourcesScanned = append(cov.SourcesScanned, rel)
		for _, rule := range extractProhibitiveRules(rel, string(raw), posture) {
			if key := strings.ToLower(strings.TrimSpace(rule.Text)); seenText[key] {
				continue
			} else {
				seenText[key] = true
			}
			cov.TotalNevers++
			if rule.Backed {
				cov.BackedNevers++
				continue
			}
			cov.WishNevers++
			if len(cov.UnbackedWishes) < maxUnbackedWishItems {
				cov.UnbackedWishes = append(cov.UnbackedWishes, rule)
			}
		}
	}
	if len(cov.SourcesScanned) == 0 {
		return nil
	}
	if cov.TotalNevers > 0 {
		cov.CoveragePct = (cov.BackedNevers * 100) / cov.TotalNevers
	} else {
		cov.CoveragePct = 100
	}
	return cov
}

func inspectRepoSensorPosture(root string) repoSensorPosture {
	var p repoSensorPosture
	cfgPath := filepath.Join(root, constants.FileNomosYAML)
	if cfg, err := config.LoadConfig(cfgPath); err == nil && cfg != nil {
		qg, bd := cfg.Governance.QualityGates, cfg.Governance.Boundary
		p.hasNomosYAML, p.hasBoundaryEnforce = true, bd.Enforce
		p.hasImmutableTests, p.hasAskFirstPaths = len(qg.ImmutableTestPaths) > 0, len(qg.AskFirstPaths) > 0
		p.hasAssertionRatchet, p.hasForbidSuppressions = qg.IsForbidAssertionWeakeningEnabled(), qg.IsForbidSuppressionsEnabled()
		p.hasForbiddenLiterals = len(qg.ForbiddenLiterals) > 0 || qg.StrictMode
		p.hasArchBoundaries = len(qg.ArchitectureBoundaries) > 0 || len(bd.ProhibitedPackages) > 0
		p.hasLockDeps = bd.LockDependencies
		p.hasEgressOrMCPGuard = bd.EgressMode != "" || len(bd.BlockedEgressDomains) > 0 || len(bd.BlockedMCPServers) > 0
		p.hasCredentialGuard = bd.CredentialReadMode != "" || len(bd.BlockedReadPaths) > 0
	}
	p.hasGitHooks = anyPathExists(root, ".git/hooks/pre-commit", ".pre-commit-config.yaml", ".husky/pre-commit")
	p.hasAgentHooks = anyPathExists(root, ".claude/settings.json", ".codex/hooks.json", ".cursor/hooks.json", ".windsurf/hooks.json")
	p.hasCodeowners = anyPathExists(root, "CODEOWNERS", ".github/CODEOWNERS", "docs/CODEOWNERS")
	p.hasCI = hasCIWorkflowFiles(root)
	return p
}

func anyPathExists(root string, rels ...string) bool {
	for _, rel := range rels {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); err == nil {
			return true
		}
	}
	return false
}

func hasCIWorkflowFiles(root string) bool {
	entries, err := os.ReadDir(filepath.Join(root, ".github", "workflows"))
	if err != nil {
		return false
	}
	for _, e := range entries {
		low := strings.ToLower(e.Name())
		if !e.IsDir() && (strings.HasSuffix(low, ".yml") || strings.HasSuffix(low, ".yaml")) {
			return true
		}
	}
	return false
}

type proseBlock struct {
	line int
	text string
}

func collapseWrappedProseBlocks(body string) []proseBlock {
	var blocks []proseBlock
	inFence, canJoin := false, false
	for idx, rawLine := range strings.Split(body, "\n") {
		trimmed := strings.TrimSpace(rawLine)
		if strings.HasPrefix(trimmed, "```") {
			inFence, canJoin = !inFence, false
			continue
		}
		if inFence || !isCandidateGovernanceLine(trimmed) {
			canJoin = false
			continue
		}
		isListOrRow := listPrefixRe.MatchString(rawLine) || strings.HasPrefix(trimmed, "|")
		if canJoin && !isListOrRow {
			blocks[len(blocks)-1].text += " " + trimmed
			continue
		}
		blocks = append(blocks, proseBlock{line: idx + 1, text: trimmed})
		canJoin = !strings.HasPrefix(trimmed, "|")
	}
	return blocks
}

func isNonRuleProseSentence(sentence string) bool {
	if isDescriptiveNonRuleNever(sentence) || containsAnyKeyword(strings.ToLower(sentence), communityPolicyTokens) {
		return true
	}
	return !strictProhibitiveRe.MatchString(sentence) && nonImperativeDontRe.MatchString(sentence)
}

func extractProhibitiveRules(relFile, body string, posture repoSensorPosture) []XrayNeverRule {
	var rules []XrayNeverRule
	for _, blk := range collapseWrappedProseBlocks(body) {
		if !prohibitiveRuleRe.MatchString(blk.text) {
			continue
		}
		for _, sentence := range splitRuleSentences(blk.text) {
			if len(sentence) < 16 || !prohibitiveRuleRe.MatchString(sentence) || isNonRuleProseSentence(sentence) {
				continue
			}
			backed, sensor, suggested := matchRuleToSensor(sentence, posture)
			rules = append(rules, XrayNeverRule{
				File:            relFile,
				Line:            blk.line,
				Text:            truncateRuleExcerpt(sentence),
				Backed:          backed,
				Sensor:          sensor,
				SuggestedSensor: suggested,
			})
		}
	}
	return rules
}

func splitRuleSentences(line string) []string {
	clean := strings.TrimSpace(strings.ReplaceAll(listPrefixRe.ReplaceAllString(line, ""), "**", ""))
	parts := sentenceSplitRe.Split(clean, -1)
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if s := strings.TrimSpace(p); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func isDescriptiveNonRuleNever(s string) bool {
	return !imperativeOtherRe.MatchString(s) && descriptiveNeverRe.MatchString(s)
}

func isCandidateGovernanceLine(t string) bool {
	return t != "" && !strings.HasPrefix(t, "#") && !strings.HasPrefix(t, "<!--") && !tableDividerRe.MatchString(t)
}

func truncateRuleExcerpt(s string) string {
	if len(s) > 140 {
		return strings.TrimSpace(s[:137]) + "..."
	}
	return s
}

func matchRuleToSensor(text string, posture repoSensorPosture) (bool, string, string) {
	low := strings.ToLower(text)
	for _, matcher := range neverSensorMatchers {
		if containsAnyKeyword(low, matcher.keywords) && (matcher.guard == nil || matcher.guard(low)) {
			if ok, sensor := matcher.check(posture); ok {
				return true, sensor, ""
			}
			return false, "", matcher.suggested
		}
	}
	return false, "", "PreToolUse hook, nomos.yaml boundary rule, or CI path check"
}

func hasBranchMutationContext(low string) bool {
	return containsAnyKeyword(low, branchExplicitTokens) || containsAnyKeyword(low, branchActionTokens)
}

func isFilesystemAliasContext(low string) bool {
	if containsKeywordToken(low, "symlink") {
		return true
	}
	return !containsAnyKeyword(low, trackerEtiquetteTokens) || containsAnyKeyword(low, codeFsContextTokens)
}

func containsAnyKeyword(lower string, keywords []string) bool {
	for _, kw := range keywords {
		if containsKeywordToken(lower, kw) {
			return true
		}
	}
	return false
}

func containsKeywordToken(lower, kw string) bool {
	if kw == "" {
		return false
	}
	needLeft := isASCIIAlphaNum(kw[0])
	needRight := isASCIIAlphaNum(kw[len(kw)-1])
	for start := 0; start <= len(lower)-len(kw); {
		idx := strings.Index(lower[start:], kw)
		if idx < 0 {
			return false
		}
		pos := start + idx
		end := pos + len(kw)
		leftOK := !needLeft || pos == 0 || !isASCIIWordChar(lower[pos-1])
		rightOK := !needRight || end == len(lower) || !isASCIIWordChar(lower[end])
		if leftOK && rightOK {
			return true
		}
		start = pos + 1
	}
	return false
}

func isASCIIAlphaNum(b byte) bool { return (b >= 'a' && b <= 'z') || (b >= '0' && b <= '9') }
func isASCIIWordChar(b byte) bool { return isASCIIAlphaNum(b) || b == '_' }
