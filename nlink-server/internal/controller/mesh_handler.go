package controller

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/nlink/nlink-server/internal/domain"
	"github.com/nlink/nlink-server/internal/network/protocol"
	"github.com/nlink/nlink-server/internal/service/device"
	"github.com/nlink/nlink-server/internal/service/user"
	"github.com/nlink/nlink-server/pkg/utils"
	"go.uber.org/zap"
)

// DeviceNotifier can send data to a connected device.
type DeviceNotifier interface {
	SendToDevice(deviceID int64, data []byte) error
}

// MeshHandler provides HTTP endpoints for mesh network management.
type MeshHandler struct {
	deviceMgr device.Manager
	auth      user.AuthService
	notifier  DeviceNotifier
	logger    *zap.Logger
}

// NewMeshHandler creates a new MeshHandler.
func NewMeshHandler(deviceMgr device.Manager, auth user.AuthService, notifier DeviceNotifier, logger *zap.Logger) *MeshHandler {
	return &MeshHandler{
		deviceMgr: deviceMgr,
		auth:      auth,
		notifier:  notifier,
		logger:    logger.Named("mesh-handler"),
	}
}

// RegisterRoutes registers mesh-related HTTP routes on the given mux.
func (h *MeshHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/mesh/devices", h.handleMeshDevices)
	mux.HandleFunc("/api/mesh/devices/", h.handleMeshDeviceByID)
}

// --- Request/Response structs ---

type MeshDeviceAssignRequest struct {
	DeviceID  int64  `json:"device_id"`
	VirtualIP string `json:"virtual_ip"`
}

type MeshDeviceUpdateRequest struct {
	VirtualIP string `json:"virtual_ip"`
}

type MeshDeviceResponse struct {
	ID         int64  `json:"id"`
	DeviceID   string `json:"device_id"`
	DeviceName string `json:"device_name"`
	VirtualIP  string `json:"virtual_ip"`
	Status     string `json:"status"`
}

func meshDeviceToResponse(d *domain.Device) MeshDeviceResponse {
	resp := MeshDeviceResponse{
		ID:         d.ID,
		DeviceID:   d.DeviceID,
		DeviceName: d.DeviceName,
		Status:     deviceStatusToString(d.Status),
	}
	if d.VirtualIP.Valid {
		resp.VirtualIP = d.VirtualIP.String
	}
	return resp
}

// --- Handlers ---

