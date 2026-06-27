# 代码示例

## 项目概述

本项目是一个基于 Go 语言的 API 模板项目，使用了以下技术栈：
- **Web 框架**: Gin
- **ORM**: GORM
- **依赖注入**: Google Wire
- **配置管理**: Viper
- **日志**: 自定义 logx 包（封装 Logrus）
- **数据库**: MySQL
- **命令行**: Cobra

## 配置管理示例

### 配置结构

```go
// config/config.go
package config

// Config 应用配置结构
type Config struct {
    Server   ServerConfig   `yaml:"server"`
    Database DatabaseConfig `yaml:"database"`
    Log      LogConfig      `yaml:"log"`
    Redis    RedisConfig    `yaml:"redis"`
    Upload   UploadConfig   `yaml:"upload"`
    View     ViewConfig     `yaml:"view"`
}

// ServerConfig 服务器配置（双端口）
type ServerConfig struct {
    Mode     string         `yaml:"mode"` // debug, release, test
    Frontend ServerEndpoint `yaml:"frontend"`
    Backend  ServerEndpoint `yaml:"backend"`
}

// ServerEndpoint 服务端点配置
type ServerEndpoint struct {
    Host string `yaml:"host"`
    Port int    `yaml:"port"`
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
    Host            string `yaml:"host"`
    Port            int    `yaml:"port"`
    User            string `yaml:"user"`
    Password        string `yaml:"password"`
    DBName          string `yaml:"dbname"`
    Charset         string `yaml:"charset"`
    MaxIdleConns    int    `yaml:"max_idle_conns"`
    MaxOpenConns    int    `yaml:"max_open_conns"`
    ConnMaxLifetime int    `yaml:"conn_max_lifetime"`
}

// LogConfig 日志配置
type LogConfig struct {
    Level      string `yaml:"level"`
    Format     string `yaml:"format"`
    EnableFile bool   `yaml:"enable_file"`
    OutputDir  string `yaml:"output_dir"`
}

// LoadConfig 加载配置文件
func LoadConfig(path string) (*Config, error) {
    viper.SetConfigFile(path)
    viper.SetConfigType("yaml")

    if err := viper.ReadInConfig(); err != nil {
        return nil, err
    }

    var config Config
    if err := viper.Unmarshal(&config, func(dc *mapstructure.DecoderConfig) {
        dc.TagName = "yaml"
    }); err != nil {
        return nil, err
    }

    return &config, nil
}
```

## Model 示例

### User Model

```go
// internal/modules/user/model/user.go
package model

// User 用户模型（PO）
type User struct {
    ID       int64  `gorm:"primaryKey" json:"id"`
    Username string `gorm:"type:varchar(50);uniqueIndex;not null" json:"username"`
    Email    string `gorm:"type:varchar(100);uniqueIndex;not null" json:"email"`
    Password string `gorm:"type:varchar(255);not null" json:"-"`
    Nickname string `gorm:"type:varchar(50)" json:"nickname"`
    Avatar   string `gorm:"type:varchar(255)" json:"avatar"`
    Status   string `gorm:"type:varchar(20);default:'active'" json:"status"`
    RoleID   int64  `gorm:"column:role_id" json:"role_id"`
}

// TableName 指定表名
func (User) TableName() string {
    return "users"
}
```

## 错误处理示例

### 模块错误定义

```go
// internal/modules/user/errors/errors.go
package errors

import "clomery/pkg/errorx"

// 用户相关错误
var (
    ErrUserNotFound      = errorx.NewNotFound("用户不存在")
    ErrUsernameExists    = errorx.NewConflict("用户名已存在")
    ErrEmailExists       = errorx.NewConflict("邮箱已存在")
    ErrInvalidUserID     = errorx.NewInvalidParameter("无效的用户ID")
    ErrInvalidPassword   = errorx.NewInvalidParameter("密码错误")
    ErrInvalidUserStatus = errorx.NewInvalidParameter("无效的状态值")
)

// 角色相关错误
var (
    ErrRoleNotFound  = errorx.NewNotFound("角色不存在")
    ErrInvalidRoleID = errorx.NewInvalidParameter("无效的角色ID")
)

// Token 相关错误
var (
    ErrTokenExpired = errorx.NewUnauthorized("Token 已过期")
    ErrTokenInvalid = errorx.NewUnauthorized("Token 无效")
)
```

## Repository 示例

