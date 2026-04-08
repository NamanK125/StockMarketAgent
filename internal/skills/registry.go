package skills

import (
	"context"
	"fmt"
)

// Registry is the central interface for skill definitions and validation.
// It's the single source of truth for what agents can do.
type Registry interface {
	// GetSkill retrieves a single skill by ID.
	GetSkill(ctx context.Context, skillID string) (*Skill, error)

	// GetSkills retrieves all skills for a given agent type.
	GetSkills(ctx context.Context, agentType string) ([]Skill, error)

	// GetSkillsByType retrieves all skills of a given type (scan, entry, exit).
	GetSkillsByType(ctx context.Context, skillType SkillType) ([]Skill, error)

	// ValidateThesis checks if a thesis is valid:
	// - All referenced skill IDs exist
	// - Skills are allowed for the agent type
	// - Skill combinations are valid (e.g., entry needs at least one exit)
	// - Gates are correctly configured
	ValidateThesis(ctx context.Context, thesis *Thesis, agentType string) error

	// ValidateSkillCombination checks if the given skill IDs can be used together.
	ValidateSkillCombination(ctx context.Context, skillIDs []string) error

	// BuildGatePath constructs the complete gate sequence for a thesis.
	// Merges GateGroups and GateConstraints from all thesis skills.
	BuildGatePath(ctx context.Context, thesis *Thesis) (*GatePath, error)

	// GetSkillsForGate retrieves all skills that pass through a specific gate.
	GetSkillsForGate(ctx context.Context, gateNumber int) ([]Skill, error)

	// List all skills (with optional filtering).
	ListSkills(ctx context.Context, filter *SkillFilter) ([]Skill, error)

	// Close any resources.
	Close(ctx context.Context) error
}

// SkillFilter provides optional filtering for ListSkills.
type SkillFilter struct {
	SkillType  *SkillType
	Category   *string
	AgentType  *string // Filter by agent type capability
}

// RegistryError wraps skill registry errors with context.
type RegistryError struct {
	Op  string // Operation (e.g., "GetSkill", "ValidateThesis")
	ID  string // Skill ID or thesis ID
	Err error
}

func (e *RegistryError) Error() string {
	return fmt.Sprintf("skill registry %s(%s): %v", e.Op, e.ID, e.Err)
}

// ValidationError represents a thesis or skill validation failure.
type ValidationError struct {
	Thesis string // Thesis or skill ID being validated
	Reason string // Why it failed
	Details map[string]string // Additional context (e.g., missing skill IDs)
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error for %s: %s", e.Thesis, e.Reason)
}

// GatePathBuilder is a helper for constructing merged gate paths.
// This will be used internally by registry implementations.
type GatePathBuilder struct {
	gates       map[int]bool               // Ordered set of gates
	constraints map[int]map[string]any     // Merged constraints per gate
}

// NewGatePathBuilder creates an empty gate path builder.
func NewGatePathBuilder() *GatePathBuilder {
	return &GatePathBuilder{
		gates:       make(map[int]bool),
		constraints: make(map[int]map[string]any),
	}
}

// AddGateGroup marks all gates in a group as required.
func (b *GatePathBuilder) AddGateGroup(group GateGroup) {
	switch group {
	case GateGroupValidation:
		b.addGates(1, 2, 3, 4, 5)
	case GateGroupSizing:
		b.addGates(6)
	case GateGroupEdge:
		b.addGates(7)
	case GateGroupCapacity:
		b.addGates(8, 9)
	case GateGroupGovernance:
		b.addGates(10, 11, 12)
	}
}

// AddConstraint adds a constraint for a specific gate.
// If the constraint already exists, it's overwritten (later skills take precedence).
func (b *GatePathBuilder) AddConstraint(gateNumber int, name string, value any) {
	b.addGates(gateNumber) // Ensure gate is in the path
	if b.constraints[gateNumber] == nil {
		b.constraints[gateNumber] = make(map[string]any)
	}
	b.constraints[gateNumber][name] = value
}

// Build returns the final GatePath.
func (b *GatePathBuilder) Build() *GatePath {
	// Convert gate map to sorted slice
	gates := make([]int, 0, len(b.gates))
	for g := range b.gates {
		gates = append(gates, g)
	}
	// Insertion sort to keep gates in order
	for i := 0; i < len(gates); i++ {
		for j := i + 1; j < len(gates); j++ {
			if gates[i] > gates[j] {
				gates[i], gates[j] = gates[j], gates[i]
			}
		}
	}

	return &GatePath{
		Gates:       gates,
		Constraints: b.constraints,
	}
}

// addGates is a helper to add one or more gates.
func (b *GatePathBuilder) addGates(gates ...int) {
	for _, g := range gates {
		b.gates[g] = true
	}
}
