package xraysamples

import (
	"strings"
	"testing"

	"github.com/mgantlett/nomos/substrate/src/nomos/modules/verify/interproc"
	"github.com/mgantlett/nomos/substrate/src/nomos/modules/verify/polyast"
)

func TestBuildDiversifiedSamples_WorstFirstAndCaps(t *testing.T) {
	var hits []CandidateHit
	hits = append(hits,
		CandidateHit{File: "a_early.ts", Line: 10, SubKind: "empty_catch", Detail: "swallowed catch", Weight: 5},
		CandidateHit{File: "a_early.ts", Line: 20, SubKind: "empty_catch", Detail: "swallowed catch", Weight: 5},
	)
	for i := 1; i <= 5; i++ {
		hits = append(hits, CandidateHit{File: "z_worst.ts", Line: i * 10, SubKind: "empty_catch", Detail: "empty catch block", Weight: 5})
	}
	for fIdx := 0; fIdx < 10; fIdx++ {
		name := "m_" + string(rune('a'+fIdx)) + ".ts"
		for l := 1; l <= 4; l++ {
			hits = append(hits, CandidateHit{File: name, Line: l, SubKind: "ignored_error", Detail: "ignored", Weight: 5})
		}
	}
	totals := map[string]int{"a_early.ts": 2, "z_worst.ts": 35}
	rows := BuildDiversifiedSamples(hits, totals)
	if len(rows) != MaxSamplesPerCategory {
		t.Fatalf("expected %d rows, got %d", MaxSamplesPerCategory, len(rows))
	}
	if rows[0].File != "z_worst.ts" || !strings.Contains(rows[0].Detail, "(35 in file)") {
		t.Fatalf("expected z_worst.ts with (35 in file) first, got %+v", rows[0])
	}
	worstCount := 0
	for _, r := range rows {
		if r.File == "z_worst.ts" {
			worstCount++
		}
	}
	if worstCount != MaxSamplesPerFile {
		t.Fatalf("expected MaxSamplesPerFile=%d for z_worst.ts, got %d", MaxSamplesPerFile, worstCount)
	}
}

func TestTopFilesByCount_SortsDescending(t *testing.T) {
	top := TopFilesByCount(map[string]int{"a.ts": 5, "b.ts": 35, "c.ts": 12, "zero.ts": 0}, 2)
	if len(top) != 2 || top[0] != "b.ts" || top[1] != "c.ts" {
		t.Fatalf("expected [b.ts c.ts], got %+v", top)
	}
}

func TestExtractUncheckedErrorHits_TypeScriptAndGo(t *testing.T) {
	tsSrc := []byte("export async function run() {\n  try {\n    await fetch('/api');\n  } catch (e) {}\n}\n")
	tsHits := ExtractUncheckedErrorHits("src/server.ts", tsSrc)
	if len(tsHits) == 0 || tsHits[0].Line <= 0 {
		t.Fatalf("expected line-level TS unchecked error hit, got %+v", tsHits)
	}
	goSrc := []byte("package p\nfunc step() error { return nil }\nfunc f() { _ = step() }\n")
	goHits := ExtractUncheckedErrorHits("pkg/p.go", goSrc)
	if len(goHits) == 0 || goHits[0].Line <= 0 {
		t.Fatalf("expected line-level Go unchecked error hit, got %+v", goHits)
	}
}

func TestExtractWorkaroundStubAndSecurityHits(t *testing.T) {
	waSrc := []byte("package p\n// HACK: temporary bypass\nfunc a() {}\n")
	waHits := ExtractWorkaroundHits("pkg/a.go", waSrc)
	if len(waHits) != 1 || waHits[0].Line != 2 || waHits[0].SubKind != "workaround" {
		t.Fatalf("unexpected workaround hits: %+v", waHits)
	}
	stubSrc := []byte("export function todoFn() {\n  throw new Error('not implemented');\n}\n")
	stubHits := ExtractStubHits("src/todo.ts", "typescript", stubSrc, polyast.DefaultEngineThresholds())
	if len(stubHits) == 0 || stubHits[0].Line <= 0 {
		t.Fatalf("expected line-level stub hit, got %+v", stubHits)
	}
	secSrc := []byte("import sqlite3\ndef bad(cur, uid):\n    return cur.execute(f'SELECT * FROM u WHERE id = {uid}')\n")
	hops := 2
	secHits := ExtractSecurityAndLeakHits("app/run.py", secSrc, &hops, "main -> bad")
	if len(secHits) == 0 || !strings.Contains(secHits[0].Detail, "reachable in 2 hops") {
		t.Fatalf("expected reachable security sink hit, got %+v", secHits)
	}
}

func TestConvertInterprocSuite_AndPhysicsHits(t *testing.T) {
	suite := interproc.SuiteReport{
		ResourceLeaks: []interproc.Finding{{File: "db.go", Line: 42, Symbol: "Open", Detail: "unclosed handle"}},
	}
	hits := ConvertInterprocSuite(suite)
	if len(hits) != 1 || hits[0].SubKind != "resource_lifecycle" || hits[0].Line != 42 {
		t.Fatalf("unexpected interproc conversion: %+v", hits)
	}
	loops := ConvertLoopAmplifications([]polyast.LoopAmplificationFinding{{File: "api.ts", Line: 19, Kind: "http_in_loop", Detail: "fetch in loop"}})
	if len(loops) != 1 || loops[0].SubKind != "loop_amplification" || loops[0].Line != 19 {
		t.Fatalf("unexpected loop conversion: %+v", loops)
	}
}