```go
// internal/modules/user/repository/user_repository.go
package repository

import (
    "context"
    "clomery/internal/infra"
    usererrors "clomery/internal/modules/user/errors"
    "clomery/internal/modules/user/model"
    "clomery/pkg/errorx"
    "gorm.io/gorm"
)

// UserRepository 用户仓储接口
type UserRepository interface {
    Create(ctx context.Context, user *model.User) error
    GetByID(ctx context.Context, userID int64) (*model.User, error)
    GetByUsername(ctx context.Context, username string) (*model.User, error)
    GetByEmail(ctx context.Context, email string) (*model.User, error)
    Update(ctx context.Context, user *model.User) error
    Delete(ctx context.Context, userID int64) error
    List(ctx context.Context, offset, limit int) ([]*model.User, int64, error)
}

// userRepository 用户仓储实现
type userRepository struct {
    db *gorm.DB
}

// NewUserRepository 创建用户仓储
func NewUserRepository(persistence *infra.Persistence) UserRepository {
    return &userRepository{db: persistence.DB}
}

// Create 创建用户
func (r *userRepository) Create(ctx context.Context, user *model.User) error {
    if err := r.db.WithContext(ctx).Create(user).Error; err != nil {
        return errorx.System(err)
    }
    return nil
}

// GetByID 根据ID获取用户
func (r *userRepository) GetByID(ctx context.Context, userID int64) (*model.User, error) {
    var user model.User
    if err := r.db.WithContext(ctx).Where("id = ?", userID).First(&user).Error; err != nil {
        if err == gorm.ErrRecordNotFound {
            return nil, usererrors.ErrUserNotFound
        }
        return nil, errorx.System(err)
    }
    return &user, nil
}

// Update 更新用户
func (r *userRepository) Update(ctx context.Context, user *model.User) error {
    if err := r.db.WithContext(ctx).Save(user).Error; err != nil {
        return errorx.System(err)
    }
    return nil
}

// Delete 删除用户（软删除）
func (r *userRepository) Delete(ctx context.Context, userID int64) error {
    if err := r.db.WithContext(ctx).Delete(&model.User{}, userID).Error; err != nil {
        return errorx.System(err)
    }
    return nil
}

// List 获取用户列表
func (r *userRepository) List(ctx context.Context, offset, limit int) ([]*model.User, int64, error) {
    var users []*model.User
    var total int64

    if err := r.db.WithContext(ctx).Model(&model.User{}).Count(&total).Error; err != nil {
        return nil, 0, errorx.System(err)
    }

    if err := r.db.WithContext(ctx).Offset(offset).Limit(limit).Find(&users).Error; err != nil {
        return nil, 0, errorx.System(err)
    }

    return users, total, nil
}
```

## Service 示例

### User Service 接口定义（API 层）

```go
// api/user/v1/types.go（DTO 部分）
package v1

// CreateUserReq 创建用户请求
type CreateUserReq struct {
    Username string  `json:"username" validate:"required,min=3,max=50"`
    Email    string  `json:"email" validate:"required,email"`
    Password string  `json:"password" validate:"required,min=6"`
    Nickname string  `json:"nickname,omitempty" validate:"omitempty,max=50"`
    RoleID   string  `json:"role_id,omitempty"`
    Status   *string `json:"status,omitempty" validate:"omitempty,oneof=active disabled"`
}

// User 用户响应 DTO
type User struct {
    ID          string        `json:"id,omitempty"`
    Username    string        `json:"username,omitempty"`
    Email       string        `json:"email,omitempty"`
    Nickname    string        `json:"nickname,omitempty"`
    Avatar      string        `json:"avatar,omitempty"`
    Status      string        `json:"status,omitempty"`
    Permissions []*Permission `json:"permissions,omitempty"`
    Session     *Session      `json:"session,omitempty"`
}
```

```go
// api/user/v1/user_service.go（接口定义）
package v1

import "context"

// UserService 用户服务接口
type UserService interface {
    CreateUser(ctx context.Context, req *CreateUserReq) (*User, error)
    GetUser(ctx context.Context, req *GetUserReq) (*User, error)
    UpdateUser(ctx context.Context, req *UpdateUserReq) (*User, error)
    DeleteUser(ctx context.Context, req *DeleteUserReq) error
    ListUsers(ctx context.Context, req *ListUsersReq) (*ListUsersResp, error)
}
```

```go
// api/user/v1/user_handler.go（路由注册）
package v1

import "github.com/gin-gonic/gin"

// RegisterUserRoutes 注册用户路由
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
```

### User Service 实现

