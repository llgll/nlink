package portforward

import (
	"fmt"
	"sync"

	"github.com/nlink/core/logger"
	"github.com/nlink/core/p2p"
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
		return "已断开"
	case TunnelStatusConnecting:
		return "连接中"
	case TunnelStatusConnected:
		return "已连接"
	case TunnelStatusRelay:
		return "中转"
	case TunnelStatusWaiting:
		return "等待中"
	default:
		return "未知"
	}
}

// Manager 端口转发管理器
type Manager struct {
	rules     map[string]*ForwardRule // ruleCode -> rule
	tunnels   map[string]TunnelStatus // targetDeviceCode -> status
	listeners map[string]*Listener    // ruleCode -> listener
	mu        sync.RWMutex
	pool      *p2p.Pool // 共享P2P连接池
}

// NewManager 创建端口转发管理器
func NewManager(pool *p2p.Pool) *Manager {
	return &Manager{
		rules:     make(map[string]*ForwardRule),
		tunnels:   make(map[string]TunnelStatus),
		listeners: make(map[string]*Listener),
		pool:      pool,
	}
}

// AddRule 添加规则
func (m *Manager) AddRule(rule *ForwardRule) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if rule.RuleCode == "" {
		return fmt.Errorf("规则编号不能为空")
	}

	m.rules[rule.RuleCode] = rule
	logger.Infof("端口转发规则已添加: %s (%s:%d -> %s:%d)",
		rule.RuleCode, rule.Protocol, rule.LocalPort, rule.TargetDeviceCode, rule.TargetPort)
	return nil
}

// RemoveRule 删除规则
func (m *Manager) RemoveRule(ruleCode string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.rules[ruleCode]; !ok {
		return fmt.Errorf("规则未找到: %s", ruleCode)
	}

	delete(m.rules, ruleCode)
	logger.Infof("端口转发规则已删除: %s", ruleCode)
	return nil
}

// EnableRule 启用规则
func (m *Manager) EnableRule(ruleCode string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	rule, ok := m.rules[ruleCode]
	if !ok {
		return fmt.Errorf("规则未找到: %s", ruleCode)
	}

	rule.Enabled = true
	logger.Infof("端口转发规则已启用: %s", ruleCode)
	return nil
}

// DisableRule 禁用规则
func (m *Manager) DisableRule(ruleCode string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	rule, ok := m.rules[ruleCode]
	if !ok {
		return fmt.Errorf("规则未找到: %s", ruleCode)
	}

	rule.Enabled = false
	logger.Infof("端口转发规则已禁用: %s", ruleCode)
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
		logger.Infof("隧道 %s 状态: %s -> %s", targetDeviceCode, old, status)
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

// ─── 监听器管理 ─────────────────────────────────────────────

// StartListener 为指定规则启动本地监听器
func (m *Manager) StartListener(ruleCode string, tunnelMgr *Multiplexer) error {
	m.mu.Lock()

	rule, ok := m.rules[ruleCode]
	if !ok {
		m.mu.Unlock()
		return fmt.Errorf("规则未找到: %s", ruleCode)
	}

	if !rule.Enabled {
		m.mu.Unlock()
		return fmt.Errorf("规则已禁用: %s", ruleCode)
	}

	// 检查是否已有监听器在运行
	if existing, exists := m.listeners[ruleCode]; exists {
		m.mu.Unlock()
		// 停止旧监听器后重新创建
		existing.Stop()
		m.mu.Lock()
	}

	listener := NewListener(rule, tunnelMgr, m.pool)
	if err := listener.Start(); err != nil {
		m.mu.Unlock()
		return fmt.Errorf("启动规则 %s 的监听器失败: %w", ruleCode, err)
	}

	m.listeners[ruleCode] = listener
	m.mu.Unlock()

	logger.Infof("规则 %s 的监听器已启动 (端口 %d)", ruleCode, rule.LocalPort)
	return nil
}

// StopListener 停止指定规则的监听器
func (m *Manager) StopListener(ruleCode string) error {
	m.mu.Lock()
	listener, ok := m.listeners[ruleCode]
	if !ok {
		m.mu.Unlock()
		return nil // 没有监听器，直接返回
	}
	delete(m.listeners, ruleCode)
	m.mu.Unlock()

	if err := listener.Stop(); err != nil {
		return fmt.Errorf("停止规则 %s 的监听器失败: %w", ruleCode, err)
	}

	logger.Infof("规则 %s 的监听器已停止", ruleCode)
	return nil
}

// StartAllListeners 为所有启用的规则启动监听器
func (m *Manager) StartAllListeners(tunnelMgr *Multiplexer) {
	m.mu.RLock()
	rules := make([]*ForwardRule, 0)
	for _, rule := range m.rules {
		if rule.Enabled {
			rules = append(rules, rule)
		}
	}
	m.mu.RUnlock()

	started := 0
	for _, rule := range rules {
		if err := m.StartListener(rule.RuleCode, tunnelMgr); err != nil {
			logger.Errorf("启动规则 %s 的监听器失败: %v", rule.RuleCode, err)
		} else {
			started++
		}
	}

	if started > 0 {
		logger.Infof("已启动 %d 个端口转发监听器", started)
	}
}

// StopAllListeners 停止所有监听器
func (m *Manager) StopAllListeners() {
	m.mu.Lock()
	listeners := make(map[string]*Listener)
	for k, v := range m.listeners {
		listeners[k] = v
	}
	m.listeners = make(map[string]*Listener)
	m.mu.Unlock()

	stopped := 0
	for ruleCode, listener := range listeners {
		if err := listener.Stop(); err != nil {
			logger.Errorf("停止规则 %s 的监听器失败: %v", ruleCode, err)
		} else {
			stopped++
		}
	}

	if stopped > 0 {
		logger.Infof("已停止 %d 个端口转发监听器", stopped)
	}
}
