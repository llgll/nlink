package platform

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/nlink/core/logger"
)

// DeviceIdentity Windows 设备唯一标识实现
// 使用 BIOS UUID 作为设备唯一标识符
type DeviceIdentity struct {
	deviceKey string
}

// NewDeviceIdentity 创建 Windows 设备标识实例
func NewDeviceIdentity() *DeviceIdentity {
	return &DeviceIdentity{}
}

// GetDeviceKey 获取设备唯一标识符
// 通过 WMI 查询 BIOS UUID，同一物理设备每次返回相同值
func (d *DeviceIdentity) GetDeviceKey() (string, error) {
	if d.deviceKey != "" {
		return d.deviceKey, nil
	}

	uuid, err := getBIOSUUID()
	if err != nil {
		return "", fmt.Errorf("get device key failed: %w", err)
	}

	// 校验 UUID 格式（xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx）
	if len(uuid) != 36 || uuid[8] != '-' || uuid[13] != '-' || uuid[18] != '-' || uuid[23] != '-' {
		return "", fmt.Errorf("invalid BIOS UUID format: %s", uuid)
	}

	// 校验是否为全零（部分主板会返回全零UUID）
	if uuid == "00000000-0000-0000-0000-000000000000" {
		return "", fmt.Errorf("BIOS UUID is all zeros, motherboard may not report a valid UUID")
	}

	d.deviceKey = uuid
	logger.Infof("Device key (BIOS UUID): %s", uuid)
	return uuid, nil
}

// getBIOSUUID 通过 WMI 获取 BIOS UUID
func getBIOSUUID() (string, error) {
	cmd := exec.Command("wmic", "csproduct", "get", "uuid")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("wmic command failed: %w", err)
	}

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || line == "UUID" {
			continue
		}
		// UUID 格式: xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx (36字符)
		if len(line) == 36 {
			return line, nil
		}
	}

	return "", fmt.Errorf("UUID not found in wmic output")
}
