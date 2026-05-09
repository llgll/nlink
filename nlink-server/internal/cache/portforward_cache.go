package cache

import (
	"sync"
	"time"
)

// PortForwardRuleCache holds cached information about a port forwarding rule.
type PortForwardRuleCache struct {
	RuleID         string
	SourceDeviceID string
	TargetDeviceID string
	SourcePort     int
	TargetPort     int
	Protocol       string // "tcp", "udp"
	Enabled        bool
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// PortForwardCache provides a concurrent cache for port forwarding rules.
// Key: SourceDeviceID, Value: []*PortForwardRuleCache (rules sourced from that device).
type PortForwardCache struct {
	data sync.Map
}

// NewPortForwardCache creates a new PortForwardCache instance.
func NewPortForwardCache() *PortForwardCache {
	return &PortForwardCache{}
}

// Set stores the list of port forwarding rules for a source device.
func (c *PortForwardCache) Set(sourceDeviceID string, rules []*PortForwardRuleCache) {
	c.data.Store(sourceDeviceID, rules)
}

// Get retrieves port forwarding rules for a source device.
// Returns nil if not found.
func (c *PortForwardCache) Get(sourceDeviceID string) []*PortForwardRuleCache {
	val, ok := c.data.Load(sourceDeviceID)
	if !ok {
		return nil
	}
	rules, _ := val.([]*PortForwardRuleCache)
	return rules
}

// Delete removes all port forwarding rules for a source device.
func (c *PortForwardCache) Delete(sourceDeviceID string) {
	c.data.Delete(sourceDeviceID)
}

// Has checks if a source device has any port forwarding rules.
func (c *PortForwardCache) Has(sourceDeviceID string) bool {
	_, ok := c.data.Load(sourceDeviceID)
	return ok
}

// AddRule appends a port forwarding rule for a source device.
// If the source device has no existing rules, a new slice is created.
func (c *PortForwardCache) AddRule(rule *PortForwardRuleCache) {
	val, loaded := c.data.LoadOrStore(rule.SourceDeviceID, []*PortForwardRuleCache{rule})
	if loaded {
		existing, _ := val.([]*PortForwardRuleCache)
		existing = append(existing, rule)
		c.data.Store(rule.SourceDeviceID, existing)
	}
}

// RemoveRule removes a specific rule by RuleID from a source device.
func (c *PortForwardCache) RemoveRule(sourceDeviceID, ruleID string) {
	rules := c.Get(sourceDeviceID)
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
		c.data.Delete(sourceDeviceID)
	} else {
		c.data.Store(sourceDeviceID, filtered)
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

// Range iterates over all source device entries in the cache.
func (c *PortForwardCache) Range(fn func(sourceDeviceID string, rules []*PortForwardRuleCache) bool) {
	c.data.Range(func(key, val any) bool {
		sourceDeviceID, _ := key.(string)
		rules, _ := val.([]*PortForwardRuleCache)
		return fn(sourceDeviceID, rules)
	})
}

// Len returns the total number of source devices with port forwarding rules.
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
