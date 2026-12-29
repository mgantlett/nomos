package workspace

import (
	"path"
	"testing"

	"github.com/mgantlett/nomos/substrate/src/nomos/core/constants"
)

func TestClassifyAgentFileRole_SeparatesCatalogFromControlConfigs(t *testing.T) {
	cases := []struct {
		rel      string
		wantRole AgentFileRole
		wantInst bool
		wantCtrl bool
	}{
		{"skills/code-and-capability-review/SKILL.md", AgentRoleSkillCatalog, true, true},
		{"personas/security/PERSONA.md", AgentRoleSkillCatalog, false, false},
		{path.Join(constants.DirAgents, "skills/review/SKILL.md"), AgentRoleControlConfig, true, true},
		{".claude/skills/review/SKILL.md", AgentRoleControlConfig, true, true},
		{".claude/settings.json", AgentRoleControlConfig, false, true},
		{"AGENTS.md", AgentRoleControlConfig, true, true},
		{"CLAUDE.md", AgentRoleControlConfig, true, true},
		{".github/workflows/ci.yml", AgentRoleNone, false, true},
		{"src/app.py", AgentRoleNone, false, false},
	}
	for _, tc := range cases {
		if got := ClassifyAgentFileRole(tc.rel); got != tc.wantRole {
			t.Fatalf("%s: role=%q want %q", tc.rel, got, tc.wantRole)
		}
		if got := IsInstructionOrRuleRelPath(tc.rel); got != tc.wantInst {
			t.Fatalf("%s: instruction=%v want %v", tc.rel, got, tc.wantInst)
		}
		if got := IsAgentControlPlaneRelPath(tc.rel); got != tc.wantCtrl {
			t.Fatalf("%s: controlPlane=%v want %v", tc.rel, got, tc.wantCtrl)
		}
	}
}
