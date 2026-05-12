package cache

import (
	"sync"
	"time"
)

// PortForwardRuleCache holds cached information about a port forwarding rule.
type PortForwardRuleCache struct {
	RuleID         string
	LocalDeviceID  string
	TargetDeviceID string
	LocalPort      int
	TargetPort     int
	Protocol       string // "tcp", "udp"
	Enabled        bool
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// PortForwardCache provides a concurrent cache for port forwarding rules.
// Key: LocalDeviceID, Value: []*PortForwardRuleCache (rules for that local device).
type PortForwardCache struct {
	data sync.Map
}

// NewPortForwardCache creates a new PortForwardCache instance.
func NewPortForwardCache() *PortForwardCache {
	return &PortForwardCache{}
}

// Set stores the list of port forwarding rules for a local device.
func (c *PortForwardCache) Set(localDeviceID string, rules []*PortForwardRuleCache) {
	c.data.Store(localDeviceID, rules)
}

// Get retrieves port forwarding rules for a local device.
// Returns nil if not found.
func (c *PortForwardCache) Get(localDeviceID string) []*PortForwardRuleCache {
	val, ok := c.data.Load(localDeviceID)
	if !ok {
		return nil
	}
	rules, _ := val.([]*PortForwardRuleCache)
	return rules
}

// Delete removes all port forwarding rules for a local device.
func (c *PortForwardCache) Delete(localDeviceID string) {
	c.data.Delete(localDeviceID)
}

// Has checks if a local device has any port forwarding rules.
func (c *PortForwardCache) Has(localDeviceID string) bool {
	_, ok := c.data.Load(localDeviceID)
	return ok
}

// AddRule appends a port forwarding rule for a local device.
// If the local device has no existing rules, a new slice is created.
func (c *PortForwardCache) AddRule(rule *PortForwardRuleCache) {
	val, loaded := c.data.LoadOrStore(rule.LocalDeviceID, []*PortForwardRuleCache{rule})
	if loaded {
		existing, _ := val.([]*PortForwardRuleCache)
		existing = append(existing, rule)
		c.data.Store(rule.LocalDeviceID, existing)
	}
}

// RemoveRule removes a specific rule by RuleID from a local device.
func (c *PortForwardCache) RemoveRule(localDeviceID, ruleID string) {
	rules := c.Get(localDeviceID)
	if rules == nil {
		return
	}

	filtered := make([]*PortForwardRuleCache, 0, len(rules))
	for _, r := range rules {
		if r.RuleID != ruleID {
			filtered = append(filtered, r)
		}
	}

	if len(filtered) == 0 {
		c.data.Delete(localDeviceID)
	} else {
		c.data.Store(localDeviceID, filtered)
	}
}

// GetByTargetDevice returns all rules targeting a specific device.
func (c *PortForwardCache) GetByTargetDevice(targetDeviceID string) []*PortForwardRuleCache {
	var matched []*PortForwardRuleCache
	c.data.Range(func(_, val any) bool {
		rules, _ := val.([]*PortForwardRuleCache)
		for _, r := range rules {
			if r.TargetDeviceID == targetDeviceID {
				matched = append(matched, r)
			}
		}
		return true
	})
	return matched
}

// Range iterates over all local device entries in the cache.
func (c *PortForwardCache) Range(fn func(localDeviceID string, rules []*PortForwardRuleCache) bool) {
	c.data.Range(func(key, val any) bool {
		localDeviceID, _ := key.(string)
		rules, _ := val.([]*PortForwardRuleCache)
		return fn(localDeviceID, rules)
	})
}

// Len returns the total number of local devices with port forwarding rules.
func (c *PortForwardCache) Len() int {
	count := 0
	c.data.Range(func(_, _ any) bool {
		count++
		return true
	})
	return count
}

// TotalRules returns the total count of all port forwarding rules across all devices.
func (c *PortForwardCache) TotalRules() int {
	total := 0
	c.data.Range(func(_, val any) bool {
		rules, _ := val.([]*PortForwardRuleCache)
		total += len(rules)
		return true
	})
	return total
}

// Clear removes all port forwarding rules from the cache.
func (c *PortForwardCache) Clear() {
	c.data.Range(func(key, _ any) bool {
		c.data.Delete(key)
		return true
	})
}
