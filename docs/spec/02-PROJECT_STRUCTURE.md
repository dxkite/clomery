# 项目结构

## 目录结构（强制）

```
.
├── api/                              # 合约层（类比 gRPC gen）
│   ├── article/v1/
│   │   ├── types.go                  # 公开 API DTO
│   │   ├── service.go                # APIService 接口
│   │   ├── handler.go                # APIHandler + RegisterAPIRoutes()
│   │   ├── admin_types.go            # 管理端 DTO
│   │   ├── admin_service.go          # AdminAPIService 接口
│   │   ├── admin_handler.go          # AdminAPIHandler + RegisterAdminAPIRoutes()
│   │   └── bus.go                    # 事件总线（ArticleBus）
│   ├── upload/v1/
│   │   ├── types.go                  # DTO
│   │   ├── service.go                # UploadService + ChunkUploadService 接口
│   │   ├── handler.go                # UploadHandler + RegisterUploadRoutes()
│   │   └── chunk_handler.go          # ChunkUploadHandler
│   └── user/v1/
│       ├── types.go                  # 所有 DTO（Auth、User、Role、Identity、IdentityRole、IdentitySession）
│       ├── auth_service.go           # AuthService 接口
│       ├── auth_handler.go           # AuthHandler + RegisterAuthRoutes()
│       ├── user_service.go           # UserService 接口
│       ├── user_handler.go           # UserHandler + RegisterUserRoutes()
│       ├── role_service.go           # RoleService 接口
│       └── role_handler.go           # RoleHandler + RegisterRoleRoutes()
├── cmd/
│   ├── root.go                       # Cobra 根命令
│   ├── server.go                     # 服务器启动命令（imports internal/app）
│   ├── script.go                     # 脚本命令（imports internal/app）
│   ├── cleanup.go                    # 清理任务命令（imports internal/app）
│   └── store_migrate.go             # 存储迁移命令（imports internal/app）
├── config/
│   ├── config.go                     # 配置结构体（ServerConfig 含 Frontend/Backend ServerEndpoint）
│   ├── config.yaml                   # 配置文件（双端口：frontend 8080, backend 8081）
│   ├── auth.go                       # 权限配置加载
│   ├── auth.yaml                     # 权限配置文件
│   └── provider.go                   # 配置提供者
├── docs/                             # 文档目录
├── internal/
│   ├── app/                          # 应用装配层
│   │   ├── lifecycle.go              # Runner / App / ModuleBootstrapper / ModuleShutdowner 接口 + 模块钩子辅助
│   │   ├── server.go                 # Server（组合 Runner，Bootstrap → 并发 Run → Shutdown）+ InitializeGlobalLogger
│   │   ├── frontend.go               # FrontendApp（Recovery+Logger+CORS，公开路由 + Client SPA）
│   │   ├── backend.go                # BackendApp（Recovery+Logger+CORS+Authorize，管理路由 + Admin SPA）
│   │   ├── gin.go                    # newGinEngine 辅助函数
│   │   ├── script.go                 # AppScript（创建 root 用户，一次性 Runner）
│   │   ├── cleanup_app.go            # CleanupApp（一次性 Runner）+ CleanupDaemonApp（守护 Runner）
│   │   ├── migrate_app.go            # MigrateApp（一次性 Runner）
│   │   ├── store_migrate_app.go      # StoreMigrateApp（一次性 Runner）
│   │   ├── wire.go                   # ServerProviderSet + ScriptProviderSet + 所有 Initialize* 函数
│   │   └── wire_gen.go               # Wire 生成的代码（禁止手写）
│   ├── infra/                        # 基础设施层
│   │   ├── persistence.go            # 持久化层（数据库）
│   │   ├── transaction.go            # 事务管理器
│   │   ├── storage.go                # 存储驱动工厂
│   │   ├── slug.go                   # Slug 生成器
│   │   ├── storage/                  # 存储驱动实现
│   │   │   ├── types.go              # 驱动接口定义
│   │   │   ├── local.go              # 本地存储驱动
│   │   │   ├── s3.go                 # S3 存储驱动
│   │   │   ├── storage.go            # 公共工具
│   │   │   └── errors.go             # 存储错误定义
│   │   └── provider.go
│   ├── middleware/                    # Gin 中间件
│   │   ├── authorize.go              # 授权中间件（TokenValidator 使用 v1.Identity）
│   │   ├── cors.go                   # CORS 中间件
│   │   ├── logger.go                 # 日志中间件
│   │   ├── recovery.go               # 恢复中间件
│   │   ├── middleware.go             # Middlewares 结构
│   │   └── provider.go
│   ├── provider.go                   # 内部模块总提供者
│   └── modules/                      # 业务模块
│       ├── article/
│       │   ├── provider.go           # SharedProviderSet：仓储层共享提供者（被 frontend/backend 同时依赖）
│       │   ├── errors/errors.go      # 模块错误定义（前后台共享）
│       │   ├── model/                # 数据库模型（PO，前后台共享）
│       │   │   ├── article.go
│       │   │   ├── category.go
│       │   │   ├── tag.go
│       │   │   └── article_tag.go
│       │   ├── repository/           # 数据层（前后台共享）
│       │   │   ├── article_repository.go
│       │   │   ├── category_repository.go
│       │   │   └── tag_repository.go
│       │   ├── frontend/             # 前台子模块（公开 API + 事件订阅）
│       │   │   ├── provider.go       # ProviderSet（ArticleBus + APIService + Module）
│       │   │   ├── api_service.go    # APIService 实现
│       │   │   └── mapper.go         # 前台 DTO 映射
│       │   └── backend/              # 后台子模块（管理 API）
│       │       ├── provider.go       # ProviderSet（AdminAPIService + Module）
│       │       ├── admin_api_service.go   # AdminAPIService 实现
│       │       └── mapper.go         # 管理端 DTO 映射
│       ├── upload/
│       │   ├── provider.go           # 上传模块提供者
│       │   ├── errors/errors.go      # 模块错误定义
│       │   ├── model/
│       │   │   ├── upload.go
│       │   │   ├── chunk_session.go
│       │   │   └── chunk_part.go
│       │   ├── dto/                  # 模块内部交互 DTO
│       │   ├── repository/
│       │   │   ├── upload_repository.go
│       │   │   └── chunk_repository.go
│       │   └── service/
│       │       ├── upload_service.go
│       │       └── chunk_service.go
│       └── user/
│           ├── provider.go           # 用户模块提供者
│           ├── errors/errors.go      # 模块错误定义
│           ├── model/
│           │   ├── user.go
│           │   ├── role.go
│           │   ├── permissions.go
│           │   └── token.go
│           ├── dto/                  # 模块内部交互 DTO
│           ├── repository/
│           │   ├── user_repository.go
│           │   ├── role_repository.go
│           │   └── token_repository.go
│           └── service/              # 业务层
│               ├── user_service.go
│               ├── auth_service.go
│               ├── role_service.go
│               ├── permission_service.go
│               ├── helper.go
│               └── mapper.go
├── pkg/                              # 公共包（与业务无关）
│   ├── bus/                          # 领域数据总线
│   ├── database/                     # 事务管理、TxPool
│   ├── errorx/                       # 错误处理
│   ├── fsx/                          # 文件系统工具
│   ├── logx/                         # 日志包
│   ├── response/                     # 统一响应格式
│   ├── validator/                    # 参数验证器
│   └── xid/                          # ID 格式化/解析
├── web/
│   ├── admin/                        # Admin SPA（服务在 Backend :8081）
│   │   └── src/api/                  # API 调用使用 /api/v1/*（无 /admin/ 前缀）
│   ├── client/                       # Client SPA（服务在 Frontend :8080）
│   ├── filesystem.go                 # 前端文件系统嵌入
│   └── provider.go                   # 前端 Provider
├── main.go                           # 程序入口（go:generate 指向 ./internal/app）
├── go.mod
└── go.sum
```

