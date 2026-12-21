package xray

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestXraySignalSamples_WorstFirstLineLevelUncheckedAndWorkarounds(t *testing.T) {
	root := t.TempDir()
	write := func(rel, content string) {
		t.Helper()
		full := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("a_one.ts", "export function one() {\n  try { x(); } catch (e) {}\n}\n")
	write("z_many.ts", "// HACK: temporary patch\nexport function many() {\n  try { a(); } catch (e) {}\n  try { b(); } catch (e) {}\n  try { c(); } catch (e) {}\n  try { d(); } catch (e) {}\n}\n")
	rep, err := ScanRepository(root, DefaultScanOptions())
	if err != nil {
		t.Fatalf("ScanRepository: %v", err)
	}
	ue := rep.SignalSamples["unchecked_errors"]
	if len(ue) == 0 || ue[0].File != "z_many.ts" || ue[0].Line <= 0 {
		t.Fatalf("expected z_many.ts line-level sample first for unchecked_errors, got %+v", ue)
	}
	wa := rep.SignalSamples["workarounds"]
	if len(wa) != 1 || wa[0].File != "z_many.ts" || wa[0].Line != 1 {
		t.Fatalf("expected line-level workaround sample on z_many.ts:1, got %+v", wa)
	}
	raw, jErr := json.Marshal(rep)
	if jErr != nil {
		t.Fatal(jErr)
	}
	var wire map[string]any
	if err := json.Unmarshal(raw, &wire); err != nil {
		t.Fatal(err)
	}
	if _, ok := wire["signal_samples"]; !ok {
		t.Fatalf("missing signal_samples wire key in v4.50.5 XrayReport JSON")
	}
}
