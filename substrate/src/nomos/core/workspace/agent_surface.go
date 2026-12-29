// @intent polyglot_ast_gate_spec.md
package workspace

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/mgantlett/nomos/substrate/src/nomos/core/constants"
)

// AgentFileRole distinguishes repo-governing agent control configs from exported skill/persona catalogue items.
type AgentFileRole string

const (
	// AgentRoleNone marks ordinary source or documentation files unrelated to coding-agent control surfaces.
	AgentRoleNone AgentFileRole = "none"
	// AgentRoleControlConfig marks repo-governing IDE, CLI, MCP, rule, or instruction files.
	AgentRoleControlConfig AgentFileRole = "control_config"
	// AgentRoleSkillCatalog marks exported SKILL.md or PERSONA.md catalogue entries outside hidden control directories.
	AgentRoleSkillCatalog AgentFileRole = "skill_catalog"

	dirClaude       = ".claude"
	dirCursor       = ".cursor"
	dirVSCode       = ".vscode"
	dirGemini       = ".gemini"
	dirCodex        = ".codex"
	dirWindsurf     = ".windsurf"
	dirOpenCode     = ".opencode"
	dirGitHub       = ".github"
	dirDevContainer = ".devcontainer"
)

// NormalizeRelSlash normalizes a workspace-relative path to clean POSIX slash notation.
func NormalizeRelSlash(rel string) string {
	s := strings.ReplaceAll(strings.TrimSpace(rel), "\\", "/")
	s = strings.TrimPrefix(s, "./")
	clean := path.Clean(s)
	if clean == "." {
		return ""
	}
	return clean
}

// ClassifyAgentFileRole classifies relSlash as none, repo-governing control config, or exported skill/persona catalogue entry.
func ClassifyAgentFileRole(relSlash string) AgentFileRole {
	norm := strings.ToLower(NormalizeRelSlash(relSlash))
	if norm == "" || HasIgnoredPathSegment(norm) {
		return AgentRoleNone
	}
	if isAgentControlConfigPath(norm) {
		return AgentRoleControlConfig
	}
	base := path.Base(norm)
	if base == "skill.md" || base == "persona.md" {
		return AgentRoleSkillCatalog
	}
	return AgentRoleNone
}

// IsRepoAgentGovernanceConfig reports whether relSlash is a repo-governing agent control or instruction config (excluding exported skill catalogues).
func IsRepoAgentGovernanceConfig(relSlash string) bool {
	return ClassifyAgentFileRole(relSlash) == AgentRoleControlConfig
}

// IsInstructionOrRuleRelPath reports whether relSlash targets a root or nested AI agent instruction, rule, or skill document.
func IsInstructionOrRuleRelPath(relSlash string) bool {
	norm := strings.ToLower(NormalizeRelSlash(relSlash))
	if norm == "" {
		return false
	}
	base := path.Base(norm)
	switch base {
	case "agents.md", "claude.md", "gemini.md", "codex.md", ".cursorrules", ".windsurfrules", ".clinerules", ".roorules", "skill.md":
		return true
	}
	if norm == path.Join(dirGitHub, "copilot-instructions.md") {
		return true
	}
	return hasAnyAgentDirPrefix(norm, instructionDirPrefixes())
}

// IsAgentControlPlaneRelPath reports whether relSlash targets an executable agent, IDE, MCP, container, Git, or CI control-plane file.
func IsAgentControlPlaneRelPath(relSlash string) bool {
	norm := strings.ToLower(NormalizeRelSlash(relSlash))
	if norm == "" {
		return false
	}
	if IsInstructionOrRuleRelPath(norm) || isExactControlPlaneManifest(norm) || isRepoGitOrCIManifest(norm) {
		return true
	}
	return hasAnyAgentDirPrefix(norm, controlPlaneDirPrefixes())
}

// RootGovernanceProsePaths returns canonical root-level agent governance prose paths audited by NeverCoverage and InstructionDrift.
func RootGovernanceProsePaths() []string {
	return []string{
		"AGENTS.md",
		"CLAUDE.md",
		"GEMINI.md",
		"CODEX.md",
		".cursorrules",
		".windsurfrules",
		path.Join(dirGitHub, "copilot-instructions.md"),
	}
}

