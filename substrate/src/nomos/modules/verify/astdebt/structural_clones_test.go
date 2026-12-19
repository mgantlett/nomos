package astdebt_test

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mgantlett/nomos/substrate/src/nomos/modules/verify/astdebt"
)

func TestDetectStructuralClones_ParallelLargeCorpusDeterminism(t *testing.T) {
	pyBody := []byte(`def transform_alpha(items):
    out = []
    for item in items:
        if item is None:
            continue
        val = str(item).strip()
        if len(val) > 3:
            out.append(val.lower())
        else:
            out.append("default")
    return out
`)
	goBody := []byte(`package demo

func computeOne(xs []int) int {
	total := 0
	count := 0
	for _, v := range xs {
		if v < 0 {
			continue
		}
		count++
		if v > 10 {
			total += v * 2
		} else {
			total += v
		}
	}
	if count == 0 || total == 0 {
		return -1
	}
	return total + count
}
`)
	files := make(map[string][]byte, 48)
	for i := 0; i < 24; i++ {
		files[fmt.Sprintf("pkg/mod_%02d.py", i)] = pyBody
		files[fmt.Sprintf("cmd/mod_%02d.go", i)] = goBody
	}

	first := astdebt.DetectStructuralClones(files, astdebt.DefaultMinCloneLines)
	second := astdebt.DetectStructuralClones(files, astdebt.DefaultMinCloneLines)
	if len(first) != 2 || len(second) != 2 {
		t.Fatalf("expected 2 deterministic clone groups across 48 files, got %d and %d", len(first), len(second))
	}
	if first[0].Hash != second[0].Hash || len(first[0].Occurrences) != 24 {
		t.Fatalf("expected deterministic 24-occurrence clone bucket, got %+v", first[0])
	}
}

// @verifies TC-TS-29
func TestDetectNearCloneShingles_FlagsType3CopyPasteTemplateAndAllowsDistinctFuncs(t *testing.T) {
	fileA := []byte(`package audit

import "strings"

func ValidateOrderRows(rows []string) []string {
	var out []string
	seen := make(map[string]bool)
	skipped := 0
	for _, raw := range rows {
		clean := strings.TrimSpace(raw)
		if clean == "" {
			skipped++
			continue
		}
		if strings.HasPrefix(clean, "#") {
			skipped++
			continue
		}
		norm := strings.ToLower(clean)
		norm = strings.TrimSuffix(norm, ";")
		norm = strings.TrimSpace(norm)
		if norm == "none" {
			skipped++
			continue
		}
		if seen[norm] {
			continue
		}
		seen[norm] = true
		if len(norm) > 64 {
			norm = norm[:64]
		}
		out = append(out, norm)
	}
	if skipped > 100 || len(out) == 0 {
		return nil
	}
	return out
}
`)
	fileB := []byte(`package audit

import "strings"

func ValidateInvoiceEntries(entries []string) []string {
	var result []string
	visited := make(map[string]bool)
	ignored := 0
	for _, item := range entries {
		trimmed := strings.TrimSpace(item)
		if trimmed == "" {
			ignored++
			continue
		}
		if strings.HasPrefix(trimmed, "//") {
			ignored++
			continue
		}
		canon := strings.ToLower(trimmed)
		canon = strings.TrimSuffix(canon, ",")
		canon = strings.TrimSpace(canon)
		if canon == "null" {
			ignored++
			continue
		}
		if visited[canon] {
			continue
		}
		visited[canon] = true
		if len(canon) > 128 {
			canon = canon[:128]
		}
		canon = strings.TrimPrefix(canon, "./")
		result = append(result, canon)
	}
	if ignored > 200 || len(result) == 0 {
		return nil
	}
	return result
}

func ComputeHistogram(nums []int) map[int]int {
	counts := make(map[int]int)
	total := 0
	for i, n := range nums {
		if n < 0 {
			n = -n
		}
		counts[n] += i + 1
		total += n
		if total > 1000 {
			counts[0] = total
		}
	}
	if total == 0 {
		return nil
	}
	return counts
}
`)
	near := astdebt.DetectNearCloneShingles(map[string][]byte{"order.go": fileA, "invoice.go": fileB})
	if len(near) != 1 || len(near[0].Occurrences) != 2 {
		t.Fatalf("expected 1 Type-3 shingle near-clone group across order.go and invoice.go, got %+v", near)
	}
	combined := astdebt.DetectStructuralClones(map[string][]byte{"order.go": fileA, "invoice.go": fileB}, astdebt.DefaultMinCloneLines)
	if len(combined) != 1 {
		t.Fatalf("expected DetectStructuralClones to surface 1 Type-3 shingle group without exact match, got %+v", combined)
	}
}

