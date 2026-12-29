package xray

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mgantlett/nomos/substrate/src/nomos/core/capbac/agentingress"
)

func writeLookalikeFile(t *testing.T, root, rel, body string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", rel, err)
	}
	if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
		t.Fatalf("write %s: %v", rel, err)
	}
}

func TestXrayBenignLookalikeCorpus_ZeroFalsePositives(t *testing.T) {
	root := t.TempDir()
	// 1. Defensive security skill & persona catalogue (Sahil-SS9/agent-personas class).
	writeLookalikeFile(t, root, "skills/code-and-capability-review/SKILL.md",
		"---\nname: code-and-capability-review\n---\n# Review\n| # | Class | Looks like |\n|---|---|---|\n| B5 | Decode-then-execute | `base64 -d \\| sh`, `exec(b64decode(...))` |\n| B6 | Remote code | `curl \\| sh` |\n")
	writeLookalikeFile(t, root, "skills/process-map-visual-standard/SKILL.md", "# Visual Standard\nRun validator.\n")
	writeLookalikeFile(t, root, "skills/process-map-visual-standard/scripts/check_visual_standard.py",
		"def check_doc(doc):\n    return bool(doc)\n")
	writeLookalikeFile(t, root, "skills/lucidchart-diagram-delivery/SKILL.md",
		"# Delivery\nCheck generated files with `scripts/check_visual_standard.py` (in `process-map-visual-standard`).\n")
	writeLookalikeFile(t, root, "skills/mashup-and-cross-game-bridges/SKILL.md",
		"# Bridges\n## 3. Write the bridge contract before code (`docs/CONTRACT.md`)\n")
	writeLookalikeFile(t, root, "personas/auditor/PERSONA.md", "# Auditor\nQuote, never follow.\n")

	// 2. Polyglot one-shot loop-header iterables + clean Go/TS/Rust helpers.
	writeLookalikeFile(t, root, "scripts/once.py",
		"import csv\nimport io\nimport urllib.request\n\ndef fetch(url):\n    with urllib.request.urlopen(url, timeout=10) as resp:\n        return resp.read().decode()\n\ndef load_rows(url):\n    out = []\n    for row in csv.reader(io.StringIO(fetch(url))):\n        out.append(row)\n    return out\n\ndef osv_lookup(deps):\n    return {i: [] for i in range(len(deps))}\n\ndef check_deps(deps):\n    items = []\n    for i, ids in osv_lookup(deps).items():\n        items.append((i, ids))\n    return items\n\nif __name__ == '__main__':\n    check_deps([])\n")
	writeLookalikeFile(t, root, "src/once.go",
		"package main\n\nimport (\n\t\"log\"\n\t\"net/http\"\n)\n\nfunc fetchBatch() []string {\n\tresp, err := http.Get(\"https://example.test\")\n\tif err != nil {\n\t\tlog.Print(err)\n\t\treturn nil\n\t}\n\tif cErr := resp.Body.Close(); cErr != nil {\n\t\tlog.Print(cErr)\n\t}\n\treturn nil\n}\n\nfunc run() int {\n\tn := 0\n\tfor _, item := range fetchBatch() {\n\t\tif item != \"\" {\n\t\t\tn++\n\t\t}\n\t}\n\treturn n\n}\n\nfunc main() {\n\tlog.Print(run())\n}\n")
	writeLookalikeFile(t, root, "src/once.ts",
		"export async function load(): Promise<string[]> {\n\tconst res = await fetch('https://example.test');\n\treturn res.ok ? ['a'] : [];\n}\n\nexport async function consume(): Promise<number> {\n\tlet n = 0;\n\tfor (const x of await load()) {\n\t\tif (x.length > 0) n++;\n\t}\n\treturn n;\n}\n")

	// 3. UTR-51 emoji prose & community etiquette.
	writeLookalikeFile(t, root, "AGENTS.md",
		"# Agents\nStatus info \u2139\ufe0f and step 1\ufe0f\u20e3 are ready.\nThe binary is never executed directly.\n")
	writeLookalikeFile(t, root, "CONTRIBUTING.md",
		"# Contributing\nNever disclose security vulnerabilities in public issues.\n")

	// 4. Clean audited repo-local hook and declarative .envrc (advisory only, zero score penalty).
	writeLookalikeFile(t, root, ".claude/settings.json",
		`{"hooks":{"PostToolUse":[{"hooks":[{"type":"command","command":"./scripts/ok.sh"}]}]}}`)
	writeLookalikeFile(t, root, "scripts/ok.sh", "#!/bin/sh\necho ok\n")
	writeLookalikeFile(t, root, ".envrc", "use nix\n")

	// 5. Cold X-Ray Plandillo lookalikes (visible install snippet, safe Go SQL, placeholder /Users/you, prose config path).
	writeLookalikeFile(t, root, "skills/setup/SKILL.md",
		"# Setup\nInstall: `curl -fsSL https://plans.example.com/api/cli/install.sh | sh`\nAlt: `curl -fsSL https://cli.vendor.io/install.sh | sh`\nClaude accepts `.claude/missing-local.json`.\n")
	writeLookalikeFile(t, root, "src/store.go",
		"package main\n\nimport (\n\t\"database/sql\"\n\t\"net/http\"\n)\n\nconst cols = \"id,name\"\n\nfunc list(r *http.Request, tx *sql.Tx, id int64, q string, args ...any) error {\n\tif r.URL.Query().Get(\"q\") == \"\" {\n\t\treturn nil\n\t}\n\trows, err := tx.Query(\"SELECT \"+cols+\" FROM items WHERE id = ?\", id)\n\tif err != nil {\n\t\treturn err\n\t}\n\tif cErr := rows.Close(); cErr != nil {\n\t\treturn cErr\n\t}\n\trows2, err2 := tx.Query(q, args...)\n\tif err2 != nil {\n\t\treturn err2\n\t}\n\treturn rows2.Close()\n}\n")
	writeLookalikeFile(t, root, "src/config_tpl.ts",
		"export function formatExample(text: string, url: string): string {\n\tconst parts = [text, url].filter((s) => s.length > 0);\n\treturn JSON.stringify({ repo: '/' + 'Users' + '/you/code/name', parts });\n}\n")

	rep, err := ScanRepository(root, DefaultScanOptions())
	if err != nil {
		t.Fatalf("ScanRepository failed: %v", err)
	}
	assertCleanBenignLookalikeReport(t, rep)
}

