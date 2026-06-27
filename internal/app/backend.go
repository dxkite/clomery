package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	v1friend "clomery/api/friend/v1"
	v1post "clomery/api/post/v1"
	v1sitecfg "clomery/api/sitecfg/v1"
	v1upload "clomery/api/upload/v1"
	v1user "clomery/api/user/v1"
	"clomery/config"
	"clomery/internal/middleware"
	friendbackend "clomery/internal/modules/friend/backend"
	postbackend "clomery/internal/modules/post/backend"
	sitecfgbackend "clomery/internal/modules/sitecfg/backend"
	"clomery/internal/modules/upload"
	"clomery/internal/modules/user"
	"clomery/pkg/logx"
)

// BackendApp 管理端：Admin API（无前端 SPA）。
type BackendApp struct {
	cfg             *config.Config
	userModule      *user.Module
	uploadModule    *upload.Module
	postModule      *postbackend.Module
	friendModule    *friendbackend.Module
	sitecfgModule   *sitecfgbackend.Module
	middlewares     *middleware.Middlewares

	modules []any
	server  *http.Server
}

// NewBackendApp Wire 构造函数。
func NewBackendApp(
	cfg *config.Config,
	userModule *user.Module,
	uploadModule *upload.Module,
	postModule *postbackend.Module,
	friendModule *friendbackend.Module,
	sitecfgModule *sitecfgbackend.Module,
	middlewares *middleware.Middlewares,
) *BackendApp {
	return &BackendApp{
		cfg:           cfg,
		userModule:    userModule,
		uploadModule:  uploadModule,
		postModule:    postModule,
		friendModule:  friendModule,
		sitecfgModule: sitecfgModule,
		middlewares:   middlewares,
	}
}

// Bootstrap 构建管理端路由、中间件链与 http.Server，并触发模块 Bootstrap。
func (a *BackendApp) Bootstrap(ctx context.Context) error {
	a.modules = []any{a.userModule, a.uploadModule}
	if err := bootstrapModules(ctx, a.modules); err != nil {
		return err
	}

	router := newGinEngine(a.cfg)
	router.Use(a.middlewares.Recovery)
	router.Use(a.middlewares.Logger)
	router.Use(a.middlewares.CORS)
	router.Use(a.middlewares.Locale)
	router.Use(a.middlewares.Authorize)

	v1Group := router.Group("/api/v1")
	v1user.RegisterAuthRoutes(v1Group, a.userModule.AuthService)
	v1user.RegisterRoleRoutes(v1Group, a.userModule.RoleService)
	v1user.RegisterUserRoutes(v1Group, a.userModule.UserService)
	v1upload.RegisterUploadRoutes(v1Group, a.uploadModule.UploadService, a.uploadModule.ChunkUploadService)
	v1post.RegisterAdminAPIRoutes(v1Group, a.postModule.AdminAPIService)
	v1friend.RegisterAdminAPIRoutes(v1Group, a.friendModule.AdminAPIService)
	v1sitecfg.RegisterAdminAPIRoutes(v1Group, a.sitecfgModule.AdminAPIService)

	mux := http.NewServeMux()
	mux.Handle("/api/", router)

	addr := fmt.Sprintf("%s:%d", a.cfg.Server.Backend.Host, a.cfg.Server.Backend.Port)
	a.server = &http.Server{Addr: addr, Handler: mux}
	return nil
}

// Run 启动 HTTP 监听；在 ctx 取消时触发优雅关闭。
func (a *BackendApp) Run(ctx context.Context) error {
	if a.server == nil {
		return errors.New("BackendApp: 未 Bootstrap 就调用 Run")
	}

	logx.G(ctx).WithField("addr", a.server.Addr).Info("Backend 服务器启动")

	errCh := make(chan error, 1)
	go func() {
		if err := a.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
			return
		}
		errCh <- nil
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = a.server.Shutdown(shutdownCtx)
		return nil
	}
}

// Shutdown 幂等的资源释放：兜底关闭 http.Server，并调用模块 Shutdown。
func (a *BackendApp) Shutdown(ctx context.Context) error {
	if a.server != nil {
		_ = a.server.Shutdown(ctx)
	}
	return shutdownModules(ctx, a.modules)
}
