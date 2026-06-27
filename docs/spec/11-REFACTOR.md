# 项目重构指南

本指南帮助你将任意 Go 项目结构重构为本项目的 DDD 风格模块化架构。

## 目录

- [重构前准备](#重构前准备)
- [重构步骤](#重构步骤)
- [常见场景](#常见场景)
- [验证清单](#验证清单)
- [常见问题](#常见问题)

## 重构前准备

### 1. 了解目标架构

阅读以下文档，理解目标架构：
- [项目结构](02-PROJECT_STRUCTURE.md)
- [三层架构规范](03-ARCHITECTURE.md)
- [开发流程](09-DEVELOPMENT_WORKFLOW.md)

### 2. 备份代码

```bash
# 创建新分支
git checkout -b refactor/ddd-architecture

# 或创建备份
cp -r . ../project-backup
```

### 3. 分析现有结构

识别现有项目中的：
- 业务模块（如 user、order、product）
- Handler/Controller 层
- Service 层
- Repository/DAO 层
- Model/Entity
- 外部依赖（数据库、Redis、HTTP 客户端）

### 4. 制定重构计划

- 确定重构顺序（建议从最简单的模块开始）
- 评估工作量
- 确定是否需要分阶段重构


## 重构步骤

### 阶段 1：创建目标目录结构

#### 1.1 创建基础目录

```bash
# 创建 API 层目录
mkdir -p api/user/v1
mkdir -p api/order/v1

# 创建内部模块目录
mkdir -p internal/modules/user/{model,repository,service,errors}
mkdir -p internal/modules/order/{model,repository,service,errors}

# 创建基础设施目录
mkdir -p internal/infra
mkdir -p internal/middleware

# 创建公共包目录
mkdir -p pkg/{errorx,logx,response,validator,xid}

# 创建其他目录
mkdir -p cmd
mkdir -p config
mkdir -p internal/app
```

#### 1.2 创建 Provider 文件

```bash
# 创建各模块的 provider.go
touch internal/modules/user/provider.go
touch internal/modules/order/provider.go
touch internal/infra/provider.go
touch internal/middleware/provider.go
touch internal/provider.go
```


### 阶段 2：迁移公共包

#### 2.1 迁移错误处理

**场景 A：使用错误码常量**

旧代码：
```go
// internal/errors/errors.go
const (
    ErrUserNotFound = 1001
    ErrInvalidParam = 1002
)
```

新代码：
```go
// pkg/errorx/defs.go
type ErrNotFound interface {
    NotFound()
}

type ErrInvalidParameter interface {
    InvalidParameter()
}

// pkg/errorx/impls.go
func NewNotFound(message string) error {
    return &notFoundError{message: message}
}

func NewInvalidParameter(message string) error {
    return &invalidParameterError{message: message}
}
```

**场景 B：使用自定义错误结构**

旧代码：
```go
type AppError struct {
    Code    int
    Message string
}
```

新代码：参考 `pkg/errorx/` 实现类型化错误接口。

#### 2.2 迁移日志系统

**场景 A：直接使用 logrus**

旧代码：
```go
import "github.com/sirupsen/logrus"

logrus.Info("message")
```

新代码：
```go
import "clomery/pkg/logx"

logx.G(ctx).Info("message")
```

**场景 B：使用全局 logger 变量**

旧代码：
```go
var logger *logrus.Logger

func init() {
    logger = logrus.New()
}
```

新代码：
```go
// 在 main.go 或 cmd/server.go 中初始化
if err := app.InitializeGlobalLogger(cfg); err != nil {
    log.Fatal(err)
}

// 使用时
logx.G(ctx).WithField("key", "value").Info("message")
```

#### 2.3 迁移响应格式

旧代码：
```go
c.JSON(200, gin.H{
    "code": 0,
    "data": data,
})
```

新代码：
```go
import "clomery/pkg/response"

response.Success(c.Writer, data)
response.Error(c.Writer, err)
```


### 阶段 3：重构基础设施层

#### 3.1 迁移数据库连接

**场景 A：全局 DB 变量**

旧代码：
```go
// global/db.go
var DB *gorm.DB

func InitDB() {
    DB, _ = gorm.Open(mysql.Open(dsn), &gorm.Config{})
}
```

新代码：
```go
// internal/infra/persistence.go
type Persistence struct {
    DB *gorm.DB
}

func NewPersistence(cfg *config.Config, gormLog gormLogger.Interface) (*Persistence, error) {
    db, err := newDB(cfg, gormLog)
    if err != nil {
        return nil, err
    }
    return &Persistence{DB: db}, nil
}
```

**场景 B：数据库工厂函数**

旧代码：
```go
func GetDB() *gorm.DB {
    return db
}
```

新代码：通过 Wire 注入 `*infra.Persistence`。

#### 3.2 迁移 Redis 连接

旧代码：
```go
var RedisClient *redis.Client
```

新代码：直接在需要 Redis 的 Provider 中创建并注入，或封装为独立的 Provider：
```go
func NewRedisClient(cfg *config.Config) (*redis.Client, error) {
    rdb := redis.NewClient(&redis.Options{
        Addr: fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port),
    })
    if err := rdb.Ping(context.Background()).Err(); err != nil {
        return nil, err
    }
    return rdb, nil
}
```


### 阶段 4：按模块重构业务代码

以 `user` 模块为例，展示完整的重构流程。

#### 4.1 迁移 Model

**场景 A：扁平 Model 目录**

旧代码：
```go
// models/user.go
package models

type User struct {
    ID       uint   `gorm:"primaryKey"`
    Username string `gorm:"unique"`
    Email    string
}
```

新代码：
```go
// internal/user/model/user.go
package model

type User struct {
    Model  // 嵌入基础 Model
    Username string `gorm:"type:varchar(50);uniqueIndex;not null" json:"username"`
    Email    string `gorm:"type:varchar(100);uniqueIndex;not null" json:"email"`
}

func (User) TableName() string {
    return "users"
}
```

**场景 B：Model 包含业务方法**

旧代码：
```go
type User struct {
    ID uint
}

func (u *User) IsActive() bool {
    return u.Status == "active"
}
```

新代码：
```go
// Model 只包含数据结构
type User struct {
    Model
    Status string
}

// 业务方法移到 Service 层
func (s *userService) IsUserActive(user *model.User) bool {
    return user.Status == "active"
}
```

#### 4.2 迁移 Repository

**场景 A：DAO 模式**

旧代码：
```go
// dao/user_dao.go
package dao

type UserDAO struct {
    db *gorm.DB
}

func NewUserDAO(db *gorm.DB) *UserDAO {
    return &UserDAO{db: db}
}

func (d *UserDAO) GetByID(id uint) (*models.User, error) {
    var user models.User
    err := d.db.First(&user, id).Error
    return &user, err
}
```

新代码：
```go
// internal/user/repository/user_repository.go
package repository

import (
    "context"
    "clomery/internal/infra"
    "clomery/internal/modules/user/model"
    "clomery/pkg/errorx"
    "gorm.io/gorm"
)

type UserRepository interface {
    GetByID(ctx context.Context, userID int64) (*model.User, error)
}

type userRepository struct {
    db *gorm.DB
}

func NewUserRepository(persistence *infra.Persistence) UserRepository {
    return &userRepository{db: persistence.DB}
}

func (r *userRepository) GetByID(ctx context.Context, userID int64) (*model.User, error) {
    var user model.User
    if err := r.db.WithContext(ctx).Where("id = ?", userID).First(&user).Error; err != nil {
        if err == gorm.ErrRecordNotFound {
            return nil, errorx.NewNotFound("用户不存在")
        }
        return nil, errorx.System(err)
    }
    return &user, nil
}
```

**关键变更**：
1. 定义接口 `UserRepository`
2. 实现使用私有结构体 `userRepository`
3. 通过 `NewUserRepository` 返回接口
4. 注入 `*infra.Persistence` 而不是 `*gorm.DB`
5. 所有方法接收 `context.Context`
6. 使用 `errorx` 包装错误


#### 4.3 迁移 Service

**场景 A：Service 直接操作数据库**

旧代码：
```go
// service/user_service.go
package service

type UserService struct {
    db *gorm.DB
}

func (s *UserService) GetUser(id uint) (*models.User, error) {
    var user models.User
    err := s.db.First(&user, id).Error
    return &user, err
}
```

新代码：
```go
// internal/user/service/user_service.go
package service

import (
    "context"
    v1 "clomery/api/user/v1"
    "clomery/internal/modules/user/model"
    "clomery/internal/modules/user/repository"
    "clomery/pkg/xid"
)

type userService struct {
    userRepo repository.UserRepository
}

func NewUserService(userRepo repository.UserRepository) v1.UserService {
    return &userService{userRepo: userRepo}
}

func (s *userService) GetUser(ctx context.Context, req *v1.GetUserReq) (*v1.User, error) {
    userID, err := xid.ParseID(req.ID)
    if err != nil {
        return nil, errorx.NewInvalidParameter("无效的用户ID")
    }
    
    user, err := s.userRepo.GetByID(ctx, userID)
    if err != nil {
        return nil, err
    }
    
    return &v1.User{
        ID:       xid.FormatID(user.ID),
        Username: user.Username,
        Email:    user.Email,
    }, nil
}
```

**关键变更**：
1. Service 实现 API 层定义的接口（`v1.UserService`）
2. 依赖 Repository 接口而不是直接操作数据库
3. 接收和返回 API 层定义的 DTO
4. 负责 PO ↔ DTO 转换
5. 使用 `xid` 包处理 ID 格式化

**场景 B：Service 包含事务逻辑**

旧代码：
```go
func (s *UserService) CreateUserWithProfile(user *User, profile *Profile) error {
    return s.db.Transaction(func(tx *gorm.DB) error {
        if err := tx.Create(user).Error; err != nil {
            return err
        }
        profile.UserID = user.ID
        return tx.Create(profile).Error
    })
}
```

新代码（使用 `TransactionManager`）：
```go
// 注入事务管理器
type userService struct {
    txManager database.TransactionManager
    userRepo  repository.UserRepository
    profileRepo repository.ProfileRepository
}

func (s *userService) CreateUserWithProfile(ctx context.Context, req *v1.CreateUserReq) (*v1.User, error) {
    user := &model.User{Username: req.Username, Email: req.Email}
    profile := &model.Profile{Bio: req.Bio}

    err := s.txManager.Transaction(ctx, func(txCtx context.Context) error {
        if err := s.userRepo.Create(txCtx, user); err != nil {
            return err
        }
        profile.UserID = user.ID
        return s.profileRepo.Create(txCtx, profile)
    })
    if err != nil {
        return nil, err
    }

    return toUserResp(user), nil
}
```

**注意**：事务通过 Context 传递，Repository 通过 GORM 插件自动获取事务连接，无需 `CreateWithTx` 等额外方法。详见 `12-TRANSACTION.md`。


#### 4.4 迁移 Handler/Controller

**场景 A：传统 Controller**

旧代码：
```go
// controller/user_controller.go
package controller

type UserController struct {
    userService *service.UserService
}

func (c *UserController) GetUser(ctx *gin.Context) {
    id := ctx.Param("id")
    user, err := c.userService.GetUser(id)
    if err != nil {
        ctx.JSON(500, gin.H{"error": err.Error()})
        return
    }
    ctx.JSON(200, user)
}
```

新代码分为两个文件：

**API 层 - Service 接口定义**：
```go
// api/user/v1/user_service.go
package v1

import (
    "context"
    "github.com/gin-gonic/gin"
)

// GetUserReq 获取用户请求
type GetUserReq struct {
    ID string `json:"id" validate:"required"`
}

// User 用户响应
type User struct {
    ID       string `json:"id,omitempty"`
    Username string `json:"username,omitempty"`
    Email    string `json:"email,omitempty"`
}

// UserService 用户服务接口
type UserService interface {
    GetUser(ctx context.Context, req *GetUserReq) (*User, error)
}

// RegisterUserRoutes 注册用户路由
func RegisterUserRoutes(v1Group *gin.RouterGroup, userService UserService) {
    h := NewUserHandler(userService)
    userGroup := v1Group.Group("/users")
    {
        userGroup.GET("/:id", h.GetUser)
    }
}
```

**API 层 - Handler 实现**：
```go
// api/user/v1/user_handler.go
package v1

import (
    "clomery/pkg/errorx"
    "clomery/pkg/logx"
    "clomery/pkg/response"
    "github.com/gin-gonic/gin"
)

type UserHandler struct {
    userService UserService
}

func NewUserHandler(userService UserService) *UserHandler {
    return &UserHandler{
        userService: userService,
    }
}

func (h *UserHandler) GetUser(c *gin.Context) {
    req := &GetUserReq{
        ID: c.Param("id"),
    }
    
    user, err := h.userService.GetUser(c, req)
    if err != nil {
        logx.G(c).
            WithError(err).
            Error("获取用户失败")
        response.Error(c.Writer, err)
        return
    }
    
    response.Success(c.Writer, user)
}
```

**关键变更**：
1. Handler 和 Service 接口定义在 `api/{module}/v1/`
2. Handler 不再注入 logger，使用 `logx.G(ctx)`
3. 使用 `response.Success/Error` 统一响应格式
4. DTO 定义在 API 层
5. 路由注册函数在 API 层

**场景 B：RESTful 路由**

旧代码：
```go
r.GET("/users/:id", controller.GetUser)
r.POST("/users", controller.CreateUser)
r.PUT("/users/:id", controller.UpdateUser)
r.DELETE("/users/:id", controller.DeleteUser)
```

新代码：
```go
// api/user/v1/user_service.go
func RegisterUserRoutes(v1Group *gin.RouterGroup, userService UserService) {
    h := NewUserHandler(userService)
    userGroup := v1Group.Group("/users")
    {
        userGroup.POST("", h.CreateUser)
        userGroup.GET("/:id", h.GetUser)
        userGroup.PUT("/:id", h.UpdateUser)
        userGroup.DELETE("/:id", h.DeleteUser)
        userGroup.GET("", h.ListUsers)
    }
}

// internal/app/backend.go（管理路由注册在 BackendApp.Bootstrap）
type BackendApp struct {
    cfg             *config.Config
    userModule      *user.Module
    middlewares     *middleware.Middlewares
    adminFileSystem web.AdminFileSystem

    modules []any
    server  *http.Server
}

func NewBackendApp(
    cfg *config.Config,
    userModule *user.Module,
    middlewares *middleware.Middlewares,
    adminFileSystem web.AdminFileSystem,
) *BackendApp {
    return &BackendApp{cfg: cfg, userModule: userModule,
        middlewares: middlewares, adminFileSystem: adminFileSystem}
}

func (a *BackendApp) Bootstrap(ctx context.Context) error {
    a.modules = []any{a.userModule}
    if err := bootstrapModules(ctx, a.modules); err != nil { return err }

    router := newGinEngine(a.cfg)
    router.Use(a.middlewares.Recovery, a.middlewares.Logger, a.middlewares.CORS,
        a.middlewares.Locale, a.middlewares.Authorize)

    v1Group := router.Group("/api/v1")
    v1user.RegisterUserRoutes(v1Group, a.userModule.UserService)

    mux := http.NewServeMux()
    mux.Handle("/api/", router)
    mux.Handle("/", http.FileServer(a.adminFileSystem))

    addr := fmt.Sprintf("%s:%d", a.cfg.Server.Backend.Host, a.cfg.Server.Backend.Port)
    a.server = &http.Server{Addr: addr, Handler: mux}
    return nil
}

// Run / Shutdown 省略，模式见 internal/app/backend.go；细节见 15-LIFECYCLE.md
```


#### 4.5 创建模块 Provider

```go
// internal/modules/user/provider.go
package user

import (
    "clomery/internal/modules/user/repository"
    "clomery/internal/modules/user/service"
    "github.com/google/wire"
)

var ProviderSet = wire.NewSet(
    // Repository
    repository.NewUserRepository,
    
    // Service
    service.NewUserService,
)
```

#### 4.6 更新总 Provider

```go
// internal/provider.go
package internal

import (
    "clomery/internal/infra"
    "clomery/internal/middleware"
    "clomery/internal/modules/user"
    "github.com/google/wire"
)

var ProviderSet = wire.NewSet(
    infra.ProviderSet,
    middleware.ProviderSet,
    user.ProviderSet,
)
```


### 阶段 5：配置 Wire 依赖注入

#### 5.1 创建 Wire 配置

```go
// internal/app/wire.go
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

var ServerProviderSet = wire.NewSet(
    database.NewLogger,
    config.ProviderSet,
    internal.ProviderSet,
    web.ProviderSet,
    NewFrontendApp,
    NewBackendApp,
)

var ScriptProviderSet = wire.NewSet(
    database.NewLogger,
    config.ProviderSet,
    internal.ProviderSet,
)

func InitializeServer(cfg *config.Config) (*Server, error) {
    wire.Build(ServerProviderSet, NewServer)
    return nil, nil
}
```

#### 5.2 生成 Wire 代码

```bash
# 安装 wire（如果未安装）
go install github.com/google/wire/cmd/wire@latest

# 生成 wire 代码
go generate ./...

# 或手动运行
go run -mod=mod github.com/google/wire/cmd/wire ./internal/app
```

#### 5.3 更新 main.go

```go
// main.go
package main

//go:generate go run -mod=mod github.com/google/wire/cmd/wire ./internal/app

import (
    "os"
    "clomery/cmd"
)

func main() {
    if err := cmd.Execute(); err != nil {
        os.Exit(1)
    }
}
```

#### 5.4 更新启动命令

```go
// cmd/server.go
package cmd

import (
    "fmt"
    "os"
    "clomery/config"
    "clomery/internal/app"
    "github.com/spf13/cobra"
)

var serverCmd = &cobra.Command{
    Use:   "server",
    Short: "启动 HTTP 服务器",
    Run:   runServer,
}

func init() {
    rootCmd.AddCommand(serverCmd)
}

func runServer(c *cobra.Command, args []string) {
    configPath := GetConfigPath(c)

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


### 阶段 6：迁移中间件

#### 6.1 统一中间件管理

旧代码：
```go
// middleware/logger.go
func Logger() gin.HandlerFunc {
    return func(c *gin.Context) {
        log.Println("request")
        c.Next()
    }
}

// main.go
r.Use(middleware.Logger())
r.Use(middleware.CORS())
```

新代码：
```go
// internal/middleware/middleware.go
package middleware

import "github.com/gin-gonic/gin"

type Middlewares struct {
    Recovery gin.HandlerFunc
    Logger   gin.HandlerFunc
    CORS     gin.HandlerFunc
}

func NewMiddlewares() *Middlewares {
    return &Middlewares{
        Recovery: Recovery(),
        Logger:   Logger(),
        CORS:     CORS(),
    }
}

// internal/middleware/logger.go
func Logger() gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        c.Next()
        
        logx.G(c).
            WithField("latency", time.Since(start)).
            WithField("status", c.Writer.Status()).
            Info("HTTP 请求")
    }
}

// internal/app/backend.go — 参见上文 BackendApp.Bootstrap 示例；
// 核心：中间件链和路由注册全部放进 Bootstrap，NewBackendApp 只存依赖。
```

#### 6.2 创建中间件 Provider

```go
// internal/middleware/provider.go
package middleware

import "github.com/google/wire"

var ProviderSet = wire.NewSet(
    NewMiddlewares,
)
```


## 常见场景

### 场景 1：MVC 架构迁移

**原始结构**：
```
project/
├── controllers/
│   └── user_controller.go
├── models/
│   └── user.go
├── services/
│   └── user_service.go
└── main.go
```

**迁移步骤**：
1. `models/user.go` → `internal/modules/user/model/user.go`
2. `services/user_service.go` → `internal/modules/user/service/user_service.go`
3. 创建 `internal/modules/user/repository/user_repository.go`（从 Service 中分离数据访问）
4. `controllers/user_controller.go` → `api/user/v1/user_handler.go` + `api/user/v1/user_service.go`

### 场景 2：分层架构迁移

**原始结构**：
```
project/
├── handler/
├── service/
├── dao/
├── model/
└── utils/
```

**迁移步骤**：
1. `model/` → `internal/modules/{module}/model/`（按模块拆分）
2. `dao/` → `internal/modules/{module}/repository/`
3. `service/` → `internal/modules/{module}/service/`
4. `handler/` → `api/{module}/v1/`
5. `utils/` → `pkg/`（公共工具）或 `internal/infra/`（基础设施）

### 场景 3：单体应用迁移

**原始结构**：
```
project/
├── api/
│   ├── user.go
│   ├── order.go
│   └── product.go
├── db/
│   └── db.go
└── main.go
```

**迁移步骤**：
1. 识别业务模块（user、order、product）
2. 为每个模块创建目录结构
3. 将 `api/user.go` 拆分为：
   - `internal/modules/user/model/`
   - `internal/modules/user/repository/`
   - `internal/modules/user/service/`
   - `api/user/v1/`
4. `db/db.go` → `internal/infra/persistence.go`

### 场景 4：微服务单体化

如果要将多个微服务合并为单体（使用模块化架构）：

```
user-service/     → internal/modules/user/
order-service/    → internal/modules/order/
product-service/  → internal/modules/product/
```

每个服务成为一个独立模块，保持模块间低耦合。


### 阶段 7：测试和验证

#### 7.1 编译检查

```bash
# 检查所有包是否可以编译
go build ./...

# 检查特定模块
go build ./internal/modules/user/...
go build ./api/user/v1/...
```

#### 7.2 运行测试

```bash
# 运行所有测试
go test ./...

# 运行特定模块测试
go test ./internal/modules/user/...
```

#### 7.3 启动服务

```bash
# 生成 Wire 代码
go generate ./...

# 启动服务
go run . server

# 或编译后运行
go build -o app .
./app server
```

#### 7.4 接口测试

```bash
# 测试用户接口（管理 API 在 Backend :8081）
curl -X POST http://localhost:8081/api/v1/users \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{"username":"test","email":"test@example.com","password":"123456"}'

curl http://localhost:8081/api/v1/users/1 \
  -H "Authorization: Bearer YOUR_TOKEN"

# 测试公开接口（Frontend :8080）
curl http://localhost:8080/api/v1/articles
```


### 阶段 8：错误管理迁移

#### 8.1 创建模块错误定义

在每个模块下创建 `errors` 目录，定义模块级别的错误实例：

```go
// internal/{module}/errors/errors.go
package errors

import "clomery/pkg/errorx"

// User 模块错误定义

// 用户相关错误
var (
    ErrUserNotFound      = errorx.NewNotFound("用户不存在")
    ErrUserAlreadyExists = errorx.NewConflict("用户已存在")
    ErrUsernameExists    = errorx.NewConflict("用户名已存在")
    ErrEmailExists       = errorx.NewConflict("邮箱已存在")
    ErrInvalidUserID     = errorx.NewInvalidParameter("无效的用户ID")
    ErrInvalidPassword   = errorx.NewInvalidParameter("密码错误")
)

// 角色相关错误
var (
    ErrRoleNotFound      = errorx.NewNotFound("角色不存在")
    ErrRoleAlreadyExists = errorx.NewConflict("角色名称已存在")
    ErrInvalidRoleID     = errorx.NewInvalidParameter("无效的角色ID")
)
```

#### 8.2 迁移错误使用

**Repository 层**：优先使用模块错误实例，系统错误使用 `errorx.System(err)`

旧代码：
```go
if err == gorm.ErrRecordNotFound {
    return nil, errorx.NewNotFound("用户不存在")
}
```

新代码：
```go
import usererrors "clomery/internal/modules/user/errors"

if err == gorm.ErrRecordNotFound {
    return nil, usererrors.ErrUserNotFound
}
```

**Service 层**：优先使用模块错误实例，需要动态信息时才使用 `errorx.NewXxx()` 函数

旧代码：
```go
if _, err := s.userRepo.GetByUsername(ctx, req.Username); err == nil {
    return nil, errorx.NewConflict("用户名已存在")
}
```

新代码：
```go
import usererrors "clomery/internal/modules/user/errors"

if _, err := s.userRepo.GetByUsername(ctx, req.Username); err == nil {
    return nil, usererrors.ErrUsernameExists
}
```

**Handler 层**：直接返回 Service 层的错误，由统一错误处理中间件处理

```go
user, err := h.userService.GetUser(c, req)
if err != nil {
    logx.G(c).WithError(err).Error("获取用户失败")
    response.Error(c.Writer, err)  // 统一错误处理
    return
}
```

#### 8.3 错误导入规范

使用别名导入避免包名冲突：

```go
import (
    usererrors "clomery/internal/modules/user/errors"
    ordererrors "clomery/internal/modules/order/errors"
)

// 使用模块错误
return usererrors.ErrUserNotFound
return ordererrors.ErrOrderNotFound
```

#### 8.4 创建错误文档

为每个模块创建 `errors/README.md` 说明错误使用方式：

```markdown
# User 模块错误定义

## 使用方式

### Repository 层
- 优先使用模块错误实例
- 系统错误使用 `errorx.System(err)`

### Service 层
- 优先使用模块错误实例
- 需要动态信息时使用 `errorx.NewXxx()` 函数

### 导入方式
\`\`\`go
import usererrors "clomery/internal/modules/user/errors"
\`\`\`
```


## 验证清单

### 代码结构

- [ ] 所有业务模块按 DDD 风格组织在 `internal/modules/{module}/`
- [ ] API 层代码在 `api/{module}/v1/`
- [ ] 基础设施代码在 `internal/infra/`
- [ ] 公共包在 `pkg/`
- [ ] 每个模块有自己的 `provider.go`
- [ ] 每个模块有自己的 `errors/` 目录

### 依赖注入

- [ ] 所有依赖通过 Wire 注入
- [ ] 没有全局变量（除了配置和日志）
- [ ] 所有构造函数返回接口
- [ ] Wire 代码已生成且无错误

### 接口设计

- [ ] Repository 定义了接口
- [ ] Service 实现了 API 层定义的接口
- [ ] 接口不使用 `I` 前缀
- [ ] 实现使用私有结构体

### 错误处理

- [ ] 每个模块有自己的 `errors/` 目录
- [ ] 模块错误使用 `Err` 前缀命名（如 `ErrUserNotFound`）
- [ ] Repository 层优先使用模块错误实例
- [ ] Service 层优先使用模块错误实例
- [ ] 系统错误使用 `errorx.System()` 包装
- [ ] Handler 层使用 `response.Error()` 统一响应
- [ ] 错误导入使用别名（如 `usererrors`）

### 日志记录

- [ ] 使用 `logx.G(ctx)` 获取日志实例
- [ ] 不再显式注入 logger
- [ ] 日志调用使用链式方法：`WithField().WithError().Info()`
- [ ] 没有直接使用 `logrus` 的代码

### 数据模型

- [ ] Model 使用 `int64` 类型的 ID
- [ ] DTO 使用 `string` 类型的 ID
- [ ] 使用 `xid.FormatID()` 和 `xid.ParseID()` 转换
- [ ] 状态字段使用字符串枚举

### Context 传递

- [ ] 所有方法接收 `context.Context`
- [ ] Handler 直接传递 `*gin.Context` 给 Service
- [ ] Repository 使用 `db.WithContext(ctx)`

### 配置管理

- [ ] 配置使用 Viper 加载
- [ ] 配置结构定义在 `config/config.go`
- [ ] 配置文件在 `config/config.yaml`


## 常见问题

### Q1: 重构过程中如何保证服务可用？

**A**: 采用渐进式重构策略：

1. **并行开发**：新旧代码共存
   ```
   project/
   ├── old/          # 旧代码
   ├── internal/     # 新代码
   └── main.go       # 根据配置选择使用新旧代码
   ```

2. **按模块重构**：一次重构一个模块
   - 先重构独立性强的模块（如 user）
   - 再重构依赖较多的模块（如 order）

3. **功能开关**：使用配置控制新旧代码
   ```go
   if cfg.UseNewArchitecture {
       // 使用新架构
   } else {
       // 使用旧架构
   }
   ```

### Q2: 如何处理循环依赖？

**A**: 遵循依赖规则：

1. **依赖方向**：Handler → Service → Repository → Infra
2. **接口隔离**：通过接口打破循环依赖
3. **事件驱动**：使用事件解耦模块间依赖

示例：
```go
// 错误：Service 之间相互依赖
type UserService struct {
    orderService *OrderService  // ❌
}

type OrderService struct {
    userService *UserService    // ❌
}

// 正确：通过接口依赖
type UserService struct {
    orderService OrderServiceInterface  // ✅
}

type OrderService struct {
    userService UserServiceInterface    // ✅
}
```

### Q3: 旧代码中的全局变量如何处理？

**A**: 逐步消除全局变量：

1. **数据库连接**：
   ```go
   // 旧代码
   var DB *gorm.DB
   
   // 新代码：通过 Persistence 注入
   func NewUserRepository(persistence *infra.Persistence) UserRepository {
       return &userRepository{db: persistence.DB}
   }
   ```

2. **配置**：
   ```go
   // 旧代码
   var Config *AppConfig
   
   // 新代码：通过参数传递
   func NewUserService(cfg *config.Config, repo UserRepository) UserService {
       return &userService{cfg: cfg, repo: repo}
   }
   ```

3. **Logger**：
   ```go
   // 旧代码
   var Logger *logrus.Logger
   
   // 新代码：使用全局日志函数
   logx.G(ctx).Info("message")
   ```

### Q4: 如何处理大量的 DTO 转换代码？

**A**: 使用辅助函数和工具：

1. **创建转换函数**：
   ```go
   // internal/user/service/mapper.go
   func toUserResp(user *model.User) *v1.User {
       return &v1.User{
           ID:       xid.FormatID(user.ID),
           Username: user.Username,
           Email:    user.Email,
       }
   }
   
   func toUserModel(req *v1.CreateUserReq) *model.User {
       return &model.User{
           Username: req.Username,
           Email:    req.Email,
       }
   }
   ```

2. **使用代码生成工具**（可选）：
   - [copier](https://github.com/jinzhu/copier)
   - [mapstructure](https://github.com/mitchellh/mapstructure)

### Q5: 事务如何处理？

**A**: 使用 `database.TransactionManager` 在 Service 层控制事务，Repository 通过 GORM 插件自动获取事务连接，无需额外方法：

```go
func (s *userService) CreateUserWithProfile(ctx context.Context, req *v1.CreateUserReq) (*v1.User, error) {
    user := &model.User{Username: req.Username}
    profile := &model.Profile{}

    err := s.txManager.Transaction(ctx, func(txCtx context.Context) error {
        if err := s.userRepo.Create(txCtx, user); err != nil {
            return err  // 自动回滚
        }
        profile.UserID = user.ID
        return s.profileRepo.Create(txCtx, profile)  // 返回 nil 自动提交
    })
    if err != nil {
        return nil, err
    }

    return toUserResp(user), nil
}
```

Repository 使用标准方法，无需 `CreateWithTx` 等变体，详见 `12-TRANSACTION.md`。

### Q6: 如何处理复杂的查询逻辑？

**A**: 在 Repository 层封装复杂查询：

```go
// internal/user/repository/user_repository.go
type UserRepository interface {
    // 简单查询
    GetByID(ctx context.Context, userID int64) (*model.User, error)
    
    // 复杂查询
    SearchUsers(ctx context.Context, filter *UserFilter) ([]*model.User, int64, error)
}

type UserFilter struct {
    Username string
    Email    string
    Status   string
    Page     int
    PageSize int
}

func (r *userRepository) SearchUsers(ctx context.Context, filter *UserFilter) ([]*model.User, int64, error) {
    query := r.db.WithContext(ctx).Model(&model.User{})
    
    // 动态构建查询条件
    if filter.Username != "" {
        query = query.Where("username LIKE ?", "%"+filter.Username+"%")
    }
    if filter.Email != "" {
        query = query.Where("email LIKE ?", "%"+filter.Email+"%")
    }
    if filter.Status != "" {
        query = query.Where("status = ?", filter.Status)
    }
    
    // 统计总数
    var total int64
    if err := query.Count(&total).Error; err != nil {
        return nil, 0, errorx.System(err)
    }
    
    // 分页查询
    var users []*model.User
    offset := (filter.Page - 1) * filter.PageSize
    if err := query.Offset(offset).Limit(filter.PageSize).Find(&users).Error; err != nil {
        return nil, 0, errorx.System(err)
    }
    
    return users, total, nil
}
```

### Q7: 如何处理文件上传等特殊场景？

**A**: 在 Handler 层处理文件，Service 层处理业务逻辑：

```go
// api/user/v1/user_handler.go
func (h *UserHandler) UploadAvatar(c *gin.Context) {
    // 接收文件
    file, err := c.FormFile("avatar")
    if err != nil {
        response.Error(c.Writer, errorx.InvalidParameter(err))
        return
    }
    
    // 保存文件
    filename := fmt.Sprintf("avatars/%s", file.Filename)
    if err := c.SaveUploadedFile(file, filename); err != nil {
        response.Error(c.Writer, errorx.System(err))
        return
    }
    
    // 调用 Service 更新用户头像
    userID := c.Param("id")
    req := &UpdateAvatarReq{
        ID:     userID,
        Avatar: filename,
    }
    
    user, err := h.userService.UpdateAvatar(c, req)
    if err != nil {
        response.Error(c.Writer, err)
        return
    }
    
    response.Success(c.Writer, user)
}
```

### Q8: 如何进行单元测试？

**A**: 使用 mock 进行单元测试：

```go
// internal/user/service/user_service_test.go
package service

import (
    "context"
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
)

// Mock Repository
type MockUserRepository struct {
    mock.Mock
}

func (m *MockUserRepository) GetByID(ctx context.Context, userID int64) (*model.User, error) {
    args := m.Called(ctx, userID)
    if args.Get(0) == nil {
        return nil, args.Error(1)
    }
    return args.Get(0).(*model.User), args.Error(1)
}

// 测试用例
func TestGetUser(t *testing.T) {
    // 创建 mock
    mockRepo := new(MockUserRepository)
    mockRepo.On("GetByID", mock.Anything, int64(1)).Return(&model.User{
        Model:    model.Model{ID: 1},
        Username: "test",
    }, nil)
    
    // 创建 service
    service := NewUserService(mockRepo)
    
    // 执行测试
    user, err := service.GetUser(context.Background(), &v1.GetUserReq{ID: "1"})
    
    // 断言
    assert.NoError(t, err)
    assert.Equal(t, "test", user.Username)
    mockRepo.AssertExpectations(t)
}
```


## 重构技巧

### 1. 使用 IDE 重构工具

- **GoLand/VSCode**：使用"重命名"、"移动"等重构功能
- **批量替换**：使用正则表达式批量修改导入路径

### 2. 编写迁移脚本

```bash
#!/bin/bash
# migrate.sh - 批量移动文件

# 迁移 Model
for file in models/*.go; do
    module=$(basename "$file" .go)
    mkdir -p "internal/$module/model"
    mv "$file" "internal/$module/model/"
done

# 迁移 Repository
for file in dao/*.go; do
    module=$(basename "$file" _dao.go)
    mkdir -p "internal/$module/repository"
    mv "$file" "internal/$module/repository/${module}_repository.go"
done
```

### 3. 使用 Git 分支策略

```bash
# 主分支
git checkout main

# 创建重构分支
git checkout -b refactor/module-user

# 完成一个模块后合并
git checkout main
git merge refactor/module-user

# 继续下一个模块
git checkout -b refactor/module-order
```

### 4. 保持向后兼容

在重构过程中，可以保留旧代码的兼容层：

```go
// 旧接口（标记为废弃）
// Deprecated: 使用 v1.UserService 代替
func GetUser(id uint) (*User, error) {
    // 调用新接口
    service := getNewUserService()
    return service.GetUser(context.Background(), &v1.GetUserReq{
        ID: xid.FormatID(int64(id)),
    })
}
```

### 5. 文档先行

在重构前，先更新文档：
1. 绘制新的架构图
2. 定义新的接口
3. 编写迁移计划
4. 团队评审

## 参考资源

### 相关文档

- [项目结构](02-PROJECT_STRUCTURE.md)
- [三层架构规范](03-ARCHITECTURE.md)
- [基础设施管理](04-EXTERNAL_MANAGEMENT.md)
- [命名规范](05-NAMING_CONVENTIONS.md)
- [错误处理规范](06-ERROR_HANDLING.md)
- [日志记录规范](07-LOGGING.md)
- [Wire 依赖注入](08-WIRE_DEPENDENCY_INJECTION.md)
- [开发流程](09-DEVELOPMENT_WORKFLOW.md)
- [代码示例](10-CODE_EXAMPLES.md)

### 工具推荐

- **Wire**：依赖注入代码生成
- **golangci-lint**：代码质量检查
- **goimports**：自动整理导入
- **mockery**：生成 mock 代码

### 学习资源

- [领域驱动设计（DDD）](https://domain-driven-design.org/)
- [Clean Architecture](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)
- [Go 项目布局](https://github.com/golang-standards/project-layout)

## 总结

重构是一个渐进的过程，不要试图一次性完成所有重构。建议：

1. **从简单模块开始**：选择依赖少、逻辑简单的模块作为试点
2. **保持小步快跑**：每次重构一个小功能，及时测试验证
3. **持续集成**：频繁合并代码，避免大规模冲突
4. **团队协作**：定期同步进度，统一编码规范
5. **文档同步**：及时更新文档，记录重构决策

重构完成后，你将获得：
- ✅ 清晰的模块化架构
- ✅ 易于测试和维护的代码
- ✅ 灵活的依赖注入机制
- ✅ 统一的错误处理和日志记录
- ✅ 可扩展的基础设施层

祝重构顺利！🎉
