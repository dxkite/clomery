# 日志记录规范

## 严格禁止

❌ **禁止**直接使用 `logrus.Info/Error` 等：

```go
logrus.Info("消息")  // 错误！
logrus.Error("错误") // 错误！
```

❌ **禁止**显式注入 `logx.Logger`：

```go
// 错误！不要显式注入 logger
func NewUserHandler(service UserService, logger logx.Logger) *UserHandler {
    return &UserHandler{
        userService: service,
        logger:      logger,
    }
}
```

## 正确方式

✅ **必须**使用全局日志函数 `logx.G(ctx)` 获取日志实例：

```go
// ✅ 正确：不注入 logger，直接使用 logx.G
func NewUserHandler(service UserService) *UserHandler {
    return &UserHandler{
        userService: service,
    }
}

// 使用时通过 logx.G(ctx) 获取日志实例
func (h *UserHandler) CreateUser(c *gin.Context) {
    logx.G(c).
        WithField("user_id", userID).
        WithError(err).
        Error("创建用户失败")
}
```

## 各层日志使用

### Handler 层（api/v1/）

使用 `logx.G(c)` 获取日志实例：

```go
func (h *UserHandler) CreateUser(c *gin.Context) {
    logx.G(c).
        WithField("user_id", userID).
        WithError(err).
        Error("创建用户失败")
}
```

### Service 层

使用 `logx.G(ctx)` 获取日志实例：

```go
func (s *userService) CreateUser(ctx context.Context, req *v1.CreateUserReq) (*v1.User, error) {
    logx.G(ctx).
        WithField("username", req.Username).
        Info("开始创建用户")
    
    // ...
    
    logx.G(ctx).
        WithField("user_id", user.ID).
        Info("用户创建成功")
    
    return toUserResp(user), nil
}
```

### Repository 层

使用 `logx.G(ctx)` 获取日志实例：

```go
func (r *articleRepository) GetByID(ctx context.Context, id int64) (*model.Article, error) {
    var article model.Article
    if err := r.db.WithContext(ctx).First(&article, id).Error; err != nil {
        logx.G(ctx).
            WithField("article_id", id).
            WithError(err).
            Error("查询文章失败")
        return nil, errorx.System(err)
    }
    return &article, nil
}
```

## 日志级别

- `Debug`: 调试信息（请求参数、响应数据）
- `Info`: 重要操作（创建成功、更新成功）
- `Warn`: 警告信息（性能问题、即将过期）
- `Error`: 错误信息（**必须包含 `err` 字段**）

## 日志字段规范

使用 `WithField` 和 `WithFields` 添加结构化数据：

```go
// 单个字段
logx.G(ctx).
    WithField("user_id", userID).
    Info("用户登录成功")

// 多个字段
logx.G(ctx).
    WithFields(map[string]any{
        "user_id":  userID,
        "username": username,
        "ip":       c.ClientIP(),
    }).
    Info("用户操作记录")
```

## 必须包含的字段

### 错误日志

- `err`: 错误对象
- 相关业务标识（如 `user_id`、`order_id`）

```go
logx.G(ctx).
    WithError(err).
    WithField("user_id", userID).
    Error("操作失败")
```

### 信息日志

- 相关业务标识
- 关键操作参数

```go
logx.G(ctx).
    WithField("user_id", userID).
    WithField("action", "login").
    Info("用户登录")
```

## logx 全局日志

### 初始化全局日志

在程序启动时初始化全局日志实例：

```go
// cmd/server.go
func runServer(c *cobra.Command, args []string) {
    cfg, err := config.LoadConfig(configPath)
    if err != nil {
        fmt.Printf("加载配置失败: %v\n", err)
        os.Exit(1)
    }

    // 初始化全局日志
    if err := app.InitializeGlobalLogger(cfg); err != nil {
        fmt.Printf("初始化全局日志失败: %v\n", err)
        os.Exit(1)
    }

    // ...
}
```

### 使用全局日志函数 `logx.G`

`logx.G` 是获取日志实例的快捷函数：

```go
// 定义在 pkg/logx/default.go
func GetLogger(ctx context.Context) Entry {
    return Default.WithContext(ctx)
}

var G = GetLogger
```

### logx.Entry 接口

`logx.Entry` 接口定义在 `pkg/logx/wrap.go` 中：

```go
type Entry interface {
    Trace(args ...interface{})
    Debug(args ...interface{})
    Info(args ...interface{})
    Warn(args ...interface{})
    Error(args ...interface{})
    
    Tracef(format string, args ...interface{})
    Debugf(format string, args ...interface{})
    Infof(format string, args ...interface{})
    Warnf(format string, args ...interface{})
    Errorf(format string, args ...interface{})
    
    WithField(key string, value interface{}) Entry
    WithFields(fields map[string]any) Entry
    WithError(err error) Entry
    WithContext(ctx context.Context) Entry
}
```

## 关键约束

- **禁止显式注入 `logx.Logger`，统一使用 `logx.G(ctx)` 获取日志实例**
- **禁止任何形式的 `logrus.xx` 直接调用**
- **禁止在任何地方暴露 `logrus` 类型**
- **必须使用 `logx.G(ctx).WithField().WithError()` 链式调用**
- **所有日志调用必须传入 `context.Context`**

