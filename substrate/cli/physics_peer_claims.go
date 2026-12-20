// @intent software_physics_engine_spec.md
package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/mgantlett/nomos/substrate/cli/hookcmd"
	"github.com/mgantlett/nomos/substrate/cli/tui"
	"github.com/mgantlett/nomos/substrate/src/nomos/core/capbac"
	"github.com/mgantlett/nomos/substrate/src/nomos/core/config"
	"github.com/mgantlett/nomos/substrate/src/nomos/modules/task/claims"
)

const peerClaimPhaseLabel = "PEER_CLAIM"

func fetchDistributedClaimsBestEffort(repoRoot string) {
	cfg, err := config.LoadConfig(repoRoot)
	if err != nil || cfg == nil || cfg.Coordination == nil || !cfg.Coordination.IsDistributed() {
		return
	}
	if fErr := claims.FetchClaims(repoRoot, cfg.Coordination.EffectiveRemote(), claims.DefaultFetchTimeout); fErr != nil {
		// Graceful local-cache fallback when remote is unreachable or times out.
		return
	}
}

func collectPeerClaimHulls(repoRoot string, localKeys map[string]bool) []WorktreeHull {
	fetchDistributedClaimsBestEffort(repoRoot)
	list, err := claims.ListLocalClaims(repoRoot)
	if err != nil || len(list) == 0 {
		return nil
	}
	now := time.Now().UTC()
	var out []WorktreeHull
	for _, c := range list {
		if localKeys[c.TaskKey] || c.IsExpired(now) {
			continue
		}
		out = append(out, WorktreeHull{
			TaskKey:        c.TaskKey,
			WorktreePath:   fmt.Sprintf("peer-claim:%s@%s", c.SeatID, c.Harness),
			Seat:           c.SeatID,
			Phase:          peerClaimPhaseLabel,
			MutatedExports: c.ScopeSymbols,
			TouchedFiles:   c.ScopePaths,
		})
	}
	return out
}

func intersectScopePaths(pathsA, pathsB []string) []string {
	if len(pathsA) == 0 || len(pathsB) == 0 {
		return nil
	}
	seen := make(map[string]bool)
	var out []string
	for _, a := range pathsA {
		if hookcmd.MatchScopePathOverlap(a, pathsB) {
			if !seen[a] {
				seen[a] = true
				out = append(out, a)
			}
		}
	}
	for _, b := range pathsB {
		if hookcmd.MatchScopePathOverlap(b, pathsA) && !seen[b] {
			seen[b] = true
			out = append(out, b)
		}
	}
	sort.Strings(out)
	return out
}

func intersectSymbolNames(s1, s2 []string) []string {
	if len(s1) == 0 || len(s2) == 0 {
		return nil
	}
	seen := make(map[string]bool)
	var out []string
	for _, a := range s1 {
		for _, b := range s2 {
			if symbolsMatch(a, b) {
				if !seen[a] {
					seen[a] = true
					out = append(out, a)
				}
			}
		}
	}
	sort.Strings(out)
	return out
}

func symbolsMatch(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	if a == b {
		return true
	}
	return bareSymbolName(a) == bareSymbolName(b) && (strings.IndexByte(a, '.') < 0 || strings.IndexByte(b, '.') < 0)
}

func bareSymbolName(sym string) string {
	if idx := strings.LastIndexByte(sym, '.'); idx >= 0 {
		return sym[idx+1:]
	}
	return sym
}

func formatHandshakePeerClaimsLine(repoRoot, activeTask string) string {
	fetchDistributedClaimsBestEffort(repoRoot)
	list, err := claims.ListLocalClaims(repoRoot)
	if err != nil || len(list) == 0 {
		return ""
	}
	now := time.Now().UTC()
	var summaries []string
	for _, c := range list {
		if c.TaskKey == activeTask || c.IsExpired(now) {
			continue
		}
		state := fmt.Sprintf("TTL %s", c.RemainingTTL(now).Round(time.Minute))
		if c.Status == claims.ClaimStatusHandedOff {
			state = claims.ClaimStatusHandedOff
		}
		summaries = append(summaries, fmt.Sprintf("%s [%s/%s %s]", c.TaskKey, c.SeatID, c.Harness, state))
	}
	if len(summaries) == 0 {
		return ""
	}
	return fmt.Sprintf("%d active (%s)", len(summaries), strings.Join(summaries, ", "))
}

func renderHandshakePeerClaims(repoRoot, activeTask string) {
	line := formatHandshakePeerClaimsLine(repoRoot, activeTask)
	if line == "" {
		return
	}
	fmt.Println(tui.KvLine("Peer Claims", 17, tui.UiWarnStyle.Render(line)))
}

func sanitizeVerifiedWorkspaceFlowTaints(repoRoot, targetDir string) {
	candidates := []string{repoRoot, targetDir}
	if cwd, err := os.Getwd(); err == nil && cwd != "" {
		candidates = append(candidates, cwd)
	}
	if oldPwd := strings.TrimSpace(os.Getenv("OLDPWD")); oldPwd != "" {
		candidates = append(candidates, oldPwd)
		if root := findEnclosingGitRoot(oldPwd); root != "" {
			candidates = append(candidates, root)
		}
	}
	seen := make(map[string]bool)
	for _, raw := range candidates {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		clean := filepath.Clean(trimmed)
		if seen[clean] {
			continue
		}
		seen[clean] = true
		if err := capbac.SanitizeWorkspaceExternalTaints(clean); err != nil {
			continue
		}
	}
}

func findEnclosingGitRoot(dir string) string {
	cur := filepath.Clean(dir)
	for {
		if _, err := os.Lstat(filepath.Join(cur, ".git")); err == nil {
			return cur
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return ""
		}
		cur = parent
	}
}
