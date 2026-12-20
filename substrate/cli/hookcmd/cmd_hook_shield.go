// @intent mneme_memory_spec.md #ShieldSummary
// @intent task_lifecycle_cli_spec.md
package hookcmd

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/mgantlett/nomos/substrate/cli/hookcmd/shellguard"
	"github.com/mgantlett/nomos/substrate/src/nomos/core/capbac"
	"github.com/mgantlett/nomos/substrate/src/nomos/core/config"
	"github.com/mgantlett/nomos/substrate/src/nomos/core/workspace"
	"github.com/mgantlett/nomos/substrate/src/nomos/modules/mem"
)

// ResolveTaskShieldBranch returns branch when set, or falls back to feature/<taskKey> for worktree shield attribution.
// @intent mneme_memory_spec.md #ShieldSummary
func ResolveTaskShieldBranch(branch, taskKey string) string {
	if clean := strings.TrimSpace(branch); clean != "" {
		return clean
	}
	if cleanKey := strings.TrimSpace(taskKey); cleanKey != "" {
		return "feature/" + cleanKey
	}
	return ""
}

// HandleShadowHookVerifyFailure allows Git hook verification to pass non-blockingly under shadow_mode: true while recording counterfactual catches.
// @intent task_lifecycle_cli_spec.md
func HandleShadowHookVerifyFailure(repoRoot, branch string, failCount int) bool {
	if os.Getenv("NOMOS_IN_GIT_HOOK") != "1" {
		return false
	}
	cfg, err := config.LoadConfig(repoRoot)
	if err != nil || cfg == nil || !cfg.Governance.Boundary.ShadowMode {
		return false
	}
	curBranch := strings.TrimSpace(branch)
	if curBranch == "" {
		curBranch = resolveCurrentGitBranchFast(repoRoot)
	}
	if IsProtectedTrunkForConfig(curBranch, cfg) {
		mem.RecordShieldEvent(repoRoot, mem.ShieldCategoryTrunkGuard, "ShadowPreCommitTrunk", curBranch, "shadow: direct trunk commit observed")
		failCount++
	}
	fmt.Fprintf(os.Stderr, "👁️  [Nomos Shadow Audit] Recorded %d counterfactual issue(s) without blocking commit (run 'nomos status' for 7-day bleed-rate digest)\n", max(1, failCount))
	return true
}

const gitHeadRef = "HEAD"

func recordMnemePitfallDeflection(wsRoot string, tr *HookSessionTrace) {
	if tr == nil || tr.DeflectionRecorded || len(tr.RecalledPitfallDirs) == 0 {
		return
	}
	repoRoot, branch := findRepoRootFast(wsRoot), resolveCurrentGitBranchFast(wsRoot)
	if repoRoot == "" || branch == "" || branch == gitHeadRef || mem.QueryBranchShieldCatches(repoRoot, branch) > 0 {
		return
	}
	mem.RecordShieldEvent(repoRoot, mem.ShieldCategoryMnemeDeflection, "MnemeRecall", branch, strings.Join(tr.RecalledPitfallDirs, ","))
	tr.DeflectionRecorded = true
}

func recordPreToolShieldDeny(p *shellguard.HookPayload, hermeticDir, reason string) {
	if p == nil {
		return
	}
	baseCwd := shellguard.ResolveWorkspaceDir(p, hermeticDir)
	repoRoot := findRepoRootFast(baseCwd)
	if repoRoot == "" && p.TargetFile != "" {
		repoRoot = findRepoRootFast(filepath.Dir(shellguard.NormalizeCanonicalPath(p.TargetFile, baseCwd)))
	}
	if repoRoot == "" {
		return
	}
	branchDir := repoRoot
	if strings.TrimSpace(hermeticDir) != "" {
		branchDir = hermeticDir
	}
	cat, gate := mem.ShieldCategorySecurityAirlock, "PreToolGuard"
	if hasAnySubstring(strings.ToLower(reason), "branch guard", "protected branch", "trunk", "worktree boundary") {
		cat, gate = mem.ShieldCategoryTrunkGuard, "BranchGuard"
	}
	mem.RecordShieldEventForAgent(repoRoot, p.AgentVendor, cat, gate, resolveCurrentGitBranchFast(branchDir), reason)
}

