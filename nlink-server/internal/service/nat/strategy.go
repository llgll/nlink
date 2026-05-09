package nat

import (
	"go.uber.org/zap"
)

// PunchStrategy defines the approach to use for hole punching.
type PunchStrategy int

const (
	// StrategyDirect means devices can connect directly (no NAT).
	StrategyDirect PunchStrategy = iota
	// StrategyFullCone uses simple port prediction.
	StrategyFullCone
	// StrategyRestrictedCone uses address-restricted punching.
	StrategyRestrictedCone
	// StrategyPortRestricted uses port-restricted punching.
	StrategyPortRestricted
	// StrategySymmetric uses port prediction with multiple attempts.
	StrategySymmetric
	// StrategyRelay falls back to relay when punching is not possible.
	StrategyRelay
)

// String returns a human-readable name for the strategy.
func (s PunchStrategy) String() string {
	switch s {
	case StrategyDirect:
		return "direct"
	case StrategyFullCone:
		return "full_cone"
	case StrategyRestrictedCone:
		return "restricted_cone"
	case StrategyPortRestricted:
		return "port_restricted"
	case StrategySymmetric:
		return "symmetric"
	case StrategyRelay:
		return "relay"
	default:
		return "unknown"
	}
}

// StrategySelector selects the best hole punching strategy based on NAT types.
type StrategySelector struct {
	logger *zap.Logger
}

// NewStrategySelector creates a new StrategySelector.
func NewStrategySelector(logger *zap.Logger) *StrategySelector {
	return &StrategySelector{logger: logger.Named("strategy")}
}

// Select determines the best strategy given two NAT types.
func (s *StrategySelector) Select(natA, natB NATType) PunchStrategy {
	// If either side has no NAT, direct connection is possible.
	if natA == NATTypeNone || natB == NATTypeNone {
		return StrategyDirect
	}

	// Symmetric NAT is very hard to punch through.
	if natA == NATTypeSymmetric && natB == NATTypeSymmetric {
		s.logger.Warn("both sides symmetric NAT, falling back to relay")
		return StrategyRelay
	}

	if natA == NATTypeSymmetric || natB == NATTypeSymmetric {
		// One side symmetric: try port prediction, may need relay fallback.
		return StrategySymmetric
	}

	// Full cone NAT is the easiest to punch.
	if natA == NATTypeFullCone && natB == NATTypeFullCone {
		return StrategyFullCone
	}

	if natA == NATTypeFullCone || natB == NATTypeFullCone {
		return StrategyFullCone
	}

	// Port restricted.
	if natA == NATTypePortRestricted || natB == NATTypePortRestricted {
		return StrategyPortRestricted
	}

	// Default: restricted cone.
	return StrategyRestrictedCone
}

// CanPunchDirectly returns true if direct hole punching is feasible.
func (s *StrategySelector) CanPunchDirectly(natA, natB NATType) bool {
	strategy := s.Select(natA, natB)
	return strategy != StrategyRelay
}

// EstimateAttempts returns the recommended number of punch attempts.
func (s *StrategySelector) EstimateAttempts(strategy PunchStrategy) int {
	switch strategy {
	case StrategyDirect:
		return 1
	case StrategyFullCone:
		return 3
	case StrategyRestrictedCone:
		return 5
	case StrategyPortRestricted:
		return 5
	case StrategySymmetric:
		return 20 // port prediction requires many attempts
	case StrategyRelay:
		return 0
	default:
		return 3
	}
}

// PortPredictor estimates the next port for symmetric NAT.
type PortPredictor struct {
	logger *zap.Logger
}

// NewPortPredictor creates a new PortPredictor.
func NewPortPredictor(logger *zap.Logger) *PortPredictor {
	return &PortPredictor{logger: logger.Named("port-predictor")}
}

// PredictPorts generates a list of candidate ports based on observed port deltas.
func (pp *PortPredictor) PredictPorts(basePort int, deltas []int, count int) []int {
	if len(deltas) == 0 {
		// No data, return sequential ports around base.
		ports := make([]int, count)
		for i := 0; i < count; i++ {
			ports[i] = basePort + i - count/2
		}
		return ports
	}

	// Calculate average delta.
	avgDelta := 0
	for _, d := range deltas {
		avgDelta += d
	}
	avgDelta /= len(deltas)

	// Predict ports using average delta.
	ports := make([]int, count)
	current := basePort
	for i := 0; i < count; i++ {
		current += avgDelta
		// Wrap around valid port range.
		if current > 65535 {
			current = 1024 + (current % 65535)
		}
		ports[i] = current
	}

	return ports
}
