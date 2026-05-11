package portforward

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
	"time"

	"github.com/nlink/nlink-server/config"
	"github.com/nlink/nlink-server/internal/cache"
	"github.com/nlink/nlink-server/internal/domain"
	"github.com/nlink/nlink-server/internal/repository"
	"github.com/nlink/nlink-server/internal/workerpool"
	"go.uber.org/zap"
)

// Manager 定义端口转发规则管理的接口。
// 负责规则的增删改查，以及设备上下线时的隧道和监听器生命周期管理。
type Manager interface {
	// CreateRule 创建一条新的端口转发规则。
	// 如果目标设备已在线则立即发起打洞，否则进入等待状态。
	CreateRule(ctx context.Context, rule *domain.PortForwardRule) error
	// GetRule 根据规则 ID 获取规则详情。
	GetRule(ctx context.Context, ruleID int64) (*domain.PortForwardRule, error)
	// GetRuleByCode 根据规则业务 Code 获取规则详情。
	GetRuleByCode(ctx context.Context, ruleCode string) (*domain.PortForwardRule, error)
	// GetUserRules 返回指定用户的所有端口转发规则。
	GetUserRules(ctx context.Context, userID int64) ([]*domain.PortForwardRule, error)
	// GetRulesByDeviceCode 返回指定设备（通过设备 Code）作为源设备或目标设备的所有端口转发规则。
	GetRulesByDeviceCode(ctx context.Context, deviceCode string) ([]*domain.PortForwardRule, error)
	// UpdateRule 更新一条已有的端口转发规则。
	UpdateRule(ctx context.Context, rule *domain.PortForwardRule) error
	// DeleteRule 删除一条端口转发规则，并清理关联的监听器和隧道资源。
	DeleteRule(ctx context.Context, ruleID int64) error
	// OnDeviceOnline 设备上线时被调用。
	// 启动该设备作为源设备的监听器，并为等待该设备（作为目标设备）的规则发起打洞。
	OnDeviceOnline(deviceID int64)
	// OnDeviceOffline 设备下线时被调用。
	// 停止该设备上的监听器，关闭相关隧道，并将受影响的规则标记为等待状态。
	OnDeviceOffline(deviceID int64)
	// OnTargetOnline 目标设备上线时被调用。
	// 触发所有等待该目标设备的规则发起打洞。
	OnTargetOnline(targetDeviceID int64)
}

// ruleState 追踪端口转发规则的运行时状态。
type ruleState struct {
	// Rule 规则的持久化数据。
	Rule *domain.PortForwardRule
	// Listener 本端设备上的本地监听器（接收外部流量）。
	Listener *Listener
	// Tunnel 源设备与目标设备之间的 P2P 隧道。
	Tunnel *Tunnel
	// Waiting 为 true 表示目标设备尚未上线，规则处于等待状态。
	Waiting bool
}

// manager 是 Manager 接口的具体实现。
// 维护规则和隧道的运行时状态，协调设备上下线事件与打洞流程。
type manager struct {
	// db 数据库连接。
	db *sql.DB
	// ruleRepo 端口转发规则的数据持久化仓库。
	ruleRepo repository.PortForwardRepository
	// cache 应用缓存，用于查询设备在线状态。
	cache *cache.Cache
	// config 端口转发相关配置（最大规则数、隧道参数等）。
	config config.PortForwardConfig
	// pool 工作池，用于异步执行打洞等耗时任务。
	pool *workerpool.Pool
	// logger 结构化日志实例。
	logger *zap.Logger

	// mu 保护 rules 和 tunnels 的并发访问。
	mu sync.RWMutex
	// rules 存储所有规则的运行时状态，key 为规则 ID。
	rules map[int64]*ruleState
	// tunnels 存储所有活跃的 P2P 隧道，key 为 tunnelKey（"较小设备ID:较大设备ID"）。
	tunnels map[string]*Tunnel
}