## 架构风格

本项目采用 **领域驱动设计（DDD）风格的模块化架构**：

- **按业务模块组织**：每个业务模块（如 user、article、upload）独立管理自己的 model、repository、service
- **清晰的分层**：API 合约层、业务层、数据层、基础设施层分离
- **依赖倒置**：上层依赖接口，下层实现接口
- **双端口服务器**：Frontend `:8080`（公开 API + Client SPA）、Backend `:8081`（管理 API + Admin SPA）

## API 层合约模式

`api/` 层遵循类似 gRPC 生成代码的模式：

- **`types.go`** = 消息类型（DTO，使用 `json`/`form`/`validate` 标签，不使用 `binding` 标签）
- **`service.go`** = 服务接口（类比 proto ServiceServer）
- **`handler.go`** = Handler 实现 + 路由注册函数（类比 proto server stub + RegisterXxxServer）

`internal/modules/*/service/` 负责实现 `api/` 中定义的接口。

## DTO 分层

项目存在两类 DTO，**职责不可混用**：

| 类型 | 位置 | 用途 | 可见性 |
|------|------|------|--------|
| **契约 DTO** | `api/{module}/v1/types.go`（及 `admin_types.go`） | 1. 对外 HTTP 请求/响应<br>2. **跨模块**共享的数据结构（一个模块 Service 调另一模块 Service 时） | 对外公开、跨模块共享 |
| **内部 DTO** | `internal/modules/{module}/dto/` | 模块**内部**交互：service 内部、service↔repository 之间的数据传递 | 仅模块内部，不对外暴露、不跨模块引用 |

