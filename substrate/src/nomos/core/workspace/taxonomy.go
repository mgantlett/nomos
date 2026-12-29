// Package workspace provides canonical directory-ignore, 12-language core source taxonomy, and AI-native dialect predicates.
package workspace

import (
	"path/filepath"
	"strings"

	"github.com/mgantlett/nomos/substrate/src/nomos/core/constants"
)

var canonicalIntermediateDirs = map[string]bool{
	"Intermediate":     true,
	"Saved":            true,
	"DerivedDataCache": true,
	"Binaries":         true,
	"node_modules":     true,
	"target":           true,
	".build":           true,
	"build":            true,
	"dist":             true,
	"webdist":          true,
	"out":              true,
	"vendor":           true,
	"vendors":          true,
	"third_party":      true,
	"third-party":      true,
	"3rdparty":         true,
	".git":             true,
	".hg":              true,
	".svn":             true,
	".tmp":             true,
	".svelte-kit":      true,
	".vitepress":       true,
	".next":            true,
	".nuxt":            true,
	".output":          true,
	".turbo":           true,
	".parcel-cache":    true,
	"cache":            true,
	".venv":            true,
	"venv":             true,
	"site-packages":    true,
	"__pycache__":      true,
	".pytest_cache":    true,
	".mypy_cache":      true,
	".ruff_cache":      true,
	".tox":             true,
	"coverage":         true,
	"_app":             true,
}

const (
	langTypeScript = "typescript"
	langJavaScript = "javascript"
	langCPP        = "cpp"
	langPHP        = "php"
)

var extToLanguage = map[string]string{
	".go":     "go",
	".ts":     langTypeScript,
	".tsx":    langTypeScript,
	".mts":    langTypeScript,
	".cts":    langTypeScript,
	".js":     langJavaScript,
	".jsx":    langJavaScript,
	".mjs":    langJavaScript,
	".cjs":    langJavaScript,
	".svelte": "svelte",
	".py":     "python",
	".pyi":    "python",
	".rb":     "ruby",
	".rs":     "rust",
	".c":      "c",
	".h":      "c",
	".cpp":    langCPP,
	".cc":     langCPP,
	".cxx":    langCPP,
	".hpp":    langCPP,
	".hh":     langCPP,
	".hxx":    langCPP,
	".java":   "java",
	".kt":     "kotlin",
	".kts":    "kotlin",
	".cs":     "csharp",
	".blood":  "blood",
	".rt":     "rattle",
	".php":    langPHP,
	".phtml":  langPHP,
	".md":     "markdown",
	".mdx":    "markdown",
	".yaml":   "yaml",
	".yml":    "yaml",
	".html":   "html",
	".htm":    "html",
	".css":    "css",
	".scss":   "css",
}

var codeLanguageSet = map[string]bool{
	"go":           true,
	langTypeScript: true,
	langJavaScript: true,
	"svelte":       true,
	"python":       true,
	"ruby":         true,
	"rust":         true,
	"rattle":       true,
	"blood":        true,
	"c":            true,
	langCPP:        true,
	"java":         true,
	"kotlin":       true,
	"csharp":       true,
	langPHP:        true,
}

var unscannedCodeExtMap = map[string]string{
	".swift": "swift", ".zig": "zig", ".scala": "scala", ".sc": "scala",
	".ex": "elixir", ".exs": "elixir", ".dart": "dart", ".lua": "lua",
	".hs": "haskell", ".clj": "clojure", ".cljs": "clojure", ".erl": "erlang",
	".pl": "perl", ".pm": "perl", ".r": "r", ".jl": "julia",
	".sol": "solidity", ".vue": "vue", ".sh": "shell", ".bash": "shell",
	".groovy": "groovy", ".ml": "ocaml", ".fs": "fsharp", ".nim": "nim",
	".bend":  "bend",
	".bendx": "bend",
	".lean":  "lean",
	".agda":  "agda",
}

var testDirNames = map[string]bool{
	"test": true, "tests": true, "__tests__": true, "spec": true, "specs": true,
}

var barrelOrEntryStems = map[string]bool{
	"main": true, "index": true, "mod": true, "lib": true, "__init__": true, "__main__": true,
}

var testFileSuffixes = []string{
	"_test.go", "_test.py", "_spec.rb", "_test.rb", "_test.rs",
	".test.ts", ".spec.ts", ".test.tsx", ".spec.tsx",
	".test.mts", ".spec.mts", ".test.cts", ".spec.cts",
	".test.svelte.ts", ".spec.svelte.ts", "_test.svelte.ts",
	".test.js", ".spec.js", ".test.jsx", ".spec.jsx",
	".test.mjs", ".spec.mjs", ".test.cjs", ".spec.cjs",
	"test.java", "tests.java", "test.kt", "test.cs", "tests.cs", "specs.cs", "spec.cs",
	"test.php", "tests.php",
	"-test.c", "-test.cc", "-test.cpp", "_tests.c", "_tests.cc", "_tests.cpp",
	"_test.blood", "_tests.blood", "_test.rt", "_tests.rt",
}

