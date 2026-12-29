package physast

import (
	"encoding/json"
	"regexp"
	"strings"
)

var (
	jsCPNsImportRe   = regexp.MustCompile(`(?m)\bimport\s+(?:\*\s+as\s+)?([A-Za-z_$][A-Za-z0-9_$]*)\s+from\s*['"](?:node:)?child_process['"]|\b(?:const|let|var)\s+([A-Za-z_$][A-Za-z0-9_$]*)\s*=\s*(?:await\s+)?(?:require|import)\s*\(\s*['"](?:node:)?child_process['"]\s*\)`)
	jsCPNamedImpRe   = regexp.MustCompile(`(?m)\bimport\s*\{([^}]+)\}\s*from\s*['"](?:node:)?child_process['"]|\{([^}]+)\}\s*=\s*(?:await\s+)?(?:require|import)\s*\(\s*['"](?:node:)?child_process['"]\s*\)`)
	jsCPChainExecRe  = regexp.MustCompile(`require\s*\(\s*['"](?:node:)?child_process['"]\s*\)\s*\.\s*exec\s*\(\s*(?:` + "`" + `[^` + "`" + `]*\$\{|[^,\n)]*\+\s*[A-Za-z_])`)
	jsExecCallSiteRe = regexp.MustCompile(`(?:([A-Za-z_$][A-Za-z0-9_$]*)\s*\.\s*)?([A-Za-z_$][A-Za-z0-9_$]*)\s*\(`)
	jsDynExecArgRe   = regexp.MustCompile(`^\s*(?:` + "`" + `[^` + "`" + `]*\$\{|[^,\n)]*\+\s*[A-Za-z_])`)
)

// ContainsForbiddenLiteral matches root-anchored host-path patterns (such as /home/, /Users/, /var/home/) without matching relative imports or URL segments.
func ContainsForbiddenLiteral(text, pat string) bool {
	if len(pat) < 4 || pat[0] != '/' || pat[len(pat)-1] != '/' {
		return strings.Contains(text, pat)
	}
	for off := 0; off < len(text); {
		rel := strings.Index(text[off:], pat)
		if rel < 0 {
			return false
		}
		idx := off + rel
		off = idx + len(pat)
		if isForbiddenPathMatch(text, idx, off) {
			return true
		}
	}
	return false
}

func isForbiddenPathMatch(text string, idx, after int) bool {
	if after >= len(text) || !isPathSegStartByte(text[after]) {
		return false
	}
	if idx >= 7 && text[idx-7:idx] == "file://" {
		return !strings.HasPrefix(text[after:], "user/") && !strings.HasPrefix(text[after:], "example/")
	}
	return idx == 0 || strings.IndexByte("\"'`=: \t([,;{", text[idx-1]) >= 0
}

