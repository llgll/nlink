package controller

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/nlink/nlink-server/internal/domain"
	"github.com/nlink/nlink-server/internal/service/device"
	"github.com/nlink/nlink-server/internal/service/user"
	"github.com/nlink/nlink-server/pkg/utils"
	"go.uber.org/zap"
)

// DeviceHandler provides HTTP endpoints for device management.
type DeviceHandler struct {
	deviceMgr device.Manager
	auth      user.AuthService
	logger    *zap.Logger
}

// NewDeviceHandler creates a new DeviceHandler.
func NewDeviceHandler(deviceMgr device.Manager, auth user.AuthService, logger *zap.Logger) *DeviceHandler {
	return &DeviceHandler{
		deviceMgr: deviceMgr,
		auth:      auth,
		logger:    logger.Named("device-handler"),
	}
}

// RegisterRoutes registers device-related HTTP routes on the given mux.
func (h *DeviceHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/devices", h.handleDevices)
	mux.HandleFunc("/api/devices/", h.handleDeviceByID)
}

// --- Request/Response structs ---

type DeviceRegisterRequest struct {
	DeviceName    string `json:"device_name"`
	DeviceKey     string `json:"device_key"`
	OSType        int    `json:"os_type"`
	IPv6          string `json:"ipv6"`
	ClientVersion string `json:"client_version"`
}

type DeviceUpdateRequest struct {
	DeviceName    string `json:"device_name,omitempty"`
	OSType        int    `json:"os_type,omitempty"`
	IPv6          string `json:"ipv6,omitempty"`
	ClientVersion string `json:"client_version,omitempty"`
}

type DeviceResponse struct {
	ID            int64  `json:"id"`
	DeviceID      string `json:"device_id"`
	DeviceName    string `json:"device_name"`
	VirtualIP     string `json:"virtual_ip,omitempty"`
	LanIP         string `json:"lan_ip,omitempty"`
	PublicIP      string `json:"public_ip,omitempty"`
	NatType       string `json:"nat_type,omitempty"`
	Status        string `json:"status"`
	LastSeen      string `json:"last_seen,omitempty"`
	OSType        int    `json:"os_type"`
	IPv6          string `json:"ipv6,omitempty"`
	ClientVersion string `json:"client_version,omitempty"`
	CreatedAt     string `json:"created_at"`
}

func deviceStatusToString(status domain.DeviceStatus) string {
	switch status {
	case domain.DeviceStatusOnline:
		return "online"
	case domain.DeviceStatusOffline:
		return "offline"
	default:
		return fmt.Sprintf("unknown(%d)", int(status))
	}
}

func deviceToResponse(d *domain.Device) DeviceResponse {
	resp := DeviceResponse{
		ID:         d.ID,
		DeviceID:   d.DeviceID,
		DeviceName: d.DeviceName,
		Status:     deviceStatusToString(d.Status),
		CreatedAt:  d.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}
	if d.VirtualIP.Valid {
		resp.VirtualIP = d.VirtualIP.String
	}
	if d.LanIP.Valid {
		resp.LanIP = d.LanIP.String
	}
	if d.PublicIP.Valid {
		resp.PublicIP = d.PublicIP.String
	}
	if d.NatType.Valid {
		resp.NatType = d.NatType.String
	}
	if d.LastHeartbeat.Valid {
		resp.LastSeen = d.LastHeartbeat.Time.Format("2006-01-02T15:04:05Z")
	}
	if d.OSType.Valid {
		resp.OSType = int(d.OSType.Int64)
	}
	if d.IPv6.Valid {
		resp.IPv6 = d.IPv6.String
	}
	if d.ClientVersion.Valid {
		resp.ClientVersion = d.ClientVersion.String
	}
	return resp
}

// --- Handlers ---

