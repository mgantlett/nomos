package xraysamples

import (
	"fmt"

	"github.com/mgantlett/nomos/substrate/src/nomos/core/capbac/agentingress"
	"github.com/mgantlett/nomos/substrate/src/nomos/modules/verify"
	"github.com/mgantlett/nomos/substrate/src/nomos/modules/verify/astdebt"
	"github.com/mgantlett/nomos/substrate/src/nomos/modules/verify/polyast"
	"github.com/mgantlett/nomos/substrate/src/nomos/modules/verify/sensorsummary"
)

// DriftEntry carries one instruction-drift finding into sample ranking.
type DriftEntry struct {
	File   string
	Line   int
	Kind   string
	Target string
}

// DustEntry carries one unreached source file into sample ranking.
type DustEntry struct {
	File     string
	LOC      int
	Language string
}

// HotspotEntry carries per-file summary counts needed to rank and extract deep samples.
type HotspotEntry struct {
	File                 string
	Language             string
	LOC                  int
	Stubs                int
	UncheckedErrors      int
	UntrackedWorkarounds int
	SecuritySinks        int
	SecretLeaks          int
	EntrypointHops       *int
	EntrypointPath       string
	PhysicsTotal         int
}

// DarkMatterEntry carries one historical co-change dark-matter pair.
type DarkMatterEntry struct {
	FileA       string
	FileB       string
	CouplingPct int
}

// CorpusInputs bundles already-computed X-Ray findings for diversified sample generation.
type CorpusInputs struct {
	Ingress          []agentingress.AgentIngressFinding
	Drift            []DriftEntry
	Dust             []DustEntry
	Clones           []astdebt.CloneGroup
	MagicClusters    []verify.MagicStringCluster
	BoundaryFindings []sensorsummary.BoundaryDriftFinding
	AllFuncs         []polyast.FunctionMetric
	Hotspots         map[string]HotspotEntry
	Sources          map[string][]byte
	Thresholds       polyast.EngineThresholds
	DarkMatter       []DarkMatterEntry
	PhysicsHits      []CandidateHit
}

// BuildAllCategorySamples builds worst-first diversified samples for all 12 scorecard categories.
func BuildAllCategorySamples(in CorpusInputs) map[string][]SampleRow {
	out := make(map[string][]SampleRow)
	put := func(key string, hits []CandidateHit, totals map[string]int) {
		if rows := BuildDiversifiedSamples(hits, totals); len(rows) > 0 {
			out[key] = rows
		}
	}
	collectDirectSamples(put, in)
	collectStructuralSamples(put, in)
	collectSizeSamples(put, in)
	collectDeepCategorySamples(put, in)
	collectPhysicsCategorySamples(put, in)
	if len(out) == 0 {
		return nil
	}
	return out
}

type sampleSink func(key string, hits []CandidateHit, totals map[string]int)

func collectDirectSamples(put sampleSink, in CorpusInputs) {
	var sc, dr, du []CandidateHit
	for _, f := range in.Ingress {
		sc = append(sc, CandidateHit{
			File:    f.File,
			Line:    max(1, f.Line),
			SubKind: f.RuleID,
			Detail:  f.Summary,
			Weight:  30,
		})
	}
	put("supply_chain", sc, nil)
	for _, it := range in.Drift {
		dr = append(dr, CandidateHit{
			File:    it.File,
			Line:    it.Line,
			SubKind: it.Kind,
			Detail:  it.Target,
			Weight:  4,
		})
	}
	put("drift", dr, nil)
	for _, d := range in.Dust {
		du = append(du, CandidateHit{
			File:    d.File,
			SubKind: "unreached",
			Detail:  fmt.Sprintf("%d LOC unreached (%s)", d.LOC, d.Language),
			Weight:  d.LOC,
		})
	}
	put("dust", du, nil)
}

