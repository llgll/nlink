package controller

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/nlink/nlink-server/internal/service/user"
	"github.com/nlink/nlink-server/pkg/utils"
	"go.uber.org/zap"
)

// UserHandler provides HTTP endpoints for user management.
type UserHandler struct {
	auth    user.AuthService
	userMgr user.Manager
	logger  *zap.Logger
}

// NewUserHandler creates a new UserHandler.
func NewUserHandler(auth user.AuthService, userMgr user.Manager, logger *zap.Logger) *UserHandler {
	return &UserHandler{
		auth:    auth,
		userMgr: userMgr,
		logger:  logger.Named("user-handler"),
	}
}

// RegisterRoutes registers user-related HTTP routes on the given mux.
func (h *UserHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/user/register", h.handleRegister)
	mux.HandleFunc("/api/user/login", h.handleLogin)
	mux.HandleFunc("/api/user/logout", h.handleLogout)
	mux.HandleFunc("/api/user/profile", h.handleProfile)
	mux.HandleFunc("/api/user/refresh", h.handleRefreshToken)
}

// --- Request/Response structs ---

type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Nickname string `json:"nickname"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type UserProfileResponse struct {
	ID       int64  `json:"id"`
	Email    string `json:"email"`
	Nickname string `json:"nickname"`
	Status   int    `json:"status"`
}

type RefreshRequest struct {
	Token string `json:"token"`
}

// --- Handlers ---

// handleRegister godoc
// @Summary      用户注册
// @Description  创建一个新的用户账户
// @Tags         user
// @Accept       json
// @Produce      json
// @Param        body  body      RegisterRequest  true  "注册信息"
// @Success      201   {object}  utils.R
// @Failure      400   {string}  string  "invalid request body"
// @Failure      409   {string}  string  "email already registered"
// @Failure      500   {string}  string  "internal error"
// @Router       /api/user/register [post]
func (h *UserHandler) handleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		utils.RespFail(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespFail(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Email == "" || req.Password == "" {
		utils.RespFail(w, http.StatusBadRequest, "email and password are required")
		return
	}

	u, err := h.auth.Register(req.Email, req.Password, req.Nickname)
	if err != nil {
		if strings.Contains(err.Error(), "already registered") {
			utils.RespFail(w, http.StatusConflict, err.Error())
			return
		}
		h.logger.Error("register failed", zap.Error(err))
		utils.RespFail(w, http.StatusInternalServerError, "registration failed")
		return
	}

	// Auto-login after registration: generate token.
	token, err := h.auth.Login(req.Email, req.Password)
	if err != nil {
		h.logger.Error("auto-login after register failed", zap.Error(err))
		utils.RespOKStatus(w, http.StatusCreated, map[string]interface{}{"token": ""})
		return
	}

	h.logger.Info("user registered", zap.Int64("userID", u.ID), zap.String("email", req.Email))
	utils.RespOKStatus(w, http.StatusCreated, map[string]interface{}{"token": token})
}

// handleLogin godoc
// @Summary      用户登录
// @Description  验证用户身份并返回访问令牌
// @Tags         user
// @Accept       json
// @Produce      json
// @Param        body  body      LoginRequest  true  "登录信息"
// @Success      200   {object}  utils.R
// @Failure      400   {string}  string  "invalid request body"
// @Failure      401   {string}  string  "invalid credentials"
// @Failure      500   {string}  string  "internal error"
// @Router       /api/user/login [post]
func (h *UserHandler) handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		utils.RespFail(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespFail(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Email == "" || req.Password == "" {
		utils.RespFail(w, http.StatusBadRequest, "email and password are required")
		return
	}

	token, err := h.auth.Login(req.Email, req.Password)
	if err != nil {
		h.logger.Warn("login failed", zap.String("email", req.Email), zap.Error(err))
		utils.RespFail(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	h.logger.Info("user logged in", zap.String("email", req.Email))
	utils.RespOK(w, map[string]interface{}{"token": token})
}

// handleLogout godoc
// @Summary      用户登出
// @Description  使当前访问令牌失效
// @Tags         user
// @Accept       json
// @Produce      json
// @Param        Authorization  header    string  true  "Bearer token"
// @Success      200            {object}  utils.R
// @Failure      401            {string}  string  "unauthorized"
// @Router       /api/user/logout [post]
// @Security     BearerAuth
func (h *UserHandler) handleLogout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		utils.RespFail(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	token := utils.ExtractToken(r)
	if token == "" {
		utils.RespFail(w, http.StatusUnauthorized, "missing token")
		return
	}

	if err := h.auth.Logout(token); err != nil {
		h.logger.Warn("logout error", zap.Error(err))
	}

	utils.RespOK(w, nil)
}

// handleProfile godoc
// @Summary      获取用户信息
// @Description  获取当前登录用户的详细信息
// @Tags         user
// @Accept       json
// @Produce      json
// @Param        Authorization  header    string  true  "Bearer token"
// @Success      200            {object}  utils.R
// @Failure      401            {string}  string  "unauthorized"
// @Failure      404            {string}  string  "user not found"
// @Router       /api/user/profile [get]
// @Security     BearerAuth
func (h *UserHandler) handleProfile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		utils.RespFail(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	token := utils.ExtractToken(r)
	if token == "" {
		utils.RespFail(w, http.StatusUnauthorized, "missing token")
		return
	}

	userID, err := h.auth.ValidateToken(token)
	if err != nil {
		utils.RespFail(w, http.StatusUnauthorized, "invalid token")
		return
	}

	u, err := h.userMgr.GetUserByID(r.Context(), userID)
	if err != nil {
		utils.RespFail(w, http.StatusNotFound, "user not found")
		return
	}

	utils.RespOK(w, UserProfileResponse{
		ID:       u.ID,
		Email:    u.Email,
		Nickname: u.Nickname,
		Status:   int(u.Status),
	})
}

// handleRefreshToken godoc
// @Summary      刷新访问令牌
// @Description  使用当前令牌获取一个新的访问令牌
// @Tags         user
// @Accept       json
// @Produce      json
// @Param        Authorization  header    string  true  "Bearer token"
// @Success      200            {object}  utils.R
// @Failure      401            {string}  string  "unauthorized"
// @Router       /api/user/refresh [post]
// @Security     BearerAuth
func (h *UserHandler) handleRefreshToken(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		utils.RespFail(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	token := utils.ExtractToken(r)
	if token == "" {
		utils.RespFail(w, http.StatusUnauthorized, "missing token")
		return
	}

	newToken, err := h.auth.RefreshToken(token)
	if err != nil {
		utils.RespFail(w, http.StatusUnauthorized, "invalid or expired token")
		return
	}

	utils.RespOK(w, map[string]interface{}{"token": newToken})
}
