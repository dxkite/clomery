# Wire 依赖注入配置

## 全局日志初始化

项目使用全局日志 `logx.G(ctx)`，不再通过 Wire 注入 `logx.Logger`。

在程序启动时初始化全局日志，并用 `signal.NotifyContext` 驱动优雅关闭：

```go
// cmd/server.go
func runServer(c *cobra.Command, args []string) {
    cfg, err := config.LoadConfig(configPath)
    if err != nil {
        fmt.Printf("加载配置失败: %v\n", err)
        os.Exit(1)
    }

    if err := app.InitializeGlobalLogger(cfg); err != nil {
        fmt.Printf("初始化全局日志失败: %v\n", err)
        os.Exit(1)
    }

    srv, err := app.InitializeServer(cfg)
    if err != nil {
        fmt.Printf("初始化服务器失败: %v\n", err)
        os.Exit(1)
    }

    ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
    defer stop()

    if err := srv.Run(ctx); err != nil && !errors.Is(err, http.ErrServerClosed) {
        fmt.Printf("服务器运行失败: %v\n", err)
        os.Exit(1)
    }
}
```

> `*Server` / 各 App 的 `Run(ctx)` 不再接受 `*config.Config`——配置由构造函数通过 Wire 注入。生命周期协议见 [15-LIFECYCLE.md](15-LIFECYCLE.md)。

## Wire 提供者集合（模块化）

项目采用模块化的 Wire 提供者组织方式：

### 模块 Provider

每个业务模块都有自己的 `provider.go` 文件：

```go
// internal/modules/user/provider.go
package user

import (
    v1 "clomery/api/user/v1"
    "clomery/internal/modules/user/repository"
    "clomery/internal/modules/user/service"
    "github.com/google/wire"
)

var ProviderSet = wire.NewSet(
    // Repository
    repository.NewUserRepository,
    repository.NewTokenRepository,
    repository.NewRoleRepository,

    // Service
    service.NewUserService,
    service.NewAuthService,
    service.NewRoleService,
    service.NewPermissionService,
    service.NewTokenValidator,
    service.NewAPIRoleService,
    service.NewAPIAuthService,

    // Module 聚合结构
    NewModule,
)

// Module 暴露给 app 层使用的服务集合
type Module struct {
    UserService v1.UserService
    AuthService v1.AuthService
    RoleService v1.RoleService
}
```

### 基础设施 Provider

```go
// internal/infra/provider.go
package infra

import "github.com/google/wire"

var ProviderSet = wire.NewSet(
    NewPersistence,       // 持久化层（数据库）
    NewTransactionManager, // 事务管理器
    NewSlugGenerator,     // Slug 生成器
    NewStorage,           // 对象存储驱动
)
```

### 中间件 Provider

```go
// internal/middleware/provider.go
package middleware

import "github.com/google/wire"

var ProviderSet = wire.NewSet(
    NewMiddlewares,
)
```

### 模块按前后端拆分（article 示例）

当一个模块需要同时被 `FrontendApp` 和 `BackendApp` 装配，可以拆成 `frontend` / `backend` 两个子包，并把**共享的仓储/领域模型**保留在根包下：

```go
// internal/modules/article/provider.go
package article

// SharedProviderSet：前后台子模块共享的构造器。只允许声明一次，否则 Wire 冲突。
var SharedProviderSet = wire.NewSet(
    repository.NewArticleRepository,
    repository.NewCategoryRepository,
    repository.NewTagRepository,
)

// internal/modules/article/frontend/provider.go
package frontend

// ArticleBus 目前仅前台发布/订阅，在本 ProviderSet 内单例化。
var ProviderSet = wire.NewSet(
    v1.NewArticleBus,
    NewAPIService,
    NewModule,
)

// internal/modules/article/backend/provider.go
package backend

var ProviderSet = wire.NewSet(
    NewAdminAPIService,
    NewModule,
)
```

### 内部模块总 Provider

