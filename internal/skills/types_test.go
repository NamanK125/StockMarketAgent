package skills

import (
	"testing"
)

func TestSkillCanBeUsedByAgent(t *testing.T) {
	tests := []struct {
		name          string
		skill         Skill
		agentType     string
		expectedAllow bool
	}{
		{
			name: "skill with no agent restrictions",
			skill: Skill{
				ID:                "test_skill",
				AllowedAgentTypes: []string{},
			},
			agentType:     "any_agent",
			expectedAllow: true,
		},
		{
			name: "agent in allowed list",
			skill: Skill{
				ID:                "test_skill",
				AllowedAgentTypes: []string{"momentum_trader", "pullback_scout"},
			},
			agentType:     "momentum_trader",
			expectedAllow: true,
		},
		{
			name: "agent not in allowed list",
			skill: Skill{
				ID:                "test_skill",
				AllowedAgentTypes: []string{"momentum_trader"},
			},
			agentType:     "hedger",
			expectedAllow: false,
		},
		{
			name: "wildcard allows all",
			skill: Skill{
				ID:                "test_skill",
				AllowedAgentTypes: []string{"*"},
			},
			agentType:     "any_agent_type",
			expectedAllow: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.skill.CanBeUsedByAgent(tt.agentType)
			if result != tt.expectedAllow {
				t.Errorf("CanBeUsedByAgent(%q) = %v, want %v", tt.agentType, result, tt.expectedAllow)
			}
		})
	}
}

func TestSkillGetConstraintForGate(t *testing.T) {
	skill := Skill{
		ID: "test_skill",
		GateConstraints: map[int]map[string]any{
			6: {"multiplier": 1.0, "maxQty": 100},
			7: {"minEdge": 50},
		},
	}

	tests := []struct {
		name               string
		gateNumber         int
		constraintName     string
		expectedValue      any
		expectedExists     bool
	}{
		{name: "existing constraint", gateNumber: 6, constraintName: "multiplier", expectedValue: 1.0, expectedExists: true},
		{name: "different constraint same gate", gateNumber: 6, constraintName: "maxQty", expectedValue: 100, expectedExists: true},
		{name: "constraint in different gate", gateNumber: 7, constraintName: "minEdge", expectedValue: 50, expectedExists: true},
		{name: "non-existent gate", gateNumber: 8, constraintName: "anything", expectedValue: nil, expectedExists: false},
		{name: "non-existent constraint", gateNumber: 6, constraintName: "missing", expectedValue: nil, expectedExists: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			val, exists := skill.GetConstraintForGate(tt.gateNumber, tt.constraintName)
			if exists != tt.expectedExists {
				t.Errorf("GetConstraintForGate exists = %v, want %v", exists, tt.expectedExists)
			}
			if exists && val != tt.expectedValue {
				t.Errorf("GetConstraintForGate value = %v, want %v", val, tt.expectedValue)
			}
		})
	}
}

func TestThesisHasExpired(t *testing.T) {
	thesis := Thesis{
		ThesisID:   "thesis1",
		ExpiryAtTime: 1000,
	}

	tests := []struct {
		name             string
		currentTime      int64
		expectedExpired  bool
	}{
		{name: "before expiry", currentTime: 999, expectedExpired: false},
		{name: "at expiry boundary", currentTime: 1000, expectedExpired: true},
		{name: "after expiry", currentTime: 1001, expectedExpired: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := thesis.HasExpired(tt.currentTime)
			if result != tt.expectedExpired {
				t.Errorf("HasExpired(%d) = %v, want %v", tt.currentTime, result, tt.expectedExpired)
			}
		})
	}
}

func TestThesisAllSkillIDs(t *testing.T) {
	thesis := Thesis{
		ThesisID:      "thesis1",
		ScanSkillIDs:  []string{"scan1", "scan2"},
		EntrySkillIDs: []string{"entry1"},
		ExitSkillIDs:  []string{"exit1", "exit2"},
	}

	allSkills := thesis.AllSkillIDs()

	expected := 5
	if len(allSkills) != expected {
		t.Errorf("AllSkillIDs length = %d, want %d", len(allSkills), expected)
	}

	// Verify scan skills are first
	if allSkills[0] != "scan1" || allSkills[1] != "scan2" {
		t.Errorf("scan skills not first: %v", allSkills)
	}

	// Verify entry skill is in middle
	if allSkills[2] != "entry1" {
		t.Errorf("entry skill not in correct position: %v", allSkills)
	}

	// Verify exit skills are last
	if allSkills[3] != "exit1" || allSkills[4] != "exit2" {
		t.Errorf("exit skills not last: %v", allSkills)
	}
}

func TestGatePathBuilder(t *testing.T) {
	builder := NewGatePathBuilder()

	// Add validation gates
	builder.AddGateGroup(GateGroupValidation)
	builder.AddGateGroup(GateGroupSizing)
	builder.AddConstraint(6, "multiplier", 1.0)
	builder.AddConstraint(7, "minEdge", 100)

	path := builder.Build()

	// Check gates are present
	expectedGates := 7 // Gates 1-7
	if len(path.Gates) != expectedGates {
		t.Errorf("built path gates count = %d, want %d", len(path.Gates), expectedGates)
	}

	// Check gates are in order
	for i := 0; i < len(path.Gates)-1; i++ {
		if path.Gates[i] > path.Gates[i+1] {
			t.Errorf("gates not in order: %v", path.Gates)
			break
		}
	}

	// Check constraints
	if mult, ok := path.Constraints[6]["multiplier"]; !ok || mult != 1.0 {
		t.Errorf("constraint for gate 6 multiplier not correct: %v", path.Constraints[6])
	}

	if edge, ok := path.Constraints[7]["minEdge"]; !ok || edge != 100 {
		t.Errorf("constraint for gate 7 minEdge not correct: %v", path.Constraints[7])
	}
}

func TestSkillValidationError(t *testing.T) {
	err1 := &SkillValidationError{
		Skill:   "entry_skill",
		Gate:    7,
		Message: "friction constraint not met",
	}

	errStr := err1.Error()
	if errStr == "" {
		t.Errorf("SkillValidationError.Error() returned empty string")
	}
	if len(errStr) == 0 {
		t.Errorf("error message should contain skill and gate info")
	}

	err2 := &SkillValidationError{
		Skill:   "exit_skill",
		Message: "trailing stop pct invalid",
	}
	errStr2 := err2.Error()
	if len(errStr2) == 0 {
		t.Errorf("error message without gate should still work")
	}
}
