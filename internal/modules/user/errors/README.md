# User 模块错误定义

本目录包含 user 模块的所有错误定义。

## 设计原则

1. **模块化**：每个业务模块管理自己的错误
2. **集中管理**：模块内所有错误定义在 `errors.go` 中
3. **语义化**：错误变量名清晰表达错误含义
4. **可复用**：错误实例可在模块内多处使用

## 错误分类

### 用户相关错误

```go
ErrUserNotFound      // 用户不存在
ErrUserAlreadyExists // 用户已存在
ErrUsernameExists    // 用户名已存在
ErrEmailExists       // 邮箱已存在
ErrInvalidUserID     // 无效的用户ID
ErrInvalidPassword   // 密码错误
ErrInvalidUserStatus // 无效的状态值
ErrCannotDeleteSystemRole // 系统角色不能删除
```

### 角色相关错误

```go
ErrRoleNotFound      // 角色不存在
ErrRoleAlreadyExists // 角色名称已存在
ErrInvalidRoleID     // 无效的角色ID
```

### 权限相关错误

```go
ErrPermissionNotFound // 权限不存在
```

### Token 相关错误

```go
ErrTokenNotFound // Token 不存在
ErrTokenExpired  // Token 已过期
ErrTokenInvalid  // Token 无效
```

## 使用方式

### Repository 层

```go
import (
    "clomery/internal/modules/user/errors"
)

func (r *userRepository) GetByID(ctx context.Context, userID int64) (*model.User, error) {
    var user model.User
    if err := r.db.WithContext(ctx).First(&user, userID).Error; err != nil {
        if err == gorm.ErrRecordNotFound {
            return nil, errors.ErrUserNotFound
        }
        return nil, errorx.System(err)
    }
    return &user, nil
}
```

### Service 层

```go
import (
    "clomery/internal/modules/user/errors"
)

func (s *userService) CreateUser(ctx context.Context, req *v1.CreateUserReq) (*v1.User, error) {
    // 检查用户名是否已存在
    _, err := s.userRepo.GetByUsername(ctx, req.Username)
    if err == nil {
        return nil, errors.ErrUsernameExists
    }
    
    // 检查邮箱是否已存在
    _, err = s.userRepo.GetByEmail(ctx, req.Email)
    if err == nil {
        return nil, errors.ErrEmailExists
    }
    
    // ...
}
```

## 添加新错误

当需要添加新的错误时：

1. 在 `errors.go` 中定义错误变量
2. 使用 `errorx` 包的函数创建错误实例
3. 在相应的代码中使用该错误变量

示例：

```go
// errors.go
var (
    ErrUserLocked = errorx.NewForbidden("用户已被锁定")
)

// user_service.go
func (s *userService) Login(ctx context.Context, req *v1.LoginReq) (*v1.LoginResp, error) {
    user, err := s.userRepo.GetByUsername(ctx, req.Username)
    if err != nil {
        return nil, err
    }
    
    if user.Status == "locked" {
        return nil, errors.ErrUserLocked
    }
    
    // ...
}
```

## 优势

1. **集中管理**：所有错误定义在一个文件中，易于查找和维护
2. **避免重复**：相同的错误信息只定义一次
3. **类型安全**：使用变量而不是字符串，编译时检查
4. **易于修改**：修改错误信息只需改一处
5. **便于测试**：可以直接比较错误变量

## 注意事项

1. **不要在错误变量中包含动态信息**
   ```go
   // ❌ 错误：包含动态信息
   var ErrUserNotFoundWithID = errorx.NewNotFound("用户 123 不存在")
   
   // ✅ 正确：使用通用错误
   var ErrUserNotFound = errorx.NewNotFound("用户不存在")
   ```

2. **需要动态信息时使用 errorx 函数**
   ```go
   // 需要包含具体信息时
   return errorx.NewNotFound(fmt.Sprintf("用户 %d 不存在", userID))
   ```

3. **保持错误信息简洁明了**
   ```go
   // ✅ 好的错误信息
   var ErrUserNotFound = errorx.NewNotFound("用户不存在")
   
   // ❌ 不好的错误信息
   var ErrUserNotFound = errorx.NewNotFound("在数据库中没有找到指定ID的用户记录")
   ```

4. **错误变量命名规范**
   - 使用 `Err` 前缀
   - 使用驼峰命名
   - 名称应清晰表达错误含义