```go
// internal/modules/user/service/user_service.go
package service

import (
    "context"
    v1 "clomery/api/user/v1"
    usererrors "clomery/internal/modules/user/errors"
    "clomery/internal/modules/user/model"
    "clomery/internal/modules/user/repository"
    "clomery/pkg/errorx"
    "clomery/pkg/xid"
)

// userService 用户服务实现
type userService struct {
    userRepo repository.UserRepository
    roleRepo repository.RoleRepository
}

// NewUserService 创建用户服务
func NewUserService(userRepo repository.UserRepository, roleRepo repository.RoleRepository) v1.UserService {
    return &userService{userRepo: userRepo, roleRepo: roleRepo}
}

// CreateUser 创建用户
func (s *userService) CreateUser(ctx context.Context, req *v1.CreateUserReq) (*v1.User, error) {
    _, err := s.userRepo.GetByUsername(ctx, req.Username)
    if err == nil {
        return nil, usererrors.ErrUsernameExists
    }

    _, err = s.userRepo.GetByEmail(ctx, req.Email)
    if err == nil {
        return nil, usererrors.ErrEmailExists
    }

    password, err := HashPassword(req.Password)
    if err != nil {
        return nil, errorx.System(err)
    }

    user := &model.User{
        ID:       xid.NewInt64(),
        Username: req.Username,
        Email:    req.Email,
        Password: password,
        Nickname: req.Nickname,
        Status:   v1.UserStatusActive,
    }

    if err := s.userRepo.Create(ctx, user); err != nil {
        return nil, err
    }

    return &v1.User{
        ID:       xid.FormatID(user.ID),
        Username: user.Username,
        Email:    user.Email,
        Nickname: user.Nickname,
        Status:   user.Status,
    }, nil
}

// GetUser 根据 ID 获取用户
func (s *userService) GetUser(ctx context.Context, req *v1.GetUserReq) (*v1.User, error) {
    userID, err := xid.ParseID(req.ID)
    if err != nil {
        return nil, usererrors.ErrInvalidUserID
    }

    user, err := s.userRepo.GetByID(ctx, userID)
    if err != nil {
        return nil, err
    }

    return &v1.User{
        ID:       xid.FormatID(user.ID),
        Username: user.Username,
        Email:    user.Email,
        Nickname: user.Nickname,
        Avatar:   user.Avatar,
        Status:   user.Status,
    }, nil
}
```

## Handler 示例

### User Handler

```go
// api/user/v1/user_handler.go
package v1

import (
    "clomery/pkg/errorx"
    "clomery/pkg/logx"
    "clomery/pkg/response"
    "github.com/gin-gonic/gin"
)

// UserHandler 用户处理器
type UserHandler struct {
    userService UserService
}

// NewUserHandler 创建用户处理器
func NewUserHandler(userService UserService) *UserHandler {
    return &UserHandler{userService: userService}
}

// CreateUser 创建用户
func (h *UserHandler) CreateUser(c *gin.Context) {
    var req CreateUserReq
    if err := c.ShouldBindJSON(&req); err != nil {
        logx.G(c).WithError(err).Error("参数校验失败")
        response.Error(c.Writer, errorx.InvalidParameter(err))
        return
    }

    user, err := h.userService.CreateUser(c, &req)
    if err != nil {
        response.Error(c.Writer, err)
        return
    }

    response.Success(c.Writer, user)
}

// GetUser 获取用户详情
func (h *UserHandler) GetUser(c *gin.Context) {
    req := &GetUserReq{ID: c.Param("id")}

    user, err := h.userService.GetUser(c, req)
    if err != nil {
        logx.G(c).WithError(err).Error("获取用户失败")
        response.Error(c.Writer, err)
        return
    }

    response.Success(c.Writer, user)
}

// UpdateUser 更新用户
func (h *UserHandler) UpdateUser(c *gin.Context) {
    var req UpdateUserReq
    if err := c.ShouldBindJSON(&req); err != nil {
        logx.G(c).WithError(err).Error("参数校验失败")
        response.Error(c.Writer, errorx.InvalidParameter(err))
        return
    }
    req.ID = c.Param("id")

    user, err := h.userService.UpdateUser(c, &req)
    if err != nil {
        logx.G(c).WithError(err).Error("更新用户失败")
        response.Error(c.Writer, err)
        return
    }

    response.Success(c.Writer, user)
}

// DeleteUser 删除用户
func (h *UserHandler) DeleteUser(c *gin.Context) {
    req := &DeleteUserReq{ID: c.Param("id")}

    if err := h.userService.DeleteUser(c, req); err != nil {
        logx.G(c).WithError(err).Error("删除用户失败")
        response.Error(c.Writer, err)
        return
    }

    response.Success(c.Writer, nil)
}

// ListUsers 获取用户列表
func (h *UserHandler) ListUsers(c *gin.Context) {
    var req ListUsersReq
    if err := c.ShouldBindQuery(&req); err != nil {
        logx.G(c).WithError(err).Error("参数校验失败")
        response.Error(c.Writer, errorx.InvalidParameter(err))
        return
    }

    resp, err := h.userService.ListUsers(c, &req)
    if err != nil {
        logx.G(c).WithError(err).Error("获取用户列表失败")
        response.Error(c.Writer, err)
        return
    }

    response.Success(c.Writer, resp)
}
```

