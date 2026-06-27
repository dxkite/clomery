# 三层架构规范

## 架构图

```
             ┌──────────────────────────────────────────────────────┐
             │                    cmd/server.go                      │
             │ 加载配置 → 初始化日志 → Wire 注入 → signal.NotifyContext │
             │             (SIGINT/SIGTERM) → srv.Run(ctx)           │
             └────────────────────────┬─────────────────────────────┘
                                      │
                  ┌───────────────────▼──────────────────────────┐
                  │                internal/app/                  │
                  │   Server (组合 Runner)                         │
                  │   Bootstrap apps → 并发 Run → 逆序 Shutdown    │
                  ├──────────────────────┬───────────────────────┤
                  │                      │                       │
           ┌──────▼───────┐       ┌──────▼─────────┐
           │ FrontendApp  │       │ BackendApp      │  ← 实现 App 接口
           │ :8080        │       │ :8081           │    (Bootstrap/Run/Shutdown)
           │ Recovery     │       │ Recovery+Logger │
           │ Logger+CORS  │       │ CORS+Authorize  │
           │ 公开 API     │       │ 管理 API        │
           │ Client SPA   │       │ Admin SPA       │
           └──────┬───────┘       └──────┬──────────┘
                  │                      │
                  ▼                      ▼
       Handler (api/{module}/v1/) → Service → Repository → Persistence (infra)
              ↓                         ↓         ↓            ↓
           HTTP 处理                 业务逻辑  数据库操作   基础设施层
```

生命周期细节参见 [15-LIFECYCLE.md](15-LIFECYCLE.md)。

## 模块化架构

项目采用 **DDD 风格的模块化架构**，按业务模块组织代码：

```
api/user/v1/                 # 用户模块 API 层
  ├── types.go                   # 所有 DTO（含 Identity 类型）
  ├── auth_service.go            # AuthService 接口
  ├── auth_handler.go            # AuthHandler + RegisterAuthRoutes()
  ├── user_service.go            # UserService 接口
  ├── user_handler.go            # UserHandler + RegisterUserRoutes()
  ├── role_service.go            # RoleService 接口
  └── role_handler.go            # RoleHandler + RegisterRoleRoutes()

internal/modules/user/       # 用户模块内部实现
  ├── provider.go                # Wire 提供者
  ├── model/                     # 数据模型（PO）
  ├── dto/                       # 模块内部 DTO（不对外、不跨模块）
  ├── repository/                # 数据访问层
  ├── service/                   # 业务逻辑层（实现 API 层的接口）
  └── errors/                    # 模块错误定义

internal/modules/article/    # 文章模块：前后端子模块拆分（示范）
  ├── provider.go                # SharedProviderSet（仓储共享）
  ├── model/ · repository/ · errors/
  ├── frontend/                  # 前台子模块：APIService + Module（Bootstrap 内做事件订阅）
  └── backend/                   # 后台子模块：AdminAPIService + Module

internal/infra/              # 基础设施层
  ├── persistence.go             # 持久化层（数据库）
  ├── transaction.go             # 事务管理器
  ├── storage.go                 # 对象存储
  ├── slug.go                    # Slug 生成器
  └── provider.go

internal/app/                # 应用装配层
  ├── lifecycle.go               # Runner / App / ModuleBootstrapper / ModuleShutdowner 接口
  ├── server.go                  # Server（组合 Runner）+ InitializeGlobalLogger
  ├── frontend.go                # FrontendApp（公开路由 + Client SPA）
  ├── backend.go                 # BackendApp（管理路由 + Admin SPA）
  ├── script.go · cleanup_app.go · migrate_app.go · store_migrate_app.go  # 脚本 Runner
  ├── wire.go                    # ServerProviderSet + ScriptProviderSet
  └── wire_gen.go                # 生成代码
```

## 各层职责与约束

