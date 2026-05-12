package controller

import (
	"encoding/json"
	"net/http"

	"github.com/nlink/nlink-server/internal/domain"
	"github.com/nlink/nlink-server/internal/network/protocol"
	"github.com/nlink/nlink-server/internal/service/device"
	"github.com/nlink/nlink-server/middleware"
	"github.com/nlink/nlink-server/pkg/utils"
	"go.uber.org/zap"
)

// DeviceNotifier 可以向已连接的设备发送数据。
type DeviceNotifier interface {
	SendToDevice(deviceID int64, data []byte) error
}

// Broadcaster 是用于向设备广播消息的接口。
type Broadcaster interface {
	BroadcastToOthers(userID int64, excludeDeviceID int64, msgType protocol.MessageType, payload interface{}) error
	BroadcastToUserDevices(userID int64, deviceIDs []int64, msgType protocol.MessageType, payload interface{}) error
	SendToDevice(deviceID int64, data []byte) error
}

// MeshHandler 提供组网管理的 HTTP 接口。
type MeshHandler struct {
	deviceMgr   device.Manager
	notifier    DeviceNotifier
	broadcaster Broadcaster
	logger      *zap.Logger
}

// NewMeshHandler 创建一个新的 MeshHandler。
func NewMeshHandler(deviceMgr device.Manager, notifier DeviceNotifier, logger *zap.Logger) *MeshHandler {
	return &MeshHandler{
		deviceMgr: deviceMgr,
		notifier:  notifier,
		logger:    logger.Named("mesh-handler"),
	}
}

// SetBroadcaster 设置用于向设备广播消息的接口。
func (h *MeshHandler) SetBroadcaster(b Broadcaster) {
	h.broadcaster = b
}

// --- 请求/响应结构体 ---

type MeshDeviceAssignRequest struct {
	DeviceCode string `json:"device_code"`
	VirtualIP  string `json:"virtual_ip"`
}

type MeshDeviceUpdateRequest struct {
	VirtualIP string `json:"virtual_ip"`
}

type MeshDeviceResponse struct {
	DeviceCode string `json:"device_code"`
	DeviceName string `json:"device_name"`
	VirtualIP  string `json:"virtual_ip"`
	Status     string `json:"status"`
}

func meshDeviceToResponse(d *domain.Device) MeshDeviceResponse {
	resp := MeshDeviceResponse{
		DeviceCode: d.DeviceCode,
		DeviceName: d.DeviceName,
		Status:     deviceStatusToString(d.Status),
	}
	if d.VirtualIP.Valid {
		resp.VirtualIP = d.VirtualIP.String
	}
	return resp
}

// --- 处理函数 ---

// ListMeshDevices 返回所有已分配虚拟 IP 的设备列表。
// @Summary      获取组网设备列表
// @Description  获取所有已分配 virtual_ip 的设备
// @Tags         mesh
// @Accept       json
// @Produce      json
// @Param        Authorization  header    string  true  "Bearer token"
// @Success      200            {object}  utils.R
// @Failure      401            {string}  string  "unauthorized"
// @Failure      500            {string}  string  "internal error"
// @Router       /api/mesh/devices [get]
// @Security     BearerAuth
func (h *MeshHandler) ListMeshDevices(w http.ResponseWriter, r *http.Request) {
	devices, err := h.deviceMgr.GetMeshDevices(r.Context())
	if err != nil {
		h.logger.Error("list mesh devices failed", zap.Error(err))
		utils.RespFail(w, http.StatusInternalServerError, "internal error")
		return
	}

	result := make([]MeshDeviceResponse, 0, len(devices))
	for _, d := range devices {
		result = append(result, meshDeviceToResponse(d))
	}

	utils.RespOK(w, map[string]interface{}{
		"count":   len(result),
		"devices": result,
	})
}

