# 应用生命周期规范（Runner / App / Module 钩子）

本文档描述 `internal/app/` 下所有可运行实体的生命周期协议，以及模块在生命周期中可选参与的钩子。

## 总体目标

- 所有可运行实体（HTTP 应用、守护脚本、一次性脚本）**实现统一的 `Runner` 接口**，`cmd` 层以同一种方式调度。
- HTTP 应用再进一步实现 `App` 接口（`Bootstrap` / `Run` / `Shutdown`），**HTTP 监听在 `Run` 中实现**。
- **Bootstrap 职责下沉到 App**：每个 App 在自己的 `Bootstrap` 里调用它所持有模块的可选 `Bootstrap` 钩子；`Server` 不感知模块。
- 顶层 `Server` 是"组合 Runner"：顺序 Bootstrap 多个 App，并发 Run，监听 OS 信号（`SIGINT` / `SIGTERM`）触发优雅关闭。

## 接口定义（`internal/app/lifecycle.go`）

```go
// Runner 任何可运行组件：HTTP 应用、守护脚本、一次性脚本。
type Runner interface {
    Run(ctx context.Context) error
}

// App 具完整生命周期的应用（当前由 FrontendApp / BackendApp 实现）。
// 约定：
//   Bootstrap 内完成路由构建、http.Server 构造，并调用所属模块的 Bootstrap；
//   Run 启动 HTTP 监听；在 ctx 取消时自行触发 http.Server.Shutdown 并返回；
//   Shutdown 做资源释放（含模块 Shutdown），幂等。
type App interface {
    Runner
    Bootstrap(ctx context.Context) error
    Shutdown(ctx context.Context) error
}

// 模块钩子（可选实现）
type ModuleBootstrapper interface {
    Bootstrap(ctx context.Context) error
}

type ModuleShutdowner interface {
    Shutdown(ctx context.Context) error
}
```

辅助函数（同文件）：

- `bootstrapModules(ctx, modules []any) error`：按顺序调用实现了 `ModuleBootstrapper` 的模块 `Bootstrap`。
- `shutdownModules(ctx, modules []any) error`：**逆序**调用 `ModuleShutdowner.Shutdown`，收集首个错误返回。

## App 的实现约定

以 `FrontendApp` / `BackendApp` 为例（`internal/app/frontend.go` / `backend.go`）：

1. **构造函数**（`NewFrontendApp` / `NewBackendApp`）：仅由 Wire 注入依赖并存储到结构体字段，**禁止副作用**（不要构造 `http.Server`、不要订阅事件、不要启动 goroutine）。
2. **`Bootstrap(ctx)`**：
   - 收集本 App 依赖的模块到 `a.modules = []any{...}`。
   - 调用 `bootstrapModules(ctx, a.modules)` —— 让每个模块按需初始化（事件订阅、后台缓存预热等）。
   - 构建 Gin 引擎、注册中间件 + 路由，组装 `http.Handler`，创建 `a.server = &http.Server{Addr, Handler}`。
3. **`Run(ctx)`**：
   - 校验 `a.server != nil`；若未 Bootstrap 直接返回错误。
   - 在 goroutine 里 `ListenAndServe`，错误通过 channel 回传。
   - `select` 监听 `ctx.Done()`：触发一次 `http.Server.Shutdown(timeoutCtx)`（默认 10s），返回 `nil`。
   - 若 Listener 自己退出则返回其错误。`http.ErrServerClosed` 视为正常退出（返回 `nil`）。
4. **`Shutdown(ctx)`**：
   - 兜底再调用一次 `a.server.Shutdown(ctx)`（幂等）。
   - 调用 `shutdownModules(ctx, a.modules)` 让模块按逆序释放资源。

## 模块钩子的使用时机

模块默认**不需要**实现这两个接口；仅当模块需要"构造时不应触发、启动阶段才触发"的副作用时实现它们。

| 场景 | 放 `NewModule` | 放 `Bootstrap` |
|------|---------------|---------------|
| 存储服务实例、仓储引用 | ✅ | ❌ |
| 事件总线订阅（`bus.Subscribe`） | ❌ | ✅ |
| 事件切面注册（`AddFilter` / `AddHook`） | ❌ | ✅ |
| 启动后台定时器、cron 任务 | ❌ | ✅ |
| 预加载/预热缓存 | ❌ | ✅ |
| 关闭 goroutine、刷新缓冲 | N/A | `Shutdown` |
| 关闭外部连接池（模块自身持有的） | N/A | `Shutdown` |

**原因**：Wire 的构造函数语义是"创建对象"。副作用塞进构造函数会让依赖图难以测试、重复注入时多次订阅、Shutdown 路径与 Bootstrap 不对称。

**示例**（`internal/modules/article/frontend/provider.go`）：

