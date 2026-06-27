# 基础设施管理规范（Infra 层）

## Infra 层设计

基础设施依赖统一在 `internal/infra/` 目录下管理，包括：

- **Persistence（持久化层）**：数据库连接管理
- **Cache（缓存层）**：Redis 等缓存服务
- **Client（客户端层）**：HTTP/gRPC 外部服务客户端
- **其他基础设施**：消息队列、对象存储等

### Persistence 持久化层

```go
// Persistence 持久化层
type Persistence struct {
    DB *gorm.DB  // 数据库连接
    // 可扩展：多数据库连接
    // ReadDB  *gorm.DB  // 读库
    // WriteDB *gorm.DB  // 写库
}
```

### Cache 缓存层（可选）

```go
// Cache 缓存层
type Cache struct {
    Redis redis.Client  // Redis 客户端
    // 可扩展：其他缓存
}
```

### Client 客户端层（可选）

```go
// Client 外部服务客户端
type Client struct {
    PostmanEcho PostmanEchoClient  // HTTP 客户端示例
    // 可扩展：其他外部服务
    // UserService UserServiceClient  // gRPC 客户端示例
}
```

## 目录结构

```
internal/infra/
├── persistence.go      # 持久化层（数据库）
├── transaction.go      # 事务管理器
├── storage.go          # 存储驱动工厂
├── slug.go             # Slug 生成器
├── storage/            # 存储驱动实现
│   ├── types.go        # StorageDriver 接口定义
│   ├── local.go        # 本地存储驱动
│   ├── s3.go           # S3 存储驱动（支持 AWS/MinIO/OSS/COS）
│   ├── storage.go      # 公共工具函数
│   └── errors.go       # 存储错误定义
└── provider.go         # Wire 依赖注入提供者
```

## 实现规范

### 1. Persistence 持久化层（`persistence.go`）

```go
package infra

import (
    "fmt"
    "time"
    "clomery/config"
    "gorm.io/driver/mysql"
    "gorm.io/gorm"
    gormLogger "gorm.io/gorm/logger"
)

// Persistence 持久化层
type Persistence struct {
    DB *gorm.DB  // 数据库连接
}

// NewPersistence 创建持久化层实例
func NewPersistence(cfg *config.Config, gormLog gormLogger.Interface) (*Persistence, error) {
    db, err := newDB(cfg, gormLog)
    if err != nil {
        return nil, err
    }

    return &Persistence{
        DB: db,
    }, nil
}

// newDB 创建数据库连接
func newDB(cfg *config.Config, log gormLogger.Interface) (*gorm.DB, error) {
    dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Local",
        cfg.Database.User,
        cfg.Database.Password,
        cfg.Database.Host,
        cfg.Database.Port,
        cfg.Database.DBName,
        cfg.Database.Charset,
    )

    db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
        Logger: log,
    })
    if err != nil {
        return nil, err
    }

    sqlDB, err := db.DB()
    if err != nil {
        return nil, err
    }

    sqlDB.SetMaxIdleConns(cfg.Database.MaxIdleConns)
    sqlDB.SetMaxOpenConns(cfg.Database.MaxOpenConns)
    sqlDB.SetConnMaxLifetime(time.Duration(cfg.Database.ConnMaxLifetime) * time.Second)

    return db, nil
}
```

### 2. Cache 缓存层（`cache.go`，可选）

```go
package infra

import (
    "fmt"
    "clomery/config"
    "github.com/redis/go-redis/v9"
)

// Cache 缓存层
type Cache struct {
    Redis *redis.Client
}

// NewCache 创建缓存层实例
func NewCache(cfg *config.Config) (*Cache, error) {
    rdb := redis.NewClient(&redis.Options{
        Addr:     fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port),
        Password: cfg.Redis.Password,
        DB:       cfg.Redis.DB,
    })

    return &Cache{
        Redis: rdb,
    }, nil
}
```

### 3. Client 客户端层（`client.go`，可选）

```go
package infra

import (
    "time"
)

// Client 外部服务客户端
type Client struct {
    // 可扩展：ExampleClient ExampleServiceClient
}

// NewClient 创建客户端层实例
// 从 config 中读取外部服务配置（需在 config.Config 中自定义配置字段）
func NewClient() (*Client, error) {
    return &Client{}, nil
}
```

