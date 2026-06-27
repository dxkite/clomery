# 错误处理规范

## 错误管理架构

项目采用**两级错误管理**：

1. **全局错误类型**（`pkg/errorx/`）：定义错误类型接口、`*Error` 富错误类型、创建与提取函数
2. **模块错误定义**（`internal/modules/{module}/errors/`）：定义模块特定的错误实例

### 架构图

```
pkg/errorx/                    # 全局错误类型
├── defs.go                    # 错误类型接口（marker interface）
├── impls.go                   # 错误类型实现（marker 载体）
├── error.go                   # *Error 富错误类型（模板、参数、扩展数据）
├── helpers.go                 # 创建函数、提取函数、HTTP 映射
├── is.go                      # 类型判断函数
└── wrap.go                    # 错误包装

pkg/response/                  # 统一响应
└── response.go                # Response{Code, Message, Data, Details}

pkg/validator/                 # 校验适配
├── validator.go               # gin 验证器配置（validate tag + json 字段名）
└── error.go                   # 校验错误 → errorx 转换

internal/modules/{module}/errors/   # 模块错误定义
└── errors.go                       # 模块错误实例
```

## 核心设计

### Marker Interface（错误分类）

通过 marker interface 标记错误类型，`IsXxx()` 函数沿 `Unwrap()` 链查找：

```go
// pkg/errorx/defs.go
type ErrNotFound interface {
    NotFound()
}

type ErrInvalidParameter interface {
    InvalidParameter()
}

type ErrConflict interface {
    Conflict()
}

type ErrUnauthorized interface {
    Unauthorized()
}

type ErrForbidden interface {
    Forbidden()
}

type ErrSystem interface {
    System()
}
```

### *Error 富错误类型

`*Error` 是核心错误类型，支持**错误码**、**消息模板**、**动态参数**、**扩展数据**：

```go
// pkg/errorx/error.go
type Error struct {
    typed    error          // 内部 typed error（携带 marker interface）
    code     string         // 自定义错误码，如 "file_too_large"
    template string         // 消息模板，{key} 占位符
    params   map[string]any // 模板参数
    details  any            // 扩展数据（序列化到响应 details 字段）
}

func (e *Error) Error() string   // 渲染模板，替换 {key} → 参数值
func (e *Error) Unwrap() error   // 返回内部 typed error（IsXxx() 兼容）
func (e *Error) Code() string    // 返回自定义错误码
func (e *Error) Details() any    // 返回扩展数据
func (e *Error) Params() map[string]any // 返回模板参数（i18n 翻译用）
```

**不可变构建器**（每次返回新副本，并发安全）：

| 方法 | 说明 |
|---|---|
| `WithCode(code string)` | 设置自定义错误码 |
| `WithParams(kvs ...any)` | 填充模板参数（key-value 交替） |
| `WithDetails(details any)` | 附加扩展数据 |
| `WithCause(cause error)` | 替换底层 cause（保留 marker 类型） |

## 错误创建

### NewXxx 创建函数

`NewXxx(msg string) *Error` 创建对应类型的错误，返回 `*Error` 支持链式调用：

```go
// 静态错误
errorx.NewNotFound("用户不存在")

// 带自定义错误码
errorx.NewNotFound("用户不存在").WithCode("user_not_found")

// 带消息模板 + 错误码
errorx.NewInvalidParameter("文件大小 {size} 超过限制 {limit}").WithCode("file_too_large")

// 包装已有错误为 typed error（保持 error 接口）
errorx.System(err)
errorx.NotFound(err)
errorx.InvalidParameter(err)
```

### 模板语法

消息模板使用 `{key}` 占位符，通过 `WithParams()` 填充：

```go
var ErrFileTooLarge = errorx.NewInvalidParameter("文件大小 {size} 超过限制 {limit}").
    WithCode("file_too_large")

// 使用时填充参数
return errors.ErrFileTooLarge.WithParams("size", "15MB", "limit", "5MB")
// → message: "文件大小 15MB 超过限制 5MB"
```

无参数时直接返回模板原文：

```go
var ErrUserNotFound = errorx.NewNotFound("用户不存在").WithCode("user_not_found")

return errors.ErrUserNotFound
// → message: "用户不存在"
```

## 模块错误定义

每个业务模块在 `errors/` 目录下定义错误实例：

```go
// internal/modules/user/errors/errors.go
package errors

import "clomery/pkg/errorx"

// 用户相关错误
var (
    ErrUserNotFound      = errorx.NewNotFound("用户不存在").WithCode("user_not_found")
    ErrUserAlreadyExists = errorx.NewConflict("用户已存在").WithCode("user_already_exists")
    ErrUsernameExists    = errorx.NewConflict("用户名已存在").WithCode("username_exists")
    ErrEmailExists       = errorx.NewConflict("邮箱已存在").WithCode("email_exists")
    ErrInvalidUserID     = errorx.NewInvalidParameter("无效的用户ID").WithCode("invalid_user_id")
    ErrInvalidPassword   = errorx.NewInvalidParameter("密码错误").WithCode("invalid_password")
)

// 角色相关错误
var (
    ErrRoleNotFound      = errorx.NewNotFound("角色不存在").WithCode("role_not_found")
    ErrRoleAlreadyExists = errorx.NewConflict("角色名称已存在").WithCode("role_already_exists")
)

// Token 相关错误
var (
    ErrTokenExpired = errorx.NewUnauthorized("Token 已过期").WithCode("token_expired")
    ErrTokenInvalid = errorx.NewUnauthorized("Token 无效").WithCode("token_invalid")
)
```