// AssignVirtualIP 为设备分配虚拟 IP，使其加入组网。
// @Summary      分配 virtual_ip
// @Description  为设备分配 virtual_ip，加入组网
// @Tags         mesh
// @Accept       json
// @Produce      json
// @Param        Authorization  header    string                   true  "Bearer token"
// @Param        body           body      MeshDeviceAssignRequest  true  "分配信息"
// @Success      200            {object}  utils.R
// @Failure      400            {string}  string  "invalid request"
// @Failure      401            {string}  string  "unauthorized"
// @Failure      500            {string}  string  "internal error"
// @Router       /api/mesh/devices [post]
// @Security     BearerAuth
func (h *MeshHandler) AssignVirtualIP(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		utils.RespFail(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req MeshDeviceAssignRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespFail(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.DeviceCode == "" || req.VirtualIP == "" {
		utils.RespFail(w, http.StatusBadRequest, "device_code and virtual_ip are required")
		return
	}

	// Verify the device belongs to this user.
	dev, err := h.deviceMgr.GetDeviceByCode(r.Context(), req.DeviceCode)
	if err != nil {
		utils.RespFail(w, http.StatusNotFound, "device not found")
		return
	}
	if dev.UserID != userID {
		utils.RespFail(w, http.StatusForbidden, "forbidden")
		return
	}

	if err := h.deviceMgr.AssignVirtualIP(r.Context(), dev.ID, req.VirtualIP); err != nil {
		h.logger.Error("assign virtual IP failed", zap.Error(err))
		utils.RespFail(w, http.StatusInternalServerError, "failed to assign virtual IP")
		return
	}

	// If device is online, push virtual_ip_assigned message.
	h.pushVirtualIPAssigned(dev.ID, req.VirtualIP)

	// 广播 mesh_device_joined 给其他在线设备
	if h.broadcaster != nil {
		go func() {
			joinedPayload := &protocol.MeshDeviceJoinedPayload{
				DeviceCode: dev.DeviceCode,
				DeviceName: dev.DeviceName,
				VirtualIP:  req.VirtualIP,
				Status:     "online",
			}
			h.broadcaster.BroadcastToOthers(dev.UserID, dev.ID, protocol.MsgTypeMeshDeviceJoined, joinedPayload)
		}()
	}

	h.logger.Info("virtual IP assigned via API",
		zap.String("deviceCode", req.DeviceCode),
		zap.String("virtualIP", req.VirtualIP),
	)

	utils.RespOK(w, map[string]interface{}{
		"device_code": req.DeviceCode,
		"virtual_ip":  req.VirtualIP,
	})
}

// UpdateVirtualIP 修改设备的虚拟 IP。
// @Summary      修改 virtual_ip
// @Description  修改设备的 virtual_ip
// @Tags         mesh
// @Accept       json
// @Produce      json
// @Param        Authorization  header    string                   true  "Bearer token"
// @Param        code           path      string                   true  "设备 Code"
// @Param        body           body      MeshDeviceUpdateRequest  true  "更新信息"
// @Success      200            {object}  utils.R
// @Failure      400            {string}  string  "invalid request"
// @Failure      401            {string}  string  "unauthorized"
// @Failure      403            {string}  string  "forbidden"
// @Failure      404            {string}  string  "device not found"
// @Failure      500            {string}  string  "internal error"
// @Router       /api/mesh/devices/{code} [patch]
// @Security     BearerAuth
func (h *MeshHandler) UpdateVirtualIP(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		utils.RespFail(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	deviceCode := r.PathValue("code")
	if deviceCode == "" {
		utils.RespFail(w, http.StatusBadRequest, "missing device code")
		return
	}

	dev, err := h.deviceMgr.GetDeviceByCode(r.Context(), deviceCode)
	if err != nil {
		utils.RespFail(w, http.StatusNotFound, "device not found")
		return
	}
	if dev.UserID != userID {
		utils.RespFail(w, http.StatusForbidden, "forbidden")
		return
	}

	var req MeshDeviceUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespFail(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.VirtualIP == "" {
		utils.RespFail(w, http.StatusBadRequest, "virtual_ip is required")
		return
	}

	if err := h.deviceMgr.AssignVirtualIP(r.Context(), dev.ID, req.VirtualIP); err != nil {
		h.logger.Error("update virtual IP failed", zap.Error(err))
		utils.RespFail(w, http.StatusInternalServerError, "failed to update virtual IP")
		return
	}

	// If device is online, push virtual_ip_assigned message.
	h.pushVirtualIPAssigned(dev.ID, req.VirtualIP)

	h.logger.Info("virtual IP updated via API",
		zap.String("deviceCode", deviceCode),
		zap.String("virtualIP", req.VirtualIP),
	)

	utils.RespOK(w, map[string]interface{}{
		"device_code": deviceCode,
		"virtual_ip":  req.VirtualIP,
	})
}

// ReleaseVirtualIP 释放设备的虚拟 IP，将其从组网中移除。
// @Summary      释放 virtual_ip
// @Description  将设备从组网中移除（释放 virtual_ip）
// @Tags         mesh
// @Accept       json
// @Produce      json
// @Param        Authorization  header    string  true  "Bearer token"
// @Param        code           path      string  true  "设备 Code"
// @Success      200            {object}  utils.R
// @Failure      401            {string}  string  "unauthorized"
// @Failure      403            {string}  string  "forbidden"
// @Failure      404            {string}  string  "device not found"
// @Failure      500            {string}  string  "internal error"
// @Router       /api/mesh/devices/{code} [delete]
// @Security     BearerAuth
func (h *MeshHandler) ReleaseVirtualIP(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		utils.RespFail(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	deviceCode := r.PathValue("code")
	if deviceCode == "" {
		utils.RespFail(w, http.StatusBadRequest, "missing device code")
		return
	}

	dev, err := h.deviceMgr.GetDeviceByCode(r.Context(), deviceCode)
	if err != nil {
		utils.RespFail(w, http.StatusNotFound, "device not found")
		return
	}
	if dev.UserID != userID {
		utils.RespFail(w, http.StatusForbidden, "forbidden")
		return
	}

	if err := h.deviceMgr.ReleaseVirtualIP(r.Context(), dev.ID); err != nil {
		h.logger.Error("release virtual IP failed", zap.Error(err))
		utils.RespFail(w, http.StatusInternalServerError, "failed to release virtual IP")
		return
	}

	// 广播 mesh_device_left 给其他在线设备
	if h.broadcaster != nil {
		go func() {
			leftPayload := &protocol.MeshDeviceLeftPayload{
				DeviceCode: dev.DeviceCode,
			}
			h.broadcaster.BroadcastToOthers(dev.UserID, dev.ID, protocol.MsgTypeMeshDeviceLeft, leftPayload)
		}()
	}

	h.logger.Info("virtual IP released via API",
		zap.String("deviceCode", deviceCode),
	)

	utils.RespOK(w, map[string]bool{"released": true})
}

// pushVirtualIPAssigned 在设备在线时推送 virtual_ip_assigned 消息。
func (h *MeshHandler) pushVirtualIPAssigned(deviceID int64, virtualIP string) {
	payload, err := protocol.MarshalPayload(&protocol.VirtualIPAssignedPayload{
		DeviceID:  deviceID,
		VirtualIP: virtualIP,
	})
	if err != nil {
		h.logger.Error("marshal virtual_ip_assigned payload", zap.Error(err))
		return
	}

	msg := &protocol.Message{
		Type:    protocol.MsgTypeVirtualIPAssigned,
		Payload: payload,
	}

	data, err := protocol.MarshalMessage(msg)
	if err != nil {
		h.logger.Error("marshal virtual_ip_assigned message", zap.Error(err))
		return
	}

	if err := h.notifier.SendToDevice(deviceID, data); err != nil {
		h.logger.Debug("device not reachable for push notification",
			zap.Int64("deviceID", deviceID),
			zap.Error(err),
		)
	}
}
