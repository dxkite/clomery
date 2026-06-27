package app

import (
	"context"
	"errors"
	"sync"
	"time"

	"clomery/config"
	"clomery/pkg/bus"
	"clomery/pkg/logx"
)

// InitializeGlobalLogger 初始化全局日志
func InitializeGlobalLogger(cfg *config.Config) error {
	logxCfg := &logx.Config{
		Level:      cfg.Log.Level,
		Format:     cfg.Log.Format,
		EnableFile: cfg.Log.EnableFile,
		OutputDir:  cfg.Log.OutputDir,
	}
	return logx.InitGlobalLogger(logxCfg)
}

// shutdownTimeout App 优雅关闭的最长等待时间。
const shutdownTimeout = 10 * time.Second

// Server 顶层组合 Runner：串联多个 App 的 Bootstrap / Run / Shutdown。
// Server 不感知模块——模块生命周期由各 App 在自身 Bootstrap / Shutdown 中负责。
type Server struct {
	evtDriver bus.EventDriver
	apps      []App
}

// NewServer 创建双端服务器。Wire 注入 FrontendApp / BackendApp。
func NewServer(evtDriver bus.EventDriver, frontend *FrontendApp, backend *BackendApp) *Server {
	return &Server{apps: []App{frontend, backend}, evtDriver: evtDriver}
}

// Run 执行完整启动流程：Bootstrap → 并发 Run → 关停。
// ctx 取消（通常来自 OS 信号）或任一 App 出错都会触发退出。
func (s *Server) Run(ctx context.Context) error {
	// 启动事件驱动器
	go func() {
		logx.G(ctx).Info("EventDriver 启动")
		if err := s.evtDriver.Run(ctx); err != nil {
			logx.G(ctx).WithError(err).Warn("EventDriver 运行出错")
			return
		}
		defer s.evtDriver.Shutdown(ctx)
		logx.G(ctx).Info("EventDriver 停止")
	}()

	for _, a := range s.apps {
		if err := a.Bootstrap(ctx); err != nil {
			return err
		}
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	errCh := make(chan error, len(s.apps))
	var wg sync.WaitGroup
	for _, a := range s.apps {
		wg.Add(1)
		go func(a App) {
			defer wg.Done()
			errCh <- a.Run(runCtx)
		}(a)
	}

	var firstErr error
	select {
	case firstErr = <-errCh:
		cancel()
	case <-ctx.Done():
	}

	shutdownCtx, stop := context.WithTimeout(context.Background(), shutdownTimeout)
	defer stop()
	for i := len(s.apps) - 1; i >= 0; i-- {
		if err := s.apps[i].Shutdown(shutdownCtx); err != nil && !errors.Is(err, context.Canceled) {
			logx.G(ctx).WithError(err).Warn("App Shutdown 出错")
		}
	}

	wg.Wait()
	return firstErr
}
