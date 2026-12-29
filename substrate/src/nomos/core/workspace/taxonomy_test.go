package workspace

import "testing"

func TestWorkspaceTaxonomyPredicates(t *testing.T) {
	if !IsIgnoredScanDir("node_modules") || !IsIgnoredScanDir("worktrees") || !IsIgnoredScanDir(".venv") {
		t.Fatal("expected canonical build, worktree, and virtualenv directories to be ignored")
	}
	if IsIgnoredScanDir("substrate") || IsIgnoredScanDir("testdata") {
		t.Fatal("expected source and testdata directories not to be classified as ignored intermediate dirs")
	}
	if !HasIgnoredPathSegment("web/node_modules/pkg/index.js") || HasIgnoredPathSegment("substrate/cli/root.go") {
		t.Fatal("unexpected HasIgnoredPathSegment classification")
	}
	if LanguageByExt("main.go") != "go" || LanguageByExt(".tsx") != "typescript" || LanguageByExt("App.svelte") != "svelte" {
		t.Fatal("unexpected LanguageByExt mapping")
	}
	if !IsCodeSourceExt("service.py") || IsCodeSourceExt("types.d.ts") || IsCodeSourceExt("README.md") {
		t.Fatal("unexpected IsCodeSourceExt result")
	}
	if !IsJSFamilyExt("index.mjs") || !IsWebScriptOrSvelteExt("View.svelte") || !IsCFamilyExt("engine.hpp") {
		t.Fatal("unexpected language family helper result")
	}
	if !IsPolyglotTestPath("pkg/foo_test.go") || !IsPolyglotTestPath("src/__tests__/app.ts") || IsPolyglotTestPath("pkg/foo.go") {
		t.Fatal("unexpected IsPolyglotTestPath classification")
	}
	if !IsJSConfigFilePath("vite.config.ts") || !IsBarrelOrEntryStem("__init__") || len(DefaultBaseBranchRefs()) != 4 {
		t.Fatal("unexpected config, barrel, or base-branch helper result")
	}
}

// @verifies TC-POLY-009
func TestWorkspaceTaxonomy_BloodAndRattle(t *testing.T) {
	if LanguageByExt("main.blood") != "blood" || LanguageByExt("lib.rt") != "rattle" {
		t.Fatal("expected blood and rattle language mappings")
	}
	if !IsCodeSourceExt("app.blood") || !IsCodeSourceExt("mod.rt") {
		t.Fatal("expected .blood and .rt to be code source extensions")
	}
	if IsCodeSourceExt("apps/bawk/package.blood") || IsCodeSourceExt("workspace.blood") {
		t.Fatal("expected package.blood and workspace.blood excluded from code source extensions")
	}
	if !IsPolyglotTestPath("pkg/array_tests.blood") || !IsPolyglotTestPath("src/math_test.rt") {
		t.Fatal("expected .blood and .rt test suffixes to be recognized")
	}
	if !IsGeneratedArtifactFileName("nat-rec.core.antt") || !IsAuxiliaryNonProdFile("apps/bawk/package.blood") {
		t.Fatal("expected .core.antt generated and package.blood auxiliary classifications")
	}
}