规则：
- 跨模块 Service 调用（如 `article` 调用 `user`）**只能**使用 `api/.../types.go` 中的契约 DTO
- `internal/modules/{module}/dto/` 中的类型**禁止**被其他模块 import
- 禁止在 `api/.../types.go` 堆砌只在模块内部使用的结构

## 各目录职责

### api/{module}/v1/

- 合约层定义，遵循 types.go / service.go / handler.go 三文件模式
- DTO 定义（请求/响应结构体，仅 `json`/`form`/`validate` 标签）
- Service 接口定义（业务层接口）
- Handler 实现（HTTP 请求处理）
- 路由注册函数（如 `RegisterAPIRoutes`、`RegisterAdminAPIRoutes`）

### internal/app/

- **应用装配层**：HTTP 应用生命周期、CLI 脚本装配、Wire 依赖注入配置。
- `lifecycle.go`：`Runner` / `App` / `ModuleBootstrapper` / `ModuleShutdowner` 接口（详见 [15-LIFECYCLE.md](15-LIFECYCLE.md)）。
- `server.go`：`Server`（组合 Runner：Bootstrap → 并发 Run → 逆序 Shutdown）+ `InitializeGlobalLogger`。
- `frontend.go`：`FrontendApp`（Recovery + Logger + CORS，公开文章路由 + Client SPA）。
- `backend.go`：`BackendApp`（Recovery + Logger + CORS + Authorize，管理路由 + Admin SPA）。
- `wire.go`：`ServerProviderSet`、`ScriptProviderSet`、所有 `Initialize*` 函数。
- `wire_gen.go`：Wire 生成代码（禁止手写）。
- 脚本应用：`script.go`、`cleanup_app.go`（含 `CleanupDaemonApp`）、`migrate_app.go`、`store_migrate_app.go`，均实现 `Runner`。

### internal/modules/{module}/

- `provider.go`：模块的 Wire 提供者（结构参考 [Wire 文档](08-WIRE_DEPENDENCY_INJECTION.md)）。
- `errors/`：模块错误定义。
- `model/`：数据库模型（PO - Persistent Object）。
- `dto/`：模块**内部**交互 DTO（service 内部、service↔repository 的中间结构；不对外、不跨模块）。
- `repository/`：数据访问层（数据库操作）。
- `service/`：业务逻辑层（实现 `api/` 层定义的 Service 接口）。

#### 前后端拆分（`article` 示例）

当一个模块同时提供"前台公开服务"和"后台管理服务"，且两个服务由不同的 App 挂载时，可将 `service` 层按用途拆分为 `frontend/` 与 `backend/` 两个子包：

