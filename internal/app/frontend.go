package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"time"

	astroruntime "github.com/dxkite/astro-runtime"
	"github.com/gin-gonic/gin"

	v1friend "clomery/api/friend/v1"
	v1llms "clomery/api/llms"
	v1post "clomery/api/post/v1"
	v1sitecfg "clomery/api/sitecfg/v1"
	"clomery/config"
	"clomery/internal/middleware"
	friendfrontend "clomery/internal/modules/friend/frontend"
	postfrontend "clomery/internal/modules/post/frontend"
	sitecfgbackend "clomery/internal/modules/sitecfg/backend"
	"clomery/pkg/logx"
)

// FrontendApp 对外门面：公开 API + Astro SSR。
type FrontendApp struct {
	cfg           *config.Config
	postModule    *postfrontend.Module
	friendModule  *friendfrontend.Module
	sitecfgModule *sitecfgbackend.Module

	modules []any
	server  *http.Server
	rt      *astroruntime.Runtime
}

// NewFrontendApp Wire 构造函数。仅存储依赖，不做副作用。
func NewFrontendApp(
	cfg *config.Config,
	postModule *postfrontend.Module,
	friendModule *friendfrontend.Module,
	sitecfgModule *sitecfgbackend.Module,
) *FrontendApp {
	return &FrontendApp{
		cfg:           cfg,
		postModule:    postModule,
		friendModule:  friendModule,
		sitecfgModule: sitecfgModule,
	}
}

// Bootstrap 构建 Gin 引擎、路由与 http.Server，并触发模块 Bootstrap。
func (a *FrontendApp) Bootstrap(ctx context.Context) error {
	a.modules = []any{a.postModule}
	if err := bootstrapModules(ctx, a.modules); err != nil {
		return err
	}

	router := newGinEngine(a.cfg)
	router.Use(middleware.Recovery())
	router.Use(middleware.Logger())
	router.Use(middleware.CORS())
	router.Use(middleware.Locale())

	v1Group := router.Group("/api/v1")
	v1post.RegisterAPIRoutes(v1Group, a.postModule.APIService)
	v1friend.RegisterAPIRoutes(v1Group, a.friendModule.APIService)
	v1sitecfg.RegisterAPIRoutes(v1Group, a.sitecfgModule.AdminAPIService)

	// AI 大模型内容访问路由
	v1llms.NewHandler(a.postModule.APIService, a.sitecfgModule.AdminAPIService).RegisterRoutes(router)

	// 加载 SSR pack
	packPath := filepath.Join(a.cfg.View.TemplateDir, a.cfg.View.Name+".pack")
	poolOpts := []astroruntime.PoolOption{
		astroruntime.WithEnv(map[string]string{
			"API_BASE_URL": fmt.Sprintf("http://127.0.0.1:%d", a.cfg.Server.Frontend.Port),
		}),
	}
	if secs := a.cfg.View.RequestTimeout; secs != 0 {
		poolOpts = append(poolOpts, astroruntime.WithRequestTimeout(time.Duration(secs)*time.Second))
	} else {
		poolOpts = append(poolOpts, astroruntime.WithRequestTimeout(15*time.Second)) // 默认 15s
	}

	rt, err := astroruntime.NewRuntime(
		astroruntime.WithPackFile(packPath),
		astroruntime.WithCacheDir(a.cfg.View.CacheDir),
		astroruntime.WithPoolOptions(poolOpts...),
	)
	if err != nil {
		return fmt.Errorf("load SSR runtime: %w", err)
	}
	a.rt = rt

	// runtime stats 调试端点
	router.GET("/api/v1/runtime/stats", func(c *gin.Context) {
		s := rt.Stats()
		c.JSON(http.StatusOK, gin.H{
			"code": "success",
			"data": gin.H{
				"pool_size": s.Size,
				"idle":      s.Idle,
				"busy":      s.Busy,
			},
		})
	})

	mux := http.NewServeMux()
	mux.Handle("/api/", router)
	mux.Handle("/llms.txt", router)   // 防止被 Astro SSR 拦截
	mux.Handle("/_/", router)         // 防止被 Astro SSR 拦截
	mux.Handle("/rss.xml", router)    // 防止被 Astro SSR 拦截
	mux.Handle("/sitemap.xml", router) // 防止被 Astro SSR 拦截
	mux.Handle("/robots.txt", router) // 防止被 Astro SSR 拦截
	mux.Handle("/", rt)

	addr := fmt.Sprintf("%s:%d", a.cfg.Server.Frontend.Host, a.cfg.Server.Frontend.Port)
	a.server = &http.Server{Addr: addr, Handler: mux}
	return nil
}

// Run 启动 HTTP 监听；在 ctx 取消时触发优雅关闭。
func (a *FrontendApp) Run(ctx context.Context) error {
	if a.server == nil {
		return errors.New("FrontendApp: 未 Bootstrap 就调用 Run")
	}

	logx.G(ctx).WithField("addr", a.server.Addr).Info("Frontend 服务器启动")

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
func (a *FrontendApp) Shutdown(ctx context.Context) error {
	if a.server != nil {
		_ = a.server.Shutdown(ctx)
	}
	return shutdownModules(ctx, a.modules)
}
