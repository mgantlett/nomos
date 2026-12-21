package xraysamples

import (
	"fmt"

	"github.com/mgantlett/nomos/substrate/src/nomos/modules/verify/interproc"
	"github.com/mgantlett/nomos/substrate/src/nomos/modules/verify/physast"
	"github.com/mgantlett/nomos/substrate/src/nomos/modules/verify/polyast"
)

func makePhysicsHit(file string, line int, subKind, detail string, weight int) CandidateHit {
	return CandidateHit{
		File:    file,
		Line:    line,
		SubKind: subKind,
		Detail:  sanitizeDetailText(detail),
		Weight:  weight,
	}
}

// ConvertLoopAmplifications converts loop amplification findings into CandidateHit rows.
func ConvertLoopAmplifications(items []polyast.LoopAmplificationFinding) []CandidateHit {
	out := make([]CandidateHit, 0, len(items))
	for _, it := range items {
		detail := it.Detail
		if detail == "" {
			detail = it.Kind
		}
		out = append(out, makePhysicsHit(it.File, it.Line, "loop_amplification", detail, 5))
	}
	return out
}

// ConvertStateEntropy converts state-soup findings into CandidateHit rows.
func ConvertStateEntropy(items []polyast.StateEntropyFinding) []CandidateHit {
	out := make([]CandidateHit, 0, len(items))
	for _, it := range items {
		detail := fmt.Sprintf("%s (%s)", it.TypeName, it.Kind)
		out = append(out, makePhysicsHit(it.File, it.Line, "state_entropy", detail, 5))
	}
	return out
}

// ConvertFlowCausality converts flow causality findings into CandidateHit rows.
func ConvertFlowCausality(items []physast.FlowCausalityFinding) []CandidateHit {
	out := make([]CandidateHit, 0, len(items))
	for _, it := range items {
		out = append(out, makePhysicsHit(it.File, it.Line, "flow_causality", it.Detail, 6))
	}
	return out
}

// ConvertErrorConservation converts error-conservation findings into CandidateHit rows.
func ConvertErrorConservation(items []physast.ErrorConservationFinding) []CandidateHit {
	out := make([]CandidateHit, 0, len(items))
	for _, it := range items {
		out = append(out, makePhysicsHit(it.File, it.Line, "error_conservation", it.Detail, 5))
	}
	return out
}

// ConvertStabilityGradients converts inverted-gravity package import findings into CandidateHit rows.
func ConvertStabilityGradients(items []physast.StabilityGradientFinding) []CandidateHit {
	out := make([]CandidateHit, 0, len(items))
	for _, it := range items {
		detail := fmt.Sprintf("%s imports volatile %s (dI=%.2f)", it.CallerPkg, it.CalleePkg, it.DeltaI)
		out = append(out, makePhysicsHit(it.File, 0, "inverted_gravity", detail, 6))
	}
	return out
}

// ConvertTemporalCompat converts temporal breaking-change findings into CandidateHit rows.
func ConvertTemporalCompat(items []physast.TemporalCompatFinding) []CandidateHit {
	out := make([]CandidateHit, 0, len(items))
	for _, it := range items {
		detail := fmt.Sprintf("%s %s: %s", it.Surface, it.Symbol, it.Detail)
		out = append(out, makePhysicsHit(it.File, 0, "temporal_breaking", detail, 7))
	}
	return out
}

// ConvertInterprocSuite converts all six 3rd-order interprocedural probe suites into CandidateHit rows.
func ConvertInterprocSuite(suite interproc.SuiteReport) []CandidateHit {
	var out []CandidateHit
	appendGroup := func(items []interproc.Finding, subKind string, weight int) {
		for _, it := range items {
			detail := it.Detail
			if it.Symbol != "" {
				detail = fmt.Sprintf("%s: %s", it.Symbol, detail)
			}
			out = append(out, makePhysicsHit(it.File, it.Line, subKind, detail, weight))
		}
	}
	appendGroup(suite.CallEffects, "call_effect", 6)
	appendGroup(suite.ResourceLeaks, "resource_lifecycle", 6)
	appendGroup(suite.RetryIdempotency, "retry_idempotency", 6)
	appendGroup(suite.WireConservation, "wire_conservation", 7)
	appendGroup(suite.ClosureRaces, "closure_race", 7)
	appendGroup(suite.TestOracleSignals, "mock_theater", 5)
	return out
}
