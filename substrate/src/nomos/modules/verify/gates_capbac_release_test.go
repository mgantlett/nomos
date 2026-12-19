package verify

import (
	"strings"
	"testing"

	"github.com/mgantlett/nomos/substrate/src/nomos/modules/verify/vscope"
)

func TestCapBACLeaseGate_Baseline(t *testing.T) {
	gate := &CapBACLeaseGate{}
	if gate.Name() != "CapBAC Task Lease Authorization Invariant" {
		t.Fatalf("unexpected name: %s", gate.Name())
	}

	ctx := &vscope.VerifyContext{
		IsBaseline: true,
		TaskID:     "",
		Phase:      "IDLE",
	}

	res, err := gate.Evaluate(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.Passed {
		t.Fatalf("expected pass for baseline: %v", res.Message)
	}
}

func TestReleaseReceiptGate(t *testing.T) {
	gate := &ReleaseReceiptGate{}
	if gate.Name() != "Two-Phase Commit Release Receipt Invariant" {
		t.Fatalf("unexpected name: %s", gate.Name())
	}

	ctx := &vscope.VerifyContext{
		RepoRoot: ".",
	}

	res, err := gate.Evaluate(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.Passed {
		t.Fatalf("expected pass for release receipt gate: %v", res.Message)
	}
}

func TestCollectPolyglotStringLiterals_IgnoresBlockCommentsAndSuppressMessage(t *testing.T) {
	javaSrc := []byte("/*\n * Licensed under the Apache License (the \"License\");\n * distributed on an \"AS IS\" BASIS.\n */\nclass Svc {\n  @SuppressWarnings(\"unchecked\")\n  String a = \"CUSTOM_CODE\";\n  String b = \"CUSTOM_CODE\";\n}\n")
	counts := make(map[string]map[string]int)
	collectPolyglotStringLiteralsFromBytes("pkg/Svc.java", javaSrc, counts)
	if counts["pkg"]["License"] != 0 || counts["pkg"]["AS IS"] != 0 || counts["pkg"]["unchecked"] != 0 {
		t.Fatalf("expected block-comment Apache license and @SuppressWarnings strings ignored, got %+v", counts["pkg"])
	}
	if counts["pkg"]["CUSTOM_CODE"] != 2 {
		t.Fatalf("expected real Java code literal counted twice, got %+v", counts["pkg"])
	}

	csSrc := []byte("[SuppressMessage(\"ApiDesign\", \"RS0026\", Justification = \"Grandfathered\")]\npublic class Repo { string x = \"REAL_CONST\"; }\n")
	csCounts := make(map[string]map[string]int)
	collectPolyglotStringLiteralsFromBytes("cs/Repo.cs", csSrc, csCounts)
	if csCounts["cs"]["Grandfathered"] != 0 || csCounts["cs"]["REAL_CONST"] != 1 {
		t.Fatalf("expected SuppressMessage ignored and REAL_CONST counted, got %+v", csCounts["cs"])
	}
}

func TestCollectPolyglotStringLiterals_FiltersBenignPropertyKeys(t *testing.T) {
	var b strings.Builder
	b.WriteString("const rows = [\n")
	for i := 0; i < 12; i++ {
		b.WriteString("  { \"title\": \"x\", \"reason\": \"y\", \"dll\": \"user32.dll\" },\n")
	}
	b.WriteString("];\n")
	counts := make(map[string]map[string]int)
	collectPolyglotStringLiteralsFromBytes("src/win.js", []byte(b.String()), counts)
	if counts["src"]["title"] != 0 || counts["src"]["reason"] != 0 {
		t.Fatalf("expected benign property keys filtered, got %+v", counts["src"])
	}
	if counts["src"]["user32.dll"] != 12 {
		t.Fatalf("expected user32.dll counted 12 times, got %+v", counts["src"])
	}
}
