package xray_test

import (
	"path/filepath"
	"testing"

	"github.com/mgantlett/nomos/substrate/src/nomos/modules/verify/xray"
)

func TestTopologyPolyglot_PythonRubyJVMCSharpAndCCppReachability(t *testing.T) {
	root := filepath.Join(t.TempDir(), "polyglot-11")

	// Python relative leading-dot imports (from ._client import ... and from . import models)
	writePrecisionFile(t, root, "pkg/__init__.py", "from ._client import Client\nfrom . import models\n")
	writePrecisionFile(t, root, "pkg/_client.py", "from .models import Item\ndef fetch(): return Item()\n")
	writePrecisionFile(t, root, "pkg/models.py", "class Item:\n    pass\n")

	// Ruby gem lib/ require + Rails Zeitwerk app/
	writePrecisionFile(t, root, "gem-a/lib/gema.rb", "require 'gema/worker'\n")
	writePrecisionFile(t, root, "gem-a/lib/gema/worker.rb", "class Worker; def run; 1; end; end\n")
	writePrecisionFile(t, root, "app/models/order.rb", "class Order; def id; 1; end; end\n")

	// Java Spring DI + same-package peer
	writePrecisionFile(t, root, "src/main/java/acme/App.java", "package acme;\n@SpringBootApplication\npublic class App { public static void main(String[] a) { new Helper(); } }\n")
	writePrecisionFile(t, root, "src/main/java/acme/Helper.java", "package acme;\nclass Helper { int ok() { return 1; } }\n")
	writePrecisionFile(t, root, "src/main/java/acme/web/OrderController.java", "package acme.web;\n@RestController\npublic class OrderController { int get() { return 200; } }\n")

	// C# namespace + using + .Tests project exclusion
	writePrecisionFile(t, root, "src/Acme/Engine.cs", "using Acme.Core;\nnamespace Acme {\npublic class Engine { public int Run() { return 1; } }\n}\n")
	writePrecisionFile(t, root, "src/Acme/Core/Rule.cs", "namespace Acme.Core {\npublic class Rule { public int Eval() { return 1; } }\n}\n")
	writePrecisionFile(t, root, "src/Acme.Tests/EngineTester.cs", "namespace Acme.Tests {\npublic class EngineTester { public void Ok() { } }\n}\n")

	// C shared-header compilation unit linkage + C++ include/ header lib
	writePrecisionFile(t, root, "csrc/server.h", "int handle_cmd(void);\n")
	writePrecisionFile(t, root, "csrc/server.c", "#include \"server.h\"\nint main(void) { return handle_cmd(); }\n")
	writePrecisionFile(t, root, "csrc/commands.c", "#include \"server.h\"\nint handle_cmd(void) { return 0; }\n")
	writePrecisionFile(t, root, "include/fmt/core.h", "inline int fmt_ok(void) { return 1; }\n")

	rep, err := xray.ScanRepository(root, xray.DefaultScanOptions())
	if err != nil {
		t.Fatalf("ScanRepository failed: %v", err)
	}
	if rep.UnreachedFiles != 0 {
		t.Fatalf("expected 0 unreached dust across all polyglot ecosystems, got %d dust=%+v",
			rep.UnreachedFiles, rep.Topology.Dust)
	}
}

// @verifies TC-POLY-009
func TestTopologyPolyglot_BloodAndRattleReachabilityAndCoreAnttExclusion(t *testing.T) {
	root := filepath.Join(t.TempDir(), "blood-rattle")

	// Blood package.blood + namespace + qualified reference
	writePrecisionFile(t, root, "apps/hello/package.blood", "Package {\n  name: \"hello\"\n  entry: \"hello.main\"\n}\n")
	writePrecisionFile(t, root, "apps/hello/main.blood", "namespace hello;\nfn main() {\n  std.io.print(\"hi\")\n}\n")
	writePrecisionFile(t, root, "std/io/mod.blood", "namespace std.io;\npub fn print(s: str) { let _ = s }\n")
	writePrecisionFile(t, root, "apps/hello/main_tests.blood", "namespace hello;\nfn test_ok() { assert true }\n")

	// Rattle Bazel crate + mixed .rt/.rs mod resolution + .core.antt exclusion
	writePrecisionFile(t, root, "crates/demo/BUILD.bazel", "rattle_library(\n  name = \"demo\",\n)\n")
	writePrecisionFile(t, root, "crates/demo/src/lib.rt", "mod helper;\npub fn run(x: u8) -> u8 ensures { result >= x } { helper::inc(x) }\n")
	writePrecisionFile(t, root, "crates/demo/src/helper.rs", "pub fn inc(x: u8) -> u8 { x + 1 }\n")
	writePrecisionFile(t, root, "mathlib/nat-rec.core.antt", "def huge : Nat := 0\n")

	rep, err := xray.ScanRepository(root, xray.DefaultScanOptions())
	if err != nil {
		t.Fatalf("ScanRepository failed: %v", err)
	}
	if rep.Languages["blood"] != 3 || rep.Languages["rattle"] != 1 || rep.Languages["rust"] != 1 {
		t.Fatalf("unexpected blood/rattle/rust counts: %+v", rep.Languages)
	}
	if rep.UnreachedFiles != 0 {
		t.Fatalf("expected 0 unreached files, got %d dust=%+v", rep.UnreachedFiles, rep.Topology.Dust)
	}
}
