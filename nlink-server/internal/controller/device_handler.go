package controller

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/nlink/nlink-server/internal/domain"
	"github.com/nlink/nlink-server/internal/service/device"
	"github.com/nlink/nlink-server/middleware"
	"github.com/nlink/nlink-server/pkg/utils"
	"go.uber.org/zap"
)

// DeviceHandler 提供设备管理的 HTTP 接口。
type DeviceHandler struct {
	deviceMgr device.Manager
	logger    *zap.Logger
}

// NewDeviceHandler 创建一个新的 DeviceHandler。
func NewDeviceHandler(deviceMgr device.Manager, logger *zap.Logger) *DeviceHandler {
	return &DeviceHandler{
		deviceMgr: deviceMgr,
		logger:    logger.Named("device-handler"),
	}
}

// --- 请求/响应结构体 ---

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
	DeviceCode    string `json:"device_code"`
	DeviceKey     string `json:"device_key,omitempty"`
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
		DeviceCode: d.DeviceCode,
		DeviceKey:  d.DeviceKey,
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

// --- 处理函数 ---

// ListDevices 返回当前用户的所有设备。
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
func (h *DeviceHandler) ListDevices(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		utils.RespFail(w, http.StatusUnauthorized, "unauthorized")
		return
	}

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

// RegisterDevice 为当前用户注册一个新设备。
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
func (h *DeviceHandler) RegisterDevice(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		utils.RespFail(w, http.StatusUnauthorized, "unauthorized")
		return
	}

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

// GetDevice 根据设备 Code 返回设备详情。
// @Summary      获取设备详情
// @Description  根据设备Code获取设备详细信息
// @Tags         device
// @Accept       json
// @Produce      json
// @Param        Authorization  header    string  true  "Bearer token"
// @Param        code           path      string  true  "设备 Code"
// @Success      200            {object}  utils.R
// @Failure      401            {string}  string  "unauthorized"
// @Failure      403            {string}  string  "forbidden"
// @Failure      404            {string}  string  "device not found"
// @Router       /api/devices/{code} [get]
// @Security     BearerAuth
func (h *DeviceHandler) GetDevice(w http.ResponseWriter, r *http.Request) {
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

	utils.RespOK(w, map[string]interface{}{
		"device": deviceToResponse(dev),
	})
}

// UpdateDevice 根据设备 Code 更新设备信息。
// @Summary      更新设备信息
// @Description  根据设备Code更新设备信息
// @Tags         device
// @Accept       json
// @Produce      json
// @Param        Authorization  header    string               true  "Bearer token"
// @Param        code           path      string               true  "设备 Code"
// @Param        body           body      DeviceUpdateRequest  true  "更新信息"
// @Success      200            {object}  utils.R
// @Failure      400            {string}  string  "invalid request"
// @Failure      401            {string}  string  "unauthorized"
// @Failure      403            {string}  string  "forbidden"
// @Failure      404            {string}  string  "device not found"
// @Router       /api/devices/{code} [put]
// @Security     BearerAuth
func (h *DeviceHandler) UpdateDevice(w http.ResponseWriter, r *http.Request) {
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

// DeleteDevice 根据设备 Code 删除设备。
// @Summary      删除设备
// @Description  根据设备Code删除一个设备
// @Tags         device
// @Accept       json
// @Produce      json
// @Param        Authorization  header    string  true  "Bearer token"
// @Param        code           path      string  true  "设备 Code"
// @Success      200            {object}  utils.R
// @Failure      401            {string}  string  "unauthorized"
// @Failure      403            {string}  string  "forbidden"
// @Failure      404            {string}  string  "device not found"
// @Failure      500            {string}  string  "delete failed"
// @Router       /api/devices/{code} [delete]
// @Security     BearerAuth
func (h *DeviceHandler) DeleteDevice(w http.ResponseWriter, r *http.Request) {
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

	if err := h.deviceMgr.DeleteDevice(r.Context(), dev.ID); err != nil {
		h.logger.Error("delete device failed", zap.Error(err))
		utils.RespFail(w, http.StatusInternalServerError, "delete failed")
		return
	}

	h.logger.Info("device deleted", zap.Int64("userID", userID), zap.String("deviceCode", deviceCode))
	utils.RespOK(w, map[string]bool{"deleted": true})
}
