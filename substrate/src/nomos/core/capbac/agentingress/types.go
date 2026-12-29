// Package agentingress implements offline Law 7 static scanners for AI coding-agent
// supply-chain manifests, stealth Unicode payloads, Git config traps, and CI prompt injection.
// @intent nomos_hermetic_worktree_spec.md #AgentIngressFinding
package agentingress

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"github.com/mgantlett/nomos/substrate/src/nomos/core/workspace"
)

const (
	// RuleStealthUnicode identifies steganographic Unicode Tags, BiDi overrides, zero-width invisibles, and GlassWorm Variation Selectors.
	RuleStealthUnicode = "ASC-UNI-01"
	// RuleAgentConfig identifies unpinned 8-agent auto-exec hooks, folderOpen tasks, auth/base-URL redirects, and approval bypasses.
	RuleAgentConfig = "ASC-CFG-01"
	// RuleGitTrap identifies hostile .gitmodules carriage-return/symlink traps and unpinned non-LFS .gitattributes filter drivers.
	RuleGitTrap = "ASC-GIT-01"
	// RuleCITrap identifies PromptPwnd untrusted GitHub event interpolations inside AI agent CI workflows.
	RuleCITrap = "ASC-CI-01"
	// RuleInstructionPayload identifies covert HTML-comment prompt injections, untrusted pipe-to-shell loaders, base64 exec stagers, and non-disclosure directives in agent markdown files.
	RuleInstructionPayload = "ASC-INS-01"

	// DispositionHostile marks verified hostile ingress findings that penalize HangoverScore and trigger alerts.
	DispositionHostile = "hostile"
	// DispositionAdvisory marks non-hostile review-surface findings (such as audited clean repo-local hooks).
	DispositionAdvisory = "advisory"
	// ConfidenceVerified marks findings corroborated by structural/deterministic evidence.
	ConfidenceVerified = "verified"
	// ConfidenceHeuristic marks lower-confidence findings that surface as advisories on cold scans.
	ConfidenceHeuristic = "heuristic"

	dirClaude       = ".claude"
	dirCursor       = ".cursor"
	dirVSCode       = ".vscode"
	dirGemini       = ".gemini"
	dirCodex        = ".codex"
	dirWindsurf     = ".windsurf"
	dirOpenCode     = ".opencode"
	dirAgents       = ".agents"
	dirGitHub       = ".github"
	dirDevContainer = ".devcontainer"
)

// AgentIngressFinding reports one deterministic Law 7 agent supply-chain finding (#AgentIngressFinding).
// @intent nomos_hermetic_worktree_spec.md #AgentIngressFinding
type AgentIngressFinding struct {
	RuleID      string `json:"rule_id"`
	File        string `json:"file"`
	Line        int    `json:"line"`
	Summary     string `json:"summary"`
	Remedy      string `json:"remedy"`
	SHA256      string `json:"sha256,omitempty"`
	Disposition string `json:"disposition,omitempty"`
	Confidence  string `json:"confidence,omitempty"`
}

// IsHostile reports whether f represents a hostile verified supply-chain finding rather than a review advisory.
func (f AgentIngressFinding) IsHostile() bool {
	if f.Disposition == DispositionAdvisory || f.Confidence == ConfidenceHeuristic {
		return false
	}
	if f.Disposition == DispositionHostile {
		return true
	}
	return !strings.HasPrefix(f.Summary, repoLocalHookSummaryPrefix)
}

// ComputeSHA256Hex computes the lowercase 64-character SHA-256 hex digest of data (@intent nomos_hermetic_worktree_spec.md #AgentIngressFinding).
func ComputeSHA256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// NormalizeRelSlash normalizes a workspace-relative path to clean POSIX slash notation (@intent nomos_hermetic_worktree_spec.md #AgentIngressFinding).
func NormalizeRelSlash(rel string) string {
	return workspace.NormalizeRelSlash(rel)
}

// IsInstructionOrRuleRelPath reports whether relSlash targets a root or nested AI agent instruction or rule document (@intent nomos_hermetic_worktree_spec.md #AgentIngressFinding).
func IsInstructionOrRuleRelPath(relSlash string) bool {
	return workspace.IsInstructionOrRuleRelPath(relSlash)
}

// IsAgentControlPlaneRelPath reports whether relSlash targets an executable agent, IDE, MCP, container, Git, or CI control-plane file (@intent nomos_hermetic_worktree_spec.md #AgentIngressFinding).
func IsAgentControlPlaneRelPath(relSlash string) bool {
	return workspace.IsAgentControlPlaneRelPath(relSlash)
}

func isPinnedDigest(relSlash string, data []byte, pins map[string]string) bool {
	if len(pins) == 0 {
		return false
	}
	norm := NormalizeRelSlash(relSlash)
	expected := strings.ToLower(strings.TrimSpace(pins[norm]))
	if expected == "" {
		for k, v := range pins {
			if strings.EqualFold(NormalizeRelSlash(k), norm) {
				expected = strings.ToLower(strings.TrimSpace(v))
				break
			}
		}
	}
	if expected == "" {
		return false
	}
	return expected == ComputeSHA256Hex(data)
}