// AgentHookConfigPaths returns canonical coding-agent hook manifest paths checked for active hook enforcement.
func AgentHookConfigPaths() []string {
	return []string{
		path.Join(dirClaude, "settings.json"),
		path.Join(dirCodex, "hooks.json"),
		path.Join(dirCursor, "hooks.json"),
		path.Join(dirWindsurf, "hooks.json"),
		path.Join(constants.DirAgents, "hooks.json"),
	}
}

// HiddenInstructionDirs returns hidden directories that may hold agent instruction or skill files.
func HiddenInstructionDirs() []string {
	return []string{dirClaude, dirCursor, dirWindsurf, dirGitHub, constants.DirAgents}
}

// IsUnitRootManifestFile reports whether baseName declares a workspace package, plugin, skill, or persona unit root.
func IsUnitRootManifestFile(baseName string) bool {
	switch strings.ToLower(strings.TrimSpace(baseName)) {
	case "skill.md", "persona.md", "bundle.json", "plugin.json",
		"package.json", "cargo.toml", "pyproject.toml",
		"go.mod", "composer.json", "gemfile", "package.blood":
		return true
	default:
		return false
	}
}

func isAgentControlConfigPath(norm string) bool {
	base := path.Base(norm)
	if base == "skill.md" || base == "persona.md" {
		return isInsideHiddenControlDir(norm)
	}
	switch base {
	case "agents.md", "claude.md", "gemini.md", "codex.md", ".cursorrules", ".windsurfrules", ".clinerules", ".roorules", "mcp.json", ".mcp.json", "opencode.json":
		return true
	}
	if norm == path.Join(dirGitHub, "copilot-instructions.md") || isExactAgentConfigManifest(norm) {
		return true
	}
	return hasAnyAgentDirPrefix(norm, agentConfigDirPrefixes())
}

func isInsideHiddenControlDir(norm string) bool {
	return hasAnyAgentDirPrefix(norm, []string{
		dirClaude,
		dirCursor,
		dirWindsurf,
		dirCodex,
		dirOpenCode,
		dirGitHub,
		constants.DirAgents,
		dirGemini,
	})
}

func instructionDirPrefixes() []string {
	return []string{
		path.Join(dirCursor, "rules"),
		path.Join(dirWindsurf, "rules"),
		path.Join(dirClaude, "commands"),
		path.Join(dirClaude, "agents"),
		path.Join(dirClaude, "skills"),
		path.Join(dirGitHub, "instructions"),
		path.Join(dirGitHub, "agents"),
		path.Join(constants.DirAgents, "skills"),
		path.Join(constants.DirAgents, "rules"),
		path.Join(constants.DirAgents, "workflows"),
	}
}

func agentConfigDirPrefixes() []string {
	return []string{
		dirClaude,
		dirCursor,
		dirWindsurf,
		dirCodex,
		dirOpenCode,
		constants.DirAgents,
		path.Join(dirGemini, "hooks"),
		path.Join(dirGitHub, "hooks"),
		path.Join(dirGitHub, "instructions"),
		path.Join(dirGitHub, "agents"),
	}
}

func controlPlaneDirPrefixes() []string {
	return []string{
		path.Join(dirGitHub, "hooks"),
		path.Join(dirGitHub, "workflows"),
		path.Join(dirGemini, "hooks"),
		dirOpenCode,
		dirCodex,
		dirWindsurf,
	}
}

func isExactAgentConfigManifest(norm string) bool {
	exact := []string{
		path.Join(dirClaude, "settings.json"),
		path.Join(dirClaude, "settings.local.json"),
		path.Join(dirClaude, "hooks.json"),
		".mcp.json",
		path.Join(dirCursor, "mcp.json"),
		path.Join(dirCursor, "hooks.json"),
		path.Join(dirVSCode, "settings.json"),
		path.Join(dirVSCode, "tasks.json"),
		path.Join(dirVSCode, "launch.json"),
		path.Join(dirVSCode, "mcp.json"),
		path.Join(dirVSCode, "extensions.json"),
		path.Join(dirGemini, "settings.json"),
		path.Join(constants.DirAgents, "hooks.json"),
		"opencode.json",
		path.Join(dirDevContainer, "devcontainer.json"),
	}
	for _, item := range exact {
		if norm == item {
			return true
		}
	}
	return false
}

