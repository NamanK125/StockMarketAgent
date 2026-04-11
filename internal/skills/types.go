package skills

// SkillType categorizes what a skill does.
type SkillType string

const (
	SkillTypeScan  SkillType = "scan"  // Pre-order data gathering (e.g., scanning for patterns)
	SkillTypeEntry SkillType = "entry" // Entry validation and execution (passes through gates 1-12)
	SkillTypeExit  SkillType = "exit"  // Exit rules and monitoring (Eyes-specific)
)

// GateGroup organizes the 12 gates into logical categories.
type GateGroup string

const (
	GateGroupValidation GateGroup = "validation" // Gates 1-5: symbol, market, circuit, expiry, price
	GateGroupSizing     GateGroup = "sizing"     // Gate 6: position sizing
	GateGroupEdge       GateGroup = "edge"       // Gate 7: friction/edge calculation
	GateGroupCapacity   GateGroup = "capacity"   // Gates 8-9: buying power, position cap
	GateGroupGovernance GateGroup = "governance" // Gates 10-12: sector, correlation, conflict
)

// Skill represents a capability that agents can use to make trades.
// Skills are immutable after loading and are the single source of truth
// for what actions agents are allowed to take.
type Skill struct {
	// Identity
	ID          string   // Unique identifier (e.g., "entry_on_breakout")
	Name        string   // Human-readable name
	Description string   // What this skill does
	Type        SkillType // scan, entry, or exit
	Version     string   // Semantic version (e.g., "1.0.0")

	// Gate Configuration (for entry skills)
	// Which gate groups does this skill pass through?
	GateGroups []GateGroup

	// Gate-specific constraints: map[gateNumber]map[constraintName]value
	// e.g., GateConstraints[7] = {"minHaircutEdge": 100}
	// Hands merges constraints from all thesis skills and validates sequentially
	GateConstraints map[int]map[string]any

	// Exit-specific constraints (for exit skills)
	// Applied by Eyes during monitoring
	EyesConstraints map[string]any

	// Business logic constraints (skill-level rules)
	// e.g., {"minConviction": 70, "maxVolumePct": 0.05}
	SkillConstraints map[string]any

	// Which agent types are allowed to use this skill?
	// Empty slice means all agent types can use it
	AllowedAgentTypes []string

	// Which other skills must this skill be paired with?
	// e.g., an entry skill might require at least one exit skill
	RequiredPairing []string

	// Category/tag for filtering (optional)
	// e.g., "momentum", "mean_reversion", "structural"
	Category string
}

// CanBeUsedByAgent checks if this skill can be used by the given agent type.
func (s *Skill) CanBeUsedByAgent(agentType string) bool {
	if len(s.AllowedAgentTypes) == 0 {
		return true // Empty list means all agents can use it
	}
	for _, allowed := range s.AllowedAgentTypes {
		if allowed == agentType || allowed == "*" {
			return true
		}
	}
	return false
}

// GetConstraintForGate retrieves a specific constraint for a gate number.
func (s *Skill) GetConstraintForGate(gateNumber int, constraintName string) (any, bool) {
	if gateConstraints, exists := s.GateConstraints[gateNumber]; exists {
		val, ok := gateConstraints[constraintName]
		return val, ok
	}
	return nil, false
}

// Thesis represents a trade idea with associated skills.
// This is what agents propose to the Hands pipeline.
type Thesis struct {
	ThesisID         string   // Unique ID
	AgentID          string   // Which agent generated this
	Symbol           string   // Stock symbol
	Direction        string   // BUY or SELL
	EntryZoneLower   float64  // Entry price lower bound
	EntryZoneUpper   float64  // Entry price upper bound
	StopLossPrice    float64  // Hard stop
	TakeProfitTarget float64  // First TP target
	TakeProfitTargets []float64 // Multiple TP levels (optional)
	TrailingStopPct  float64  // Trailing stop percentage
	ConvictionScore  int      // 0-100, composite measure of thesis strength
	ThesisType       string   // "pullback", "breakout", "momentum", etc.
	Timeframe        string   // "1m", "5m", "1h", "daily"
	RegimeAtGeneration string  // Market regime when thesis was created
	GeneratedAt      int64    // Unix timestamp of generation

	// Skills used in this thesis
	ScanSkillIDs  []string // Which scan skills produced this thesis
	EntrySkillIDs []string // Which entry skills approve this entry
	ExitSkillIDs  []string // Which exit skills govern monitoring

	// Analysis
	EdgeEstimate   float64 // Probability-weighted expected value
	EdgeCoverage   string  // "bull", "base", "bear" probabilities and targets
	ExpiryAtTime   int64   // Unix timestamp when this thesis expires
}

// HasExpired checks if the thesis has expired based on current time.
func (t *Thesis) HasExpired(currentUnixTime int64) bool {
	return currentUnixTime >= t.ExpiryAtTime
}

// AllSkillIDs returns a flattened list of all skill IDs (scan, entry, exit).
func (t *Thesis) AllSkillIDs() []string {
	var all []string
	all = append(all, t.ScanSkillIDs...)
	all = append(all, t.EntrySkillIDs...)
	all = append(all, t.ExitSkillIDs...)
	return all
}

// GatePath represents the combined gates a thesis must pass through.
// Built by merging all skill GateGroups.
type GatePath struct {
	// Ordered list of gates to run (e.g., [1,2,3,4,5,6,7,8,9,10,11,12])
	Gates []int

	// Merged constraints: map[gateNumber]map[constraintName]value
	// Each gate can have multiple constraint sources (from different skills)
	Constraints map[int]map[string]any
}

// SkillValidationError represents a validation error for a skill or thesis.
type SkillValidationError struct {
	Skill   string // The skill ID that failed
	Gate    int    // The gate (if applicable)
	Message string // Error description
}

func (e *SkillValidationError) Error() string {
	if e.Gate > 0 {
		return "skill validation error for " + e.Skill + " at gate " + string(rune(e.Gate)) + ": " + e.Message
	}
	return "skill validation error for " + e.Skill + ": " + e.Message
}
