package router

import (
	"net/http"

	"github.com/nlink/nlink-server/internal/controller"
	"github.com/nlink/nlink-server/internal/service/user"
	"github.com/nlink/nlink-server/middleware"
	httpSwagger "github.com/swaggo/http-swagger"
	"go.uber.org/zap"
)

// NewRouter 创建一个新的 HTTP 路由器，注册所有路由。
//
// 公开路由（注册、登录）无需认证即可访问。
// 其他所有路由均通过认证中间件包装，由中间件统一验证 Bearer token，
// 并将已认证的用户 ID 注入到请求上下文中。
//
// 每个路由与一个处理函数一一对应（方法 + 路径 → 处理函数）。
func NewRouter(
	userCtrl *controller.UserHandler,
	deviceCtrl *controller.DeviceHandler,
	pfCtrl *controller.PortForwardHandler,
	meshCtrl *controller.MeshHandler,
	authSvc user.AuthService,
	logger *zap.Logger,
) http.Handler {

	// ---- 公开路由（无需认证） ----
	publicMux := http.NewServeMux()
	publicMux.HandleFunc("POST /api/user/register", userCtrl.Register)
	publicMux.HandleFunc("POST /api/user/login", userCtrl.Login)

	// Swagger 接口文档（公开访问，无需认证）
	publicMux.HandleFunc("GET /swagger/", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
	))

	// ---- 受保护路由（需要认证） ----
	protectedMux := http.NewServeMux()

	// 用户管理
	protectedMux.HandleFunc("POST /api/user/logout", userCtrl.Logout)
	protectedMux.HandleFunc("GET /api/user/profile", userCtrl.GetProfile)
	protectedMux.HandleFunc("POST /api/user/refresh", userCtrl.RefreshToken)

	// 设备管理
	protectedMux.HandleFunc("GET /api/devices", deviceCtrl.ListDevices)
	protectedMux.HandleFunc("POST /api/devices", deviceCtrl.RegisterDevice)
	protectedMux.HandleFunc("GET /api/devices/{code}", deviceCtrl.GetDevice)
	protectedMux.HandleFunc("PUT /api/devices/{code}", deviceCtrl.UpdateDevice)
	protectedMux.HandleFunc("DELETE /api/devices/{code}", deviceCtrl.DeleteDevice)

	// 端口转发规则
	protectedMux.HandleFunc("GET /api/rules", pfCtrl.ListRules)
	protectedMux.HandleFunc("POST /api/rules", pfCtrl.CreateRule)
	protectedMux.HandleFunc("GET /api/rules/{code}", pfCtrl.GetRule)
	protectedMux.HandleFunc("PUT /api/rules/{code}", pfCtrl.UpdateRule)
	protectedMux.HandleFunc("DELETE /api/rules/{code}", pfCtrl.DeleteRule)

	// 组网管理
	protectedMux.HandleFunc("GET /api/mesh/devices", meshCtrl.ListMeshDevices)
	protectedMux.HandleFunc("POST /api/mesh/devices", meshCtrl.AssignVirtualIP)
	protectedMux.HandleFunc("PATCH /api/mesh/devices/{code}", meshCtrl.UpdateVirtualIP)
	protectedMux.HandleFunc("DELETE /api/mesh/devices/{code}", meshCtrl.ReleaseVirtualIP)

	logger.Info("HTTP 路由注册完成")

	// ---- 组合：公开路由直接放行，受保护路由走认证中间件 ----
	mainMux := http.NewServeMux()
	mainMux.Handle("/api/user/register", publicMux)
	mainMux.Handle("/api/user/login", publicMux)
	mainMux.Handle("/swagger/", publicMux)
	mainMux.Handle("/", middleware.AuthMiddleware(authSvc)(protectedMux))

	return mainMux
}