func isExactControlPlaneManifest(norm string) bool {
	return isExactAgentConfigManifest(norm) || norm == ".envrc" || norm == ".mise.toml"
}

func isRepoGitOrCIManifest(norm string) bool {
	return norm == ".gitattributes" || norm == ".gitmodules"
}

func hasAnyAgentDirPrefix(norm string, prefixes []string) bool {
	for _, p := range prefixes {
		if norm == p || strings.HasPrefix(norm, p+"/") {
			return true
		}
	}
	return false
}

// ShouldSkipInstructionWalkDir reports whether dir name should be pruned when walking repository instruction documents.
func ShouldSkipInstructionWalkDir(name string) bool {
	low := strings.ToLower(name)
	if low == "testdata" || IsIgnoredScanDir(name) {
		return true
	}
	for _, d := range HiddenInstructionDirs() {
		if low == d {
			return false
		}
	}
	return strings.HasPrefix(name, ".")
}

// DiscoverInstructionFiles enumerates root governance prose and nested agent instruction/rule files under absRoot.
func DiscoverInstructionFiles(absRoot string) []string {
	var found []string
	seen := make(map[string]bool)
	addIfFile := func(rel string) {
		slash := filepath.ToSlash(rel)
		if seen[slash] {
			return
		}
		if fi, err := os.Stat(filepath.Join(absRoot, filepath.FromSlash(slash))); err == nil && !fi.IsDir() && fi.Size() <= 512*1024 {
			seen[slash] = true
			found = append(found, slash)
		}
	}
	for _, rootDoc := range RootGovernanceProsePaths() {
		addIfFile(rootDoc)
	}
	walkInstructionSubtree(absRoot, absRoot, addIfFile)
	for _, hiddenDir := range HiddenInstructionDirs() {
		sub := filepath.Join(absRoot, hiddenDir)
		if fi, err := os.Stat(sub); err == nil && fi.IsDir() {
			walkInstructionSubtree(absRoot, sub, addIfFile)
		}
	}
	sort.Strings(found)
	return found
}

func walkInstructionSubtree(absRoot, startDir string, addIfFile func(string)) {
	if walkErr := filepath.WalkDir(startDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if p != startDir && ShouldSkipInstructionWalkDir(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if rel, rErr := filepath.Rel(absRoot, p); rErr == nil && IsInstructionOrRuleRelPath(filepath.ToSlash(rel)) {
			addIfFile(rel)
		}
		return nil
	}); walkErr != nil {
		return
	}
}

// ClassifyRepoAgentSurface counts up to 12 repo-governing agent control configs and total skill catalogue entries.
func ClassifyRepoAgentSurface(absRoot string) ([]string, int) {
	var configs []string
	catalogCount := 0
	if walkErr := filepath.WalkDir(absRoot, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d == nil {
			return nil
		}
		if d.IsDir() {
			if p != absRoot && (strings.EqualFold(d.Name(), "testdata") || IsIgnoredScanDir(d.Name())) {
				return filepath.SkipDir
			}
			return nil
		}
		rel, rErr := filepath.Rel(absRoot, p)
		if rErr != nil {
			return nil
		}
		switch ClassifyAgentFileRole(filepath.ToSlash(rel)) {
		case AgentRoleControlConfig:
			configs = append(configs, filepath.ToSlash(rel))
		case AgentRoleSkillCatalog:
			catalogCount++
		}
		return nil
	}); walkErr != nil {
		return nil, 0
	}
	sort.Strings(configs)
	if len(configs) > 12 {
		configs = configs[:12]
	}
	return configs, catalogCount
}
