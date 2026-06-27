package app

import "context"

// Runner 任何可运行组件（HTTP 应用、守护脚本、一次性脚本）。
type Runner interface {
	Run(ctx context.Context) error
}

// App 具完整生命周期的应用。当前由 FrontendApp / BackendApp 实现。
// 约定：
//   - Bootstrap 内完成路由构建、http.Server 构造，并调用所属模块的 Bootstrap。
//   - Run 启动 HTTP 监听；在 ctx 取消时自行触发 http.Server.Shutdown 并返回。
//   - Shutdown 做资源释放（含模块 Shutdown），幂等。
type App interface {
	Runner
	Bootstrap(ctx context.Context) error
	Shutdown(ctx context.Context) error
}

// ModuleBootstrapper 模块可选实现的启动钩子。
type ModuleBootstrapper interface {
	Bootstrap(ctx context.Context) error
}

// ModuleShutdowner 模块可选实现的关闭钩子。
type ModuleShutdowner interface {
	Shutdown(ctx context.Context) error
}

// bootstrapModules 对一组模块按顺序调用 Bootstrap（仅针对实现了 ModuleBootstrapper 的）。
func bootstrapModules(ctx context.Context, modules []any) error {
	for _, m := range modules {
		if b, ok := m.(ModuleBootstrapper); ok {
			if err := b.Bootstrap(ctx); err != nil {
				return err
			}
		}
	}
	return nil
}

// shutdownModules 对一组模块逆序调用 Shutdown（仅针对实现了 ModuleShutdowner 的），返回首个非空错误。
func shutdownModules(ctx context.Context, modules []any) error {
	var firstErr error
	for i := len(modules) - 1; i >= 0; i-- {
		s, ok := modules[i].(ModuleShutdowner)
		if !ok {
			continue
		}
		if err := s.Shutdown(ctx); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}
