# 命名规范

## 文件命名

- 文件名一律小写蛇形：`user_handler.go`、`user_service.go`、`user_repository.go`
- 测试文件以 `_test.go` 结尾：`user_handler_test.go`
- 每个聚合根一个文件

### 文件位置

- 契约 DTO（对外 + 跨模块共享）：`api/{module}/v1/types.go`（管理端：`admin_types.go`）
- Service 接口定义：`api/{module}/v1/service.go`（管理端：`admin_service.go`）
- Handler 实现 + 路由注册：`api/{module}/v1/handler.go`（管理端：`admin_handler.go`）
- Service 实现：`internal/modules/{module}/service/user_service.go`
- Repository：`internal/modules/{module}/repository/user_repository.go`
- Model（PO）：`internal/modules/{module}/model/user.go`
- 内部 DTO（模块内部交互，仅模块内使用）：`internal/modules/{module}/dto/`

## 接口命名

**接口不使用 `I` 前缀**：使用 `UserService`、`UserRepository`（**不是** `IUserService`、`IUserRepository`）

```go
// ✅ 正确：接口不使用 I 前缀
type UserService interface {
    CreateUser(ctx context.Context, req *CreateUserReq) (*User, error)
}

type UserRepository interface {
    Create(ctx context.Context, user *model.User) error
}

// ❌ 错误：不要使用 I 前缀
type IUserService interface { ... }
type IUserRepository interface { ... }
```

## 实现命名

实现使用私有结构体（小写开头）：

```go
// ✅ 正确：实现使用私有结构体
type userService struct {
    userRepo UserRepository
}

func NewUserService(repo UserRepository) UserService {
    return &userService{userRepo: repo}
}

type userRepository struct {
    db *gorm.DB
}

func NewUserRepository(persistence *infra.Persistence) UserRepository {
    return &userRepository{db: persistence.DB}
}
```

## 变量命名

- 包内私有变量：小写开头 `userRepo`
- 导出变量：大写开头 `UserHandler`
- 常量：全大写蛇形 `USER_STATUS_ACTIVE` 或驼峰 `UserStatusActive`

## 数据库与 JSON

### 数据库字段

- 使用小写蛇形：`user_name`、`created_at`
- 使用 `gorm` 标签显式指定

```go
type User struct {
    Username string `gorm:"type:varchar(50);uniqueIndex;not null" json:"username"`
    Email    string `gorm:"type:varchar(100);uniqueIndex;not null" json:"email"`
}
```

### JSON 字段

- 使用小写驼峰：`userName`、`createdAt`
- 使用 `json` 标签显式指定
- 响应 DTO 中使用 `omitempty`

```go
type User struct {
    ID        string `json:"id,omitempty"`
    Username  string `json:"username,omitempty"`
    Email     string `json:"email,omitempty"`
}
```

## ID 格式化规范

- **数据库模型（PO）中的 ID 使用 `int64` 类型**
- **响应 DTO 中的 ID 必须使用 `string` 类型**
- 使用 `pkg/xid.FormatID()` 将 `int64` ID 格式化为字符串
- 使用 `pkg/xid.ParseID()` 将字符串 ID 解析为 `int64`

```go
// Model (PO)
type User struct {
    ID int64 `gorm:"primaryKey;autoIncrement" json:"id"`
    // ...
}

// Response DTO
type User struct {
    ID string `json:"id,omitempty"`  // 使用 string
    // ...
}

// 转换
user := &User{
    ID: xid.FormatID(userModel.ID),  // int64 -> string
}
```

## 状态枚举规范

**状态字段必须使用字面量枚举**，不允许使用数字：

```go
// ✅ 正确：使用字面量（定义在 api/{module}/v1/ 中）
const (
    UserStatusActive   = "active"
    UserStatusDisabled = "disabled"
)

type User struct {
    Status string `gorm:"type:varchar(20);default:'active'" json:"status"`
}

// ❌ 错误：不要使用数字
const (
    UserStatusActive   = 1
    UserStatusDisabled = 2
)
```

状态枚举定义在 `api/{module}/v1/` 的 Service 接口文件中。

## 模块命名

- 模块目录使用小写单数：`user`、`order`、`product`（不是 `users`、`orders`）
- API 路径使用复数：`/api/v1/users`、`/api/v1/orders`

