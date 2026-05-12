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
		return "", fmt.Errorf("获取设备标识失败: %w", err)
	}

	// 校验 UUID 格式（xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx）
	if len(uuid) != 36 || uuid[8] != '-' || uuid[13] != '-' || uuid[18] != '-' || uuid[23] != '-' {
		return "", fmt.Errorf("BIOS UUID 格式无效: %s", uuid)
	}

	// 校验是否为全零（部分主板会返回全零UUID）
	if uuid == "00000000-0000-0000-0000-000000000000" {
		return "", fmt.Errorf("BIOS UUID 为全零，主板可能未提供有效UUID")
	}

	d.deviceKey = uuid
	logger.Infof("设备标识 (BIOS UUID): %s", uuid)
	return uuid, nil
}

// getBIOSUUID 通过 WMI 获取 BIOS UUID
// 优先使用 PowerShell Get-CimInstance（兼容新版 Windows），失败后回退到 wmic
func getBIOSUUID() (string, error) {
	// 方式1: PowerShell Get-CimInstance（Windows 10/11 推荐）
	uuid, err := getBIOSUUIDViaPowerShell()
	if err == nil {
		return uuid, nil
	}
	logger.Debugf("PowerShell 获取 UUID 失败，尝试 wmic: %v", err)

	// 方式2: wmic（旧版 Windows 兼容）
	uuid, err = getBIOSUUIDViaWmic()
	if err == nil {
		return uuid, nil
	}
	logger.Debugf("wmic 获取 UUID 失败: %v", err)

	return "", fmt.Errorf("所有获取 UUID 的方式均失败，请确认系统支持 WMI/CIM")
}

// getBIOSUUIDViaPowerShell 通过 PowerShell Get-CimInstance 获取 BIOS UUID
func getBIOSUUIDViaPowerShell() (string, error) {
	cmd := exec.Command("powershell", "-NoProfile", "-Command",
		"(Get-CimInstance -ClassName Win32_ComputerSystemProduct).UUID")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("PowerShell 命令执行失败: %w", err)
	}

	uuid := strings.TrimSpace(string(output))
	if uuid != "" {
		return uuid, nil
	}

	return "", fmt.Errorf("PowerShell 输出中未找到 UUID")
}

// getBIOSUUIDViaWmic 通过 wmic 获取 BIOS UUID（旧版 Windows 兼容）
func getBIOSUUIDViaWmic() (string, error) {
	cmd := exec.Command("wmic", "csproduct", "get", "uuid")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("wmic 命令执行失败: %w", err)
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

	return "", fmt.Errorf("wmic 输出中未找到 UUID")
}