var jsConfigSuffixes = []string{
	".config.js", ".config.ts", ".config.mjs", ".config.cjs", ".config.mts", ".config.cts",
}

// IsIgnoredScanDir reports whether a directory name belongs to canonical VCS, worktree, dependency, or build trees (@intent polyglot_ast_gate_spec.md).
func IsIgnoredScanDir(name string) bool {
	if name == "" {
		return false
	}
	if name == constants.DirWorktrees || canonicalIntermediateDirs[name] {
		return true
	}
	lower := strings.ToLower(name)
	return lower == constants.DirWorktrees || canonicalIntermediateDirs[lower]
}

// HasIgnoredPathSegment reports whether any directory segment of relPath satisfies IsIgnoredScanDir.
func HasIgnoredPathSegment(relPath string) bool {
	slash := filepath.ToSlash(strings.TrimSpace(relPath))
	parts := strings.Split(slash, "/")
	if len(parts) <= 1 {
		return false
	}
	for _, seg := range parts[:len(parts)-1] {
		if IsIgnoredScanDir(seg) {
			return true
		}
	}
	return false
}

// LanguageByExt resolves the canonical polyglot language identifier for a path or file extension (@intent polyglot_ast_gate_spec.md).
func LanguageByExt(pathOrExt string) string {
	return extToLanguage[normalizeExt(pathOrExt)]
}

// IsCodeLanguage reports whether lang is one of the 11 executable source languages.
func IsCodeLanguage(lang string) bool {
	return codeLanguageSet[strings.ToLower(strings.TrimSpace(lang))]
}

// IsCorePolyglotLanguage reports whether lang is one of the core multi-runtime AST languages (go, typescript/javascript, python, rust).
func IsCorePolyglotLanguage(lang string) bool {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "go", "typescript", "javascript", "python", "rust":
		return true
	default:
		return false
	}
}

// UnscannedCodeExtLanguage resolves a recognized but unimplemented programming language name for coverage accounting.
func UnscannedCodeExtLanguage(pathOrExt string) string {
	return unscannedCodeExtMap[normalizeExt(pathOrExt)]
}

// IsCodeSourceExt reports whether pathOrExt resolves to an executable code language (excluding .d.ts and Blood manifests).
func IsCodeSourceExt(pathOrExt string) bool {
	if IsTypeDeclarationFile(pathOrExt) {
		return false
	}
	base := strings.ToLower(filepath.Base(pathOrExt))
	if base == "package.blood" || base == "workspace.blood" {
		return false
	}
	return codeLanguageSet[LanguageByExt(pathOrExt)]
}

// IsJSFamilyExt reports whether pathOrExt has a TypeScript or JavaScript source extension.
func IsJSFamilyExt(pathOrExt string) bool {
	lang := LanguageByExt(pathOrExt)
	return lang == langTypeScript || lang == langJavaScript
}

// IsTypeScriptOnlyExt reports whether pathOrExt has a TypeScript (.ts/.tsx/.mts/.cts) extension rather than JavaScript.
func IsTypeScriptOnlyExt(pathOrExt string) bool {
	switch normalizeExt(pathOrExt) {
	case ".ts", ".tsx", ".mts", ".cts":
		return true
	default:
		return false
	}
}

// CImplementationExts returns the canonical C and C++ non-header implementation file extensions.
func CImplementationExts() []string {
	return []string{".c", ".cpp", ".cc", ".cxx"}
}

// RelativeImportProbeSuffixes returns the canonical extension and barrel suffixes for extensionless import resolution.
func RelativeImportProbeSuffixes() []string {
	return []string{
		"", ".ts", ".tsx", ".js", ".jsx", ".mjs", ".cjs", ".svelte",
		".py", ".rs", ".rt", ".blood", ".rb", ".go", ".php", ".h", ".hpp", ".c", ".cpp", ".cc",
		"/index.ts", "/index.tsx", "/index.js", "/index.mjs", "/index.php", "/mod.ts",
		"/__init__.py", "/mod.rs", "/lib.rs", "/mod.rt", "/lib.rt", "/main.rt", "/main.blood", "/lib.blood",
	}
}

// IsWebScriptOrSvelteExt reports whether pathOrExt is a JS/TS or Svelte component file.
func IsWebScriptOrSvelteExt(pathOrExt string) bool {
	lang := LanguageByExt(pathOrExt)
	return lang == langTypeScript || lang == langJavaScript || lang == "svelte"
}

// IsCFamilyExt reports whether pathOrExt has a C or C++ header or implementation extension.
func IsCFamilyExt(pathOrExt string) bool {
	lang := LanguageByExt(pathOrExt)
	return lang == "c" || lang == "cpp"
}