### 模块错误命名规范

- 使用 `Err` 前缀 + 驼峰命名
- 错误码使用 `snake_case`，语义清晰

```go
// 错误变量命名
var ErrUserNotFound = ...      // ✅
var UserNotFoundError = ...    // ❌

// 错误码命名
.WithCode("user_not_found")   // ✅
.WithCode("UserNotFound")     // ❌
.WithCode("error_1001")       // ❌ 避免数字码
```

## 错误使用规范

### Repository 层

使用模块错误实例，系统错误使用 `errorx.System()`：

```go
func (r *userRepository) GetByID(ctx context.Context, userID int64) (*model.User, error) {
    var user model.User
    if err := r.db.WithContext(ctx).Where("id = ?", userID).First(&user).Error; err != nil {
        if err == gorm.ErrRecordNotFound {
            return nil, errors.ErrUserNotFound
        }
        return nil, errorx.System(err)
    }
    return &user, nil
}
```

### Service 层

优先使用模块错误实例，需要动态信息时使用 `WithParams()` 或 `WithDetails()`：

```go
func (s *userService) CreateUser(ctx context.Context, req *CreateUserReq) (*User, error) {
    // 使用模块错误实例
    _, err := s.userRepo.GetByUsername(ctx, req.Username)
    if err == nil {
        return nil, errors.ErrUsernameExists
    }

    // 模板参数：动态消息
    if fileSize > maxSize {
        return nil, errors.ErrFileTooLarge.WithParams("size", humanize.Bytes(fileSize), "limit", humanize.Bytes(maxSize))
    }

    // 扩展数据：附加结构化信息
    return nil, errors.ErrFileTooLarge.
        WithParams("size", "15MB", "limit", "5MB").
        WithDetails(map[string]any{
            "max_size":    maxSize,
            "actual_size": fileSize,
        })
}
```

**使用 IsXxx 判断错误类型**：

```go
user, err := s.userRepo.GetByUsername(ctx, req.Username)
if err != nil {
    if errorx.IsNotFound(err) {
        return nil, errors.ErrInvalidPassword // 隐藏用户不存在信息
    }
    return nil, err
}
```

### Handler 层

统一使用 `response.Error()`，参数校验错误用 `validator.Error()` 适配。两者均接受 `context.Context` 参数以支持 i18n（详见 [14-I18N.md](14-I18N.md)）：

```go
import (
    "clomery/pkg/logx"
    "clomery/pkg/response"
    "clomery/pkg/validator"
)

func (h *UserHandler) CreateUser(c *gin.Context) {
    var req CreateUserReq
    if err := c.ShouldBindJSON(&req); err != nil {
        logx.G(c).WithError(err).Error("参数校验失败")
        response.Error(c, c.Writer, validator.Error(c, err))
        return
    }

    user, err := h.userService.CreateUser(c, &req)
    if err != nil {
        response.Error(c, c.Writer, err)
        return
    }

    response.Success(c.Writer, user)
}
```

### Validator 校验适配（pkg/validator）

`pkg/validator/` 负责两件事：

**1. 配置 gin 验证器**（`validator.go`）：

- 使用 `validate` tag（替代 gin 默认的 `binding` tag）
- 字段名取 `json` tag 值（校验错误报告 JSON 字段名而非 Go 字段名）

```go
// pkg/validator/validator.go
v.SetTagName("validate")
v.RegisterTagNameFunc(func(fld reflect.StructField) string {
    name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
    ...
})
```

**2. 校验错误转 errorx**（`error.go`）：

`validator.Error(ctx, err)` 将绑定/校验错误转为结构化 errorx 错误（支持 i18n）：

- `validator.ValidationErrors` → `*errorx.Error` code=`validation_failed`，details 包含字段级错误
- 其他绑定错误 → `errorx.InvalidParameter(err)` 保留原始 error chain

```go
// 校验失败时的响应示例
{
  "code": "validation_failed",
  "message": "参数校验失败",
  "details": [
    {"field": "username", "tag": "required", "message": "username为必填项"},
    {"field": "email", "tag": "email", "message": "email邮箱格式不正确"}
  ]
}
```

## 提取函数

从错误链中提取信息（沿 `Unwrap()` 链查找）：

| 函数 | 说明 | 回退 |
|---|---|---|
| `ErrorCode(err)` | 提取自定义错误码 | 回退到 `ErrorName(err)` |
| `ErrorName(err)` | 提取错误类型名称 | `"systemError"` |
| `ErrorParams(err)` | 提取模板参数 | `nil` |
| `ErrorDetails(err)` | 提取扩展数据 | `nil` |
| `HttpStatusCode(err)` | 提取 HTTP 状态码 | `500` |

