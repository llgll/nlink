package portforward

import (
	"fmt"
	"sync"

	"github.com/nlink/core/logger"
)

// ForwardRule 端口转发规则
type ForwardRule struct {
	RuleCode         string `json:"rule_code"` // 规则业务Code
	RuleName         string `json:"rule_name"`
	SourceDeviceCode string `json:"source_device_code"` // 源设备业务Code
	TargetDeviceCode string `json:"target_device_code"` // 目标设备业务Code
	Protocol         string `json:"protocol"`           // tcp, udp
	LocalPort        int    `json:"local_port"`
	TargetPort       int    `json:"target_port"`
	Enabled          bool   `json:"enabled"`
}

// TunnelStatus 隧道状态
type TunnelStatus int

const (
	TunnelStatusDisconnected TunnelStatus = iota
	TunnelStatusConnecting
	TunnelStatusConnected
	TunnelStatusRelay
	TunnelStatusWaiting
)

func (s TunnelStatus) String() string {
	switch s {
	case TunnelStatusDisconnected:
		return "Disconnected"
	case TunnelStatusConnecting:
		return "Connecting"
	case TunnelStatusConnected:
		return "Connected"
	case TunnelStatusRelay:
		return "Relay"
	case TunnelStatusWaiting:
		return "Waiting"
	default:
		return "Unknown"
	}
}

// Manager 端口转发管理器
type Manager struct {
	rules   map[string]*ForwardRule
	tunnels map[string]TunnelStatus // targetDeviceID -> status
	mu      sync.RWMutex
}

// NewManager 创建端口转发管理器
func NewManager() *Manager {
	return &Manager{
		rules:   make(map[string]*ForwardRule),
		tunnels: make(map[string]TunnelStatus),
	}
}

// AddRule 添加规则
func (m *Manager) AddRule(rule *ForwardRule) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if rule.RuleCode == "" {
		return fmt.Errorf("rule_code is required")
	}

	m.rules[rule.RuleCode] = rule
	logger.Infof("Port forward rule added: %s (%s:%d -> %s:%d)",
		rule.RuleCode, rule.Protocol, rule.LocalPort, rule.TargetDeviceCode, rule.TargetPort)
	return nil
}

// RemoveRule 删除规则
func (m *Manager) RemoveRule(ruleCode string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.rules[ruleCode]; !ok {
		return fmt.Errorf("rule not found: %s", ruleCode)
	}

	delete(m.rules, ruleCode)
	logger.Infof("Port forward rule removed: %s", ruleCode)
	return nil
}

// EnableRule 启用规则
func (m *Manager) EnableRule(ruleCode string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	rule, ok := m.rules[ruleCode]
	if !ok {
		return fmt.Errorf("rule not found: %s", ruleCode)
	}

	rule.Enabled = true
	logger.Infof("Port forward rule enabled: %s", ruleCode)
	return nil
}

// DisableRule 禁用规则
func (m *Manager) DisableRule(ruleCode string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	rule, ok := m.rules[ruleCode]
	if !ok {
		return fmt.Errorf("rule not found: %s", ruleCode)
	}

	rule.Enabled = false
	logger.Infof("Port forward rule disabled: %s", ruleCode)
	return nil
}

// GetRules 获取所有规则
func (m *Manager) GetRules() []*ForwardRule {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make([]*ForwardRule, 0, len(m.rules))
	for _, rule := range m.rules {
		result = append(result, rule)
	}
	return result
}

// GetRulesByTarget 获取目标设备的所有规则
func (m *Manager) GetRulesByTarget(targetDeviceCode string) []*ForwardRule {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make([]*ForwardRule, 0)
	for _, rule := range m.rules {
		if rule.TargetDeviceCode == targetDeviceCode && rule.Enabled {
			result = append(result, rule)
		}
	}
	return result
}

// SetTunnelStatus 设置隧道状态
func (m *Manager) SetTunnelStatus(targetDeviceCode string, status TunnelStatus) {
	m.mu.Lock()
	defer m.mu.Unlock()

	old := m.tunnels[targetDeviceCode]
	m.tunnels[targetDeviceCode] = status
	if old != status {
		logger.Infof("Tunnel %s status: %s -> %s", targetDeviceCode, old, status)
	}
}

// GetTunnelStatus 获取隧道状态
func (m *Manager) GetTunnelStatus(targetDeviceCode string) TunnelStatus {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.tunnels[targetDeviceCode]
}

// GetUniqueTargets 获取所有去重的目标设备Code
func (m *Manager) GetUniqueTargets() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	seen := make(map[string]bool)
	result := make([]string, 0)
	for _, rule := range m.rules {
		if rule.Enabled && !seen[rule.TargetDeviceCode] {
			seen[rule.TargetDeviceCode] = true
			result = append(result, rule.TargetDeviceCode)
		}
	}
	return result
}

// RuleCount 获取规则数
func (m *Manager) RuleCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.rules)
}

// EnabledRuleCount 获取启用规则数
func (m *Manager) EnabledRuleCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	count := 0
	for _, rule := range m.rules {
		if rule.Enabled {
			count++
		}
	}
	return count
}
