// Package xray implements polyglot entrypoint classification and test-suite reachability.
package xray

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/mgantlett/nomos/substrate/src/nomos/core/workspace"
	"github.com/mgantlett/nomos/substrate/src/nomos/modules/verify/impact"
	"github.com/mgantlett/nomos/substrate/src/nomos/modules/verify/physast"
)

var (
	goPackageMainRe = regexp.MustCompile(`(?m)^\s*package\s+main\b`)
	cMainFuncRe     = regexp.MustCompile(`(?m)\b(?:public\s+static\s+void\s+main|static\s+(?:async\s+)?(?:Task(?:<int>)?|void|int)\s+Main|fun\s+main|int\s+main)\s*\(`)
	entrypointDirs  = map[string]bool{
		"routes": true, "pages": true, "cmd": true, "bin": true, "script": true, "scripts": true,
		"examples": true, "_examples": true, "docs": true, "docs_src": true,
		"build-logic": true, "build-support": true, "buildSrc": true,
	}
	jsEntryStems = map[string]bool{
		"index": true, "mod": true, "main": true,
		"cli": true, "server": true, "app": true,
	}
	pyEntryBases = map[string]bool{
		"__main__.py": true, "main.py": true, "app.py": true, "cli.py": true,
		"manage.py": true, "wsgi.py": true, "asgi.py": true, "setup.py": true,
	}
	rustEntryBases = map[string]bool{
		"main.rs":  true,
		"lib.rs":   true,
		"build.rs": true,
		"main.rt":  true,
		"lib.rt":   true,
		"build.rt": true,
	}
	webHookBases     = map[string]bool{"service-worker.ts": true, "service-worker.js": true, "middleware.ts": true}
	jsModuleSyntaxRe = regexp.MustCompile(`(?m)^\s*(?:import|export)\b|\b(?:module\.exports|exports\.[A-Za-z_$]|require\s*\(|define\s*\()`)
)

func buildTopologyGraphState(in topologyBuildInput) *topologyGraphState {
	files, idx := buildTopologyIndexes(in)
	adj := buildPolyglotAdjacency(in, files, idx)
	inDeg, outDeg := computeGraphDegrees(files, adj)
	manifestEntries := discoverManifestEntrypoints(in.absRoot, idx.fileSet)
	return &topologyGraphState{
		files:        files,
		fileSet:      idx.fileSet,
		adj:          adj,
		inDegree:     inDeg,
		outDegree:    outDeg,
		prodRoots:    discoverProductionRoots(in, files, idx, inDeg, manifestEntries),
		auxTestReach: computeTestSuiteReachability(in, idx, adj),
	}
}

func buildTopologyIndexes(in topologyBuildInput) ([]string, *topologyIndexMaps) {
	files, fileSet := make([]string, 0, len(in.nonTestSources)), make(map[string]bool, len(in.nonTestSources))
	dirToFiles, stemIndex := make(map[string][]string), make(map[string][]string)
	for rel := range in.nonTestSources {
		files, fileSet[rel] = append(files, rel), true
		d := path.Dir(rel)
		dirToFiles[d] = append(dirToFiles[d], rel)
		stem := strings.TrimSuffix(path.Base(rel), path.Ext(rel))
		stemIndex[stem] = append(stemIndex[stem], rel)
	}
	sort.Strings(files)
	for d := range dirToFiles {
		sort.Strings(dirToFiles[d])
	}
	return files, &topologyIndexMaps{
		fileSet:      fileSet,
		dirToFiles:   dirToFiles,
		stemIndex:    stemIndex,
		goPkgDirs:    indexGoModulePackages(in.absRoot, dirToFiles),
		goAnchor:     selectGoPackageAnchors(dirToFiles, in.hotspotsByFile),
		cargoCrates:  physast.IndexCargoWorkspaceCrates(in.absRoot, files),
		jsWorkspaces: indexJSWorkspacePackages(in.absRoot, fileSet),
		poly:         buildPolyglotTopologyIndex(in, files),
	}
}

func computeGraphDegrees(files []string, adj map[string][]string) (map[string]int, map[string]int) {
	inDeg, outDeg := make(map[string]int, len(files)), make(map[string]int, len(files))
	for _, u := range files {
		outDeg[u] = len(adj[u])
		for _, v := range adj[u] {
			inDeg[v]++
		}
	}
	return inDeg, outDeg
}

func discoverProductionRoots(
	in topologyBuildInput, files []string, idx *topologyIndexMaps,
	inDeg map[string]int, manifestRoots map[string]bool,
) []string {
	explicitByEco := make(map[string][]string)
	filesByEco := make(map[string][]string)
	rootSet := make(map[string]bool)
	for _, f := range files {
		lang := languageForTopologyFile(f, in.hotspotsByFile)
		eco := moduleEcosystemForLanguage(lang)
		filesByEco[eco] = append(filesByEco[eco], f)
		if isToolingConfigRoot(f) {
			rootSet[f] = true
		} else if manifestRoots[f] || isExplicitLanguageEntrypoint(f, lang, in.nonTestSources[f], idx.poly) {
			explicitByEco[eco] = append(explicitByEco[eco], f)
			rootSet[f] = true
		}
	}
	for eco, ecoFiles := range filesByEco {
		if len(explicitByEco[eco]) > 0 {
			if anchor := idx.goAnchor["."]; eco == "go" && anchor != "" && inDeg[anchor] == 0 {
				rootSet[anchor] = true
			}
			continue
		}
		for _, f := range selectPureLibraryRoots(eco, ecoFiles, inDeg) {
			rootSet[f] = true
		}
	}
	roots := make([]string, 0, len(rootSet))
	for f := range rootSet {
		roots = append(roots, f)
	}
	sort.Strings(roots)
	return roots
}

