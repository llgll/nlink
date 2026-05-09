package nat

import (
	"fmt"
	"net"

	"go.uber.org/zap"
)

// NATType represents the type of NAT detected.
type NATType int

const (
	NATTypeUnknown        NATType = 0
	NATTypeNone           NATType = 1 // Public IP, no NAT
	NATTypeFullCone       NATType = 2
	NATTypeRestrictedCone NATType = 3
	NATTypePortRestricted NATType = 4
	NATTypeSymmetric      NATType = 5
)

// String returns a human-readable name for the NAT type.
func (t NATType) String() string {
	switch t {
	case NATTypeNone:
		return "none"
	case NATTypeFullCone:
		return "full_cone"
	case NATTypeRestrictedCone:
		return "restricted_cone"
	case NATTypePortRestricted:
		return "port_restricted"
	case NATTypeSymmetric:
		return "symmetric"
	default:
		return "unknown"
	}
}

// DetectionResult holds the outcome of NAT detection.
type DetectionResult struct {
	NATType   NATType
	PublicIP   string
	PublicPort int
	LocalIP    string
	LocalPort  int
}

// Detector performs NAT type detection using STUN-like probing.
type Detector struct {
	stunServers []string
	logger      *zap.Logger
}

// NewDetector creates a new NAT Detector with the given STUN server addresses.
func NewDetector(stunServers []string, logger *zap.Logger) *Detector {
	return &Detector{
		stunServers: stunServers,
		logger:      logger.Named("nat-detector"),
	}
}

// Detect performs NAT detection for a local UDP connection.
func (d *Detector) Detect(localConn *net.UDPConn) (*DetectionResult, error) {
	if len(d.stunServers) == 0 {
		return nil, fmt.Errorf("no STUN servers configured")
	}

	localAddr := localConn.LocalAddr().(*net.UDPAddr)

	result := &DetectionResult{
		NATType:  NATTypeUnknown,
		LocalIP:  localAddr.IP.String(),
		LocalPort: localAddr.Port,
	}

	// Step 1: Send STUN request to primary server to get public address.
	publicAddr, err := d.querySTUN(localConn, d.stunServers[0])
	if err != nil {
		return nil, fmt.Errorf("STUN query failed: %w", err)
	}

	result.PublicIP = publicAddr.IP.String()
	result.PublicPort = publicAddr.Port

	// If public address matches local, there's no NAT.
	if result.PublicIP == result.LocalIP {
		result.NATType = NATTypeNone
		return result, nil
	}

	// Step 2: Determine NAT type (simplified).
	// TODO: Implement full NAT detection algorithm:
	// - Test with different STUN server to check if public port changes (symmetric)
	// - Test with STUN server from different IP to check cone behavior
	// For now, assume restricted cone NAT.
	result.NATType = NATTypeRestrictedCone

	d.logger.Info("NAT detection result",
		zap.String("natType", result.NATType.String()),
		zap.String("publicIP", result.PublicIP),
		zap.Int("publicPort", result.PublicPort),
		zap.String("localIP", result.LocalIP),
		zap.Int("localPort", result.LocalPort),
	)

	return result, nil
}

// querySTUN sends a STUN binding request and returns the observed address.
func (d *Detector) querySTUN(localConn *net.UDPConn, serverAddr string) (*net.UDPAddr, error) {
	// TODO: Implement STUN binding request (RFC 5389).
	// 1. Build STUN binding request message.
	// 2. Send to serverAddr.
	// 3. Parse response to extract XOR-MAPPED-ADDRESS.
	// For now, return a placeholder.
	return nil, fmt.Errorf("STUN query not implemented")
}