// NewManager 创建端口转发管理器实例。
// 参数：
//   - db: 数据库连接
//   - ruleRepo: 规则持久化仓库
//   - c: 应用缓存
//   - cfg: 端口转发配置
//   - pool: 工作池
//   - logger: 日志实例
func NewManager(
	db *sql.DB,
	ruleRepo repository.PortForwardRepository,
	c *cache.Cache,
	cfg config.PortForwardConfig,
	pool *workerpool.Pool,
	logger *zap.Logger,
) Manager {
	return &manager{
		db:       db,
		ruleRepo: ruleRepo,
		cache:    c,
		config:   cfg,
		pool:     pool,
		logger:   logger.Named("portforward-manager"),
		rules:    make(map[int64]*ruleState),
		tunnels:  make(map[string]*Tunnel),
	}
}

// CreateRule 创建端口转发规则。
// 流程：检查规则数量限制 → 初始化规则状态 → 检查目标设备是否在线 → 发起打洞或进入等待。
func (m *manager) CreateRule(ctx context.Context, rule *domain.PortForwardRule) error {
	// 检查该用户的规则数量是否已达上限。
	rules, _ := m.GetUserRules(ctx, rule.UserID)
	if len(rules) >= m.config.MaxRulesPerUser {
		return fmt.Errorf("max rules per user (%d) reached", m.config.MaxRulesPerUser)
	}

	rule.CreatedAt = time.Now()
	rule.UpdatedAt = time.Now()

	// TODO: 插入数据库持久化。
	// result, err := m.db.ExecContext(ctx, ...)

	state := &ruleState{
		Rule:    rule,
		Waiting: false,
	}

	m.mu.Lock()
	m.rules[rule.ID] = state
	m.mu.Unlock()

	// 检查目标设备是否在线：在线则立即发起打洞，否则标记为等待状态。
	if targetState, ok := m.cache.GetDevice(rule.TargetDeviceID); ok && targetState.Online {
		m.startTunnel(rule)
	} else {
		state.Waiting = true
		m.logger.Info("规则已创建，等待目标设备上线",
			zap.Int64("ruleID", rule.ID),
			zap.Int64("targetDeviceID", rule.TargetDeviceID),
		)
	}

	return nil
}

// GetRule 根据规则 ID 获取规则。
// 优先从内存缓存查找，缓存未命中则查询数据库。
func (m *manager) GetRule(ctx context.Context, ruleID int64) (*domain.PortForwardRule, error) {
	// 优先从内存缓存查找。
	m.mu.RLock()
	if state, ok := m.rules[ruleID]; ok {
		rule := state.Rule
		m.mu.RUnlock()
		return rule, nil
	}
	m.mu.RUnlock()

	// 缓存未命中，查询数据库。
	if m.ruleRepo != nil {
		rule, err := m.ruleRepo.GetByID(ctx, ruleID)
		if err != nil {
			return nil, fmt.Errorf("get rule from db: %w", err)
		}
		if rule == nil {
			return nil, fmt.Errorf("rule not found: %d", ruleID)
		}
		return rule, nil
	}
	return nil, fmt.Errorf("rule not found: %d", ruleID)
}

// GetRuleByCode 根据规则业务 Code 获取规则。
// 优先从内存缓存遍历查找，缓存未命中则查询数据库。
func (m *manager) GetRuleByCode(ctx context.Context, ruleCode string) (*domain.PortForwardRule, error) {
	// 优先从内存缓存遍历查找。
	m.mu.RLock()
	for _, state := range m.rules {
		if state.Rule.RuleCode == ruleCode {
			rule := state.Rule
			m.mu.RUnlock()
			return rule, nil
		}
	}
	m.mu.RUnlock()

	// 缓存未命中，查询数据库。
	if m.ruleRepo != nil {
		rule, err := m.ruleRepo.GetByCode(ctx, ruleCode)
		if err != nil {
			return nil, fmt.Errorf("get rule from db: %w", err)
		}
		if rule == nil {
			return nil, fmt.Errorf("rule not found: %s", ruleCode)
		}
		return rule, nil
	}
	return nil, fmt.Errorf("rule not found: %s", ruleCode)
}

