package vscope

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mgantlett/nomos/substrate/src/nomos/core/config"
	"github.com/mgantlett/nomos/substrate/src/nomos/core/constants"
)

// @verifies TC-POLY-008
func TestBaselineEnvelopeLoadingAndApply(t *testing.T) {
	if _, ok := LoadBaselineEnvelopeBounds(""); ok {
		t.Fatalf("expected empty root to return ok=false")
	}
	dir := t.TempDir()
	if _, ok := LoadBaselineEnvelopeBounds(dir); ok {
		t.Fatalf("expected missing baseline json to return ok=false")
	}
	baseline := `{"schema_version":"1.0","baseline_envelope":{"observed_max_file_loc":1200,"observed_max_func_loc":110,"observed_max_complexity":26,"observed_max_cds":180,"observed_max_package_files":18}}`
	if err := os.WriteFile(filepath.Join(dir, constants.FileNomosBaselineJSON), []byte(baseline), 0o644); err != nil {
		t.Fatalf("write baseline: %v", err)
	}
	env, ok := LoadBaselineEnvelopeBounds(dir)
	if !ok || env.ObservedMaxFileLOC != 1200 || env.ObservedMaxComplexity != 26 || env.ObservedMaxCDS != 180 {
		t.Fatalf("unexpected envelope: ok=%v env=%+v", ok, env)
	}

	ctx := &VerifyContext{RepoRoot: dir, WorktreePath: dir}
	cfg := config.DefaultNomosConfig()
	cfg.Governance.QualityGates.StrictMode = false
	maxFile, maxFunc, maxCC, maxCDS := 400, 60, 14, 45
	dsts := []*int{&maxFile, &maxFunc, &maxCC, &maxCDS}
	vals := []int{0, 80, 0, 0}
	maxFunc = 80
	ApplyBaselineEnvelopeToUnset(ctx, cfg, dsts, vals)
	if maxFile != 1200 || maxFunc != 80 || maxCC != 26 || maxCDS != 180 {
		t.Fatalf("expected unset fields lifted and explicit override preserved, got file=%d func=%d cc=%d cds=%d", maxFile, maxFunc, maxCC, maxCDS)
	}

	cfg.Governance.QualityGates.StrictMode = true
	strictFile, strictFunc, strictCC, strictCDS := 400, 60, 14, 45
	ApplyBaselineEnvelopeToUnset(ctx, cfg, []*int{&strictFile, &strictFunc, &strictCC, &strictCDS}, []int{0, 0, 0, 0})
	if strictFile != 400 || strictFunc != 60 || strictCC != 14 || strictCDS != 45 {
		t.Fatalf("expected strict_mode=true to ignore baseline envelope, got file=%d func=%d cc=%d cds=%d", strictFile, strictFunc, strictCC, strictCDS)
	}
}
