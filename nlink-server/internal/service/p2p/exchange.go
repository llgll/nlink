package p2p

import (
	"encoding/json"
	"fmt"

	"go.uber.org/zap"
)

// ExchangeParams holds the parameters exchanged between two devices for hole punching.
type ExchangeParams struct {
	DeviceID   int64  `json:"device_id"`
	PublicIP   string `json:"public_ip"`
	PublicPort int    `json:"public_port"`
	LocalIP    string `json:"local_ip"`
	LocalPort  int    `json:"local_port"`
	NATType    int    `json:"nat_type"`
	AssignedIP string `json:"assigned_ip"`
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
	e.logger.Info("exchanging parameters",
		zap.Int64("deviceA", paramsA.DeviceID),
		zap.Int64("deviceB", paramsB.DeviceID),
	)

	// 发送 B 的参数给 A
	payloadA, _ := json.Marshal(map[string]interface{}{
		"device_id":   paramsB.DeviceID,
		"public_ip":   paramsB.PublicIP,
		"public_port": paramsB.PublicPort,
		"local_ip":    paramsB.LocalIP,
		"local_port":  paramsB.LocalPort,
		"nat_type":    paramsB.NATType,
	})

	errA := e.signaler.SendSignal(&SignalMessage{
		Type:       "punch_offer",
		FromDevice: paramsB.DeviceID,
		ToDevice:   paramsA.DeviceID,
		Payload:    payloadA,
	})
	if errA != nil {
		e.logger.Error("send params B to A failed", zap.Error(errA))
	}

	// 发送 A 的参数给 B
	payloadB, _ := json.Marshal(map[string]interface{}{
		"device_id":   paramsA.DeviceID,
		"public_ip":   paramsA.PublicIP,
		"public_port": paramsA.PublicPort,
		"local_ip":    paramsA.LocalIP,
		"local_port":  paramsA.LocalPort,
		"nat_type":    paramsA.NATType,
	})

	errB := e.signaler.SendSignal(&SignalMessage{
		Type:       "punch_offer",
		FromDevice: paramsA.DeviceID,
		ToDevice:   paramsB.DeviceID,
		Payload:    payloadB,
	})
	if errB != nil {
		e.logger.Error("send params A to B failed", zap.Error(errB))
	}

	if errA != nil || errB != nil {
		return fmt.Errorf("exchange failed: A=%v, B=%v", errA, errB)
	}

	return nil
}