```go
// internal/provider.go
package internal

import (
    "clomery/internal/infra"
    "clomery/internal/middleware"
    "clomery/internal/modules/article"
    articlebackend "clomery/internal/modules/article/backend"
    articlefrontend "clomery/internal/modules/article/frontend"
    "clomery/internal/modules/upload"
    "clomery/internal/modules/user"
    "github.com/google/wire"
)

var ProviderSet = wire.NewSet(
    infra.ProviderSet,
    middleware.ProviderSet,
    user.ProviderSet,
    upload.ProviderSet,
    article.SharedProviderSet,   // 共享仓储
    articlefrontend.ProviderSet, // 前台子模块（Bus + APIService + Module）
    articlebackend.ProviderSet,  // 后台子模块（AdminAPIService + Module）
)
```

> 规则：同一类型只能在一个 ProviderSet 中被声明。若仓储分别出现在 `frontend.ProviderSet` 和 `backend.ProviderSet`，`wire` 会报 "multiple providers for ...repository.ArticleRepository"。

## Wire 主配置

`internal/app/wire.go` 中定义两个 ProviderSet 和所有 Initialize 函数：

```go
//go:build wireinject
// +build wireinject

package app

import (
    "github.com/google/wire"
    "clomery/config"
    "clomery/internal"
    "clomery/pkg/database"
    "clomery/web"
)

// ServerProviderSet 服务器提供者集合
var ServerProviderSet = wire.NewSet(
    database.NewLogger,
    config.ProviderSet,
    internal.ProviderSet,
    web.ProviderSet,
    NewFrontendApp,
    NewBackendApp,
)

// ScriptProviderSet 脚本提供者集合
var ScriptProviderSet = wire.NewSet(
    database.NewLogger,
    config.ProviderSet,
    internal.ProviderSet,
)

// InitializeServer 初始化服务器
func InitializeServer(cfg *config.Config) (*Server, error) {
    wire.Build(ServerProviderSet, NewServer)
    return nil, nil
}

// InitializeAppScript 初始化应用脚本（用户创建等）
func InitializeAppScript(cfg *config.Config) (*AppScript, error) {
    wire.Build(ScriptProviderSet, NewAppScript)
    return nil, nil
}

// InitializeMigrateApp 初始化数据库迁移脚本
func InitializeMigrateApp(cfg *config.Config) (*MigrateApp, error) {
    wire.Build(ScriptProviderSet, NewMigrateApp)
    return nil, nil
}

// InitializeCleanupApp 初始化清理任务应用
func InitializeCleanupApp(cfg *config.Config) (*CleanupApp, error) {
    wire.Build(ScriptProviderSet, NewCleanupApp)
    return nil, nil
}

// InitializeStoreMigrateApp 初始化存储迁移应用
func InitializeStoreMigrateApp(cfg *config.Config) (*StoreMigrateApp, error) {
    wire.Build(ScriptProviderSet, NewStoreMigrateApp)
    return nil, nil
}
```

## 注入顺序

```
LoadConfig
  |
InitGlobalLogger (启动时初始化，不通过 Wire)
  |
NewLogger (使用全局日志)
  |
NewPersistence (持久化层)
  |
NewTransactionManager
  |
NewSlugGenerator / NewStorage
  |
NewXxRepository (各模块 Repository)
  |
NewXxService (各模块 Service)
  |
NewXxModule (各模块 Module：仅存储依赖，不做副作用)
  |
NewMiddlewares
  |
NewFrontendApp / NewBackendApp (不启动；仅装配)
  |
NewServer (组合 Runner，持有 []App)
```

> 副作用（事件订阅、后台 goroutine、`http.Server` 构造）**不**在这条注入链上——它们发生在 `srv.Run(ctx)` 里的 `App.Bootstrap(ctx)` 阶段，见 [15-LIFECYCLE.md](15-LIFECYCLE.md)。

## 生成 Wire 代码

```bash
# 方式1: 使用 go generate（推荐）
go generate ./...

# 方式2: 直接运行 wire
go run -mod=mod github.com/google/wire/cmd/wire ./internal/app
```

生成的文件：
- `internal/app/wire_gen.go`（**禁止手写！**）

## 构造函数规范

### Repository 构造函数