```
internal/modules/article/
  ├── provider.go                     # SharedProviderSet：跨子模块共享（当前仅 repository 构造器）
  ├── model/ · repository/ · errors/  # 数据层保持共享
  ├── frontend/                       # package frontend
  │   ├── provider.go                 # ProviderSet（Bus + APIService + Module）+ Module.Bootstrap 做事件订阅
  │   ├── api_service.go              # v1.APIService 实现
  │   └── mapper.go
  └── backend/                        # package backend
      ├── provider.go                 # ProviderSet（AdminAPIService + Module）
      ├── admin_api_service.go        # v1.AdminAPIService 实现
      └── mapper.go
```

约束：
- **repository 构造器只声明一次**，放在根 `provider.go` 的 `SharedProviderSet` 中。子包 ProviderSet 不再重复声明，否则 Wire 会报"multiple providers for ..."。
- `internal/provider.go` 同时纳入 `article.SharedProviderSet` + `articlefrontend.ProviderSet` + `articlebackend.ProviderSet`。
- `ArticleBus` 若**仅被前台使用**，放在前台 ProviderSet 内即可；若未来后台也需发布/订阅，将 `v1.NewArticleBus` 提升到根 `SharedProviderSet`。
- 事件订阅 / 过滤器 / Hook 的注册放入前台 `Module.Bootstrap`，**不要**放构造函数（参考 [15-LIFECYCLE.md](15-LIFECYCLE.md)）。

### internal/infra/

- `persistence.go`：持久化层（数据库连接管理）
- `transaction.go`：事务管理器
- `storage.go`：对象存储驱动工厂
- `slug.go`：Slug 生成器
- `storage/`：存储驱动实现
- `provider.go`：基础设施提供者

### internal/middleware/

- Gin 中间件（日志、恢复、CORS、授权等）
- `authorize.go`：授权中间件，`TokenValidator` 接口使用 `v1.Identity`

### internal/provider.go

- 汇总所有内部模块的 Wire 提供者

### pkg/

- `bus/`：领域数据总线（Aspect、Filter、Hook、EventBus）
- `database/`：事务管理（TransactionManager、TxPool）
- `errorx/`：错误处理（类型化错误接口、错误包装）
- `fsx/`：文件系统工具
- `logx/`：日志包装（封装 Logrus，提供 `logx.G(ctx)` 全局日志）
- `response/`：统一响应格式
- `validator/`：参数验证
- `xid/`：ID 格式化工具（int64 <-> string）

### web/

- `admin/`：管理后台前端项目（Admin SPA，部署在 Backend `:8081`）
  - `src/api/`：API 调用使用 `/api/v1/*`（无 `/admin/` 前缀，端口隔离取代路径前缀）
- `client/`：客户端前端项目（Client SPA，部署在 Frontend `:8080`）
- `filesystem.go`：前端文件系统嵌入（使用 Go embed）
- `provider.go`：前端 Provider（Wire 依赖注入）

## 双端口服务器架构

### Frontend Server (:8080)

中间件：Recovery + Logger + CORS（不含 Authorize）

```
GET  /api/v1/articles          # 公开文章列表
GET  /api/v1/articles/:id      # 公开文章详情
GET  /api/v1/categories        # 公开分类列表
GET  /api/v1/tags              # 公开标签列表
GET  /api/v1/archives          # 公开归档列表
/*                             # Client SPA
```

### Backend Server (:8081)

中间件：Recovery + Logger + CORS + Authorize

```
POST /api/v1/auth/register
POST /api/v1/auth/login
POST /api/v1/auth/logout
GET  /api/v1/auth/current-user
GET/POST/PUT/DELETE /api/v1/users[/:id]
GET/POST/PUT/DELETE /api/v1/roles[/:id]
GET  /api/v1/roles/permissions
POST /api/v1/uploads
GET/DELETE /api/v1/uploads/:id
POST /api/v1/uploads/chunks/init
POST /api/v1/uploads/chunks/:uploadId/parts
POST /api/v1/uploads/chunks/:uploadId/complete
GET  /api/v1/uploads/chunks/:uploadId/progress
DELETE /api/v1/uploads/chunks/:uploadId
GET/POST/PUT/DELETE /api/v1/articles[/:id]
POST /api/v1/articles/:id/publish
GET/POST/PUT/DELETE /api/v1/categories[/:id]
GET/POST/PUT/DELETE /api/v1/tags[/:id]
GET/PUT /api/v1/settings/site
GET/PUT /api/v1/settings/profile
/*                             # Admin SPA
```