func isPathSegStartByte(b byte) bool {
	isAlpha := (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
	return isAlpha || (b >= '0' && b <= '9') || b == '_' || b == '-' || b == '.'
}

// HasJSDynamicChildProcessExec reports whether cleaned JS/TS source invokes a child_process exec binding with dynamic args.
func HasJSDynamicChildProcessExec(cleaned string) bool {
	if !strings.Contains(cleaned, "child_process") {
		return false
	}
	if jsCPChainExecRe.MatchString(cleaned) {
		return true
	}
	ns, bare := collectJSChildProcessBindings(cleaned)
	for _, idx := range jsExecCallSiteRe.FindAllStringSubmatchIndex(cleaned, -1) {
		if matchesJSExecBinding(cleaned, idx, ns, bare) && jsDynExecArgRe.MatchString(cleaned[idx[1]:]) {
			return true
		}
	}
	return false
}

func matchesJSExecBinding(cleaned string, idx []int, ns, bare map[string]bool) bool {
	fn := cleaned[idx[4]:idx[5]]
	if idx[2] >= 0 {
		return fn == "exec" && ns[cleaned[idx[2]:idx[3]]]
	}
	return bare[fn] && (idx[0] == 0 || cleaned[idx[0]-1] != '.')
}

func collectJSChildProcessBindings(cleaned string) (map[string]bool, map[string]bool) {
	ns := map[string]bool{"child_process": true}
	for _, m := range jsCPNsImportRe.FindAllStringSubmatch(cleaned, -1) {
		if m[1] != "" {
			ns[m[1]] = true
		}
		if m[2] != "" {
			ns[m[2]] = true
		}
	}
	bare := map[string]bool{}
	for _, m := range jsCPNamedImpRe.FindAllStringSubmatch(cleaned, -1) {
		list := m[1]
		if list == "" {
			list = m[2]
		}
		recordJSNamedExecAlias(list, bare)
	}
	return ns, bare
}

func recordJSNamedExecAlias(list string, bare map[string]bool) {
	for _, item := range strings.Split(list, ",") {
		tok := strings.TrimSpace(item)
		if tok == "" {
			continue
		}
		sep := " as "
		if strings.Contains(tok, ":") {
			sep = ":"
		}
		if parts := strings.SplitN(tok, sep, 2); len(parts) == 2 {
			if strings.TrimSpace(parts[0]) == "exec" {
				bare[strings.TrimSpace(parts[1])] = true
			}
		} else if tok == "exec" {
			bare["exec"] = true
		}
	}
}

var installedPkgDocCues = []string{
	"installed sdk",
	"installed skill",
	"installed cli",
	"installed package",
	"alongside that `package.json`",
	"next to that manifest",
	"in node_modules",
}

func isWorkspaceProtocolVersion(ver string) bool {
	return strings.HasPrefix(strings.TrimSpace(ver), "workspace:")
}

// MergePackageScriptsAndBins indexes script keys and runnable dependency binary names from a package.json payload (@intent polyglot_ast_gate_spec.md).
func MergePackageScriptsAndBins(raw []byte, scriptsDst, binsDst map[string]bool) {
	var parsed struct {
		Scripts         map[string]string `json:"scripts"`
		Dependencies    map[string]string `json:"dependencies"`
		DevDependencies map[string]string `json:"devDependencies"`
		Bin             json.RawMessage   `json:"bin"`
	}
	if json.Unmarshal(raw, &parsed) != nil {
		return
	}
	for k := range parsed.Scripts {
		scriptsDst[k] = true
	}
	if binsDst == nil {
		return
	}
	mergeDepBinStems(parsed.Dependencies, binsDst)
	mergeDepBinStems(parsed.DevDependencies, binsDst)
	mergeBinMapKeys(parsed.Bin, binsDst)
}

func mergeDepBinStems(deps map[string]string, binsDst map[string]bool) {
	for name := range deps {
		unscoped := name
		if slash := strings.LastIndexByte(name, '/'); slash >= 0 {
			unscoped = name[slash+1:]
		}
		if unscoped == "" {
			continue
		}
		binsDst[unscoped] = true
		if stem := strings.TrimSuffix(unscoped, "-cli"); stem != "" {
			binsDst[stem] = true
		}
	}
}

func mergeBinMapKeys(raw json.RawMessage, binsDst map[string]bool) {
	if len(raw) == 0 {
		return
	}
	var binMap map[string]string
	if json.Unmarshal(raw, &binMap) == nil {
		for k := range binMap {
			if k != "" {
				binsDst[k] = true
			}
		}
	}
}

// IsInstalledPackageDocLine reports whether prose references files shipped inside an external installed SDK package (@intent polyglot_ast_gate_spec.md).
func IsInstalledPackageDocLine(line string) bool {
	low := strings.ToLower(line)
	for _, cue := range installedPkgDocCues {
		if strings.Contains(low, cue) {
			return true
		}
	}
	return false
}

// NestedWorkspaceEntryStems returns standard entrypoint stem candidates for nested monorepo workspace packages (@intent polyglot_ast_gate_spec.md).
func NestedWorkspaceEntryStems() []string {
	return []string{
		"./index", "./main", "./app", "./App", "./server", "./cli",
		"./src/index", "./src/main", "./src/app", "./src/App", "./src/server", "./src/cli",
	}
}
