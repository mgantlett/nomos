package verify

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mgantlett/nomos/substrate/src/nomos/core/config"
	"github.com/mgantlett/nomos/substrate/src/nomos/core/constants"
	"github.com/mgantlett/nomos/substrate/src/nomos/core/workspace"
	"github.com/mgantlett/nomos/substrate/src/nomos/modules/verify/astdebt"
	"github.com/mgantlett/nomos/substrate/src/nomos/modules/verify/polyast"
	"github.com/mgantlett/nomos/substrate/src/nomos/modules/verify/polygate"
	"github.com/mgantlett/nomos/substrate/src/nomos/modules/verify/sensorsummary"
	"github.com/mgantlett/nomos/substrate/src/nomos/modules/verify/vscope"
)

// @verifies TC-TS-24
func TestR5_VenvSymlinksAllowedWhileRepoSymlinkBlocked(t *testing.T) {
	dir := initTestGitRepo(t)
	if out, err := workspace.SafeGitCommand(dir, "checkout", "-b", "feat/r5-sym").CombinedOutput(); err != nil {
		t.Fatalf("checkout: %v (%s)", err, string(out))
	}
	mustWriteVerifyFile(t, filepath.Join(dir, "app.py"), "def run():\n    return 1\n")
	if err := os.MkdirAll(filepath.Join(dir, ".venv", "bin"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(dir, "app.py"), filepath.Join(dir, ".venv", "bin", "python")); err != nil {
		t.Fatal(err)
	}

	ctx := &vscope.VerifyContext{RepoRoot: dir, WorktreePath: dir}
	cleanRes, err := (&ZeroFilesystemAliasGate{}).Evaluate(ctx)
	if err != nil || !cleanRes.Passed {
		t.Fatalf("expected untracked .venv symlink to be ignored by ZeroFilesystemAliasGate, got err=%v res=%+v", err, cleanRes)
	}

	if err := os.MkdirAll(filepath.Join(dir, "src"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(dir, "app.py"), filepath.Join(dir, "src", "bad_link.py")); err != nil {
		t.Fatal(err)
	}
	badRes, bErr := (&ZeroFilesystemAliasGate{}).Evaluate(ctx)
	if bErr != nil || badRes.Passed || !strings.Contains(badRes.Message, "bad_link.py") {
		t.Fatalf("expected src/bad_link.py symlink to fail ZeroFilesystemAliasGate, got err=%v res=%+v", bErr, badRes)
	}
}

// @verifies TC-TS-14
// @verifies TC-TS-24
func TestR5_QuotedDDLMigrationCWE89Precision(t *testing.T) {
	quotedDDL := `def q(ident):
    return '"' + ident.replace('"', '""') + '"'

def rebuild(conn, src, dst, cols):
    col_sql = ", ".join(q(c) for c in cols)
    conn.execute(f"INSERT INTO {q(dst)} ({col_sql}) SELECT {col_sql} FROM {q(src)}")
    conn.execute(f"DROP TABLE {q(src)}")
`
	if hits := sensorsummary.DetectPolyglotCWESinks("rebuild.py", []byte(quotedDDL)); len(hits) != 0 {
		t.Fatalf("expected identifier-quoted DDL migration to pass CWE-89, got %v", hits)
	}

	badValuesSQL := `def q(ident):
    return '"' + ident.replace('"', '""') + '"'

def insert_user(conn, tbl, val):
    conn.execute(f"INSERT INTO {q(tbl)} VALUES ('{val}')")
`
	if hits := sensorsummary.DetectPolyglotCWESinks("insert.py", []byte(badValuesSQL)); len(hits) == 0 || !strings.Contains(hits[0], "CWE-89") {
		t.Fatalf("expected VALUES interpolation to trigger CWE-89 even with q() present, got %v", hits)
	}

	rawTableSQL := "def wipe(conn, tbl):\n    conn.execute(f\"DELETE FROM {tbl}\")\n"
	if hits := sensorsummary.DetectPolyglotCWESinks("wipe.py", []byte(rawTableSQL)); len(hits) == 0 || !strings.Contains(hits[0], "CWE-89") {
		t.Fatalf("expected unquoted dynamic DELETE FROM {tbl} to still trigger CWE-89, got %v", hits)
	}
}

// @verifies TC-TS-23
// @verifies TC-TS-24
func TestR5_DefensiveIsinstanceAndTypeofReturnSprawl(t *testing.T) {
	py := `def chk_a(v):
    if not isinstance(v, str):
        return ["err_a"]
    return []

def chk_b(v):
    if not isinstance(v, list): return ["err_b"]
    return []

def chk_c(v):
    if not isinstance(v, dict):
        return ["err_c"]
    return []

def chk_d(v):
    if not isinstance(v, int): return ["err_d"]
    return []
`
	hits := astdebt.DetectPolyglotDesignSlop(t.TempDir(), map[string][]byte{"chk.py": []byte(py)})
	if !strings.Contains(strings.Join(hits, "\n"), "repeats 'if not isinstance(...): return ...' across 4 functions") {
		t.Fatalf("expected defensive isinstance-return sprawl hit, got %v", hits)
	}

	ts := `export function a(v: unknown) { if (typeof v !== "string") { return ["a"]; } return []; }
export function b(v: unknown) { if (typeof v !== "number") { return ["b"]; } return []; }
export function c(v: unknown) { if (typeof v !== "boolean") return ["c"]; return []; }
export function d(v: unknown) { if (typeof v !== "object") { return ["d"]; } return []; }
`
	tsHits := astdebt.DetectPolyglotDesignSlop(t.TempDir(), map[string][]byte{"chk.ts": []byte(ts)})
	if !strings.Contains(strings.Join(tsHits, "\n"), "repeats 'if (typeof ... !== ...): return ...' across 4 checks") {
		t.Fatalf("expected TS typeof-return sprawl hit, got %v", tsHits)
	}

	dir := initTestGitRepo(t)
	mustWriteVerifyFile(t, filepath.Join(dir, "chk.py"), py)
	commitAllTestGit(t, dir, "feat: baseline validator")
	editedPy := py + "\ndef chk_e(v):\n    if not isinstance(v, bool): return [\"err_e\"]\n    return []\n"
	mustWriteVerifyFile(t, filepath.Join(dir, "chk.py"), editedPy)
	ctx := &vscope.VerifyContext{RepoRoot: dir, WorktreePath: dir}
	bfHits := polygate.EvaluateNetNewBrownfieldClonesAndSlop(
		ctx,
		dir,
		map[string][]byte{"chk.py": []byte(editedPy)},
		map[string][]byte{"chk.py": []byte(py)},
		astdebt.DefaultThresholds(),
	)
	if len(bfHits) != 0 {
		t.Fatalf("expected pre-existing brownfield validator sprawl to remain exempt, got %v", bfHits)
	}
}

// @verifies TC-POLY-008
func TestWildOSS_PolyglotTestPathsAndRustPropagation(t *testing.T) {
	testPaths := []string{
		"test/res.send.js",
		"test/spec_multipart.rb",
		"test/format-impl-test.cc",
		"tests/regression/issue1364.rs",
		"Polly.Core.Tests/OutcomeTests.cs",
		"src/Polly.Specs/RetrySpecs.cs",
	}
	for _, rel := range testPaths {
		if !workspace.IsRepoTestPath("/tmp/work-repo", filepath.Join("/tmp/work-repo", rel)) {
			t.Fatalf("expected %s to be classified as a polyglot test path", rel)
		}
	}
	if workspace.IsRepoTestPath("/tmp/work-repo", "/tmp/work-repo/lib/response.js") {
		t.Fatalf("expected lib/response.js to remain a production file")
	}

	rustClean := "fn from_owned(json: Box<str>) -> Result<Box<Self>, Error> {\n    let _ = tri!(Self::from_borrowed(&json));\n    let _ = validate(&json)?;\n    Ok(Self::from_validated(json))\n}\n"
	if hits := astdebt.CheckPolyglotUncheckedErrors(astdebt.ExtRS, "src/raw.rs", []byte(rustClean)); len(hits) != 0 {
		t.Fatalf("expected Rust tri! and ? propagation discards to pass, got %v", hits)
	}
	rustBad := "fn persist() {\n    let _ = save_state();\n}\n"
	if hits := astdebt.CheckPolyglotUncheckedErrors(astdebt.ExtRS, "src/raw.rs", []byte(rustBad)); len(hits) == 0 {
		t.Fatalf("expected unpropagated Rust let _ = save_state() to fail")
	}
}

// @verifies TC-POLY-008
func TestWildOSS_RouteExamplesBrokenWireAndBrownfieldRatchets(t *testing.T) {
	dir := initTestGitRepo(t)
	mustWriteVerifyFile(t, filepath.Join(dir, "nomos.yaml"), "project: wild\ndefault_branch: main\ngovernance:\n  quality_gates:\n    strict_mode: false\n")
	mustWriteVerifyFile(t, filepath.Join(dir, "CHANGELOG.md"), "- [PR](github.com/rack/rack/pull/2375)\n- [Author]((https://github.com/example/user))\n")
	mustWriteVerifyFile(t, filepath.Join(dir, "src", "routes", "docs", "1.0", "examples", "_PopoverIconOne.svelte"), "<svg></svg>\n")
	mustWriteVerifyFile(t, filepath.Join(dir, "src", "routes", "docs", "1.0", "+page.svelte"), "<script>import Icon from './examples/_PopoverIconOne.svelte';</script>\n")
	commitAllTestGit(t, dir, "feat: baseline")

	if out, err := workspace.SafeGitCommand(dir, "checkout", "-b", "feat/wild-check").CombinedOutput(); err != nil {
		t.Fatalf("checkout: %v (%s)", err, string(out))
	}
	mustWriteVerifyFile(t, filepath.Join(dir, "src", "routes", "docs", "1.0", "examples", "_PopoverIconOne.svelte"), "<svg><circle/></svg>\n")
	ctx := &vscope.VerifyContext{RepoRoot: dir, WorktreePath: dir}

	if hits := sensorsummary.ScanOrphanedFixtures(ctx, dir); len(hits) != 0 {
		t.Fatalf("expected SvelteKit route docs example component to pass orphan check, got %v", hits)
	}
	mustWriteVerifyFile(t, filepath.Join(dir, "testdata", "dead_orphan.json"), "{}\n")
	if hits := sensorsummary.ScanOrphanedFixtures(ctx, dir); len(hits) == 0 {
		t.Fatalf("expected unreferenced testdata/dead_orphan.json to still trigger orphaned_fixture")
	}

	bwRes, bwErr := (&BrokenWireGate{}).Evaluate(ctx)
	if bwErr != nil || !bwRes.Passed {
		t.Fatalf("expected external bare and parenthesized markdown links to pass BrokenWireGate, got err=%v res=%+v", bwErr, bwRes)
	}
	mustWriteVerifyFile(t, filepath.Join(dir, "README.md"), "[Missing](./does_not_exist.md)\n")
	bwFail, _ := (&BrokenWireGate{}).Evaluate(ctx)
	if bwFail == nil || bwFail.Passed {
		t.Fatalf("expected real broken relative markdown link to fail BrokenWireGate")
	}

	t.Setenv(polygate.EnvSkipToolchainGate, "1")
	tcRes, tcErr := (&GoToolchainGate{}).Evaluate(ctx)
	if tcErr != nil || !tcRes.Passed {
		t.Fatalf("expected NOMOS_SKIP_TOOLCHAIN_GATE=1 to bypass GoToolchainGate, got err=%v res=%+v", tcErr, tcRes)
	}
}

// @verifies TC-POLY-008
// @verifies TC-BENCH-01
func TestWildOSS_OracleEnrollmentAndPackageMassRatchet(t *testing.T) {
	trunk := config.DefaultNomosConfig()
	wt := config.DefaultNomosConfig()
	wt.Governance.QualityGates.BenchmarkRatchet = &config.BenchmarkRatchetConfig{
		Command: "go test -bench .",
	}
	if issue := checkBooleanGovernanceFlagsDowngrade(trunk, wt, false); !strings.Contains(issue, "benchmark_ratchet.command") {
		t.Fatalf("expected SUB worktree benchmark_ratchet enrollment to fail closed, got %q", issue)
	}
	if issue := checkBooleanGovernanceFlagsDowngrade(trunk, wt, true); issue != "" {
		t.Fatalf("expected INT worktree benchmark_ratchet enrollment to pass, got %q", issue)
	}

	dir := initTestGitRepo(t)
	mustWriteVerifyFile(t, filepath.Join(dir, "nomos.yaml"), "project: bf\ndefault_branch: main\ngovernance:\n  quality_gates:\n    strict_mode: false\n")
	bigPkg := "package big\n" + strings.Repeat("var v = 1\n", 120)
	mustWriteVerifyFile(t, filepath.Join(dir, "pkg", "a.go"), bigPkg)
	commitAllTestGit(t, dir, "feat: baseline monolith")
	if out, err := workspace.SafeGitCommand(dir, "checkout", "-b", "feat/bugfix").CombinedOutput(); err != nil {
		t.Fatalf("checkout: %v (%s)", err, string(out))
	}
	mustWriteVerifyFile(t, filepath.Join(dir, "pkg", "a.go"), bigPkg+"var fix = 2\n")
	ctx := &vscope.VerifyContext{RepoRoot: dir, WorktreePath: dir}
	thresh := astdebt.DefaultThresholds()
	thresh.MaxPackageLOC = 100
	metrics := []astdebt.FileMetric{{Name: "pkg/a.go", LOC: 122}}
	if hits := polygate.EvaluatePackageFanOutViolations(ctx, dir, metrics, thresh); len(hits) != 0 {
		t.Fatalf("expected +1 LOC surgical bugfix on pre-existing brownfield package to pass, got %v", hits)
	}
	mustWriteVerifyFile(t, filepath.Join(dir, "pkg", "a.go"), bigPkg+strings.Repeat("var bloat = 3\n", 80))
	if hits := polygate.EvaluatePackageFanOutViolations(ctx, dir, []astdebt.FileMetric{{Name: "pkg/a.go", LOC: 201}}, thresh); len(hits) == 0 {
		t.Fatalf("expected +80 LOC bloat beyond surgical headroom to fail package_mass")
	}
}

// @verifies TC-POLY-008
// @verifies TC-BENCH-01
func TestHeldOut12LanguageBrownfieldCorpus(t *testing.T) {
	engine, err := polyast.GetDefaultEngine()
	if err != nil {
		t.Fatalf("GetDefaultEngine: %v", err)
	}
	samples := map[string]string{
		"router.go":      "package chi\n// Handle routes requests.\nfunc Handle(x int) int { if x > 0 { return x }; return 0 }\n",
		"match.ts":       "export function matchVal(x: number): number { return x > 0 ? x : 0; }\n",
		"response.js":    "function send(res, ok) { if (ok) { return res; } return null; }\n",
		"Popover.svelte": "<script lang=\"ts\">\nexport let open = false;\nfunction toggle() { open = !open; }\n</script>\n<button on:click={toggle}>{open}</button>\n",
		"client.py":      "def fetch(url: str) -> str:\n    if not url:\n        return ''\n    return url\n",
		"builder.rb":     "def freeze_app(app)\n  app.freeze if app\nend\n",
		"raw.rs":         "pub fn parse_raw(v: &str) -> Result<usize, ()> { let _ = check(v)?; Ok(v.len()) }\n",
		"cjson.c":        "int parse_num(int x) { if (x < 0) { return -x; } return x; }\n",
		"format.cc":      "template <typename T> int fmt_val(T x) { return x > 0 ? 1 : 0; }\n",
		"Gson.java":      "public class Gson { public int count(int n) { return n > 0 ? n : 0; } }\n",
		"Okio.kt":        "fun byteLen(s: String): Int { return if (s.isEmpty()) 0 else s.length }\n",
		"Polly.cs":       "public class Policy { public int Retry(int n) { return n > 0 ? n : 1; } }\n",
		"Monolog.php":    "<?php\nclass Logger { public function level(int $v): int { return $v > 0 ? $v : 0; } }\n",
	}
	for name, src := range samples {
		rep, pErr := engine.ParseAndEvaluate(context.Background(), name, []byte(src))
		if pErr != nil || rep == nil || len(rep.EmptyBlocks) > 0 {
			t.Fatalf("held-out corpus sample %s failed: err=%v rep=%+v", name, pErr, rep)
		}
		if uHits := astdebt.CheckPolyglotUncheckedErrors(polyast.ResolveTargetExt(name), name, []byte(src)); len(uHits) != 0 {
			t.Fatalf("held-out corpus sample %s had unchecked-error false positive: %v", name, uHits)
		}
	}
}

// @verifies TC-POLY-008
func TestWildOSS_BaselineEnvelopeAndPHPWideSignature(t *testing.T) {
	dir := initTestGitRepo(t)
	mustWriteVerifyFile(t, filepath.Join(dir, "nomos.yaml"), "project: wild-env\ndefault_branch: main\ngovernance:\n  quality_gates:\n    strict_mode: false\n")
	mustWriteVerifyFile(t, filepath.Join(dir, constants.FileNomosBaselineJSON), `{"schema_version":"1.0","baseline_envelope":{"observed_max_file_loc":950,"observed_max_func_loc":110,"observed_max_complexity":24,"observed_max_cds":160,"observed_max_package_files":12}}`)
	ctx := &vscope.VerifyContext{RepoRoot: dir, WorktreePath: dir}

	thresh := polygate.ResolveThresholds(ctx)
	if thresh.MaxFileLOC != 950 || thresh.MaxFuncLOC != 110 || thresh.MaxComplexity != 24 || thresh.MaxCDS != 160 {
		t.Fatalf("expected Day-0 baseline envelope thresholds under strict_mode=false, got %+v", thresh)
	}
	inEnvelope := []astdebt.FunctionMetric{{File: "src/Writer.java", Name: "isValid", Complexity: 22, LOC: 90}}
	if hits, _ := polygate.FilterRatchetedComplexity(ctx, dir, inEnvelope, thresh); len(hits) != 0 {
		t.Fatalf("expected function inside Day-0 baseline envelope to pass, got %v", hits)
	}
	overEnvelope := []astdebt.FunctionMetric{{File: "src/Writer.java", Name: "isValid", Complexity: 28, LOC: 90}}
	if hits, _ := polygate.FilterRatchetedComplexity(ctx, dir, overEnvelope, thresh); len(hits) == 0 {
		t.Fatalf("expected function exceeding Day-0 observed_max_complexity to still fail")
	}

	mustWriteVerifyFile(t, filepath.Join(dir, "nomos.yaml"), "project: wild-env\ndefault_branch: main\ngovernance:\n  quality_gates:\n    strict_mode: true\n")
	strictThresh := polygate.ResolveThresholds(&vscope.VerifyContext{RepoRoot: dir, WorktreePath: dir})
	if strictThresh.MaxComplexity != astdebt.DefaultThresholds().MaxComplexity {
		t.Fatalf("expected strict_mode=true to ignore Day-0 baseline envelope, got max_complexity=%d", strictThresh.MaxComplexity)
	}

	phpClean := "<?php\nclass Formatter {\n    private function redact(string $key, mixed $value, array $rules, int $depth = 0): mixed {\n        return $value;\n    }\n}\n"
	if hits := astdebt.ScanHorizontalPacking("src/Formatter.php", []byte(phpClean)); len(hits) != 0 {
		t.Fatalf("expected PSR-12 typed PHP signature <= 140 cols to pass, got %v", hits)
	}
	phpPacked := "<?php\nclass Formatter {\n    private function redactAllValuesWithVeryLongSignature(string $firstKey, mixed $secondValue, array $thirdRules, int $fourthDepth, bool $fifthFlag = false): mixed {\n        return $secondValue;\n    }\n}\n"
	if hits := astdebt.ScanHorizontalPacking("src/Formatter.php", []byte(phpPacked)); len(hits) == 0 {
		t.Fatalf("expected PHP signature > 140 cols to fail wide_param_signature")
	}
}

// @verifies TC-POLY-008
func TestWildOSS_FileLOCBoundaryEqualityHeadroom(t *testing.T) {
	dir := initTestGitRepo(t)
	mustWriteVerifyFile(t, filepath.Join(dir, "nomos.yaml"), "project: wild-eq\ndefault_branch: main\ngovernance:\n  quality_gates:\n    strict_mode: false\n")
	mustWriteVerifyFile(t, filepath.Join(dir, constants.FileNomosBaselineJSON), `{"schema_version":"1.0","baseline_envelope":{"observed_max_file_loc":950,"observed_max_func_loc":110,"observed_max_complexity":24,"observed_max_cds":160,"observed_max_package_files":12}}`)
	baseBody := "package big\n" + strings.Repeat("var x = 1\n", 949)
	mustWriteVerifyFile(t, filepath.Join(dir, "big.go"), baseBody)
	commitAllTestGit(t, dir, "feat: Day-0 950-LOC file")
	if out, err := workspace.SafeGitCommand(dir, "checkout", "-b", "feat/fix").CombinedOutput(); err != nil {
		t.Fatalf("checkout: %v (%s)", err, string(out))
	}
	mustWriteVerifyFile(t, filepath.Join(dir, "big.go"), baseBody+strings.Repeat("var fix = 2\n", 4))
	ctx := &vscope.VerifyContext{RepoRoot: dir, WorktreePath: dir}
	thresh := polygate.ResolveThresholds(ctx)
	if hits := polygate.FilterRatchetedFileLOC(ctx, dir, []astdebt.FileMetric{{Name: "big.go", LOC: 954}}, thresh); len(hits) != 0 {
		t.Fatalf("expected +4 LOC surgical edit on baseline-max file (baseLOC == MaxFileLOC) to pass, got %v", hits)
	}
	if hits := polygate.FilterRatchetedFileLOC(ctx, dir, []astdebt.FileMetric{{Name: "big.go", LOC: 1070}}, thresh); len(hits) == 0 {
		t.Fatalf("expected +120 LOC bloat exceeding baseLOC + MaxFuncLOC to fail closed")
	}
}

// @verifies TC-POLY-008
func TestWildOSS_GeneratedSourceExclusionParity(t *testing.T) {
	for _, generated := range []string{
		"src/Models.g.cs",
		"src/schema.generated.ts",
		"api/user_pb2.py",
		"db/schema.rb",
		"services/billing/db/schema.rb",
	} {
		if polygate.IsPolyglotTargetFile(generated) {
			t.Fatalf("expected generated artifact %q excluded from IsPolyglotTargetFile", generated)
		}
	}
	for _, handwritten := range []string{
		"src/Models.cs",
		"src/schema.ts",
		"app/models/user.rb",
	} {
		if !polygate.IsPolyglotTargetFile(handwritten) {
			t.Fatalf("expected handwritten file %q retained in IsPolyglotTargetFile", handwritten)
		}
	}
}