// GetUserRules 返回指定用户的所有端口转发规则。
// TODO: 当缓存为空时应回退查询数据库。
func (m *manager) GetUserRules(ctx context.Context, userID int64) ([]*domain.PortForwardRule, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var rules []*domain.PortForwardRule
	for _, state := range m.rules {
		if state.Rule.UserID == userID {
			rules = append(rules, state.Rule)
		}
	}
	// TODO: 如果缓存为空，应回退查询数据库。
	return rules, nil
}

// GetRulesByDeviceCode 根据设备 Code 查询该设备作为源设备或目标设备的所有端口转发规则。
// 流程：通过缓存根据 deviceCode 查找设备 ID → 遍历规则列表筛选匹配的规则。
// TODO: 当缓存未命中时，应回退查询设备数据库，再通过设备 ID 查询规则数据库。
func (m *manager) GetRulesByDeviceCode(ctx context.Context, deviceCode string) ([]*domain.PortForwardRule, error) {
	// 通过缓存根据 deviceCode 查找设备。
	deviceState, ok := m.cache.GetDeviceByCode(deviceCode)
	if !ok {
		return nil, fmt.Errorf("device not found: %s", deviceCode)
	}
	deviceID := deviceState.DeviceID

	m.mu.RLock()
	defer m.mu.RUnlock()
	var rules []*domain.PortForwardRule
	for _, state := range m.rules {
		if state.Rule.SourceDeviceID == deviceID || state.Rule.TargetDeviceID == deviceID {
			rules = append(rules, state.Rule)
		}
	}
	return rules, nil
}

// UpdateRule 更新一条已有的端口转发规则。
// 同步更新内存缓存和数据库（数据库部分待实现）。
func (m *manager) UpdateRule(ctx context.Context, rule *domain.PortForwardRule) error {
	rule.UpdatedAt = time.Now()
	// TODO: 更新数据库。

	m.mu.Lock()
	if state, ok := m.rules[rule.ID]; ok {
		state.Rule = rule
	}
	m.mu.Unlock()

	return nil
}

// DeleteRule 删除端口转发规则并清理关联资源。
// 流程：停止监听器 → 判断隧道是否仍被其他规则使用 → 关闭不再需要的隧道 → 删除规则 → 清理数据库。
func (m *manager) DeleteRule(ctx context.Context, ruleID int64) error {
	m.mu.Lock()
	state, ok := m.rules[ruleID]
	if !ok {
		m.mu.Unlock()
		return fmt.Errorf("rule not found: %d", ruleID)
	}

	// 停止该规则的本地监听器。
	if state.Listener != nil {
		state.Listener.Stop()
	}

	// 检查隧道是否仍被其他规则使用，如果没有则关闭并删除。
	tunnelKey := tunnelKey(state.Rule.SourceDeviceID, state.Rule.TargetDeviceID)
	needed := m.isTunnelNeeded(tunnelKey, ruleID)
	if !needed {
		if tunnel, exists := m.tunnels[tunnelKey]; exists {
			tunnel.Close()
			delete(m.tunnels, tunnelKey)
		}
	}

	delete(m.rules, ruleID)
	m.mu.Unlock()

	// TODO: 从数据库中删除规则。
	// _, err := m.db.ExecContext(ctx, "DELETE FROM port_forward_rules WHERE id = ?", ruleID)

	m.logger.Info("规则已删除", zap.Int64("ruleID", ruleID))
	return nil
}

// OnDeviceOnline 设备上线事件处理。
// 做两件事：
//  1. 启动该设备作为源设备且已启用的规则的本地监听器。
//  2. 为等待该设备（作为目标设备）的规则发起打洞。
func (m *manager) OnDeviceOnline(deviceID int64) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// 启动该设备作为源设备的规则的本地监听器。
	for _, state := range m.rules {
		if state.Rule.SourceDeviceID == deviceID && state.Rule.Status == domain.PortForwardStatusEnabled {
			m.startListener(state)
		}
	}

	// 触发等待该设备（作为目标设备）的规则发起打洞。
	for _, state := range m.rules {
		if state.Rule.TargetDeviceID == deviceID && state.Waiting {
			state.Waiting = false
			m.startTunnel(state.Rule)
		}
	}
}