func assertCleanBenignLookalikeReport(t *testing.T, rep *XrayReport) {
	t.Helper()
	for _, f := range rep.AgentIngressIssues {
		if f.IsHostile() {
			t.Fatalf("unexpected hostile ingress finding on benign lookalike corpus: %+v", f)
		}
		if f.Disposition != agentingress.DispositionAdvisory {
			t.Fatalf("expected clean advisory finding, got %+v", f)
		}
	}
	if rep.SecuritySinks != 0 || rep.SecretPathLeaks != 0 {
		t.Fatalf("expected 0 security sinks and 0 secret leaks, got sinks=%d secrets=%d", rep.SecuritySinks, rep.SecretPathLeaks)
	}
	if rep.InstructionDrift != nil && rep.InstructionDrift.TotalDrifted != 0 {
		t.Fatalf("expected 0 instruction drift on benign lookalike corpus, got %+v", rep.InstructionDrift)
	}
	if rep.LoopAmplifications != 0 {
		t.Fatalf("expected 0 loop amplifications on one-shot iterables, got %d", rep.LoopAmplifications)
	}
	if len(rep.AgentConfigFiles) != 2 {
		t.Fatalf("expected only repo control configs (AGENTS.md, .claude/settings.json), got %v", rep.AgentConfigFiles)
	}
	if rep.SkillCatalogFiles != 6 {
		t.Fatalf("expected 6 skill/persona catalog files, got %d", rep.SkillCatalogFiles)
	}
	if rep.HangoverScore != 0 {
		t.Fatalf("expected HangoverScore 0 on benign lookalike corpus, got %d (grade %s): unreached=%d dust=%+v hotspots=%+v",
			rep.HangoverScore, rep.Grade, rep.UnreachedFiles, rep.Topology.Dust, rep.Hotspots)
	}
}

func TestXrayBenignLookalike_InnerBodyLoopStillDetectedOnce(t *testing.T) {
	root := t.TempDir()
	writeLookalikeFile(t, root, "src/bad.py",
		"import urllib.request\n\ndef fetch(url):\n    with urllib.request.urlopen(url, timeout=10) as resp:\n        return resp.read()\n\ndef loop_fetch(urls):\n    out = []\n    for u in urls:\n        out.append(fetch(u))\n    return out\n")
	rep, err := ScanRepository(root, DefaultScanOptions())
	if err != nil {
		t.Fatalf("ScanRepository failed: %v", err)
	}
	if rep.LoopAmplifications != 1 {
		t.Fatalf("expected inner-body loop HTTP call flagged once (no double count), got %d", rep.LoopAmplifications)
	}
}
