package sensorsummary

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mgantlett/nomos/substrate/src/nomos/core/constants"
)

func writeTestFile(t *testing.T, root, rel, content string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
		t.Fatalf("mkdir %s: %v", rel, err)
	}
	if err := os.WriteFile(full, []byte(content), 0644); err != nil {
		t.Fatalf("write %s: %v", rel, err)
	}
}

// @verifies TC-XRAY-06
func TestScanRepoInstructionDriftDetectsPathsScriptsAndSymbols(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, root, "pkg/auth/verify.go", "package auth\n\nfunc VerifyToken(tok string) bool { return tok != \"\" }\n")
	writeTestFile(t, root, "package.json", `{"name":"demo","scripts":{"build":"tsc","lint":"eslint ."}}`)
	writeTestFile(t, root, "Makefile", "build:\n\tgo build ./...\n")
	writeTestFile(t, root, "CLAUDE.md", strings.Join([]string{
		"# Repo Guide",
		"- Existing symbol `pkg/auth/verify.go#VerifyToken` is valid.",
		"- Dead path `pkg/auth/deleted_legacy.go` should flag.",
		"- Dead symbol `pkg/auth/verify.go#OldVerify` should flag.",
		"- Run `npm run build` and `npm run test:ghost` before PRs.",
		"- Run `make verify-missing` in CI.",
		"- Traversal `[bad](../../etc/passwd)` is confined.",
	}, "\n"))
	writeTestFile(t, root, filepath.ToSlash(filepath.Join(constants.DirAgents, "skills/deploy/SKILL.md")), "See [missing](./absent_playbook.md) for steps.\n")
	writeTestFile(t, root, ".cursor/rules/backend.mdc", "---\nglobs: missing_dir/**/*.go\n---\nKeep handlers pure.\n")

	sum := ScanRepoInstructionDrift(root)
	if sum == nil || sum.FilesChecked != 3 {
		t.Fatalf("expected 3 instruction files scanned, got %+v", sum)
	}
	if sum.DeadPaths != 3 || sum.DeadScripts != 2 || sum.DeadSymbols != 1 {
		t.Fatalf("expected paths=3 scripts=2 symbols=1, got %+v (findings=%+v)", sum, sum.Findings)
	}

	if strictViolations := EvaluateInstructionDriftRatchet(root, true); len(strictViolations) == 0 {
		t.Fatal("expected strict mode ratchet to reject non-zero instruction drift")
	}

	// Legacy nomos.baseline.json without observed_instruction_drift stays backward-compatible
	writeTestFile(t, root, constants.FileNomosBaselineJSON, `{"schema_version":"1.0","baseline_envelope":{"observed_max_file_loc":400}}`)
	if legacyViolations := EvaluateInstructionDriftRatchet(root, false); len(legacyViolations) != 0 {
		t.Fatalf("expected legacy baseline without drift pointer to stay non-breaking, got %+v", legacyViolations)
	}

	// Explicit baseline ceiling enforces net-new regressions
	writeTestFile(t, root, constants.FileNomosBaselineJSON, `{"schema_version":"1.0","baseline_envelope":{"observed_instruction_drift":5}}`)
	if ratcheted := EvaluateInstructionDriftRatchet(root, false); len(ratcheted) == 0 {
		t.Fatal("expected total_drifted=6 above observed_instruction_drift=5 to fail closed")
	}
}

func TestScanRepoInstructionDriftResolvesNestedSkillRelativeAndRootLinks(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, root, "substrate/app.go", "package app\n\nfunc Run() {}\n")
	writeTestFile(t, root, "scripts/root_tool.py", "print('root')\n")
	writeTestFile(t, root, "skills/demo/references/guide.md", "# Guide\n")
	writeTestFile(t, root, "skills/demo/scripts/helper.py", "print('skill')\n")
	writeTestFile(t, root, "skills/demo/SKILL.md", strings.Join([]string{
		"# Demo Skill",
		"- Valid doc-relative [references/guide.md](references/guide.md)",
		"- Valid doc-relative backtick `scripts/helper.py`",
		"- Missing doc-relative [references/missing.md](references/missing.md)",
	}, "\n"))
	writeTestFile(t, root, "docs/AGENTS.md", "See [substrate/app.go](substrate/app.go) for the entrypoint.\n")

	sum := ScanRepoInstructionDrift(root)
	if sum == nil || sum.FilesChecked != 2 {
		t.Fatalf("expected 2 instruction files checked, got %+v", sum)
	}
	if sum.DeadPaths != 1 || len(sum.Findings) != 1 || sum.Findings[0].Target != "skills/demo/references/missing.md" {
		t.Fatalf("expected exactly 1 dead_path for skills/demo/references/missing.md, got %+v", sum.Findings)
	}
}