```go
// Codeable / Detailable / Parameterizable 接口
type Codeable interface {
    Code() string
}

type Detailable interface {
    Details() any
}

type Parameterizable interface {
    Params() map[string]any
}
```

### WithDetails 独立函数

为任意 `error` 附加扩展数据（兼容非 `*Error` 类型）：

```go
// 为已有 error 附加 details
return errorx.WithDetails(errors.ErrUserNotFound, map[string]any{
    "user_id": req.ID,
})
```

## 统一响应格式

### Response 结构

```go
type Response struct {
    Code    string `json:"code"`
    Message string `json:"message"`
    Data    any    `json:"data,omitempty"`
    Details any    `json:"details,omitempty"`
}
```

### 成功响应

```json
{
  "code": "success",
  "message": "success",
  "data": { ... }
}
```

### 错误响应

无自定义码时回退到错误类型名称：

```json
{
  "code": "notFound",
  "message": "用户不存在"
}
```

有自定义码：

```json
{
  "code": "user_not_found",
  "message": "用户不存在"
}
```

有模板参数 + 扩展数据：

```json
{
  "code": "file_too_large",
  "message": "文件大小 15MB 超过限制 5MB",
  "details": {
    "max_size": 5242880,
    "actual_size": 15728640
  }
}
```

### 响应序列化流程

```
response.Error(ctx, w, err)
  ├── HttpStatusCode(err)   → HTTP 状态码（marker interface 匹配）
  ├── ErrorCode(err)        → 自定义 code（回退 ErrorName）
  ├── ErrorParams(err)      → 模板参数
  ├── i18n.T(ctx, code, params) → i18n 翻译（回退 err.Error()）
  └── ErrorDetails(err)     → 扩展数据（nil 时 JSON 不输出）
```

## HTTP 状态码映射

| 错误类型 | HTTP 状态码 | ErrorName |
|---|---|---|
| `ErrNotFound` | 404 | `notFound` |
| `ErrInvalidParameter` | 400 | `invalidParameter` |
| `ErrConflict` | 409 | `conflict` |
| `ErrUnauthorized` | 401 | `unauthorized` |
| `ErrForbidden` | 403 | `forbidden` |
| `ErrSystem` | 500 | `systemError` |
| `ErrUnavailable` | 503 | `serviceUnavailable` |
| `ErrNotModified` | 304 | `notModified` |
| `ErrNotImplemented` | 501 | `notImplementedError` |
| `ErrUnknown` | 500 | `systemError` |

## 错误处理原则

1. **Repository 层**：使用模块错误实例，系统错误用 `errorx.System(err)`
2. **Service 层**：优先模块错误实例，动态信息用 `WithParams()`/`WithDetails()`
3. **Handler 层**：统一 `response.Error(c, c.Writer, err)`，绑定/校验错误用 `validator.Error(c, err)` 适配
4. **禁止 panic**：所有错误必须返回 error
5. **日志记录**：在 Handler 层使用 `logx.G(c).WithError(err).Error("...")`
6. **i18n**：错误码即翻译 key，翻译文件位于 `locale/$LANG.yaml`（详见 [14-I18N.md](14-I18N.md)）

## 错误管理最佳实践

### 1. 使用模块错误实例

```go
// ✅ 定义错误实例，模块内复用
var ErrUserNotFound = errorx.NewNotFound("用户不存在").WithCode("user_not_found")

return errors.ErrUserNotFound

// ❌ 每次创建新实例
return errorx.NewNotFound("用户不存在")
```

### 2. 动态信息使用模板，不要硬编码

```go
// ✅ 模板 + WithParams
var ErrFileTooLarge = errorx.NewInvalidParameter("文件大小 {size} 超过限制 {limit}").
    WithCode("file_too_large")

return errors.ErrFileTooLarge.WithParams("size", "15MB", "limit", "5MB")

// ❌ fmt.Sprintf 临时创建
return errorx.NewInvalidParameter(fmt.Sprintf("文件大小 %s 超过限制 %s", size, limit))
```

### 3. 结构化数据使用 WithDetails

```go
// ✅ 扩展数据供客户端程序化处理
return errors.ErrFileTooLarge.
    WithParams("size", "15MB", "limit", "5MB").
    WithDetails(map[string]any{
        "max_size":    5242880,
        "actual_size": 15728640,
        "field":       "file",
    })
```

### 4. WithCause 包装底层错误

```go
// ✅ 保留模板/错误码，包装底层 cause 用于日志追踪
return errors.ErrUploadFailed.WithCause(s3Err)
```

### 5. 错误信息简洁面向用户

```go
// ✅ 简洁
var ErrUserNotFound = errorx.NewNotFound("用户不存在").WithCode("user_not_found")

// ❌ 冗长
var ErrUserNotFound = errorx.NewNotFound("在数据库中没有找到指定ID的用户记录")
```
