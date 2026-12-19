package xray_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mgantlett/nomos/substrate/src/nomos/modules/verify/xray"
)

func TestTopologyRoots_SvelteKitAliasesAndPythonEntrypoints(t *testing.T) {
	webRoot := filepath.Join(t.TempDir(), "svelte-app")
	mustWrite := func(rel, body string) {
		full := filepath.Join(webRoot, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	mustWrite("src/routes/+page.svelte", "<script lang=\"ts\">\nimport { loadFeed } from '$lib/api';\nconst items = loadFeed();\n</script>\n<p>{items}</p>\n")
	mustWrite("src/lib/api.ts", "import { normalize } from './format';\nexport function loadFeed(): string { return normalize('ok'); }\n")
	mustWrite("src/lib/format.ts", "export function normalize(v: string): string { return v.trim(); }\n")
	mustWrite("src/lib/dead_agent_helper.ts", "export function neverCalled(): number { return 99; }\n")

	rep, err := xray.ScanRepository(webRoot, xray.DefaultScanOptions())
	if err != nil {
		t.Fatalf("ScanRepository failed: %v", err)
	}
	if rep.SpineDepth != 3 || rep.ReachableFiles != 3 || rep.UnreachedFiles != 1 {
		t.Fatalf("expected SpineDepth=3 Reachable=3 Unreached=1, got spine=%d reach=%d dust=%d",
			rep.SpineDepth, rep.ReachableFiles, rep.UnreachedFiles)
	}
	if rep.Topology.Dust[0].File != "src/lib/dead_agent_helper.ts" {
		t.Fatalf("expected dead_agent_helper.ts in dust, got %+v", rep.Topology.Dust)
	}
}

func TestScanRepository_Layer4FrameworkRootsAndRootPSR4(t *testing.T) {
	nextRoot := t.TempDir()
	writeF := func(rel, body string) {
		p := filepath.Join(nextRoot, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeF("package.json", `{"name":"web","dependencies":{"next":"15.0.0"}}`)
	writeF("app/layout.tsx", "export default function Layout({ children }: any) { return children; }\n")
	writeF("app/(dash)/page.tsx", "import { Card } from '@/components/card';\nexport default function Page() { return Card(); }\n")
	writeF("components/card.tsx", "export function Card() { return null; }\n")
	rep, err := xray.ScanRepository(nextRoot, xray.DefaultScanOptions())
	if err != nil {
		t.Fatalf("ScanRepository failed: %v", err)
	}
	if rep.UnreachedFiles != 0 {
		t.Fatalf("expected 0 unreached files in Next.js App Router, got %d dust=%+v", rep.UnreachedFiles, rep.Topology.Dust)
	}

	phpRoot := t.TempDir()
	writePHP := func(rel, body string) {
		p := filepath.Join(phpRoot, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writePHP("composer.json", `{"name":"acme/console","type":"library","autoload":{"psr-4":{"Acme\\Console\\":""}}}`)
	writePHP("Command/RunCommand.php", "<?php\nnamespace Acme\\Console\\Command;\nclass RunCommand {}\n")
	phpRep, pErr := xray.ScanRepository(phpRoot, xray.DefaultScanOptions())
	if pErr != nil {
		t.Fatalf("ScanRepository php failed: %v", pErr)
	}
	if phpRep.UnreachedFiles != 0 {
		t.Fatalf("expected 0 unreached files in root PSR-4 PHP library, got %d dust=%+v", phpRep.UnreachedFiles, phpRep.Topology.Dust)
	}
}
