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
	"github.com/nlink/nlink-server/internal/workerpool"
	"go.uber.org/zap"
)

// Manager defines the interface for port forward rule management.
type Manager interface {
	// CreateRule creates a new port forward rule.
	CreateRule(ctx context.Context, rule *domain.PortForwardRule) error
	// GetRule retrieves a rule by ID.
	GetRule(ctx context.Context, ruleID int64) (*domain.PortForwardRule, error)
	// GetUserRules returns all rules for a user.
	GetUserRules(ctx context.Context, userID int64) ([]*domain.PortForwardRule, error)
	// UpdateRule updates an existing rule.
	UpdateRule(ctx context.Context, rule *domain.PortForwardRule) error
	// DeleteRule deletes a rule and cleans up associated resources.
	DeleteRule(ctx context.Context, ruleID int64) error
	// OnDeviceOnline loads and activates rules when a device comes online.
	OnDeviceOnline(deviceID int64)
	// OnDeviceOffline cleans up rules when a device goes offline.
	OnDeviceOffline(deviceID int64)
	// OnTargetOnline triggers punch for waiting rules when target comes online.
	OnTargetOnline(targetDeviceID int64)
}

// ruleState tracks the runtime state of a port forward rule.
type ruleState struct {
	Rule     *domain.PortForwardRule
	Listener *Listener
	Tunnel   *Tunnel
	Waiting  bool // true if waiting for target device to come online
}

// manager is the concrete implementation of Manager.
type manager struct {
	db     *sql.DB
	cache  *cache.Cache
	config config.PortForwardConfig
	pool   *workerpool.Pool
	logger *zap.Logger

	mu      sync.RWMutex
	rules   map[int64]*ruleState // ruleID -> state
	tunnels map[string]*Tunnel   // "sourceDeviceID:targetDeviceID" -> tunnel
}

// NewManager creates a new port forward Manager.
func NewManager(db *sql.DB, c *cache.Cache, cfg config.PortForwardConfig, pool *workerpool.Pool, logger *zap.Logger) Manager {
	return &manager{
		db:      db,
		cache:   c,
		config:  cfg,
		pool:    pool,
		logger:  logger.Named("portforward-manager"),
		rules:   make(map[int64]*ruleState),
		tunnels: make(map[string]*Tunnel),
	}
}

func (m *manager) CreateRule(ctx context.Context, rule *domain.PortForwardRule) error {
	// Check rule count limit.
	rules, _ := m.GetUserRules(ctx, rule.UserID)
	if len(rules) >= m.config.MaxRulesPerUser {
		return fmt.Errorf("max rules per user (%d) reached", m.config.MaxRulesPerUser)
	}

	rule.CreatedAt = time.Now()
	rule.UpdatedAt = time.Now()

	// TODO: Insert into database.
	// result, err := m.db.ExecContext(ctx, ...)

	state := &ruleState{
		Rule:    rule,
		Waiting: false,
	}

	m.mu.Lock()
	m.rules[rule.ID] = state
	m.mu.Unlock()

	// Check if target device is online. If so, start punch.
	if targetState, ok := m.cache.GetDevice(rule.TargetDeviceID); ok && targetState.Online {
		m.startTunnel(rule)
	} else {
		state.Waiting = true
		m.logger.Info("rule created, waiting for target device",
			zap.Int64("ruleID", rule.ID),
			zap.Int64("targetDeviceID", rule.TargetDeviceID),
		)
	}

	return nil
}

func (m *manager) GetRule(ctx context.Context, ruleID int64) (*domain.PortForwardRule, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if state, ok := m.rules[ruleID]; ok {
		return state.Rule, nil
	}
	// TODO: Query database.
	return nil, fmt.Errorf("rule not found: %d", ruleID)
}

func (m *manager) GetUserRules(ctx context.Context, userID int64) ([]*domain.PortForwardRule, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var rules []*domain.PortForwardRule
	for _, state := range m.rules {
		if state.Rule.UserID == userID {
			rules = append(rules, state.Rule)
		}
	}
	// TODO: If cache is empty, query database.
	return rules, nil
}

