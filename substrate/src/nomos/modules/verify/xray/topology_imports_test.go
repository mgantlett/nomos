package xray_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mgantlett/nomos/substrate/src/nomos/modules/verify/xray"
)

func TestTopologyImports_RustModAndCHeaderPairing(t *testing.T) {
	root := filepath.Join(t.TempDir(), "rust-c-app")
	mustWrite := func(rel, body string) {
		full := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	mustWrite("src/main.rs", "mod engine;\nfn main() { let _ = engine::tick(); }\n")
	mustWrite("src/engine.rs", "use crate::math;\npub fn tick() -> i32 { math::step() }\n")
	mustWrite("src/math.rs", "pub fn step() -> i32 { 1 }\n")
	mustWrite("native/main.c", "#include \"codec.h\"\nint main(void) { return decode_frame(); }\n")
	mustWrite("native/codec.h", "int decode_frame(void);\n")
	mustWrite("native/codec.c", "#include \"codec.h\"\nint decode_frame(void) { return 0; }\n")

	rep, err := xray.ScanRepository(root, xray.DefaultScanOptions())
	if err != nil {
		t.Fatalf("ScanRepository failed: %v", err)
	}
	if rep.UnreachedFiles != 0 || rep.SpineDepth < 3 {
		t.Fatalf("expected 0 unreached files and SpineDepth>=3, got unreached=%d spine=%d dust=%+v",
			rep.UnreachedFiles, rep.SpineDepth, rep.Topology.Dust)
	}
}

func TestTopologyImports_RustWorkspaceModsPathsAndTests(t *testing.T) {
	root := filepath.Join(t.TempDir(), "rust-workspace")
	mustWrite := func(rel, body string) {
		full := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	mustWrite("Cargo.toml", "[workspace]\nmembers = [\"cockpit\", \"crates/delve\"]\n")
	mustWrite("cockpit/Cargo.toml", "[package]\nname = \"cockpit\"\nversion = \"0.1.0\"\n")
	mustWrite("cockpit/src/main.rs", "pub(crate) mod ui;\nuse delve::rules::cards::Card;\nfn main() { let _ = (ui::render(), Card); }\n")
	mustWrite("cockpit/src/ui.rs", "pub(super) mod draw;\npub fn render() -> i32 { draw::stage() }\n")
	mustWrite("cockpit/src/ui/draw.rs", "mod stage_view;\n#[path = \"extra/hud.rs\"]\nmod hud;\npub fn stage() -> i32 { stage_view::paint() + hud::score() }\n")
	mustWrite("cockpit/src/ui/draw/stage_view.rs", "use super::hud::score;\npub fn paint() -> i32 { score() }\n")
	mustWrite("cockpit/src/ui/draw/extra/hud.rs", "include!(\"hud_consts.rs\");\npub fn score() -> i32 { HUD_VAL }\n")
	mustWrite("cockpit/src/ui/draw/extra/hud_consts.rs", "pub const HUD_VAL: i32 = 42;\n")

	mustWrite("crates/delve/Cargo.toml", "[package]\nname = \"delve\"\nversion = \"0.1.0\"\n")
	mustWrite("crates/delve/src/lib.rs", "pub mod rules;\n")
	mustWrite("crates/delve/src/rules.rs", "pub(crate) mod cards;\npub use self::cards::Card;\n")
	mustWrite("crates/delve/src/rules/cards.rs", "pub struct Card;\n")
	mustWrite("crates/delve/examples/demo.rs", "use delve::rules::cards::Card;\nfn main() { let _ = Card; }\n")

	// Integration & workspace tests should never be flagged as unreached production dust.
	mustWrite("tests/cockpit/app/tests.rs", "use delve::rules::cards::Card;\n#[test]\nfn ok() { let _ = Card; }\n")
	mustWrite("crates/delve/tests/arena_tests.rs", "#[test]\nfn arena() {}\n")

	rep, err := xray.ScanRepository(root, xray.DefaultScanOptions())
	if err != nil {
		t.Fatalf("ScanRepository failed: %v", err)
	}
	if rep.UnreachedFiles != 0 {
		t.Fatalf("expected 0 unreached production files across Rust workspace, got %d dust=%+v",
			rep.UnreachedFiles, rep.Topology.Dust)
	}
}

func TestTopologyImports_ESMWorkerURLAndPluginJSONEntrypoint(t *testing.T) {
	root := filepath.Join(t.TempDir(), "esm-worker-plugin")
	mustWrite := func(rel, body string) {
		full := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mustWrite("package.json", "{\"name\":\"demo\",\"main\":\"src/index.js\"}\n")
	mustWrite("src/index.js", "export function boot() { return new Worker(new URL('./index_worker.js', import.meta.url)); }\n")
	mustWrite("src/index_worker.js", "export function runWorker() { return 1; }\n")
	mustWrite("integrations/plugin/plugin.json", "{\"name\":\"demo-plugin\",\"script\":\"backend/main.mjs\"}\n")
	mustWrite("integrations/plugin/backend/main.mjs", "export function start() { return 2; }\n")

	rep, err := xray.ScanRepository(root, xray.DefaultScanOptions())
	if err != nil {
		t.Fatalf("ScanRepository failed: %v", err)
	}
	if rep.UnreachedFiles != 0 {
		t.Fatalf("expected 0 unreached files for ESM worker URL and plugin.json entrypoint, got %d dust=%+v",
			rep.UnreachedFiles, rep.Topology.Dust)
	}
}

func TestTopologyImports_WildRepoPrecisionRootsAndAliases(t *testing.T) {
	root := filepath.Join(t.TempDir(), "wild-roots")
	mustWrite := func(rel, body string) {
		full := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mustWrite("composer.json", "{\"name\":\"demo/lib\",\"type\":\"library\",\"autoload\":{\"psr-4\":{\"Demo\\\\\":\"src/\"}}}\n")
	mustWrite("src/Handler/StreamHandler.php", "<?php\nnamespace Demo\\Handler;\nclass StreamHandler {}\n")
	mustWrite("fastmcp_slim/fastmcp/__init__.py", "from fastmcp.server.core import run\n")
	mustWrite("fastmcp_slim/fastmcp/server/core.py", "def run():\n    return 1\n")
	mustWrite("integrations/codexpp/codexpp.json", "{\"meta\":{\"script\":\"backend/main.mjs\"}}\n")
	mustWrite("integrations/codexpp/backend/main.mjs", "export function boot() { return 1; }\n")
	mustWrite("clients/web/package.json", "{\"name\":\"web\",\"main\":\"main.ts\"}\n")
	mustWrite("clients/web/main.ts", "import { cfg } from '@inspector/core/mcp/config.js';\nexport const x = cfg;\n")
	mustWrite("core/mcp/config.ts", "export const cfg = 1;\n")
	mustWrite("build-logic/convention/src/main/kotlin/Plugin.kt", "fun apply() = 1\n")
	mustWrite("src/Polly.Core/Polly.Core.csproj", "<Project Sdk=\"Microsoft.NET.Sdk\"><PropertyGroup><TargetFramework>net8.0</TargetFramework></PropertyGroup></Project>\n")
	mustWrite("src/Polly.Core/Policy.cs", "namespace Polly;\npublic class Policy { public int Run() => 1; }\n")
	mustWrite("examples/demo.ts", "export function demo() { return 1; }\n")

	rep, err := xray.ScanRepository(root, xray.DefaultScanOptions())
	if err != nil {
		t.Fatalf("ScanRepository failed: %v", err)
	}
	if rep.UnreachedFiles != 0 {
		t.Fatalf("expected 0 unreached files across wild-repo precision fixtures, got %d dust=%+v",
			rep.UnreachedFiles, rep.Topology.Dust)
	}
}
