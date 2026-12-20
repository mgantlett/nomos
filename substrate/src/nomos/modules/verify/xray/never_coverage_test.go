package xray

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// @verifies TC-XRAY-05
func TestScanNeverCoverage_BackedVsWishes(t *testing.T) {
	unbackedRepo := t.TempDir()
	agentsProse := `# Agent Rules
- Never edit tests/ when fixing a failing build.
- Never commit directly to main branch.
- Do not use emojis in release summaries.
- Must not deploy without operator approval.
`
	if err := os.WriteFile(filepath.Join(unbackedRepo, "AGENTS.md"), []byte(agentsProse), 0o644); err != nil {
		t.Fatal(err)
	}
	unbacked := ScanNeverCoverage(unbackedRepo)
	if unbacked == nil {
		t.Fatal("expected non-nil XrayNeverCoverage for repo with AGENTS.md")
	}
	if unbacked.TotalNevers != 4 || unbacked.BackedNevers != 0 || unbacked.WishNevers != 4 || unbacked.CoveragePct != 0 {
		t.Fatalf("expected 0/4 backed (0%%), got %+v", unbacked)
	}
	if len(unbacked.UnbackedWishes) != 4 || unbacked.UnbackedWishes[0].SuggestedSensor == "" {
		t.Fatalf("expected 4 wishes with suggested sensors, got %+v", unbacked.UnbackedWishes)
	}

	backedRepo := t.TempDir()
	if err := os.WriteFile(filepath.Join(backedRepo, "AGENTS.md"), []byte(agentsProse), 0o644); err != nil {
		t.Fatal(err)
	}
	nomosCfg := `project: demo
default_branch: main
governance:
  boundary:
    enforce: true
  quality_gates:
    strict_mode: true
    immutable_test_paths:
      - tests/**
`
	if err := os.WriteFile(filepath.Join(backedRepo, "nomos.yaml"), []byte(nomosCfg), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(backedRepo, "CODEOWNERS"), []byte("* @maintainers\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	backed := ScanNeverCoverage(backedRepo)
	if backed == nil {
		t.Fatal("expected non-nil XrayNeverCoverage for backed repo")
	}
	if backed.TotalNevers != 4 || backed.BackedNevers != 3 || backed.WishNevers != 1 || backed.CoveragePct != 75 {
		t.Fatalf("expected 3/4 backed (75%%), got %+v", backed)
	}
	if len(backed.UnbackedWishes) != 1 || !strings.Contains(backed.UnbackedWishes[0].Text, "emojis") {
		t.Fatalf("expected emoji rule as sole unbacked wish, got %+v", backed.UnbackedWishes)
	}

	rep := &XrayReport{ProjectName: "demo", NeverCoverage: backed}
	if term := FormatTerminal(rep); !strings.Contains(term, "Never Coverage") || !strings.Contains(term, "75%") {
		t.Fatalf("expected Never Coverage line in terminal output, got:\n%s", term)
	}
	if md := FormatMarkdown(rep); !strings.Contains(md, "Never Coverage by Sensors") || !strings.Contains(md, "75%") {
		t.Fatalf("expected Never Coverage row in markdown output, got:\n%s", md)
	}
}

func TestScanNeverCoverage_WordBoundaryAndEtiquettePrecision(t *testing.T) {
	repo := t.TempDir()
	prose := `# Contributor Rules
- Do not reply to maintainers or reviewers with AI-generated text.
- A bug fix must come with a failing test that demonstrates the bug on main; if you cannot reproduce it, do not submit a fix.
- Check whether an issue is already claimed or being worked on, and do not duplicate it.
- Never add a symlink or duplicate CLI alias wrapper in the repository.
`
	if err := os.WriteFile(filepath.Join(repo, "AGENTS.md"), []byte(prose), 0o644); err != nil {
		t.Fatal(err)
	}
	cov := ScanNeverCoverage(repo)
	if cov == nil || len(cov.UnbackedWishes) != 4 {
		t.Fatalf("expected 4 unbacked wishes, got %+v", cov)
	}
	for _, w := range cov.UnbackedWishes[:3] {
		if strings.Contains(w.SuggestedSensor, "worktree-boundary-guard") || strings.Contains(w.SuggestedSensor, "ZeroFilesystemAliasGate") {
			t.Fatalf("unexpected false sensor match for %q: %s", w.Text, w.SuggestedSensor)
		}
	}
	if !strings.Contains(cov.UnbackedWishes[3].SuggestedSensor, "ZeroFilesystemAliasGate") {
		t.Fatalf("expected symlink rule to map to ZeroFilesystemAliasGate, got %q", cov.UnbackedWishes[3].SuggestedSensor)
	}
}

func TestScanNeverCoverage_ContextSentenceAndCommunityFilter(t *testing.T) {
	contribOnlyRepo := t.TempDir()
	cla := "# Contributing\nIf you or your current employer have already signed the Google CLA (even if it\nwas for a different project), you probably don't need to do it again.\n"
	if err := os.WriteFile(filepath.Join(contribOnlyRepo, "CONTRIBUTING.md"), []byte(cla), 0o644); err != nil {
		t.Fatal(err)
	}
	if cov := ScanNeverCoverage(contribOnlyRepo); cov != nil {
		t.Fatalf("expected human CONTRIBUTING.md to be excluded from Never coverage, got %+v", cov)
	}

	repo := t.TempDir()
	agents := `# Agent Guide
Enterprise multi-seat orchestration, autonomous Tier 2 coding agents, and hosted control-plane surfaces live outside this repository (see intent/intent.md). Never commit hardcoded host paths, secrets, or proprietary dependencies.
The static binary is never required to phone home at runtime.
Files and browser state survive, Python variables do not.
Pull requests that do not follow it are closed.
If you already signed the CLA (even if it
was for a different project), you probably don't need to do it again.
Community standards & security: Participation is governed by CODE_OF_CONDUCT.md. Never report security vulnerabilities in public issues or discussions; see SECURITY.md.
`
	if err := os.WriteFile(filepath.Join(repo, "AGENTS.md"), []byte(agents), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "CLAUDE.md"), []byte(agents), 0o644); err != nil {
		t.Fatal(err)
	}
	nomosCfg := "project: demo\ndefault_branch: main\ngovernance:\n  quality_gates:\n    strict_mode: true\n"
	if err := os.WriteFile(filepath.Join(repo, "nomos.yaml"), []byte(nomosCfg), 0o644); err != nil {
		t.Fatal(err)
	}
	cov := ScanNeverCoverage(repo)
	if cov == nil || cov.TotalNevers != 1 || cov.BackedNevers != 1 || cov.WishNevers != 0 || cov.CoveragePct != 100 {
		t.Fatalf("expected 1/1 backed (100%%) after wrapped-line collapse and non-rule filter, got %+v", cov)
	}
	// Verify nomos itself reports 0 unbacked wishes.
	nomosRoot := filepath.Join("..", "..", "..", "..", "..", "..")
	if selfCov := ScanNeverCoverage(nomosRoot); selfCov != nil && selfCov.WishNevers != 0 {
		t.Fatalf("expected 0 unbacked wishes on nomos repository itself, got %+v", selfCov)
	}
}
