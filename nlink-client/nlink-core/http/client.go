package http

import (
	"encoding/json"
	"fmt"
	"io"
	nethttp "net/http"
	"time"
)

// Client HTTP API 客户端
type Client struct {
	baseURL    string
	token      string
	httpClient *nethttp.Client
}

// NewClient 创建 HTTP 客户端
func NewClient(baseURL, token string) *Client {
	return &Client{
		baseURL: baseURL,
		token:   token,
		httpClient: &nethttp.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// DeviceInfo 设备信息
type DeviceInfo struct {
	DeviceCode string `json:"device_code"`
	DeviceName string `json:"device_name"`
	VirtualIP  string `json:"virtual_ip,omitempty"`
	LanIP      string `json:"lan_ip,omitempty"`
	PublicIP   string `json:"public_ip,omitempty"`
	NatType    string `json:"nat_type,omitempty"`
	Status     string `json:"status"`
	OSType     int    `json:"os_type,omitempty"`
}

// PortForwardRule 端口转发规则
type PortForwardRule struct {
	RuleCode         string `json:"rule_code"`
	RuleName         string `json:"rule_name,omitempty"`
	SourceDeviceCode string `json:"source_device_code"`
	TargetDeviceCode string `json:"target_device_code"`
	Protocol         string `json:"protocol"`
	LocalPort        int    `json:"local_port"`
	TargetPort       int    `json:"target_port"`
	Status           string `json:"status"`
}

// MeshDevice 组网设备
type MeshDevice struct {
	DeviceCode string `json:"device_code"`
	DeviceName string `json:"device_name"`
	VirtualIP  string `json:"virtual_ip"`
	Status     string `json:"status"`
	LanIP      string `json:"lan_ip,omitempty"`
}

// DeviceListResponse 设备列表响应
type DeviceListResponse struct {
	Count   int          `json:"count"`
	Devices []DeviceInfo `json:"devices"`
}

// RuleListResponse 规则列表响应
type RuleListResponse struct {
	Rules []PortForwardRule `json:"rules"`
}

// MeshDeviceListResponse 组网设备列表响应
type MeshDeviceListResponse struct {
	Count   int          `json:"count"`
	Devices []MeshDevice `json:"devices"`
}

// FetchDevices 获取设备列表
func (c *Client) FetchDevices() (*DeviceListResponse, error) {
	var result DeviceListResponse
	if err := c.get("/api/devices", &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// FetchRules 获取端口转发规则
func (c *Client) FetchRules() (*RuleListResponse, error) {
	var result RuleListResponse
	if err := c.get("/api/rules", &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// FetchMeshDevices 获取组网设备列表
func (c *Client) FetchMeshDevices() (*MeshDeviceListResponse, error) {
	var result MeshDeviceListResponse
	if err := c.get("/api/mesh/devices", &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) get(path string, result interface{}) error {
	url := c.baseURL + path
	req, err := nethttp.NewRequest("GET", url, nil)
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("HTTP 请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != nethttp.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}

	// 读取响应体
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("读取响应失败: %w", err)
	}

	// 解析外层包装
	var wrapper struct {
		Code int             `json:"code"`
		Msg  string          `json:"msg"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(body, &wrapper); err != nil {
		// 直接解析
		return json.Unmarshal(body, result)
	}

	if wrapper.Data != nil {
		return json.Unmarshal(wrapper.Data, result)
	}

	return nil
}
