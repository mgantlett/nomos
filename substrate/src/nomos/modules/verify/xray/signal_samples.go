// Package xray builds worst-first diversified file-and-line drill-down samples for Scorecard tiles.
package xray

import (
	"github.com/mgantlett/nomos/substrate/src/nomos/modules/verify"
	"github.com/mgantlett/nomos/substrate/src/nomos/modules/verify/astdebt"
	"github.com/mgantlett/nomos/substrate/src/nomos/modules/verify/sensorsummary"
	"github.com/mgantlett/nomos/substrate/src/nomos/modules/verify/xraysamples"
)

func buildSignalSamples(
	acc *scanAccumulator,
	clones []astdebt.CloneGroup,
	magicClusters []verify.MagicStringCluster,
	boundaryFindings []sensorsummary.BoundaryDriftFinding,
	physicsHits []xraysamples.CandidateHit,
) map[string][]XraySignalSample {
	in := xraysamples.CorpusInputs{
		Ingress:          acc.report.AgentIngressIssues,
		Clones:           clones,
		MagicClusters:    magicClusters,
		BoundaryFindings: boundaryFindings,
		AllFuncs:         acc.allFuncs,
		Hotspots:         buildSampleHotspots(acc.hotspotsByFile),
		Sources:          acc.nonTestSources,
		Thresholds:       acc.thresholds,
		PhysicsHits:      physicsHits,
	}
	attachReportMeta(&in, acc.report)
	raw := xraysamples.BuildAllCategorySamples(in)
	if len(raw) == 0 {
		return nil
	}
	out := make(map[string][]XraySignalSample, len(raw))
	for k, rows := range raw {
		wire := make([]XraySignalSample, len(rows))
		for i, r := range rows {
			wire[i] = XraySignalSample{File: r.File, Line: r.Line, Detail: r.Detail}
		}
		out[k] = wire
	}
	return out
}

func attachReportMeta(in *xraysamples.CorpusInputs, rep *XrayReport) {
	if rep.InstructionDrift != nil {
		for _, it := range rep.InstructionDrift.Items {
			in.Drift = append(in.Drift, xraysamples.DriftEntry{
				File:   it.File,
				Line:   it.Line,
				Kind:   it.Kind,
				Target: it.Target,
			})
		}
	}
	if rep.Topology != nil {
		for _, d := range rep.Topology.Dust {
			in.Dust = append(in.Dust, xraysamples.DustEntry{
				File:     d.File,
				LOC:      d.LOC,
				Language: d.Language,
			})
		}
	}
	for _, dm := range rep.DarkMatterPairs {
		in.DarkMatter = append(in.DarkMatter, xraysamples.DarkMatterEntry{
			FileA:       dm.FileA,
			FileB:       dm.FileB,
			CouplingPct: dm.CouplingPct,
		})
	}
}

func buildSampleHotspots(hotspots map[string]*XrayHotspot) map[string]xraysamples.HotspotEntry {
	out := make(map[string]xraysamples.HotspotEntry, len(hotspots))
	for f, hs := range hotspots {
		phys := hs.LoopAmplifications + hs.StateEntropyTypes + hs.FlowCausalityIssues +
			hs.ErrorConservationIssues + hs.InvertedGravityImports + hs.TemporalBreakingChanges +
			hs.TransitiveCallEffects + hs.ResourceLifecycleLeaks + hs.RetryIdempotencyIssues +
			hs.WireConservationDrifts + hs.ClosureRaceHazards + hs.MockTheaterTests
		out[f] = xraysamples.HotspotEntry{
			File:                 hs.File,
			Language:             hs.Language,
			LOC:                  hs.LOC,
			Stubs:                hs.Stubs,
			UncheckedErrors:      hs.UncheckedErrors,
			UntrackedWorkarounds: hs.UntrackedWorkarounds,
			SecuritySinks:        hs.SecuritySinks,
			SecretLeaks:          hs.SecretLeaks,
			EntrypointHops:       hs.EntrypointHops,
			EntrypointPath:       hs.EntrypointPath,
			PhysicsTotal:         phys,
		}
	}
	return out
}