```go
// NewUserRepository 创建用户仓储
func NewUserRepository(persistence *infra.Persistence) UserRepository {
    return &userRepository{db: persistence.DB}
}
```

### Service 构造函数

**不再注入 logger，统一使用 `logx.G(ctx)` 获取日志实例**

```go
// NewUserService 创建用户服务（只依赖 Repository）
func NewUserService(userRepo repository.UserRepository, roleRepo repository.RoleRepository) v1.UserService {
    return &userService{
        userRepo: userRepo,
        roleRepo: roleRepo,
    }
}
```

### Handler 构造函数

**不再注入 logger，统一使用 `logx.G(ctx)` 获取日志实例**

```go
// NewUserHandler 创建用户处理器
func NewUserHandler(userService UserService) *UserHandler {
    return &UserHandler{
        userService: userService,
    }
}
```

### 路由注册函数

**路由注册在 handler.go 中定义，由 internal/app/ 调用**

```go
// api/user/v1/user_handler.go
func RegisterUserRoutes(v1Group *gin.RouterGroup, userService UserService) {
    h := NewUserHandler(userService)

    userGroup := v1Group.Group("/users")
    {
        userGroup.POST("", h.CreateUser)
        userGroup.GET("/:id", h.GetUser)
    }
}
```

## 模块化优势

1. **清晰的依赖关系**：每个模块管理自己的依赖
2. **易于扩展**：添加新模块只需创建新的 provider.go
3. **便于维护**：模块间依赖清晰可见
4. **支持大型项目**：可以轻松管理数十个模块

## 注意事项

1. **所有构造函数必须返回接口**（Repository、Service）。
2. **不再注入 `logx.Logger`，统一使用 `logx.G(ctx)` 获取全局日志实例**。
3. **禁止手写 `wire_gen.go`**。
4. **每次修改构造函数签名后，必须重新生成 Wire 代码**。
5. **Provider 文件命名统一为 `provider.go`**。
6. **ProviderSet 变量名统一为 `ProviderSet`**（若有多子包，根包可用 `SharedProviderSet`）。
7. **模块 Provider 必须在 `internal/provider.go` 中汇总**。
8. **构造函数禁止做副作用**：不要 `Subscribe` / `AddFilter`、不要启动 goroutine、不要构造 `http.Server`。这些副作用放到对应 `Module.Bootstrap` / `App.Bootstrap`（详见 [15-LIFECYCLE.md](15-LIFECYCLE.md)）。
9. **类型唯一性**：同一个接口/类型只能由一个 Provider 声明；模块按前后端拆分时，把共享构造器放在根包的 `SharedProviderSet` 里。

## 常见错误

**错误 1**：显式注入 `logx.Logger`

```go
// 错误！不要注入 logger
func NewUserHandler(service UserService, logger logx.Logger) *UserHandler {
    return &UserHandler{
        userService: service,
        logger:      logger,
    }
}

// 正确！使用全局日志
func NewUserHandler(service UserService) *UserHandler {
    return &UserHandler{
        userService: service,
    }
}

// 使用时通过 logx.G(ctx) 获取
func (h *UserHandler) CreateUser(c *gin.Context) {
    logx.G(c).Info("创建用户")
}
```

**错误 2**：忘记更新 ProviderSet

```go
// 添加了 NewProductService，但忘记更新 ProviderSet
var ProviderSet = wire.NewSet(
    NewUserService,
    NewAuthService,
    // 忘记添加 NewProductService
)
```

**错误 3**：忘记在 internal/provider.go 中汇总新模块

```go
// 添加了 product 模块，但忘记在 internal/provider.go 中添加
var ProviderSet = wire.NewSet(
    infra.ProviderSet,
    middleware.ProviderSet,
    user.ProviderSet,
    // 忘记添加 product.ProviderSet
)
```

## 依赖检查清单

- [ ] 所有模块的 Provider 文件已创建
- [ ] 所有构造函数已添加到模块的 ProviderSet
- [ ] 新模块已在 internal/provider.go 中汇总
- [ ] 不再注入 logger，使用 logx.G(ctx)
- [ ] Wire 代码已重新生成
- [ ] 代码编译通过
