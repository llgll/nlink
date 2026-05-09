package controller

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/nlink/nlink-server/internal/domain"
	"github.com/nlink/nlink-server/internal/service/portforward"
	"github.com/nlink/nlink-server/internal/service/user"
	"github.com/nlink/nlink-server/pkg/utils"
	"go.uber.org/zap"
)

// PortForwardHandler provides HTTP endpoints for port forward rule management.
type PortForwardHandler struct {
	manager portforward.Manager
	auth    user.AuthService
	logger  *zap.Logger
}

// NewPortForwardHandler creates a new PortForwardHandler.
func NewPortForwardHandler(mgr portforward.Manager, auth user.AuthService, logger *zap.Logger) *PortForwardHandler {
	return &PortForwardHandler{
		manager: mgr,
		auth:    auth,
		logger:  logger.Named("pf-handler"),
	}
}

// RegisterRoutes registers HTTP routes on the given mux.
func (h *PortForwardHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/rules", h.handleRules)
	mux.HandleFunc("/api/rules/", h.handleRuleByID)
}

// handleRules handles GET (list) and POST (create).
func (h *PortForwardHandler) handleRules(w http.ResponseWriter, r *http.Request) {
	userID, err := h.authenticate(r)
	if err != nil {
		utils.RespFail(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	switch r.Method {
	case http.MethodGet:
		h.listRules(w, r, userID)
	case http.MethodPost:
		h.createRule(w, r, userID)
	default:
		utils.RespFail(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// handleRuleByID handles GET, PUT, DELETE for a specific rule.
func (h *PortForwardHandler) handleRuleByID(w http.ResponseWriter, r *http.Request) {
	userID, err := h.authenticate(r)
	if err != nil {
		utils.RespFail(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	// Extract rule ID from URL path.
	idStr := r.URL.Path[len("/api/rules/"):]
	if idStr == "" {
		utils.RespFail(w, http.StatusBadRequest, "missing rule ID")
		return
	}
	ruleID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		utils.RespFail(w, http.StatusBadRequest, "invalid rule ID")
		return
	}

	switch r.Method {
	case http.MethodGet:
		h.getRule(w, r, userID, ruleID)
	case http.MethodPut:
		h.updateRule(w, r, userID, ruleID)
	case http.MethodDelete:
		h.deleteRule(w, r, userID, ruleID)
	default:
		utils.RespFail(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// listRules godoc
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
func (h *PortForwardHandler) listRules(w http.ResponseWriter, r *http.Request, userID int64) {
	rules, err := h.manager.GetUserRules(r.Context(), userID)
	if err != nil {
		utils.RespFail(w, http.StatusInternalServerError, "internal error")
		return
	}
	utils.RespOK(w, rules)
}

// createRule godoc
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
func (h *PortForwardHandler) createRule(w http.ResponseWriter, r *http.Request, userID int64) {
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

// getRule godoc
// @Summary      获取单条规则详情
// @Description  根据规则ID获取端口转发规则详情
// @Tags         port-forward
// @Accept       json
// @Produce      json
// @Param        Authorization  header    string  true  "Bearer token"
// @Param        id             path      int     true  "规则 ID"
// @Success      200  {object}  utils.R
// @Failure      401  {string}  string  "unauthorized"
// @Failure      403  {string}  string  "forbidden"
// @Failure      404  {string}  string  "rule not found"
// @Router       /api/rules/{id} [get]
// @Security     BearerAuth
func (h *PortForwardHandler) getRule(w http.ResponseWriter, r *http.Request, userID, ruleID int64) {
	rule, err := h.manager.GetRule(r.Context(), ruleID)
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

// updateRule godoc
// @Summary      更新端口转发规则
// @Description  根据规则ID更新端口转发规则
// @Tags         port-forward
// @Accept       json
// @Produce      json
// @Param        Authorization  header    string                  true  "Bearer token"
// @Param        id             path      int                     true  "规则 ID"
// @Param        rule           body      domain.PortForwardRule   true  "更新后的规则信息"
// @Success      200  {object}  utils.R
// @Failure      400  {string}  string  "invalid request body"
// @Failure      401  {string}  string  "unauthorized"
// @Failure      403  {string}  string  "forbidden"
// @Failure      404  {string}  string  "rule not found"
// @Failure      500  {string}  string  "update failed"
// @Router       /api/rules/{id} [put]
// @Security     BearerAuth
func (h *PortForwardHandler) updateRule(w http.ResponseWriter, r *http.Request, userID, ruleID int64) {
	existing, err := h.manager.GetRule(r.Context(), ruleID)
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
	rule.ID = ruleID
	rule.UserID = userID

	if err := h.manager.UpdateRule(r.Context(), &rule); err != nil {
		utils.RespFail(w, http.StatusInternalServerError, "update failed")
		return
	}

	utils.RespOK(w, rule)
}

// deleteRule godoc
// @Summary      删除端口转发规则
// @Description  根据规则ID删除一条端口转发规则
// @Tags         port-forward
// @Accept       json
// @Produce      json
// @Param        Authorization  header    string  true  "Bearer token"
// @Param        id             path      int     true  "规则 ID"
// @Success      200  {object}  utils.R
// @Failure      401  {string}  string  "unauthorized"
// @Failure      403  {string}  string  "forbidden"
// @Failure      404  {string}  string  "rule not found"
// @Failure      500  {string}  string  "delete failed"
// @Router       /api/rules/{id} [delete]
// @Security     BearerAuth
func (h *PortForwardHandler) deleteRule(w http.ResponseWriter, r *http.Request, userID, ruleID int64) {
	existing, err := h.manager.GetRule(r.Context(), ruleID)
	if err != nil {
		utils.RespFail(w, http.StatusNotFound, "rule not found")
		return
	}
	if existing.UserID != userID {
		utils.RespFail(w, http.StatusForbidden, "forbidden")
		return
	}

	if err := h.manager.DeleteRule(r.Context(), ruleID); err != nil {
		utils.RespFail(w, http.StatusInternalServerError, "delete failed")
		return
	}

	utils.RespOK(w, map[string]bool{"deleted": true})
}

func (h *PortForwardHandler) authenticate(r *http.Request) (int64, error) {
	token := utils.ExtractToken(r)
	if token == "" {
		return 0, http.ErrAbortHandler
	}
	return h.auth.ValidateToken(token)
}