func (m *manager) UpdateRule(ctx context.Context, rule *domain.PortForwardRule) error {
	rule.UpdatedAt = time.Now()
	// TODO: Update database.

	m.mu.Lock()
	if state, ok := m.rules[rule.ID]; ok {
		state.Rule = rule
	}
	m.mu.Unlock()

	return nil
}

func (m *manager) DeleteRule(ctx context.Context, ruleID int64) error {
	m.mu.Lock()
	state, ok := m.rules[ruleID]
	if !ok {
		m.mu.Unlock()
		return fmt.Errorf("rule not found: %d", ruleID)
	}

	// Stop listener if running.
	if state.Listener != nil {
		state.Listener.Stop()
	}

	// Check if tunnel is still needed by other rules.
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

	// TODO: Delete from database.
	// _, err := m.db.ExecContext(ctx, "DELETE FROM port_forward_rules WHERE id = ?", ruleID)

	m.logger.Info("rule deleted", zap.Int64("ruleID", ruleID))
	return nil
}

func (m *manager) OnDeviceOnline(deviceID int64) {
	// Load all rules where this device is the source.
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, state := range m.rules {
		if state.Rule.SourceDeviceID == deviceID && state.Rule.Status == domain.PortForwardStatusEnabled {
			m.startListener(state)
		}
	}

	// Trigger punch for rules waiting for this target.
	for _, state := range m.rules {
		if state.Rule.TargetDeviceID == deviceID && state.Waiting {
			state.Waiting = false
			m.startTunnel(state.Rule)
		}
	}
}

func (m *manager) OnDeviceOffline(deviceID int64) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Close tunnels where this device is involved.
	for key, tunnel := range m.tunnels {
		// TODO: Check if tunnel involves this device.
		_ = key
		_ = tunnel
		// tunnel.Close()
		// delete(m.tunnels, key)
	}

	// Stop listeners on this device.
	for _, state := range m.rules {
		if state.Rule.SourceDeviceID == deviceID && state.Listener != nil {
			state.Listener.Stop()
		}
		if state.Rule.TargetDeviceID == deviceID {
			state.Waiting = true
		}
	}
}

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

// startListener starts a local listener for a rule.
func (m *manager) startListener(state *ruleState) {
	listener := NewListener(state.Rule, m.config, m.logger)
	state.Listener = listener
	// TODO: Start listener in background.
	m.logger.Info("listener started for rule", zap.Int64("ruleID", state.Rule.ID))
}

// startTunnel initiates a hole punch for a rule.
func (m *manager) startTunnel(rule *domain.PortForwardRule) {
	key := tunnelKey(rule.SourceDeviceID, rule.TargetDeviceID)

	m.mu.Lock()
	if _, exists := m.tunnels[key]; exists {
		m.mu.Unlock()
		return // tunnel already exists
	}

	tunnel := NewTunnel(rule, m.config.Tunnel, m.logger)
	m.tunnels[key] = tunnel
	m.mu.Unlock()

	// TODO: Initiate hole punch via p2p module.
	m.logger.Info("tunnel punch initiated",
		zap.Int64("ruleID", rule.ID),
		zap.String("tunnelKey", key),
	)
}

// isTunnelNeeded checks if a tunnel is still used by other rules.
func (m *manager) isTunnelNeeded(targetKey string, excludeRuleID int64) bool {
	for _, state := range m.rules {
		key := tunnelKey(state.Rule.SourceDeviceID, state.Rule.TargetDeviceID)
		if key == targetKey && state.Rule.ID != excludeRuleID {
			return true
		}
	}
	return false
}

func tunnelKey(sourceDeviceID, targetDeviceID int64) string {
	if sourceDeviceID > targetDeviceID {
		sourceDeviceID, targetDeviceID = targetDeviceID, sourceDeviceID
	}
	return fmt.Sprintf("%d:%d", sourceDeviceID, targetDeviceID)
}