func isToolingConfigRoot(relSlash string) bool {
	base := strings.ToLower(path.Base(relSlash))
	return workspace.IsJSConfigFilePath(relSlash) || strings.HasPrefix(base, ".eslintrc.") || strings.Contains(base, ".config.") || strings.HasSuffix(base, ".gradle.kts")
}

func moduleEcosystemForLanguage(lang string) string {
	return workspace.ModuleEcosystemForLanguage(lang)
}

func selectPureLibraryRoots(lang string, langFiles []string, inDeg map[string]int) []string {
	var publicZeroIn []string
	minSlash := 999
	for _, f := range langFiles {
		if containsInternalSegment(f) {
			continue
		}
		if slashes := strings.Count(f, "/"); slashes < minSlash {
			minSlash = slashes
		}
		if inDeg[f] == 0 {
			publicZeroIn = append(publicZeroIn, f)
		}
	}
	if (lang == "go" || lang == "jvm") && len(publicZeroIn) > 0 {
		return publicZeroIn
	}
	if lang == "csharp" {
		return filterPublicLibraryFiles(langFiles, -1)
	}
	return filterPublicLibraryFiles(langFiles, minSlash)
}

func filterPublicLibraryFiles(langFiles []string, exactSlash int) []string {
	var out []string
	for _, f := range langFiles {
		if !containsInternalSegment(f) && (exactSlash < 0 || strings.Count(f, "/") == exactSlash) {
			out = append(out, f)
		}
	}
	if len(out) > 0 {
		return out
	}
	return langFiles[:min(1, len(langFiles))]
}

func containsInternalSegment(relSlash string) bool {
	for _, seg := range strings.Split(strings.ToLower(path.Dir(relSlash)), "/") {
		if seg == "internal" || seg == "_internal" || seg == "private" {
			return true
		}
	}
	return false
}

func isExplicitLanguageEntrypoint(relSlash, lang string, src []byte, pidx *polyglotTopologyIndex) bool {
	if hasEntrypointDirOrWebConvention(relSlash) || isPolyglotFrameworkOrLibraryEntrypoint(relSlash, lang, src, pidx) {
		return true
	}
	return matchesLanguageEntrypointRule(relSlash, lang, src)
}

func hasEntrypointDirOrWebConvention(relSlash string) bool {
	for _, seg := range strings.Split(path.Dir(relSlash), "/") {
		if entrypointDirs[seg] {
			return true
		}
	}
	base := path.Base(relSlash)
	lowerBase := strings.ToLower(base)
	if strings.HasPrefix(base, "+") || strings.Contains(lowerBase, ".config.") || strings.HasSuffix(lowerBase, ".tmpl") || webHookBases[lowerBase] {
		return true
	}
	if (lowerBase == "hooks.ts" || lowerBase == "hooks.js") && path.Base(path.Dir(relSlash)) == "src" {
		return true
	}
	return strings.HasPrefix(lowerBase, "hooks.server.") || strings.HasPrefix(lowerBase, "hooks.client.")
}

func matchesLanguageEntrypointRule(relSlash, lang string, src []byte) bool {
	lowerBase := strings.ToLower(path.Base(relSlash))
	stem := strings.TrimSuffix(lowerBase, path.Ext(lowerBase))
	switch lang {
	case "go":
		return goPackageMainRe.Match(src)
	case "typescript", "javascript", "svelte":
		if strings.Count(relSlash, "/") <= 1 && jsEntryStems[stem] {
			return true
		}
		return lang == "javascript" && !jsModuleSyntaxRe.Match(src)
	case "python":
		return pyEntryBases[lowerBase] || (lowerBase == "__init__.py" && strings.Count(relSlash, "/") <= 2)
	case "rust", "rattle":
		return rustEntryBases[lowerBase]
	default:
		return stem == "main" || stem == "program" || cMainFuncRe.Match(src)
	}
}

func languageForTopologyFile(relSlash string, hotspots map[string]*XrayHotspot) string {
	if hs := hotspots[relSlash]; hs != nil && hs.Language != "" {
		return hs.Language
	}
	if lang := workspace.LanguageByExt(relSlash); lang != "" {
		return lang
	}
	return "typescript"
}

