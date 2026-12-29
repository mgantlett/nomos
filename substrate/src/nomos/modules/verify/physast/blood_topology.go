// Package physast implements Blood (.blood) namespace, package.blood manifest, and import topology resolution.
package physast

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	bloodNamespaceRe = regexp.MustCompile(`(?m)^\s*namespace\s+([A-Za-z_][A-Za-z0-9_.]*)\s*;`)
	bloodPkgNameRe   = regexp.MustCompile(`(?m)^\s*name\s*:\s*"([^"]+)"`)
	bloodPkgEntryRe  = regexp.MustCompile(`(?m)^\s*entry\s*:\s*"([^"]+)"`)
	bloodPkgDepsRe   = regexp.MustCompile(`(?m)Dep\s*\{\s*name\s*:\s*"([^"]+)"`)
	bloodUseRe       = regexp.MustCompile(`(?m)^\s*(?:pub\s+|priv\s+)?use\s+([A-Za-z_][A-Za-z0-9_.]*)`)
	bloodQualRefRe   = regexp.MustCompile(`\b((?:std|compiler|pkg)\.[A-Za-z_][A-Za-z0-9_.]*)\b`)
)

// BloodTopologyIndex maps Blood namespaces and package.blood manifests to source files and entrypoints.
type BloodTopologyIndex struct {
	NamespaceFiles map[string][]string
	PkgDirs        map[string]string
	PkgEntries     map[string]bool
	PkgDeps        map[string][]string
}

// BuildBloodTopologyIndex indexes namespace declarations and package.blood manifests across .blood files.
func BuildBloodTopologyIndex(absRoot string, files []string, sources map[string][]byte) *BloodTopologyIndex {
	idx := &BloodTopologyIndex{
		NamespaceFiles: make(map[string][]string),
		PkgDirs:        make(map[string]string),
		PkgEntries:     make(map[string]bool),
		PkgDeps:        make(map[string][]string),
	}
	seenDirs := make(map[string]bool)
	for _, f := range files {
		if !strings.HasSuffix(strings.ToLower(f), ".blood") {
			continue
		}
		if m := bloodNamespaceRe.FindSubmatch(sources[f]); len(m) > 1 {
			ns := string(m[1])
			idx.NamespaceFiles[ns] = append(idx.NamespaceFiles[ns], f)
		}
		dir := path.Dir(f)
		if !seenDirs[dir] {
			seenDirs[dir] = true
			recordBloodManifest(absRoot, dir, f, idx)
		}
	}
	return idx
}

func recordBloodManifest(absRoot, dir, sampleFile string, idx *BloodTopologyIndex) {
	manifestPath := filepath.Join(absRoot, filepath.FromSlash(dir), "package.blood")
	raw, err := os.ReadFile(manifestPath)
	if err != nil {
		return
	}
	text := string(raw)
	pkgName := ""
	if m := bloodPkgNameRe.FindStringSubmatch(text); len(m) > 1 {
		pkgName = strings.TrimSpace(m[1])
		idx.PkgDirs[pkgName] = dir
	}
	if m := bloodPkgEntryRe.FindStringSubmatch(text); len(m) > 1 {
		entry := strings.TrimSpace(m[1])
		idx.PkgEntries[path.Clean(path.Join(dir, "main.blood"))] = true
		if entry != "" && !strings.HasSuffix(entry, ".main") {
			idx.PkgEntries[entry] = true
		}
	}
	if pkgName == "" {
		pkgName = path.Base(path.Dir(sampleFile))
	}
	for _, dm := range bloodPkgDepsRe.FindAllStringSubmatch(text, -1) {
		if len(dm) > 1 {
			idx.PkgDeps[pkgName] = append(idx.PkgDeps[pkgName], dm[1])
		}
	}
}

// AppendBloodExtraImports extracts Blood use statements and qualified std/compiler/pkg module references.
func AppendBloodExtraImports(imports []string, src []byte) []string {
	text := string(src)
	seen := make(map[string]bool, len(imports))
	for _, existing := range imports {
		seen[existing] = true
	}
	for _, re := range []*regexp.Regexp{bloodUseRe, bloodQualRefRe} {
		for _, m := range re.FindAllStringSubmatch(text, -1) {
			if len(m) > 1 && !seen[m[1]] {
				seen[m[1]] = true
				imports = append(imports, m[1])
			}
		}
	}
	return imports
}

// ResolveBloodImportTargets maps a Blood import or qualified reference to indexed .blood source files.
func ResolveBloodImportTargets(rawImp string, idx *BloodTopologyIndex) []string {
	if idx == nil {
		return nil
	}
	trimmed := strings.TrimSpace(rawImp)
	if trimmed == "" {
		return nil
	}
	if files := idx.NamespaceFiles[trimmed]; len(files) > 0 {
		return append([]string(nil), files...)
	}
	parts := strings.Split(trimmed, ".")
	for n := len(parts) - 1; n >= 1; n-- {
		prefix := strings.Join(parts[:n], ".")
		if files := idx.NamespaceFiles[prefix]; len(files) > 0 {
			return append([]string(nil), files...)
		}
	}
	if len(parts) >= 2 && idx.PkgDirs[parts[1]] != "" {
		return idx.NamespaceFiles[parts[1]]
	}
	return nil
}

// IsBloodEntrypoint reports whether relSlash is a Blood binary, library, compiler, or package root entrypoint.
func IsBloodEntrypoint(relSlash string, idx *BloodTopologyIndex) bool {
	lo := strings.ToLower(relSlash)
	base := path.Base(lo)
	if base == "main.blood" || base == "lib.blood" || base == "mod.blood" {
		return true
	}
	if idx != nil && idx.PkgEntries[relSlash] {
		return true
	}
	if strings.HasPrefix(lo, "std/") || strings.HasPrefix(lo, "compiler/") {
		return strings.Count(lo, "/") <= 2
	}
	return false
}

// AddBloodNamespacePeers links the hub file of each Blood namespace to its sibling files.
func AddBloodNamespacePeers(rel string, idx *BloodTopologyIndex, edgeSet map[string]bool) {
	if idx == nil {
		return
	}
	for _, files := range idx.NamespaceFiles {
		if len(files) > 1 && files[0] == rel {
			for _, peer := range files[1:] {
				edgeSet[peer] = true
			}
		}
	}
}
