package controller

import (
	"encoding/json"
	"net/http"

	"github.com/nlink/nlink-server/internal/domain"
	"github.com/nlink/nlink-server/internal/service/portforward"
	"github.com/nlink/nlink-server/middleware"
	"github.com/nlink/nlink-server/pkg/utils"
	"go.uber.org/zap"
)

// PortForwardHandler 提供端口转发规则管理的 HTTP 接口。
type PortForwardHandler struct {
	manager portforward.Manager
	logger  *zap.Logger
}

// NewPortForwardHandler 创建一个新的 PortForwardHandler。
func NewPortForwardHandler(mgr portforward.Manager, logger *zap.Logger) *PortForwardHandler {
	return &PortForwardHandler{
		manager: mgr,
		logger:  logger.Named("pf-handler"),
	}
}

// --- 处理函数 ---

// ListRules 返回当前用户的所有端口转发规则。
// 如果提供了 device_code 查询参数，则返回该设备的规则。
// @Summary      获取端口转发规则列表
// @Description  获取当前用户的所有端口转发规则
// @Tags         port-forward
// @Accept       json
// @Produce      json
// @Param        Authorization  header    string  true  "Bearer token"
// @Success      200  {object}  utils.R
// @Failure      401  {string}  string  "unauthorized"
// @Failure      500  {string}  string  "internal error"
// @Router       /api/rules [get]
// @Security     BearerAuth
func (h *PortForwardHandler) ListRules(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		utils.RespFail(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	// 如果提供了 device_code 查询参数，则按设备 Code 查询规则。
	if deviceCode := r.URL.Query().Get("device_code"); deviceCode != "" {
		rules, err := h.manager.GetRulesByDeviceCode(r.Context(), deviceCode)
		if err != nil {
			utils.RespFail(w, http.StatusNotFound, "device not found")
			return
		}
		utils.RespOK(w, rules)
		return
	}

	// 默认按用户 ID 查询规则。
	rules, err := h.manager.GetUserRules(r.Context(), userID)
	if err != nil {
		utils.RespFail(w, http.StatusInternalServerError, "internal error")
		return
	}
	utils.RespOK(w, rules)
}

// CreateRule 为当前用户创建一条新的端口转发规则。
// @Summary      创建端口转发规则
// @Description  为当前用户创建一条新的端口转发规则
// @Tags         port-forward
// @Accept       json
// @Produce      json
// @Param        Authorization  header    string                  true  "Bearer token"
// @Param        rule           body      domain.PortForwardRule   true  "规则信息"
// @Success      201  {object}  utils.R
// @Failure      400  {string}  string  "invalid request body"
// @Failure      401  {string}  string  "unauthorized"
// @Failure      500  {string}  string  "create rule failed"
// @Router       /api/rules [post]
// @Security     BearerAuth
func (h *PortForwardHandler) CreateRule(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		utils.RespFail(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var rule domain.PortForwardRule
	if err := json.NewDecoder(r.Body).Decode(&rule); err != nil {
		utils.RespFail(w, http.StatusBadRequest, "invalid request body")
		return
	}
	rule.UserID = userID

	if err := h.manager.CreateRule(r.Context(), &rule); err != nil {
		utils.RespFail(w, http.StatusInternalServerError, "create rule failed")
		return
	}

	utils.RespOKStatus(w, http.StatusCreated, rule)
}

// GetRule 根据规则 Code 返回端口转发规则详情。
// @Summary      获取单条规则详情
// @Description  根据规则Code获取端口转发规则详情
// @Tags         port-forward
// @Accept       json
// @Produce      json
// @Param        Authorization  header    string  true  "Bearer token"
// @Param        code           path      string  true  "规则 Code"
// @Success      200  {object}  utils.R
// @Failure      401  {string}  string  "unauthorized"
// @Failure      403  {string}  string  "forbidden"
// @Failure      404  {string}  string  "rule not found"
// @Router       /api/rules/{code} [get]
// @Security     BearerAuth
func (h *PortForwardHandler) GetRule(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		utils.RespFail(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	ruleCode := r.PathValue("code")
	if ruleCode == "" {
		utils.RespFail(w, http.StatusBadRequest, "missing rule code")
		return
	}

	rule, err := h.manager.GetRuleByCode(r.Context(), ruleCode)
	if err != nil {
		utils.RespFail(w, http.StatusNotFound, "rule not found")
		return
	}
	if rule.UserID != userID {
		utils.RespFail(w, http.StatusForbidden, "forbidden")
		return
	}
	utils.RespOK(w, rule)
}

// UpdateRule 根据规则 Code 更新端口转发规则。
// @Summary      更新端口转发规则
// @Description  根据规则Code更新端口转发规则
// @Tags         port-forward
// @Accept       json
// @Produce      json
// @Param        Authorization  header    string                  true  "Bearer token"
// @Param        code           path      string                  true  "规则 Code"
// @Param        rule           body      domain.PortForwardRule   true  "更新后的规则信息"
// @Success      200  {object}  utils.R
// @Failure      400  {string}  string  "invalid request body"
// @Failure      401  {string}  string  "unauthorized"
// @Failure      403  {string}  string  "forbidden"
// @Failure      404  {string}  string  "rule not found"
// @Failure      500  {string}  string  "update failed"
// @Router       /api/rules/{code} [put]
// @Security     BearerAuth
func (h *PortForwardHandler) UpdateRule(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		utils.RespFail(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	ruleCode := r.PathValue("code")
	if ruleCode == "" {
		utils.RespFail(w, http.StatusBadRequest, "missing rule code")
		return
	}

	existing, err := h.manager.GetRuleByCode(r.Context(), ruleCode)
	if err != nil {
		utils.RespFail(w, http.StatusNotFound, "rule not found")
		return
	}
	if existing.UserID != userID {
		utils.RespFail(w, http.StatusForbidden, "forbidden")
		return
	}

	var rule domain.PortForwardRule
	if err := json.NewDecoder(r.Body).Decode(&rule); err != nil {
		utils.RespFail(w, http.StatusBadRequest, "invalid request body")
		return
	}
	rule.ID = existing.ID
	rule.RuleCode = ruleCode
	rule.UserID = userID

	if err := h.manager.UpdateRule(r.Context(), &rule); err != nil {
		utils.RespFail(w, http.StatusInternalServerError, "update failed")
		return
	}

	utils.RespOK(w, rule)
}

// DeleteRule 根据规则 Code 删除端口转发规则。
// @Summary      删除端口转发规则
// @Description  根据规则Code删除一条端口转发规则
// @Tags         port-forward
// @Accept       json
// @Produce      json
// @Param        Authorization  header    string  true  "Bearer token"
// @Param        code           path      string  true  "规则 Code"
// @Success      200  {object}  utils.R
// @Failure      401  {string}  string  "unauthorized"
// @Failure      403  {string}  string  "forbidden"
// @Failure      404  {string}  string  "rule not found"
// @Failure      500  {string}  string  "delete failed"
// @Router       /api/rules/{code} [delete]
// @Security     BearerAuth
func (h *PortForwardHandler) DeleteRule(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		utils.RespFail(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	ruleCode := r.PathValue("code")
	if ruleCode == "" {
		utils.RespFail(w, http.StatusBadRequest, "missing rule code")
		return
	}

	existing, err := h.manager.GetRuleByCode(r.Context(), ruleCode)
	if err != nil {
		utils.RespFail(w, http.StatusNotFound, "rule not found")
		return
	}
	if existing.UserID != userID {
		utils.RespFail(w, http.StatusForbidden, "forbidden")
		return
	}

	if err := h.manager.DeleteRule(r.Context(), existing.ID); err != nil {
		utils.RespFail(w, http.StatusInternalServerError, "delete failed")
		return
	}

	utils.RespOK(w, map[string]bool{"deleted": true})
}
