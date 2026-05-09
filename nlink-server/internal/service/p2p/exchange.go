package p2p

import (
	"go.uber.org/zap"
)

// ExchangeParams holds the parameters exchanged between two devices for hole punching.
type ExchangeParams struct {
	DeviceID    int64  `json:"device_id"`
	PublicIP    string `json:"public_ip"`
	PublicPort  int    `json:"public_port"`
	LocalIP     string `json:"local_ip"`
	LocalPort   int    `json:"local_port"`
	NATType     int    `json:"nat_type"`
	AssignedIP  string `json:"assigned_ip"`
}

// Exchanger handles parameter exchange between two devices.
type Exchanger struct {
	signaler *Signaler
	logger   *zap.Logger
}

// NewExchanger creates a new Exchanger.
func NewExchanger(signaler *Signaler, logger *zap.Logger) *Exchanger {
	return &Exchanger{
		signaler: signaler,
		logger:   logger.Named("exchanger"),
	}
}

// Exchange sends each device's parameters to the other device.
func (e *Exchanger) Exchange(paramsA, paramsB *ExchangeParams) error {
	// Send B's params to A.
	e.logger.Info("exchanging parameters",
		zap.Int64("deviceA", paramsA.DeviceID),
		zap.Int64("deviceB", paramsB.DeviceID),
	)

	// TODO: Send paramsB to deviceA via signaling stream.
	// TODO: Send paramsA to deviceB via signaling stream.

	return nil
}
