package nat

// Strategy 打洞策略选择器
type Strategy struct {
	natType NATType
}

// NewStrategy 创建策略选择器
func NewStrategy(natType NATType) *Strategy {
	return &Strategy{natType: natType}
}

// SelectPunchMethod 选择打洞方法
func (s *Strategy) SelectPunchMethod() []string {
	switch s.natType {
	case NATCone:
		return []string{"udp"}
	case NATPortRestricted:
		return []string{"udp", "tcp"}
	case NATSymmetric:
		return []string{"tcp"}
	default:
		return []string{"relay"}
	}
}

// ShouldUseRelay 是否应该使用中转
func (s *Strategy) ShouldUseRelay() bool {
	return s.natType == NATUnknown
}

// ExpectedSuccessRate 预期成功率
func (s *Strategy) ExpectedSuccessRate() float64 {
	switch s.natType {
	case NATCone:
		return 0.9
	case NATPortRestricted:
		return 0.7
	case NATSymmetric:
		return 0.4
	default:
		return 0.3
	}
}