// OnDeviceOffline 设备下线事件处理。
// 做三件事：
//  1. 关闭涉及该设备的所有活跃隧道（待实现）。
//  2. 停止该设备作为源设备的规则的本地监听器。
//  3. 将该设备作为目标设备的规则标记为等待状态。
func (m *manager) OnDeviceOffline(deviceID int64) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// 关闭涉及该设备的隧道。
	for key, tunnel := range m.tunnels {
		// TODO: 检查隧道是否涉及该设备。
		_ = key
		_ = tunnel
		// tunnel.Close()
		// delete(m.tunnels, key)
	}

	// 停止该设备作为源设备的监听器，并将该设备作为目标设备的规则标记为等待。
	for _, state := range m.rules {
		if state.Rule.SourceDeviceID == deviceID && state.Listener != nil {
			state.Listener.Stop()
		}
		if state.Rule.TargetDeviceID == deviceID {
			state.Waiting = true
		}
	}
}

// OnTargetOnline 目标设备上线事件处理。
// 遍历所有等待该目标设备的规则，清除等待标记并异步发起打洞。
func (m *manager) OnTargetOnline(targetDeviceID int64) {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, state := range m.rules {
		if state.Rule.TargetDeviceID == targetDeviceID && state.Waiting {
			state.Waiting = false
			go m.startTunnel(state.Rule)
		}
	}
}

// startListener 为规则启动本地监听器。
// 监听器负责在本端设备上接收外部连接流量。
func (m *manager) startListener(state *ruleState) {
	listener := NewListener(state.Rule, m.config, m.logger)
	state.Listener = listener
	// TODO: 在后台协程中启动监听器。
	m.logger.Info("规则监听器已启动", zap.Int64("ruleID", state.Rule.ID))
}

// startTunnel 为规则发起 P2P 打洞。
// 如果源设备与目标设备之间已有活跃隧道则跳过（隧道可被同设备对的多条规则复用）。
func (m *manager) startTunnel(rule *domain.PortForwardRule) {
	key := tunnelKey(rule.SourceDeviceID, rule.TargetDeviceID)

	m.mu.Lock()
	// 隧道已存在，直接复用。
	if _, exists := m.tunnels[key]; exists {
		m.mu.Unlock()
		return
	}

	tunnel := NewTunnel(rule, m.config.Tunnel, m.logger)
	m.tunnels[key] = tunnel
	m.mu.Unlock()

	// TODO: 通过 P2P 模块发起实际的打洞流程。
	m.logger.Info("隧道打洞已发起",
		zap.Int64("ruleID", rule.ID),
		zap.String("tunnelKey", key),
	)
}

// isTunnelNeeded 检查隧道是否仍被其他规则使用。
// 当某条规则被删除时，需要判断该设备对之间的隧道是否还有其他规则在使用。
// 参数：
//   - targetKey: 要检查的隧道 key
//   - excludeRuleID: 被排除的规则 ID（即正在删除的规则）
func (m *manager) isTunnelNeeded(targetKey string, excludeRuleID int64) bool {
	for _, state := range m.rules {
		key := tunnelKey(state.Rule.SourceDeviceID, state.Rule.TargetDeviceID)
		if key == targetKey && state.Rule.ID != excludeRuleID {
			return true
		}
	}
	return false
}

// tunnelKey 生成隧道的唯一标识。
// 将较小的设备 ID 放在前面，确保同一设备对的正反向规则共享同一条隧道。
// 格式："较小设备ID:较大设备ID"
func tunnelKey(sourceDeviceID, targetDeviceID int64) string {
	if sourceDeviceID > targetDeviceID {
		sourceDeviceID, targetDeviceID = targetDeviceID, sourceDeviceID
	}
	return fmt.Sprintf("%d:%d", sourceDeviceID, targetDeviceID)
}
