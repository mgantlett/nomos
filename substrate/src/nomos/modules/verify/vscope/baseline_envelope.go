package vscope

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/mgantlett/nomos/substrate/src/nomos/core/config"
	"github.com/mgantlett/nomos/substrate/src/nomos/core/constants"
)

// BaselineEnvelopeBounds records Day-0 observed structural ceilings from nomos.baseline.json (@intent polyglot_ast_gate_spec.md).
type BaselineEnvelopeBounds struct {
	ObservedMaxFileLOC      int `json:"observed_max_file_loc"`
	ObservedMaxFuncLOC      int `json:"observed_max_func_loc"`
	ObservedMaxComplexity   int `json:"observed_max_complexity"`
	ObservedMaxCDS          int `json:"observed_max_cds"`
	ObservedMaxPackageFiles int `json:"observed_max_package_files"`
}

type baselineManifestEnvelopeDoc struct {
	SchemaVersion    string                 `json:"schema_version"`
	BaselineEnvelope BaselineEnvelopeBounds `json:"baseline_envelope"`
}

// LoadBaselineEnvelopeBounds reads baseline_envelope bounds from nomos.baseline.json in root when present (@intent polyglot_ast_gate_spec.md).
func LoadBaselineEnvelopeBounds(root string) (BaselineEnvelopeBounds, bool) {
	if root == "" {
		return BaselineEnvelopeBounds{}, false
	}
	raw, err := os.ReadFile(filepath.Join(root, constants.FileNomosBaselineJSON))
	if err != nil {
		return BaselineEnvelopeBounds{}, false
	}
	var doc baselineManifestEnvelopeDoc
	if err := json.Unmarshal(raw, &doc); err != nil || doc.SchemaVersion == "" {
		return BaselineEnvelopeBounds{}, false
	}
	return doc.BaselineEnvelope, true
}

// ApplyBaselineEnvelopeToUnset lifts default or unset threshold slots to Day-0 nomos.baseline.json bounds when strict_mode is false (@intent polyglot_ast_gate_spec.md).
func ApplyBaselineEnvelopeToUnset(ctx *VerifyContext, cfg *config.EcosystemConfig, dsts []*int, vals []int) {
	if cfg == nil || cfg.Governance.QualityGates.StrictMode {
		return
	}
	env, ok := LoadBaselineEnvelopeBounds(ResolveTargetRootOrDot(ctx))
	if !ok {
		return
	}
	def := config.DefaultNomosConfig().Governance.QualityGates.Thresholds
	defVals := []int{def.MaxFileLOC, def.MaxFuncLOC, def.MaxCyclomaticComplexity, def.MaxCognitiveDebtScore}
	bounds := []int{env.ObservedMaxFileLOC, env.ObservedMaxFuncLOC, env.ObservedMaxComplexity, env.ObservedMaxCDS}
	for i, b := range bounds {
		if i < len(vals) && i < len(dsts) && (vals[i] <= 0 || vals[i] == defVals[i]) && b > *dsts[i] {
			*dsts[i] = b
		}
	}
}