### 4. 外部服务客户端示例（`postman_echo.go`）

```go
package infra

import (
    "context"
    "net/http"
    "time"
    "clomery/pkg/logx"
)

// PostmanEchoClient 客户端接口
type PostmanEchoClient interface {
    EchoPost(ctx context.Context, data map[string]interface{}) (*EchoResponse, error)
}

// postmanEchoClient 实现
type postmanEchoClient struct {
    baseURL    string
    httpClient *http.Client
}

// NewPostmanEchoClient 创建客户端
func NewPostmanEchoClient(baseURL string, timeout time.Duration) PostmanEchoClient {
    return &postmanEchoClient{
        baseURL: baseURL,
        httpClient: &http.Client{Timeout: timeout},
    }
}

// EchoPost 发送 POST 请求
func (c *postmanEchoClient) EchoPost(ctx context.Context, data map[string]interface{}) (*EchoResponse, error) {
    // 实现细节...
    logx.G(ctx).WithField("url", c.baseURL).Debug("调用外部服务")
    // ...
}
```

### 5. Provider 配置（`provider.go`）

```go
package infra

import "github.com/google/wire"

// ProviderSet 基础设施提供者集合
var ProviderSet = wire.NewSet(
    NewPersistence,
    NewTransactionManager,
    NewSlugGenerator,
    NewStorage,       // 对象存储驱动
    // NewCache,      // 可扩展：缓存层
    // NewClient,     // 可扩展：HTTP/gRPC 客户端
)
```

## 使用方式

### Repository 层

```go
// 构造函数注入 Persistence
func NewUserRepository(persistence *infra.Persistence) UserRepository {
    return &userRepository{db: persistence.DB}
}
```

### Service 层

```go
// 注入 Repository（推荐）
func NewUserService(userRepo repository.UserRepository) UserService {
    return &userService{
        userRepo: userRepo,
    }
}

// 如需使用缓存
func NewUserService(
    userRepo repository.UserRepository,
    cache *infra.Cache,
) UserService {
    return &userService{
        userRepo: userRepo,
        cache:    cache.Redis,
    }
}

// 如需调用外部服务
func NewEchoService(client *infra.Client) EchoService {
    return &echoService{
        echoClient: client.PostmanEcho,
    }
}
```

## 扩展新的基础设施

### 添加缓存层

1. 创建 `internal/infra/cache.go`
2. 定义 `Cache` 结构和 `NewCache` 函数
3. 在 `provider.go` 中添加 `NewCache`
4. 在需要的 Service 中注入 `*infra.Cache`

### 添加外部服务客户端

1. 创建 `internal/infra/client.go`
2. 定义 `Client` 结构和 `NewClient` 函数
3. 创建具体的客户端实现（如 `postman_echo.go`）
4. 在 `provider.go` 中添加 `NewClient`
5. 在需要的 Service 中注入 `*infra.Client`

### 添加消息队列

1. 创建 `internal/infra/mq.go`
2. 定义 `MessageQueue` 结构和 `NewMessageQueue` 函数
3. 在 `provider.go` 中添加 `NewMessageQueue`
4. 在需要的 Service 中注入 `*infra.MessageQueue`

## 设计原则

### 1. 单一职责

每个基础设施组件负责一类功能：
- `Persistence`：数据持久化
- `Cache`：缓存管理
- `Client`：外部服务调用

### 2. 依赖注入

所有基础设施通过 Wire 注入，不使用全局变量。

### 3. 接口抽象

外部服务客户端定义接口，便于测试和替换实现。

### 4. 配置驱动

所有基础设施配置从 `config.Config` 读取。

## 优势

- ✅ **清晰分层**：基础设施与业务逻辑分离
- ✅ **易于扩展**：添加新的基础设施组件不影响现有代码
- ✅ **便于测试**：可以轻松 mock 各个基础设施组件
- ✅ **统一管理**：所有基础设施在 infra 层统一管理
- ✅ **灵活注入**：Service 只注入需要的基础设施组件
- ✅ **类型安全**：通过接口和结构体保证类型安全