## 模块化设计原则

1. **高内聚**：每个业务模块独立管理自己的代码
2. **低耦合**：模块间通过接口通信
3. **可扩展**：添加新模块只需在 `internal/modules/` 下创建新目录
4. **易测试**：每个模块可以独立测试
5. **前后端分离**：前端代码独立在 `web/` 目录，通过 API 与后端通信
6. **静态文件嵌入**：前端构建产物嵌入到 Go 二进制文件，简化部署
7. **端口隔离**：公开 API 与管理 API 通过端口分离，取代 `/admin` 路径前缀

## 业务模块说明

### User 模块
- **功能**：用户管理、认证、角色权限管理
- **核心模型**：User、Role、Permission、Token
- **特性**：Token 认证、RBAC 权限控制、密码加密
- **Identity 类型**：`api/user/v1/types.go` 中定义 `Identity`、`IdentityRole`、`IdentitySession`，用于中间件授权和服务间传递用户上下文

### Article 模块
- **功能**：文章管理、分类管理、标签管理
- **核心模型**：Article、Category、Tag、ArticleTag
- **特性**：Markdown 支持、草稿/发布状态、Slug 自动生成、搜索筛选

### Upload 模块
- **功能**：文件上传、下载、删除
- **核心模型**：Upload、ChunkSession、ChunkPart
- **特性**：文件去重（SHA256）、引用计数、多种存储驱动、分片上传

## 前端项目说明

### 管理后台 (web/admin)
- **用途**：内容管理后台，供管理员使用
- **部署**：Backend `:8081` 上的 Admin SPA
- **功能**：文章管理、分类和标签管理、Markdown 编辑器、图片上传、仪表盘、站点配置
- **技术**：React 18 + TypeScript + Vite + shadcn/ui + Tailwind CSS

### 客户端 (web/client)
- **用途**：博客前端展示，供访客浏览
- **部署**：Frontend `:8080` 上的 Client SPA
- **功能**：文章列表和详情、分类和标签浏览、文章搜索、文章归档、SEO 优化
- **技术**：React 18 + TypeScript + Vite + Tailwind CSS

### 前端开发模式
- **开发模式**：前端独立运行开发服务器（`pnpm run dev`），API 请求自动代理到后端
- **生产模式**：前端构建后嵌入到 Go 二进制文件（`go build`），单一可执行文件部署

## 文件组织规范

### 命名规范
- **文件名**：使用小写 + 下划线（`user_service.go`）
- **包名**：使用小写，不使用下划线（`package service`）
- **接口名**：不使用 `I` 前缀（`UserService` 而非 `IUserService`）
- **模型名**：使用大驼峰（`User`、`Article`）

### API 层文件命名模式
- **`types.go`**：DTO 定义（请求/响应结构体）
- **`service.go`**：Service 接口定义
- **`handler.go`**：Handler 实现 + 路由注册函数
- **管理端前缀**：`admin_types.go`、`admin_service.go`、`admin_handler.go`

### 模块创建流程
1. 在 `internal/modules/` 创建模块目录。
2. 创建 `model/`、`dto/`、`repository/`、`service/`、`errors/` 子目录（`dto/` 按需）。若模块需在前/后台同时提供服务且各自挂在不同 App 上，可将 `service/` 改为 `frontend/` + `backend/` 子包，见上文。
3. 在 `api/{module}/v1/` 创建 API 层代码（types.go / service.go / handler.go）。
4. 创建 `provider.go` 配置 Wire 依赖注入；副作用（事件订阅、后台任务）放进 `Module.Bootstrap`，不要塞进 `NewModule`。
5. 在 `internal/provider.go` 中注册模块。
6. 在对应 App 的 `Bootstrap` 中注册路由（`internal/app/frontend.go` 或 `backend.go`），并把模块加入该 App 的 `modules []any` 列表以参与 Bootstrap/Shutdown 编排。
