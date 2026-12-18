package polyast

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

var bench12LangCorpus = []struct {
	file string
	src  []byte
}{
	{"router.go", []byte("package chi\n// Handle routes requests.\nfunc Handle(x int) int {\n\tif x > 0 {\n\t\treturn x + 1\n\t}\n\treturn 0\n}\n")},
	{"match.ts", []byte("/** Match helper. */\nexport function matchVal(x: number, y: number): number {\n  if (x > y) { return x; }\n  return y;\n}\n")},
	{"response.js", []byte("function send(res, status) {\n  if (status >= 400) { return null; }\n  return res;\n}\n")},
	{"Popover.svelte", []byte("<script lang=\"ts\">\nexport let open = false;\nfunction toggle() {\n  if (open) { open = false; } else { open = true; }\n}\n</script>\n<button on:click={toggle}>{open}</button>\n")},
	{"client.py", []byte("def fetch(url: str, retries: int) -> str:\n    if not url or retries < 0:\n        return ''\n    return url\n")},
	{"builder.rb", []byte("def freeze_app(app, flag)\n  if flag && app\n    app.freeze\n  end\nend\n")},
	{"raw.rs", []byte("/// Validate JSON input.\npub fn parse_raw(v: &str) -> Result<usize, ()> {\n    if v.is_empty() {\n        return Err(());\n    }\n    Ok(v.len())\n}\n")},
	{"cjson.c", []byte("int parse_num(int x, int lim) {\n    if (x < 0 || x > lim) { return 0; }\n    return x;\n}\n")},
	{"format.cc", []byte("template <typename T>\nint fmt_val(T x) {\n    if (x > 0) { return 1; }\n    return 0;\n}\n")},
	{"Gson.java", []byte("public class Gson {\n    public int count(int n) {\n        if (n <= 0) { return 0; }\n        return n;\n    }\n}\n")},
	{"Okio.kt", []byte("fun byteLen(s: String): Int {\n    if (s.isEmpty()) { return 0 }\n    return s.length\n}\n")},
	{"Polly.cs", []byte("public class Policy {\n    public int Retry(int n) {\n        if (n <= 0) { return 1; }\n        return n;\n    }\n}\n")},
	{"Monolog.php", []byte("<?php\nclass Logger {\n    public function level(int $v): int {\n        if ($v < 0) { return 0; }\n        return $v;\n    }\n}\n")},
}

// BenchmarkPolyglot12LangCorpus measures hot-path 12-language polyast evaluation at ~4ms per op.
// @verifies TC-BENCH-01
func BenchmarkPolyglot12LangCorpus(b *testing.B) {
	engine, err := GetDefaultEngine()
	if err != nil {
		b.Fatalf("GetDefaultEngine: %v", err)
	}
	ctx := context.Background()
	const batchPasses = 18
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for pass := 0; pass < batchPasses; pass++ {
			for _, item := range bench12LangCorpus {
				rep, pErr := engine.ParseAndEvaluate(ctx, item.file, item.src)
				if pErr != nil || rep == nil {
					b.Fatalf("ParseAndEvaluate(%s): %v", item.file, pErr)
				}
			}
		}
	}
}

// @verifies TC-BENCH-01
func TestPolyglot12LangBenchBaselinePresent(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "polyast_bench_baseline.json"))
	if err != nil {
		t.Fatalf("read polyast_bench_baseline.json: %v", err)
	}
	var metrics map[string]float64
	if err := json.Unmarshal(raw, &metrics); err != nil {
		t.Fatalf("parse polyast_bench_baseline.json: %v", err)
	}
	for _, key := range []string{
		"BenchmarkPolyglot12LangCorpus.ns_op",
		"BenchmarkPolyglot12LangCorpus.B_op",
		"BenchmarkPolyglot12LangCorpus.allocs_op",
	} {
		if metrics[key] <= 0 {
			t.Fatalf("expected positive baseline metric %s, got %v", key, metrics[key])
		}
	}
}