func collectStructuralSamples(put sampleSink, in CorpusInputs) {
	var cl, bd []CandidateHit
	clTotals := make(map[string]int)
	for _, g := range in.Clones {
		if len(g.Occurrences) == 0 {
			continue
		}
		occ := g.Occurrences[0]
		cl = append(cl, CandidateHit{
			File:    occ.File,
			Line:    occ.StartLine,
			SubKind: "ast_clone",
			Detail:  fmt.Sprintf("%d-line clone (%d sites)", g.LineCount, len(g.Occurrences)),
			Weight:  g.LineCount,
		})
		clTotals[occ.File]++
	}
	put("clones", cl, clTotals)
	for _, mc := range in.MagicClusters {
		bd = append(bd, CandidateHit{
			File:    mc.File,
			SubKind: "magic_string",
			Detail:  fmt.Sprintf("%q (%dx)", mc.Literal, mc.Count),
			Weight:  mc.Count,
		})
	}
	for _, bf := range in.BoundaryFindings {
		bd = append(bd, CandidateHit{
			File:    bf.File,
			Line:    bf.Line,
			SubKind: bf.Kind,
			Detail:  bf.Detail,
			Weight:  8,
		})
	}
	put("boundary_drift", bd, nil)
}

func collectSizeSamples(put sampleSink, in CorpusInputs) {
	var fnHits, mono []CandidateHit
	for _, fn := range in.AllFuncs {
		if fn.LOC > in.Thresholds.MaxFuncLOC || fn.Complexity > in.Thresholds.MaxComplexity {
			fnHits = append(fnHits, CandidateHit{
				File:    fn.File,
				Line:    fn.Line,
				SubKind: "oversized_func",
				Detail:  fmt.Sprintf("%s: %d LOC, V(G)=%d", fn.Name, fn.LOC, fn.Complexity),
				Weight:  max(fn.LOC, fn.Complexity*4),
			})
		}
	}
	put("oversized_funcs", fnHits, nil)
	for _, hs := range in.Hotspots {
		if hs.LOC > in.Thresholds.MaxFileLOC {
			mono = append(mono, CandidateHit{
				File:    hs.File,
				SubKind: "monolith",
				Detail:  fmt.Sprintf("%d LOC (>%d max)", hs.LOC, in.Thresholds.MaxFileLOC),
				Weight:  hs.LOC,
			})
		}
	}
	put("monoliths", mono, nil)
}

func collectDeepCategorySamples(put sampleSink, in CorpusInputs) {
	stubCounts, stubTotals := make(map[string]int), make(map[string]int)
	errCounts, waCounts, secCounts := make(map[string]int), make(map[string]int), make(map[string]int)
	var stubHits, errHits, waHits, secHits []CandidateHit
	for f, hs := range in.Hotspots {
		errCounts[f] = hs.UncheckedErrors
		waCounts[f] = hs.UntrackedWorkarounds
		secCounts[f] = hs.SecuritySinks + hs.SecretLeaks
		if hs.Stubs > 0 {
			stubCounts[f] = hs.Stubs
			stubTotals[f] += hs.Stubs
		}
	}
	for _, f := range TopFilesByCount(stubCounts, MaxDeepExtractFiles) {
		stubHits = append(stubHits, ExtractStubHits(f, in.Hotspots[f].Language, in.Sources[f], in.Thresholds)...)
	}
	for _, f := range TopFilesByCount(errCounts, MaxDeepExtractFiles) {
		errHits = append(errHits, ExtractUncheckedErrorHits(f, in.Sources[f])...)
	}
	for _, f := range TopFilesByCount(waCounts, MaxDeepExtractFiles) {
		waHits = append(waHits, ExtractWorkaroundHits(f, in.Sources[f])...)
	}
	for _, f := range TopFilesByCount(secCounts, MaxDeepExtractFiles) {
		hs := in.Hotspots[f]
		secHits = append(secHits, ExtractSecurityAndLeakHits(f, in.Sources[f], hs.EntrypointHops, hs.EntrypointPath)...)
	}
	put("stubs", stubHits, stubTotals)
	put("unchecked_errors", errHits, errCounts)
	put("workarounds", waHits, waCounts)
	put("security_sinks", secHits, secCounts)
}

func collectPhysicsCategorySamples(put sampleSink, in CorpusInputs) {
	totals := make(map[string]int, len(in.Hotspots))
	for f, hs := range in.Hotspots {
		totals[f] = hs.PhysicsTotal
	}
	hits := append([]CandidateHit(nil), in.PhysicsHits...)
	for _, dm := range in.DarkMatter {
		hits = append(hits, CandidateHit{
			File:    dm.FileA,
			SubKind: "dark_matter",
			Detail:  fmt.Sprintf("co-change with %s (%d%%)", dm.FileB, dm.CouplingPct),
			Weight:  3,
		})
		totals[dm.FileA]++
	}
	put("physics", hits, totals)
}