func TestScanRepoInstructionDriftIgnoresNegatedWarningsAndURLPlaceholders(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, root, "package.json", `{"name":"demo","scripts":{"local:gate":"echo ok"}}`)
	writeTestFile(t, root, "skills/release/SKILL.md", strings.Join([]string{
		"# Release",
		"- There is no `npm run ci`. Use `npm run local:gate`.",
		"- Don't use `npm run update-version`: it was replaced with manual edits.",
		"- Format links as [Title](URL) or [Docs](link).",
	}, "\n"))
	sum := ScanRepoInstructionDrift(root)
	if sum == nil || sum.TotalDrifted != 0 {
		t.Fatalf("expected 0 drift for negated script warnings and URL placeholders, got %+v", sum)
	}
}

func TestScanRepoInstructionDrift_Layer2CodeSpansArgvAndSubpkgDocs(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, root, "package.json", `{"name":"mono","scripts":{"release:notes":"echo ok"}}`)
	writeTestFile(t, root, "tests/Makefile", "test-all test-unittest: deps\n\techo ok\n")
	writeTestFile(t, root, "src/everything/docs/structure.md", "# Structure\n")
	writeTestFile(t, root, "AGENTS.md", strings.Join([]string{
		"# Guide",
		"To make the review deterministic, make parity explicit and make room for checks.",
		"Run `npm run --silent release:notes` and `make test-unittest`.",
		"See `docs/structure.md` for details.",
		"```sh",
		"npm run --silent release:notes",
		"```",
	}, "\n"))
	sum := ScanRepoInstructionDrift(root)
	if sum == nil || sum.TotalDrifted != 0 {
		t.Fatalf("expected 0 drift for prose make, flags, nested Makefile, and subpkg docs, got %+v", sum)
	}

	deadRoot := t.TempDir()
	writeTestFile(t, deadRoot, "package.json", `{"name":"app","scripts":{"build":"echo ok"}}`)
	writeTestFile(t, deadRoot, "packages/web/src/index.ts", "export const x = 1;\n")
	writeTestFile(t, deadRoot, "SKILL.md", "Read `packages/plugin/src/index.ts` and run `npm run --silent missing:script`.\n")
	deadSum := ScanRepoInstructionDrift(deadRoot)
	if deadSum == nil || deadSum.DeadPaths != 1 || deadSum.DeadScripts != 1 {
		t.Fatalf("expected 1 dead path + 1 dead script, got %+v", deadSum)
	}
}

func TestScanRepoInstructionDrift_BunPkgBinsAbsPlaceholderAndInstalledSDK(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, root, "package.json", `{"name":"mono","scripts":{"dev":"node dev.js"}}`)
	writeTestFile(t, root, "apps/mobile/package.json", `{"name":"mobile","dependencies":{"nitro-ui-cli":"0.6.1"}}`)
	writeTestFile(t, root, "apps/mobile/.agents/skills/nitro/SKILL.md", strings.Join([]string{
		"Run `bun run nitro-ui upgrade --json` from the app root.",
		"Read `skills/nitro/SKILL.md` alongside that `package.json` in the installed SDK.",
		"Embed output as `![...](/abs/path.mp4)`.",
	}, "\n"))
	sum := ScanRepoInstructionDrift(root)
	if sum == nil || sum.TotalDrifted != 0 {
		t.Fatalf("expected 0 drift for bun dep-bin, installed SDK prose, and ellipsis abs placeholder, got %+v", sum)
	}
}