## 统一响应封装示例

```go
// pkg/response/response.go
package response

import (
    "encoding/json"
    "clomery/pkg/errorx"
    "net/http"
)

// Response 统一响应结构
type Response struct {
    Code    string      `json:"code"`
    Message string      `json:"message"`
    Data    interface{} `json:"data,omitempty"`
}

// Success 成功响应
func Success(w http.ResponseWriter, data interface{}) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    json.NewEncoder(w).Encode(Response{
        Code:    "success",
        Message: "success",
        Data:    data,
    })
}

// Error 错误响应（自动根据 errorx 类型映射 HTTP 状态码）
func Error(w http.ResponseWriter, err error) {
    status := errorx.HttpStatusCode(err)
    name := errorx.ErrorName(err)
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(Response{
        Code:    name,
        Message: err.Error(),
    })
}
```

## 依赖注入示例

### 模块 Provider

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
    repository.NewUserRepository,
    repository.NewTokenRepository,
    repository.NewRoleRepository,
    service.NewUserService,
    service.NewAuthService,
    service.NewRoleService,
    service.NewPermissionService,
    service.NewTokenValidator,
    service.NewAPIRoleService,
    service.NewAPIAuthService,
    NewModule,
)

type Module struct {
    UserService v1.UserService
    AuthService v1.AuthService
    RoleService v1.RoleService
}

func NewModule(userService v1.UserService, authService v1.AuthService, roleService v1.RoleService) *Module {
    return &Module{
        UserService: userService,
        AuthService: authService,
        RoleService: roleService,
    }
}
```

### Wire 主配置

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

func InitializeServer(cfg *config.Config) (*Server, error) {
    wire.Build(ServerProviderSet, NewServer)
    return nil, nil
}
```

## 中间件示例

### 日志中间件

```go
// internal/middleware/logger.go
package middleware

import (
    "time"
    "clomery/pkg/logx"
    "github.com/gin-gonic/gin"
)

func Logger() gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        path := c.Request.URL.Path

        c.Next()

        logx.G(c).
            WithField("status", c.Writer.Status()).
            WithField("latency", time.Since(start)).
            WithField("method", c.Request.Method).
            WithField("path", path).
            Info("HTTP 请求")
    }
}
```

## 事务管理示例

事务通过 `pkg/database.TransactionManager` 接口统一管理，Service 层在需要跨多个 Repository 操作时使用。

```go
// internal/modules/article/service/admin_api_service.go
package service

import (
    "context"
    v1 "clomery/api/article/v1"
    "clomery/internal/modules/article/model"
    "clomery/internal/modules/article/repository"
    "clomery/pkg/database"
    "clomery/pkg/xid"
)

type adminAPIService struct {
    txManager    database.TransactionManager
    articleRepo  repository.ArticleRepository
    tagRepo      repository.TagRepository
}

// CreateArticle 创建文章（使用事务）
func (s *adminAPIService) CreateArticle(ctx context.Context, req *v1.CreateArticleReq) (*v1.AdminArticle, error) {
    var created *model.Article

    err := s.txManager.Transaction(ctx, func(txCtx context.Context) error {
        article := &model.Article{Title: req.Title, Content: req.Content}
        if err := s.articleRepo.Create(txCtx, article); err != nil {
            return err
        }

        if len(req.TagIDs) > 0 {
            tagIDs := parseTagIDs(req.TagIDs)
            if err := s.articleRepo.AddTags(txCtx, article.ID, tagIDs); err != nil {
                return err
            }
        }

        created = article
        return nil
    })

    if err != nil {
        return nil, err
    }

    return toAdminArticle(created), nil
}
```

**关键规则**：
- 事务回调中必须使用 `txCtx`，而非外层 `ctx`
- 返回 `error` 自动回滚，返回 `nil` 自动提交
- 单个 Repository 操作无需事务，直接调用即可

详细文档请参考：[事务管理规范](12-TRANSACTION.md)