func TestNomosSubstrateZeroNearCloneShingles(t *testing.T) {
	substrateRoot := filepath.Join("..", "..", "..", "..", "..")
	files := make(map[string][]byte)
	err := filepath.WalkDir(substrateRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d == nil || d.IsDir() {
			return nil
		}
		if strings.HasSuffix(d.Name(), ".go") && !strings.HasSuffix(d.Name(), "_test.go") && !strings.Contains(filepath.ToSlash(path), "/testdata/") {
			if raw, rErr := os.ReadFile(path); rErr == nil {
				rel, _ := filepath.Rel(substrateRoot, path)
				files[filepath.ToSlash(rel)] = raw
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	near := astdebt.DetectNearCloneShingles(files)
	for _, cg := range near {
		t.Logf("Near-clone shingle group [%s] (%d LOC): %+v", cg.Hash, cg.LineCount, cg.Occurrences)
	}
	if len(near) > 0 {
		t.Fatalf("expected 0 Type-3 near-clone shingle pairs across nomos substrate, got %d", len(near))
	}
}

func TestDetectStructuralClones_JSAndPHPExactAndType3Shingles(t *testing.T) {
	jsA := []byte(`export function normalizeOrderItems(rows) {
  const out = [];
  const seen = new Set();
  let skipped = 0;
  for (const raw of rows) {
    const clean = String(raw || '').trim();
    if (!clean) {
      skipped += 1;
      continue;
    }
    if (clean.startsWith('#')) {
      skipped += 1;
      continue;
    }
    const lower = clean.toLowerCase();
    const trimmed = lower.replace(/;$/, '').trim();
    if (trimmed === 'none') {
      skipped += 1;
      continue;
    }
    if (seen.has(trimmed)) {
      continue;
    }
    seen.add(trimmed);
    const clipped = trimmed.length > 64 ? trimmed.slice(0, 64) : trimmed;
    out.push(clipped);
  }
  if (skipped > 100 || out.length === 0) {
    return [];
  }
  return out;
}
`)
	jsB := []byte(`export function normalizeInvoiceItems(rows) {
  const out = [];
  const seen = new Set();
  let skipped = 0;
  for (const raw of rows) {
    const clean = String(raw || '').trim();
    if (!clean) {
      skipped += 1;
      continue;
    }
    if (clean.startsWith('//')) {
      skipped += 1;
      continue;
    }
    const lower = clean.toLowerCase();
    const trimmed = lower.replace(/;$/, '').trim();
    if (trimmed === 'null') {
      skipped += 1;
      continue;
    }
    if (seen.has(trimmed)) {
      continue;
    }
    seen.add(trimmed);
    const clipped = trimmed.length > 128 ? trimmed.slice(0, 128) : trimmed;
    out.push(clipped);
  }
  if (skipped > 200 || out.length === 0) {
    return [];
  }
  return out;
}
`)
	jsB = append(jsB[:len(jsB)-len("  return out;\n}\n")], []byte("  out.sort();\n  return out;\n}\n")...)
	nearJS := astdebt.DetectStructuralClones(map[string][]byte{"a.js": jsA, "b.js": jsB}, astdebt.DefaultMinCloneLines)
	if len(nearJS) != 1 || len(nearJS[0].Occurrences) != 2 {
		t.Fatalf("expected 1 JS Type-3 shingle near-clone group, got %+v", nearJS)
	}
	exactJS := astdebt.DetectStructuralClones(map[string][]byte{"a.js": jsA, "b.js": jsA}, astdebt.DefaultMinCloneLines)
	if len(exactJS) != 1 {
		t.Fatalf("expected exact JS clone not to be double-counted by shingles, got %d (%+v)", len(exactJS), exactJS)
	}
	phpFn := []byte("<?php\nfunction cleanRows(array $rows): array {\n  $out = [];\n  foreach ($rows as $row) {\n    $t = trim($row);\n    if ($t === '') {\n      continue;\n    }\n    $out[] = strtolower($t);\n  }\n  return $out;\n}\n")
	exactPHP := astdebt.DetectStructuralClones(map[string][]byte{"a.php": phpFn, "b.php": phpFn}, astdebt.DefaultMinCloneLines)
	if len(exactPHP) != 1 {
		t.Fatalf("expected 1 PHP exact clone group, got %+v", exactPHP)
	}
}