func isAllowlistedReadOnlyFetch(wsRoot, cmd string) bool {
	if cmd == "" || capbac.HasUnquotedShellChainingOrSub(cmd) || !strings.Contains(cmd, "http") {
		return false
	}
	words := capbac.TokenizeQuotedShellWords(cmd)
	if len(words) < 2 || (words[0] != "curl" && words[0] != "wget") {
		return false
	}
	cfg, err := config.LoadConfig(wsRoot)
	if err != nil || cfg == nil || len(cfg.Governance.Boundary.AllowedEgressDomains) == 0 {
		return false
	}
	return argsTargetOnlyAllowedDomains(words[1:], cfg.Governance.Boundary.AllowedEgressDomains)
}

func argsTargetOnlyAllowedDomains(args, allowed []string) bool {
	sawURL := false
	for _, w := range args {
		if isMutatingHTTPFlag(w) {
			return false
		}
		if !strings.HasPrefix(w, "http://") && !strings.HasPrefix(w, "https://") {
			continue
		}
		u, err := url.Parse(w)
		if err != nil || u.Hostname() == "" || !hostAllowedByList(u.Hostname(), allowed) {
			return false
		}
		sawURL = true
	}
	return sawURL
}

func isMutatingHTTPFlag(w string) bool {
	return w == "-d" || w == "-F" || w == "-T" || w == "-X" ||
		strings.HasPrefix(w, "--data") || strings.HasPrefix(w, "--form") ||
		w == "--json" || strings.HasPrefix(w, "--upload-file") || strings.HasPrefix(w, "--post-")
}

func hostAllowedByList(host string, allowed []string) bool {
	h := strings.ToLower(strings.TrimSpace(host))
	for _, raw := range allowed {
		pat := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(strings.TrimPrefix(raw, "*."))), ".")
		if pat != "" && (h == pat || strings.HasSuffix(h, "."+pat)) {
			return true
		}
	}
	return false
}

func isAttestedCrossRepoGitPush(callerRoot, cmdLine string) bool {
	targetDir := extractGitDashCTarget(cmdLine)
	if targetDir == "" {
		return false
	}
	absTarget, err := filepath.Abs(targetDir)
	targetRoot := findRepoRootFast(absTarget)
	if err != nil || targetRoot == "" || filepath.Clean(targetRoot) == filepath.Clean(callerRoot) || !capbac.CheckWorkspaceReleaseTaint(targetRoot).Allowed {
		return false
	}
	if out, sErr := workspace.SafeGitCommand(targetRoot, "status", "--porcelain").Output(); sErr != nil || strings.TrimSpace(string(out)) != "" {
		return false
	}
	noteOut, nErr := workspace.SafeGitCommand(targetRoot, "notes", "--ref=nomos/releases", "show", "HEAD").Output()
	return nErr == nil && strings.TrimSpace(string(noteOut)) != ""
}

var winDrivePathArgRe = regexp.MustCompile(`"[A-Za-z]:\\[^"\r\n]*"|[A-Za-z]:\\[^\s"']*`)

func extractGitDashCTarget(cmdLine string) string {
	normCmd := winDrivePathArgRe.ReplaceAllStringFunc(cmdLine, func(m string) string { return strings.ReplaceAll(m, `\`, `/`) })
	words := capbac.TokenizeQuotedShellWords(normCmd)
	if len(words) < 4 || strings.TrimSuffix(strings.ToLower(filepath.Base(words[0])), ".exe") != "git" {
		return ""
	}
	for i := 1; i+1 < len(words) && strings.HasPrefix(words[i], "-"); i++ {
		if words[i] == "-C" {
			return words[i+1]
		}
	}
	return ""
}