// IsTypeDeclarationFile reports whether relPath is a TypeScript ambient declaration file (.d.ts/.d.mts/.d.cts).
func IsTypeDeclarationFile(relPath string) bool {
	lower := strings.ToLower(strings.TrimSpace(relPath))
	return strings.HasSuffix(lower, ".d.ts") || strings.HasSuffix(lower, ".d.mts") || strings.HasSuffix(lower, ".d.cts")
}

// IsTestDirName reports whether name is a canonical unit/integration test directory segment.
func IsTestDirName(name string) bool {
	low := strings.ToLower(strings.TrimSpace(name))
	if testDirNames[low] {
		return true
	}
	if len(low) <= 6 {
		return false
	}
	return strings.HasSuffix(low, ".tests") || strings.HasSuffix(low, ".test") ||
		strings.HasSuffix(low, ".specs") || strings.HasSuffix(low, ".spec")
}

// IsTestDirPath reports whether any segment in relDir is a canonical test directory.
func IsTestDirPath(relDir string) bool {
	for _, seg := range strings.Split(filepath.ToSlash(strings.TrimSpace(relDir)), "/") {
		if IsTestDirName(seg) {
			return true
		}
	}
	return false
}

// TestDirNames returns the canonical ordered test directory names.
func TestDirNames() []string {
	return []string{"tests", "test", "__tests__", "spec", "specs"}
}

// IsTestFileName reports whether file basename name matches canonical polyglot test naming conventions.
func IsTestFileName(name string) bool {
	lower := strings.ToLower(filepath.Base(strings.TrimSpace(name)))
	if (strings.HasPrefix(lower, "test_") || strings.HasPrefix(lower, "spec_")) &&
		(strings.HasSuffix(lower, ".py") || strings.HasSuffix(lower, ".rb")) {
		return true
	}
	if IsJSFamilyExt(lower) && (strings.HasPrefix(lower, "test-") || strings.HasPrefix(lower, "test_")) {
		return true
	}
	for _, suf := range testFileSuffixes {
		if strings.HasSuffix(lower, suf) {
			return true
		}
	}
	return false
}

// IsRepoTestPath reports whether targetPath inside root is a polyglot test file or resides in a test directory.
func IsRepoTestPath(root, targetPath string) bool {
	rel := strings.TrimSpace(targetPath)
	if root != "" && filepath.IsAbs(rel) {
		if r, err := filepath.Rel(root, rel); err == nil && !strings.HasPrefix(r, "..") {
			rel = r
		} else {
			return IsTestFileName(rel)
		}
	}
	return IsPolyglotTestPath(rel)
}

// IsPolyglotTestPath reports whether relPath is a test file by filename suffix/prefix or test directory segment.
func IsPolyglotTestPath(relPath string) bool {
	slash := filepath.ToSlash(strings.TrimSpace(relPath))
	if IsTestFileName(slash) {
		return true
	}
	parts := strings.Split(slash, "/")
	for _, seg := range parts[:maxIndexZero(len(parts)-1)] {
		if IsTestDirName(seg) {
			return true
		}
	}
	return false
}

// IsJSConfigFilePath reports whether relPath is a JavaScript/TypeScript bundler or runner configuration file.
func IsJSConfigFilePath(relPath string) bool {
	lower := strings.ToLower(filepath.Base(strings.TrimSpace(relPath)))
	if lower == "tsconfig.json" {
		return true
	}
	for _, suf := range jsConfigSuffixes {
		if strings.HasSuffix(lower, suf) {
			return true
		}
	}
	return false
}

// IsBarrelOrEntryStem reports whether filename stem is a canonical package entrypoint or barrel stem.
func IsBarrelOrEntryStem(stem string) bool {
	return barrelOrEntryStems[strings.ToLower(strings.TrimSpace(stem))]
}

// DefaultBaseBranchRefs returns the canonical ordered git trunk branch reference candidates.
func DefaultBaseBranchRefs() []string {
	return []string{"main", "master", "origin/main", "origin/master"}
}

// AmbientHookScriptNames returns the canonical ambient IDE hook wrapper filenames managed by Nomos.
func AmbientHookScriptNames() []string {
	return []string{"nomos-hook.sh"}
}

// LegacyAmbientHookScriptNames returns retired per-event ambient hook script filenames pruned on sync.
func LegacyAmbientHookScriptNames() []string {
	return []string{
		"session-start.sh",
		"worktree-guard.sh",
		"nomos-build-guard.sh",
		"post-edit-radar.sh",
		"stop-guard.sh",
	}
}

func normalizeExt(pathOrExt string) string {
	trimmed := strings.ToLower(strings.TrimSpace(pathOrExt))
	if trimmed == "" {
		return ""
	}
	if strings.HasPrefix(trimmed, ".") && !strings.Contains(trimmed, "/") && strings.Count(trimmed, ".") == 1 {
		return trimmed
	}
	return filepath.Ext(trimmed)
}

func maxIndexZero(n int) int {
	if n < 0 {
		return 0
	}
	return n
}