| 层级 | 允许做的事 | 禁止做的事 |
|------|-----------|-----------|
| **Handler**<br>(api/{module}/v1/) | 1. 参数校验（`validate` 标签）<br>2. 调用 Service 接口（直接传递 `c`）<br>3. 统一封装响应（Success/Error）<br>4. 记录日志（使用 `logx.G(c)`） | 1. 任何业务逻辑<br>2. 直接操作 DB / 调用 Repository<br>3. 调用外部 API |
| **Service**<br>(internal/modules/{module}/service/) | 1. 业务编排、事务、数据转换<br>2. 调用 Repository 接口<br>3. 数据转换（PO ↔ 内部 DTO ↔ 契约 DTO）<br>4. 实现 API 层定义的 Service 接口 | 1. 直接执行 SQL<br>2. 直接操作数据库<br>3. import 其他模块的 `internal/.../dto/` |
| **Repository**<br>(internal/modules/{module}/repository/) | 1. 纯 gorm CRUD<br>2. PO<->DO 转换<br>3. 单表查询/多表联合<br>4. 通过 `infra.Persistence.DB` 访问数据库 | 1. 业务逻辑<br>2. 调用外部服务<br>3. 数据转换（DTO） |
| **Infra**<br>(internal/infra/) | 1. **Persistence**: 提供数据库连接<br>2. **TransactionManager**: 跨 Repository 事务控制<br>3. **Storage**: 对象存储抽象<br>4. **SlugGenerator**: Slug 生成器 | 1. 业务逻辑 |
| **App**<br>(internal/app/) | 1. 实现 `App` / `Runner` 接口（`Bootstrap` / `Run` / `Shutdown`）<br>2. 在 `Bootstrap` 里构建路由 + `http.Server` 并调用所属模块的 `ModuleBootstrapper`<br>3. 在 `Run` 里启动 `ListenAndServe`，`ctx.Done()` 触发 `Shutdown`<br>4. `Server` 组合多个 App；`cmd` 通过 `signal.NotifyContext` 驱动关闭<br>5. Wire 依赖注入配置 | 1. 业务逻辑<br>2. 直接操作数据库<br>3. 在构造函数里做副作用（事件订阅、启动 goroutine、构造 `http.Server`） |

## 依赖规则

- **Handler** 只依赖 **Service 接口**（定义在 `api/{module}/v1/`）
- **Service** 只依赖 **Repository 接口**（定义在 `internal/modules/{module}/repository/`）和 **Infra 组件**
- **Repository** 依赖 **Persistence**（通过 `infra.Persistence.DB` 访问数据库）
- **Infra** 负责初始化和管理所有基础设施依赖：
  - `Persistence`: 数据库连接（GORM）
  - `TransactionManager`: 跨 Repository 事务管理
  - `Storage`: 对象存储（本地 / S3）
  - `SlugGenerator`: URL Slug 生成

## Context 传递规则

- **Handler 层**：接收 `*gin.Context`，**直接传递 `c` 给 Service**（因为 `*gin.Context` 实现了 `context.Context` 接口）
- **Service 层**：接收 `context.Context`，调用 Repository 时直接传递
- **Repository 层**：接收 `context.Context`，用于数据库操作
- **Infra 层**：接收 `context.Context`，用于 HTTP 请求等

## 模块间通信

- **模块间通过接口通信**：一个模块的 Service 可以调用另一个模块的 Service 接口
- **禁止跨模块直接调用 Repository**：必须通过 Service 层
- **跨模块共享数据结构（契约）**：通过 `api/{module}/v1/types.go` 中的 DTO 定义，作为模块间公开契约
- **模块内部 DTO**：放在 `internal/modules/{module}/dto/`，仅模块内部使用，**禁止**被其他模块 import；若一个结构需要被跨模块使用，应提升到 `api/.../types.go`
- **事件解耦**：通过 `pkg/bus` 总线进行模块间异步通信。事件的 `Subscribe` / `AddFilter` / `AddHook` 统一放入 `Module.Bootstrap`，**禁止**写在 `NewModule` 构造函数里（详见 [15-LIFECYCLE.md](15-LIFECYCLE.md)）。

## 模块生命周期

模块可以选择实现下列钩子（定义在 `internal/app/lifecycle.go`）：

- `ModuleBootstrapper`：`Bootstrap(ctx) error` —— 启动副作用的落地点（事件订阅、预热缓存、启动后台 goroutine）。
- `ModuleShutdowner`：`Shutdown(ctx) error` —— 资源释放（逆序调用，幂等）。

调用关系：每个 App 在自己的 `Bootstrap` 中用辅助函数 `bootstrapModules` 对本 App 的 `modules []any` 按顺序调用钩子；`Shutdown` 中用 `shutdownModules` 逆序调用。`Server` **不**感知模块，仅按顺序调度 App。