// handleMeshDevices handles GET (list) and POST (assign virtual_ip).
func (h *MeshHandler) handleMeshDevices(w http.ResponseWriter, r *http.Request) {
	userID, err := h.authenticate(r)
	if err != nil {
		utils.RespFail(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	switch r.Method {
	case http.MethodGet:
		h.listMeshDevices(w, r, userID)
	case http.MethodPost:
		h.assignVirtualIP(w, r, userID)
	default:
		utils.RespFail(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// handleMeshDeviceByID handles PATCH and DELETE for a specific mesh device.
func (h *MeshHandler) handleMeshDeviceByID(w http.ResponseWriter, r *http.Request) {
	userID, err := h.authenticate(r)
	if err != nil {
		utils.RespFail(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	// Extract device ID from URL path.
	idStr := strings.TrimPrefix(r.URL.Path, "/api/mesh/devices/")
	if idStr == "" {
		utils.RespFail(w, http.StatusBadRequest, "missing device ID")
		return
	}
	deviceID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		utils.RespFail(w, http.StatusBadRequest, "invalid device ID")
		return
	}

	switch r.Method {
	case http.MethodPatch:
		h.updateVirtualIP(w, r, userID, deviceID)
	case http.MethodDelete:
		h.releaseVirtualIP(w, r, userID, deviceID)
	default:
		utils.RespFail(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// listMeshDevices godoc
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
func (h *MeshHandler) listMeshDevices(w http.ResponseWriter, r *http.Request, userID int64) {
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

// assignVirtualIP godoc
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
func (h *MeshHandler) assignVirtualIP(w http.ResponseWriter, r *http.Request, userID int64) {
	var req MeshDeviceAssignRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespFail(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.DeviceID == 0 || req.VirtualIP == "" {
		utils.RespFail(w, http.StatusBadRequest, "device_id and virtual_ip are required")
		return
	}

	// Verify the device belongs to this user.
	dev, err := h.deviceMgr.GetDevice(r.Context(), req.DeviceID)
	if err != nil {
		utils.RespFail(w, http.StatusNotFound, "device not found")
		return
	}
	if dev.UserID != userID {
		utils.RespFail(w, http.StatusForbidden, "forbidden")
		return
	}

	if err := h.deviceMgr.AssignVirtualIP(r.Context(), req.DeviceID, req.VirtualIP); err != nil {
		h.logger.Error("assign virtual IP failed", zap.Error(err))
		utils.RespFail(w, http.StatusInternalServerError, "failed to assign virtual IP")
		return
	}

	// If device is online, push virtual_ip_assigned message.
	h.pushVirtualIPAssigned(req.DeviceID, req.VirtualIP)

	h.logger.Info("virtual IP assigned via API",
		zap.Int64("deviceID", req.DeviceID),
		zap.String("virtualIP", req.VirtualIP),
	)

	utils.RespOK(w, map[string]interface{}{
		"device_id":  req.DeviceID,
		"virtual_ip": req.VirtualIP,
	})
}

// updateVirtualIP godoc
// @Summary      修改 virtual_ip
// @Description  修改设备的 virtual_ip
// @Tags         mesh
// @Accept       json
// @Produce      json
// @Param        Authorization  header    string                   true  "Bearer token"
// @Param        id             path      int                      true  "设备 ID"
// @Param        body           body      MeshDeviceUpdateRequest  true  "更新信息"
// @Success      200            {object}  utils.R
// @Failure      400            {string}  string  "invalid request"
// @Failure      401            {string}  string  "unauthorized"
// @Failure      403            {string}  string  "forbidden"
// @Failure      404            {string}  string  "device not found"
// @Failure      500            {string}  string  "internal error"
// @Router       /api/mesh/devices/{id} [patch]
// @Security     BearerAuth
func (h *MeshHandler) updateVirtualIP(w http.ResponseWriter, r *http.Request, userID, deviceID int64) {
	dev, err := h.deviceMgr.GetDevice(r.Context(), deviceID)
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

	if err := h.deviceMgr.AssignVirtualIP(r.Context(), deviceID, req.VirtualIP); err != nil {
		h.logger.Error("update virtual IP failed", zap.Error(err))
		utils.RespFail(w, http.StatusInternalServerError, "failed to update virtual IP")
		return
	}

	// If device is online, push virtual_ip_assigned message.
	h.pushVirtualIPAssigned(deviceID, req.VirtualIP)

	h.logger.Info("virtual IP updated via API",
		zap.Int64("deviceID", deviceID),
		zap.String("virtualIP", req.VirtualIP),
	)

	utils.RespOK(w, map[string]interface{}{
		"device_id":  deviceID,
		"virtual_ip": req.VirtualIP,
	})
}

// releaseVirtualIP godoc
// @Summary      释放 virtual_ip
// @Description  将设备从组网中移除（释放 virtual_ip）
// @Tags         mesh
// @Accept       json
// @Produce      json
// @Param        Authorization  header    string  true  "Bearer token"
// @Param        id             path      int     true  "设备 ID"
// @Success      200            {object}  utils.R
// @Failure      401            {string}  string  "unauthorized"
// @Failure      403            {string}  string  "forbidden"
// @Failure      404            {string}  string  "device not found"
// @Failure      500            {string}  string  "internal error"
// @Router       /api/mesh/devices/{id} [delete]
// @Security     BearerAuth
func (h *MeshHandler) releaseVirtualIP(w http.ResponseWriter, r *http.Request, userID, deviceID int64) {
	dev, err := h.deviceMgr.GetDevice(r.Context(), deviceID)
	if err != nil {
		utils.RespFail(w, http.StatusNotFound, "device not found")
		return
	}
	if dev.UserID != userID {
		utils.RespFail(w, http.StatusForbidden, "forbidden")
		return
	}

	if err := h.deviceMgr.ReleaseVirtualIP(r.Context(), deviceID); err != nil {
		h.logger.Error("release virtual IP failed", zap.Error(err))
		utils.RespFail(w, http.StatusInternalServerError, "failed to release virtual IP")
		return
	}

	h.logger.Info("virtual IP released via API",
		zap.Int64("deviceID", deviceID),
	)

	utils.RespOK(w, map[string]bool{"released": true})
}

// pushVirtualIPAssigned sends a virtual_ip_assigned message to the device if it's online.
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

func (h *MeshHandler) authenticate(r *http.Request) (int64, error) {
	token := utils.ExtractToken(r)
	if token == "" {
		return 0, http.ErrAbortHandler
	}
	return h.auth.ValidateToken(token)
}