// handleDevices handles GET (list) and POST (register).
func (h *DeviceHandler) handleDevices(w http.ResponseWriter, r *http.Request) {
	userID, err := h.authenticate(r)
	if err != nil {
		utils.RespFail(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	switch r.Method {
	case http.MethodGet:
		h.listDevices(w, r, userID)
	case http.MethodPost:
		h.registerDevice(w, r, userID)
	default:
		utils.RespFail(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// handleDeviceByID handles GET, PUT, DELETE for a specific device.
func (h *DeviceHandler) handleDeviceByID(w http.ResponseWriter, r *http.Request) {
	userID, err := h.authenticate(r)
	if err != nil {
		utils.RespFail(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	// Extract device ID from URL path.
	idStr := strings.TrimPrefix(r.URL.Path, "/api/devices/")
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
	case http.MethodGet:
		h.getDevice(w, r, userID, deviceID)
	case http.MethodPut:
		h.updateDevice(w, r, userID, deviceID)
	case http.MethodDelete:
		h.deleteDevice(w, r, userID, deviceID)
	default:
		utils.RespFail(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// listDevices godoc
// @Summary      获取设备列表
// @Description  获取当前用户的所有设备
// @Tags         device
// @Accept       json
// @Produce      json
// @Param        Authorization  header    string  true  "Bearer token"
// @Success      200            {object}  utils.R
// @Failure      401            {string}  string  "unauthorized"
// @Failure      500            {string}  string  "internal error"
// @Router       /api/devices [get]
// @Security     BearerAuth
func (h *DeviceHandler) listDevices(w http.ResponseWriter, r *http.Request, userID int64) {
	devices, err := h.deviceMgr.GetUserDevices(r.Context(), userID)
	if err != nil {
		h.logger.Error("list devices failed", zap.Error(err))
		utils.RespFail(w, http.StatusInternalServerError, "internal error")
		return
	}

	result := make([]DeviceResponse, 0, len(devices))
	for _, d := range devices {
		result = append(result, deviceToResponse(d))
	}

	utils.RespOK(w, map[string]interface{}{
		"count":   len(result),
		"devices": result,
	})
}

// registerDevice godoc
// @Summary      注册设备
// @Description  为当前用户注册一个新设备
// @Tags         device
// @Accept       json
// @Produce      json
// @Param        Authorization  header    string                true  "Bearer token"
// @Param        body           body      DeviceRegisterRequest true  "设备注册信息"
// @Success      201            {object}  utils.R
// @Failure      400            {string}  string  "invalid request"
// @Failure      401            {string}  string  "unauthorized"
// @Failure      500            {string}  string  "internal error"
// @Router       /api/devices [post]
// @Security     BearerAuth
func (h *DeviceHandler) registerDevice(w http.ResponseWriter, r *http.Request, userID int64) {
	var req DeviceRegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespFail(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.DeviceName == "" || req.DeviceKey == "" {
		utils.RespFail(w, http.StatusBadRequest, "device_name and device_key are required")
		return
	}

	dev, err := h.deviceMgr.RegisterDevice(r.Context(), userID, req.DeviceName, req.DeviceKey)
	if err != nil {
		if strings.Contains(err.Error(), "limit exceeded") {
			utils.RespFail(w, http.StatusForbidden, err.Error())
			return
		}
		h.logger.Error("register device failed", zap.Error(err))
		utils.RespFail(w, http.StatusInternalServerError, "failed to register device")
		return
	}

	// Set optional fields if provided.
	if req.OSType != 0 {
		dev.OSType = sql.NullInt64{Int64: int64(req.OSType), Valid: true}
	}
	if req.IPv6 != "" {
		dev.IPv6 = sql.NullString{String: req.IPv6, Valid: true}
	}
	if req.ClientVersion != "" {
		dev.ClientVersion = sql.NullString{String: req.ClientVersion, Valid: true}
	}
	if req.OSType != 0 || req.IPv6 != "" || req.ClientVersion != "" {
		_ = h.deviceMgr.UpdateDevice(r.Context(), dev)
	}

	h.logger.Info("device registered",
		zap.Int64("userID", userID),
		zap.Int64("deviceID", dev.ID),
		zap.String("name", req.DeviceName),
	)
	utils.RespOKStatus(w, http.StatusCreated, map[string]interface{}{
		"device": deviceToResponse(dev),
	})
}

// getDevice godoc
// @Summary      获取设备详情
// @Description  根据设备ID获取设备详细信息
// @Tags         device
// @Accept       json
// @Produce      json
// @Param        Authorization  header    string  true  "Bearer token"
// @Param        id             path      int     true  "设备 ID"
// @Success      200            {object}  utils.R
// @Failure      401            {string}  string  "unauthorized"
// @Failure      403            {string}  string  "forbidden"
// @Failure      404            {string}  string  "device not found"
// @Router       /api/devices/{id} [get]
// @Security     BearerAuth
func (h *DeviceHandler) getDevice(w http.ResponseWriter, r *http.Request, userID, deviceID int64) {
	dev, err := h.deviceMgr.GetDevice(r.Context(), deviceID)
	if err != nil {
		utils.RespFail(w, http.StatusNotFound, "device not found")
		return
	}

	if dev.UserID != userID {
		utils.RespFail(w, http.StatusForbidden, "forbidden")
		return
	}

	utils.RespOK(w, map[string]interface{}{
		"device": deviceToResponse(dev),
	})
}

// updateDevice godoc
// @Summary      更新设备信息
// @Description  根据设备ID更新设备信息
// @Tags         device
// @Accept       json
// @Produce      json
// @Param        Authorization  header    string               true  "Bearer token"
// @Param        id             path      int                  true  "设备 ID"
// @Param        body           body      DeviceUpdateRequest  true  "更新信息"
// @Success      200            {object}  utils.R
// @Failure      400            {string}  string  "invalid request"
// @Failure      401            {string}  string  "unauthorized"
// @Failure      403            {string}  string  "forbidden"
// @Failure      404            {string}  string  "device not found"
// @Router       /api/devices/{id} [put]
// @Security     BearerAuth
func (h *DeviceHandler) updateDevice(w http.ResponseWriter, r *http.Request, userID, deviceID int64) {
	dev, err := h.deviceMgr.GetDevice(r.Context(), deviceID)
	if err != nil {
		utils.RespFail(w, http.StatusNotFound, "device not found")
		return
	}

	if dev.UserID != userID {
		utils.RespFail(w, http.StatusForbidden, "forbidden")
		return
	}

	var req DeviceUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespFail(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.DeviceName != "" {
		dev.DeviceName = req.DeviceName
	}
	if req.OSType != 0 {
		dev.OSType = sql.NullInt64{Int64: int64(req.OSType), Valid: true}
	}
	if req.IPv6 != "" {
		dev.IPv6 = sql.NullString{String: req.IPv6, Valid: true}
	}
	if req.ClientVersion != "" {
		dev.ClientVersion = sql.NullString{String: req.ClientVersion, Valid: true}
	}

	if err := h.deviceMgr.UpdateDevice(r.Context(), dev); err != nil {
		h.logger.Error("update device failed", zap.Error(err))
		utils.RespFail(w, http.StatusInternalServerError, "update failed")
		return
	}

	utils.RespOK(w, map[string]interface{}{
		"device": deviceToResponse(dev),
	})
}

// deleteDevice godoc
// @Summary      删除设备
// @Description  根据设备ID删除一个设备
// @Tags         device
// @Accept       json
// @Produce      json
// @Param        Authorization  header    string  true  "Bearer token"
// @Param        id             path      int     true  "设备 ID"
// @Success      200            {object}  utils.R
// @Failure      401            {string}  string  "unauthorized"
// @Failure      403            {string}  string  "forbidden"
// @Failure      404            {string}  string  "device not found"
// @Failure      500            {string}  string  "delete failed"
// @Router       /api/devices/{id} [delete]
// @Security     BearerAuth
func (h *DeviceHandler) deleteDevice(w http.ResponseWriter, r *http.Request, userID, deviceID int64) {
	dev, err := h.deviceMgr.GetDevice(r.Context(), deviceID)
	if err != nil {
		utils.RespFail(w, http.StatusNotFound, "device not found")
		return
	}

	if dev.UserID != userID {
		utils.RespFail(w, http.StatusForbidden, "forbidden")
		return
	}

	if err := h.deviceMgr.DeleteDevice(r.Context(), deviceID); err != nil {
		h.logger.Error("delete device failed", zap.Error(err))
		utils.RespFail(w, http.StatusInternalServerError, "delete failed")
		return
	}

	h.logger.Info("device deleted", zap.Int64("userID", userID), zap.Int64("deviceID", deviceID))
	utils.RespOK(w, map[string]bool{"deleted": true})
}

func (h *DeviceHandler) authenticate(r *http.Request) (int64, error) {
	token := utils.ExtractToken(r)
	if token == "" {
		return 0, http.ErrAbortHandler
	}
	return h.auth.ValidateToken(token)
}