```go
type Module struct {
    APIService v1.APIService
    bus        *v1.ArticleBus
}

func NewModule(bus *v1.ArticleBus, apiService v1.APIService) *Module {
    return &Module{APIService: apiService, bus: bus}
}

func (m *Module) Bootstrap(ctx context.Context) error {
    m.bus.GetArticleDetailResp.Subscribe(func(ctx context.Context, data *v1.GetArticleDetailResp) {
        logx.G(ctx).WithField("data", data).Info("GetArticleDetail")
    })
    m.bus.GetArticleDetailResp.AddFilter(func(ctx context.Context, data *v1.GetArticleDetailResp) *v1.GetArticleDetailResp {
        data.Extensions["test"] = 1
        return data
    })
    return nil
}
```

## Server 的职责（`internal/app/server.go`）

`Server` 是"组合 Runner"，**不感知模块**。只按顺序：

1. 依次调 `app.Bootstrap(ctx)`；任一失败即返回。
2. 并发 `app.Run(runCtx)`，收集退出错误；`ctx` 被取消或任一 App 出错 → 取消 `runCtx` 触发所有 App 退出。
3. 用独立的超时 ctx 逆序调 `app.Shutdown(shutdownCtx)`（`shutdownTimeout = 10s`）。
4. `wg.Wait()` 等所有 Run goroutine 结束，返回首个非空错误。

`Server` 本身也实现了 `Runner`。

## `cmd` 层统一调用规范

所有入口命令必须：

```go
ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
defer stop()

runner, err := app.InitializeXxx(cfg)   // Wire 注入
if err != nil { os.Exit(1) }

if err := runner.Run(ctx); err != nil && !errors.Is(err, http.ErrServerClosed) {
    os.Exit(1)
}
```

要点：
- **Ctrl+C / SIGTERM 由 cmd 层统一捕获**，通过 `context` 下传，不要在 App 或 Server 内部直接调 `os/signal`。
- `cmd/server.go` 对 `http.ErrServerClosed` 显式豁免。
- 一次性脚本（`AppScript.Run` / `MigrateApp.Run` / `StoreMigrateApp.Run` / `CleanupApp.Run`）返回后进程退出，`ctx` 取消不会打断已经开始的 DB 操作——如需中断支持，服务层应遵循 `pkg/database` 已有的 ctx 传递规范。

## 脚本类 App 的 Runner 约定

| 应用 | 位置 | 语义 |
|------|------|------|
| `AppScript` | `internal/app/script.go` | 一次性。`Run(ctx)` 调用 `CreateRootUser(ctx)` |
| `MigrateApp` | `internal/app/migrate_app.go` | 一次性。`Run(ctx)` 调用 `AutoMigrate(ctx)` |
| `StoreMigrateApp` | `internal/app/store_migrate_app.go` | 一次性。`Run(ctx)` 调用 `Migrate(ctx)` |
| `CleanupApp` | `internal/app/cleanup_app.go` | 一次性清理。`Run(ctx)` 调用 `CleanupExpiredSessions(ctx)` |
| `CleanupDaemonApp` | `internal/app/cleanup_app.go` | 守护模式。`Run(ctx)` 按 `interval` 周期调用清理，直到 `ctx` 取消 |

**新增守护类 App 的模式**：结构体持 `interval time.Duration` 字段，`Run` 内用 `time.NewTicker` + `select { case <-ctx.Done(); case <-ticker.C: ... }` 循环。由 `cmd` 层构造时传入间隔。

## 关键约束汇总

- ❌ **不要**在构造函数里 `Subscribe` / `AddFilter` / 启动 goroutine / 构造 `http.Server`。
- ❌ **不要**让 `Server` 调模块 `Bootstrap`；Bootstrap 归属 App。
- ❌ **不要**在 `App.Run` 的阻塞路径里做 Bootstrap；Bootstrap 先于 Run。
- ✅ 模块间 `Bootstrap` 的先后顺序由所在 App 的 `modules []any` 切片顺序决定；`Shutdown` 按**逆序**执行。
- ✅ `Shutdown` 必须**幂等**：`Server` 在出错路径 + 正常退出路径都会调。
- ✅ HTTP 监听地址/超时/路由组装全部在 `App.Bootstrap` 内决定，`Run` 只负责"让它跑"。
- ✅ `Runner.Run(ctx)` 在 `ctx.Done()` 时**必须自行了结**（不要只阻塞等 ctx、也不要继续跑）。

## 新增一个 App 的流程

1. 在 `internal/app/` 新建 `xxx_app.go`，结构体里存放 Wire 注入的依赖。
2. 实现 `Bootstrap(ctx)` / `Run(ctx)` / `Shutdown(ctx)`（或仅 `Run` 如果是脚本类）。
3. 在 `internal/app/wire.go` 的合适 ProviderSet 里追加 `NewXxxApp`。
4. 若是 HTTP App，加进 `NewServer` 的入参并进 `Server.apps`。
5. `cmd` 层添加对应 cobra 子命令，复用 `signal.NotifyContext` 模式。
6. `go generate ./...` 重新生成 `wire_gen.go`。