func computeTestSuiteReachability(in topologyBuildInput, idx *topologyIndexMaps, adj map[string][]string) map[string]bool {
	reached := make(map[string]bool)
	var queue []string
	enqueue := func(target string) {
		if idx.fileSet[target] && !reached[target] {
			reached[target] = true
			queue = append(queue, target)
		}
	}
	for testRel := range in.testFiles {
		seedSingleTestReachability(in.absRoot, testRel, idx, enqueue)
	}
	for head := 0; head < len(queue); head++ {
		for _, nb := range adj[queue[head]] {
			enqueue(nb)
		}
	}
	return reached
}

func seedSingleTestReachability(absRoot, testRel string, idx *topologyIndexMaps, enqueue func(string)) {
	ext := ""
	if strings.HasSuffix(testRel, "_test.go") {
		ext = ".go"
	} else if strings.HasSuffix(testRel, "_test.blood") || strings.HasSuffix(testRel, "_tests.blood") {
		ext = ".blood"
	}
	for _, sib := range idx.dirToFiles[path.Dir(testRel)] {
		if ext != "" && strings.HasSuffix(sib, ext) {
			enqueue(sib)
		}
	}
	full := filepath.Join(absRoot, filepath.FromSlash(testRel))
	for _, imp := range impact.ExtractPolyglotFileImports(full) {
		for _, target := range resolveImportTargets(testRel, imp, idx) {
			enqueue(target)
		}
	}
}

func recordCSharpLibDir(absRoot, rel string, checked map[string]bool, pidx *polyglotTopologyIndex) {
	for _, dir := range ancestorDirs(path.Dir(rel)) {
		if checked[dir] || dir == "." {
			continue
		}
		checked[dir] = true
		fullDir := filepath.Join(absRoot, filepath.FromSlash(dir))
		if entries, err := os.ReadDir(fullDir); err == nil && isCSharpLibraryDir(fullDir, entries) {
			pidx.csLibDirs = append(pidx.csLibDirs, dir)
		}
	}
}

func isCSharpLibraryDir(fullDir string, entries []os.DirEntry) bool {
	for _, ent := range entries {
		if !ent.IsDir() && strings.HasSuffix(strings.ToLower(ent.Name()), ".csproj") {
			if raw, err := os.ReadFile(filepath.Join(fullDir, ent.Name())); err == nil {
				low := strings.ToLower(string(raw))
				return !strings.Contains(low, "<outputtype>exe</outputtype>") && !strings.Contains(low, "<outputtype>winexe</outputtype>")
			}
		}
	}
	return false
}

func hasAnyDirPrefix(relSlash string, dirs []string) bool {
	for _, dir := range dirs {
		if dir == "" || strings.HasPrefix(relSlash, dir+"/") {
			return true
		}
	}
	return false
}

func isCSharpLibraryFile(relSlash string, pidx *polyglotTopologyIndex) bool {
	return pidx != nil && len(pidx.csLibDirs) > 0 && !containsInternalSegment(relSlash) && hasAnyDirPrefix(relSlash, pidx.csLibDirs)
}

func pkgHasAnyDep(parsed rawPackageJSON, names ...string) bool {
	for _, n := range names {
		_, d := parsed.Dependencies[n]
		_, dd := parsed.DevDependencies[n]
		if d || dd {
			return true
		}
	}
	return false
}

func markFrameworkDepEntrypoints(relDir string, parsed rawPackageJSON, fileSet, roots map[string]bool) {
	isNext := pkgHasAnyDep(parsed, "next")
	isRemix := pkgHasAnyDep(parsed, "@remix-run/react", "@remix-run/node", "react-router", "@react-router/dev")
	isNitro := pkgHasAnyDep(parsed, "nitropack", "nuxt") || parsed.Name == "nitropack" || parsed.Name == "nitro"
	if !isNext && !isRemix && !isNitro {
		return
	}
	prefix := ""
	if relDir != "." && relDir != "" {
		prefix = relDir + "/"
	}
	for f := range fileSet {
		if prefix != "" && !strings.HasPrefix(f, prefix) {
			continue
		}
		rel := strings.ToLower(strings.TrimPrefix(f, prefix))
		if matchesFrameworkRoute(rel, isNext, isRemix, isNitro) {
			roots[f] = true
		}
	}
}

func matchesFrameworkRoute(lo string, isNext, isRemix, isNitro bool) bool {
	return (isNext && isNextRouteFile(lo)) ||
		(isRemix && hasAnyPathPrefix(lo, "app/routes/", "app/root.", "app/entry.", "prisma/seed.")) ||
		(isNitro && hasAnyPathPrefix(lo, "src/presets/", "src/runtime/", "server/", "pages/", "plugins/", "middleware/"))
}

func hasAnyPathPrefix(s string, prefixes ...string) bool {
	for _, p := range prefixes {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}

func isNextRouteFile(lo string) bool {
	if hasAnyPathPrefix(lo, "pages/", "src/pages/", "middleware.", "instrumentation.") {
		return true
	}
	if !hasAnyPathPrefix(lo, "app/", "src/app/") {
		return false
	}
	switch strings.TrimSuffix(path.Base(lo), path.Ext(lo)) {
	case "page", "layout", "route", "loading", "error", "not-found", "template", "default", "icon", "opengraph-image":
		return true
	}
	return false
}
