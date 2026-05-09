package router

import (
	"net/http"

	"github.com/nlink/nlink-server/internal/controller"
	httpSwagger "github.com/swaggo/http-swagger"
	"go.uber.org/zap"
)

// NewRouter creates a new HTTP router with all routes registered.
// NewRouter 创建一个新的 HTTP 路由器，注册所有路由。
func NewRouter(
	userCtrl *controller.UserHandler,
	deviceCtrl *controller.DeviceHandler,
	pfCtrl *controller.PortForwardHandler,
	meshCtrl *controller.MeshHandler,
	logger *zap.Logger,
) *http.ServeMux {
	mux := http.NewServeMux()

	// Register user management API routes.
	// 注册用户管理 API 路由。
	userCtrl.RegisterRoutes(mux)

	// Register device management API routes.
	// 注册设备管理 API 路由。
	deviceCtrl.RegisterRoutes(mux)

	// Register port forward API routes.
	// 注册端口转发 API 路由。
	pfCtrl.RegisterRoutes(mux)

	// Register mesh management API routes.
	// 注册组网管理 API 路由。
	meshCtrl.RegisterRoutes(mux)

	// Register Swagger UI endpoint.
	// 注册 Swagger UI 端点。
	mux.HandleFunc("/swagger/", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
	))

	logger.Info("HTTP routes registered")

	return mux
}
