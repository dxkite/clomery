# 事务管理规范

本文档说明如何在 Service 层使用事务管理器 `TransactionManager` 来控制跨多个 Repository 的事务操作。

## 设计思路

### 核心原则

- **Service 层控制事务**：事务的开启、提交、回滚由 Service 层通过 `TransactionManager` 显式控制
- **Repository 层透明**：Repository 不感知事务，只负责数据操作，自动使用 Context 中的事务
- **自动提交/回滚**：利用 GORM 的 `db.Transaction` 自动处理事务状态
- **Context 传递事务**：事务通过 Context 传递，TxPool 在 SQL 驱动层透明路由

### 架构图

```
Service Layer (控制事务)
    ↓
TransactionManager.Transaction(func(context.Context) error)
    ↓
将 *sql.Tx 存入 Context         ← 事务上下文
    ↓
Repository.Method(ctx, ...)    ← 直接使用原有 Repository 实例
    ↓
TxPool 自动路由到事务连接        ← SQL 驱动层透明注入，无需改动 Repository
    ↓
Repository Operations          ← 自动在事务中执行
    ↓
返回 error 或 nil
    ↓
自动回滚或提交
```

### 数据流

```mermaid
sequenceDiagram
    participant S as Service
    participant TM as TransactionManager
    participant CTX as Context
    participant R as Repository
    participant TP as TxPool
    participant DB as Database

    S->>TM: Transaction(ctx, func)
    TM->>DB: db.Transaction(func(tx))
    DB->>TM: 创建事务连接 *sql.Tx
    TM->>CTX: WithTx(ctx, sqlTx)
    TM->>S: 调用回调函数(txCtx)
    S->>R: articleRepo.Create(txCtx, ...)
    R->>TP: r.db.WithContext(txCtx).Create(...)
    TP->>CTX: GetTx(txCtx)
    CTX->>TP: 返回 *sql.Tx
    TP->>DB: 通过 *sql.Tx 执行 SQL
    S->>R: tagRepo.AddTags(txCtx, ...)
    R->>TP: 自动使用同一 *sql.Tx
    S->>TM: return nil
    TM->>DB: 提交事务
```

## 核心 API

### TransactionManager 接口

```go
type TransactionManager interface {
    // Transaction 在事务中执行函数
    // 如果 fn 返回 error，事务会自动回滚
    // 如果 fn 返回 nil，事务会自动提交
    Transaction(ctx context.Context, fn func(context.Context) error) error
}
```

### 实现原理

#### 1. 事务管理器 (`pkg/database/transaction.go`)

支持两种路径：

- **无事务**：开启新事务，提取 `*sql.Tx` 存入 context，fn 返回 nil 提交，返回 error 回滚。
- **已有事务（嵌套）**：借助 GORM SavePoint 机制创建保存点，fn 返回 error 时仅回滚到保存点，外层事务不受影响。

```go
func (tm *transactionManager) Transaction(ctx context.Context, fn func(context.Context) error) error {
    if sqlTx, ok := GetTx(ctx); ok {
        // 已在事务中：触发 GORM 的 SavePoint/RollbackTo 路径
        session := tm.db.WithContext(ctx)
        session.Statement.ConnPool = sqlTx
        return session.Transaction(func(_ *gorm.DB) error {
            return fn(ctx)
        })
    }

    return tm.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
        sqlTx, ok := tx.Statement.ConnPool.(*sql.Tx)
        if !ok {
            return fmt.Errorf("database: expected *sql.Tx in ConnPool, got %T", tx.Statement.ConnPool)
        }
        return fn(WithTx(ctx, sqlTx))
    })
}
```

#### 2. Context 辅助函数与 TxPool (`pkg/database/plugin.go`)

```go
type TxKey struct{}

// WithTx 将 *sql.Tx 存入 Context
func WithTx(ctx context.Context, tx *sql.Tx) context.Context {
    return context.WithValue(ctx, TxKey{}, tx)
}

// GetTx 从 Context 获取 *sql.Tx
func GetTx(ctx context.Context) (*sql.Tx, bool) {
    tx, ok := ctx.Value(TxKey{}).(*sql.Tx)
    return tx, ok
}

// TxPool 包装 *sql.DB，在 SQL 驱动层透明注入事务。
// Repository 无需任何修改，r.db.WithContext(txCtx).XXX() 自动路由到事务连接。
type TxPool struct{ *sql.DB }

func (p *TxPool) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
    if tx, ok := GetTx(ctx); ok {
        return tx.ExecContext(ctx, query, args...)
    }
    return p.DB.ExecContext(ctx, query, args...)
}

// QueryContext / QueryRowContext / PrepareContext 同理
```

#### 3. 初始化 (`internal/infra/persistence.go`)

```go
func newDB(cfg *config.Config, log gormLogger.Interface) (*gorm.DB, error) {
    db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{Logger: log})
    if err != nil {
        return nil, err
    }

    sqlDB, err := db.DB()
    if err != nil {
        return nil, err
    }

    // 替换为 TxPool：在 SQL 驱动层透明路由事务连接
    db.ConnPool = database.NewTxPool(sqlDB)

    return db, nil
}
```

### 使用方法

```go
err := txManager.Transaction(ctx, func(txCtx context.Context) error {
    // 直接使用现有的 Repository 实例，无需重新创建
    // Repository 会自动从 txCtx 中获取事务连接

    if err := s.articleRepo.Create(txCtx, article); err != nil {
        return err  // 返回 error 会自动回滚
    }

    if err := s.articleRepo.AddTags(txCtx, articleID, tagIDs); err != nil {
        return err  // 返回 error 会自动回滚
    }

    return nil  // 返回 nil 会自动提交
})
```

### 关键优势

1. **简化代码**：无需在事务中重新创建 Repository，直接使用 Service 中的实例
2. **驱动层透明**：TxPool 在 SQL 驱动层拦截，Repository 完全无感知
3. **嵌套事务支持**：借助 GORM 原生 SavePoint 机制，嵌套调用 Transaction 安全回滚到保存点
4. **标准库类型**：context 中存储 `*sql.Tx`，无 GORM 内部依赖

## 使用场景

### 场景 1：创建主记录并关联子记录

**示例：创建文章并添加标签**

```go
func (s *adminAPIService) CreateArticle(ctx context.Context, req *v1.CreateArticleReq) (*v1.AdminArticle, error) {
    // ==================== 事务前：数据验证和准备（不持有数据库锁） ====================

    categoryID, err := xid.ParseID(req.CategoryID)
    if err != nil {
        return nil, err
    }

    article := &model.Article{
        Title:      req.Title,
        Slug:       req.Slug,
        Content:    req.Content,
        CategoryID: categoryID,
        Status:     req.Status,
    }

    tagIDs := parseTagIDs(req.TagIDs)

    // ==================== 事务中：仅执行数据库写操作（尽量缩短事务周期） ====================

    var createdArticle *model.Article
    err = s.txManager.Transaction(ctx, func(txCtx context.Context) error {
        if err := s.articleRepo.Create(txCtx, article); err != nil {
            return err
        }

        if len(tagIDs) > 0 {
            if err := s.articleRepo.AddTags(txCtx, article.ID, tagIDs); err != nil {
                return err
            }
        }

        createdArticle = article
        return nil
    })

    if err != nil {
        return nil, err
    }

    // ==================== 事务后：查询关联数据用于返回响应 ====================

    category, _ := s.categoryRepo.GetByID(ctx, createdArticle.CategoryID)
    tags, _ := s.articleRepo.GetTagsByArticleID(ctx, createdArticle.ID)

    return toAdminArticle(createdArticle, category, tags), nil
}
```

### 场景 2：更新主记录并重建关联

**示例：更新文章并重新关联标签**

```go
func (s *adminAPIService) UpdateArticle(ctx context.Context, req *v1.UpdateArticleReq) (*v1.AdminArticle, error) {
    // ==================== 事务前：数据验证和准备（不持有数据库锁） ====================

    articleID, _ := xid.ParseID(req.ID)

    article, err := s.articleRepo.GetByID(ctx, articleID)
    if err != nil {
        return nil, err
    }

    article.Title = req.Title
    article.Content = req.Content

    tagIDs := parseTagIDs(req.TagIDs)

    // ==================== 事务中：仅执行数据库写操作（尽量缩短事务周期） ====================

    err = s.txManager.Transaction(ctx, func(txCtx context.Context) error {
        if err := s.articleRepo.Update(txCtx, article); err != nil {
            return err
        }

        if req.TagIDs != nil {
            if err := s.articleRepo.RemoveTags(txCtx, articleID); err != nil {
                return err
            }

            if len(tagIDs) > 0 {
                if err := s.articleRepo.AddTags(txCtx, articleID, tagIDs); err != nil {
                    return err
                }
            }
        }

        return nil
    })

    if err != nil {
        return nil, err
    }

    // ==================== 事务后：查询关联数据用于返回响应 ====================

    category, _ := s.categoryRepo.GetByID(ctx, article.CategoryID)
    tags, _ := s.articleRepo.GetTagsByArticleID(ctx, articleID)

    return toAdminArticle(article, category, tags), nil
}
```

### 场景 3：删除主记录并清理关联

**示例：删除文章并删除标签关联**

```go
func (s *adminAPIService) DeleteArticle(ctx context.Context, req *v1.DeleteArticleReq) error {
    articleID, _ := xid.ParseID(req.ID)

    _, err := s.articleRepo.GetByID(ctx, articleID)
    if err != nil {
        return err
    }

    return s.txManager.Transaction(ctx, func(txCtx context.Context) error {
        if err := s.articleRepo.RemoveTags(txCtx, articleID); err != nil {
            return err
        }

        return s.articleRepo.Delete(txCtx, articleID)
    })
}
```

### 场景 4：跨模块事务操作

**示例：创建订单并扣减库存**

```go
func (s *orderService) CreateOrder(ctx context.Context, req *CreateOrderReq) (*Order, error) {
    // ==================== 事务前：数据验证和准备（不持有数据库锁） ====================

    for _, item := range req.Items {
        product, err := s.productRepo.GetByID(ctx, item.ProductID)
        if err != nil {
            return nil, err
        }
        if product.Stock < item.Quantity {
            return nil, errors.New("库存不足")
        }
    }

    order := &model.Order{
        UserID:      req.UserID,
        TotalAmount: calculateTotal(req.Items),
        Status:      "pending",
    }

    // ==================== 事务中：仅执行数据库写操作（尽量缩短事务周期） ====================

    var createdOrder *model.Order
    err := s.txManager.Transaction(ctx, func(txCtx context.Context) error {
        for _, item := range req.Items {
            product, err := s.productRepo.GetByID(txCtx, item.ProductID)
            if err != nil {
                return err
            }

            if product.Stock < item.Quantity {
                return errors.New("库存不足")
            }

            product.Stock -= item.Quantity
            if err := s.productRepo.Update(txCtx, product); err != nil {
                return err
            }
        }

        if err := s.orderRepo.Create(txCtx, order); err != nil {
            return err
        }

        for _, item := range req.Items {
            orderItem := &model.OrderItem{
                OrderID:   order.ID,
                ProductID: item.ProductID,
                Quantity:  item.Quantity,
                Price:     item.Price,
            }
            if err := s.orderRepo.CreateItem(txCtx, orderItem); err != nil {
                return err
            }
        }

        createdOrder = order
        return nil
    })

    if err != nil {
        return nil, err
    }

    return toOrderDTO(createdOrder), nil
}
```

### 场景 5：嵌套事务（SavePoint）

当 Service A 调用 Service B，两者都使用 `txManager.Transaction` 时，内层自动降级为 SavePoint，内层失败只回滚到保存点，不影响外层：

```go
func (s *serviceA) DoSomething(ctx context.Context) error {
    return s.txManager.Transaction(ctx, func(txCtx context.Context) error {
        if err := s.repoA.Create(txCtx, dataA); err != nil {
            return err
        }

        // 调用 serviceB，内部也调用 Transaction
        // txCtx 已携带 *sql.Tx，内层触发 SavePoint 而非新事务
        if err := s.serviceB.DoSomething(txCtx); err != nil {
            // 内层回滚到 SavePoint，外层事务继续
            return err
        }

        return nil
    })
}
```

## Service 层依赖注入

### 添加 TransactionManager 依赖

```go
type adminAPIService struct {
    txManager    database.TransactionManager
    articleRepo  repository.ArticleRepository
    categoryRepo repository.CategoryRepository
    tagRepo      repository.TagRepository
    slugGenerator infra.SlugGenerator
}

func NewAdminAPIService(
    txManager database.TransactionManager,
    articleRepo repository.ArticleRepository,
    categoryRepo repository.CategoryRepository,
    tagRepo repository.TagRepository,
    slugGenerator infra.SlugGenerator,
) v1.AdminAPIService {
    return &adminAPIService{
        txManager:     txManager,
        articleRepo:   articleRepo,
        categoryRepo:  categoryRepo,
        tagRepo:       tagRepo,
        slugGenerator: slugGenerator,
    }
}
```

### Wire 配置

在模块的 `provider.go` 中提供事务管理器：

```go
// internal/infra/provider.go
func NewTransactionManager(persistence *Persistence) database.TransactionManager {
    return database.NewTransactionManager(persistence.DB)
}

var ProviderSet = wire.NewSet(
    NewPersistence,
    NewTransactionManager,
    NewSlugGenerator,
)
```

## 最佳实践

### ✅ 推荐做法

1. **事务范围最小化**

```go
// ✅ 只包含必要的写操作
err := txManager.Transaction(ctx, func(txCtx context.Context) error {
    return s.repo.Create(txCtx, data)
})

// 事务外执行查询
result, _ := s.repo.GetByID(ctx, id)
```

2. **及时返回错误**

```go
// ✅ 任何错误都立即返回，触发自动回滚
err := txManager.Transaction(ctx, func(txCtx context.Context) error {
    if err := step1(txCtx); err != nil {
        return err  // 自动回滚
    }

    if err := step2(txCtx); err != nil {
        return err  // 自动回滚
    }

    return nil  // 自动提交
})
```

3. **使用临时变量传递结果**

```go
// ✅ 通过闭包变量传递事务内创建的数据
var createdID int64

err := txManager.Transaction(ctx, func(txCtx context.Context) error {
    entity := &model.Entity{Name: "test"}

    if err := s.repo.Create(txCtx, entity); err != nil {
        return err
    }

    createdID = entity.ID
    return nil
})
```

4. **始终使用事务 Context**

```go
// ✅ 在事务回调中，所有 Repository 操作都使用 txCtx
err := txManager.Transaction(ctx, func(txCtx context.Context) error {
    // 使用 txCtx，不是 ctx
    if err := s.repo.Create(txCtx, data); err != nil {
        return err
    }
    return nil
})
```

### ❌ 错误做法

1. **事务中包含耗时操作**

```go
// ❌ 不要在事务中调用外部 API
err := txManager.Transaction(ctx, func(txCtx context.Context) error {
    result, err := externalAPI.Call(ctx)  // ❌ 长时间占用数据库连接
    if err != nil {
        return err
    }
    return s.repo.Create(txCtx, result)
})

// ✅ 先调用外部 API，再开启事务
result, err := externalAPI.Call(ctx)
if err != nil {
    return err
}

err = txManager.Transaction(ctx, func(txCtx context.Context) error {
    return s.repo.Create(txCtx, result)
})
```

2. **单个操作使用事务**

```go
// ❌ 单个操作不需要事务
err := txManager.Transaction(ctx, func(txCtx context.Context) error {
    return s.repo.Create(txCtx, data)
})

// ✅ 直接调用 Repository
err := s.repo.Create(ctx, data)
```

3. **只读操作使用事务**

```go
// ❌ 查询操作不需要事务
err := txManager.Transaction(ctx, func(txCtx context.Context) error {
    result, err := s.repo.GetByID(txCtx, id)
    _ = result
    return err
})

// ✅ 直接查询
result, err := s.repo.GetByID(ctx, id)
```

4. **使用原始 Context 而非事务 Context**

```go
// ❌ 在事务回调中使用原始 ctx，不会在事务中执行
err := txManager.Transaction(ctx, func(txCtx context.Context) error {
    if err := s.repo.Create(ctx, data); err != nil {  // ❌ ctx，不是 txCtx
        return err
    }
    return nil
})

// ✅ 使用事务 Context (txCtx)
err := txManager.Transaction(ctx, func(txCtx context.Context) error {
    if err := s.repo.Create(txCtx, data); err != nil {
        return err
    }
    return nil
})
```

## 注意事项

### 1. 错误处理

- 事务回调中返回任何 `error` 都会触发**自动回滚**
- 返回 `nil` 会触发**自动提交**
- 无需手动调用 `Commit()` 或 `Rollback()`

### 2. 嵌套事务

- 支持嵌套调用 `Transaction`：内层检测到 context 已有 `*sql.Tx`，自动走 GORM SavePoint 路径
- 内层失败只回滚到保存点，外层事务不受影响，可继续执行或整体回滚

### 3. 事务隔离级别

- 使用数据库默认隔离级别（通常是 `REPEATABLE READ`）
- 如需修改，在数据库配置层设置

### 4. 死锁预防

- 保持事务简短
- 按固定顺序访问表和行
- 避免在事务中执行用户交互或外部调用

### 5. 长事务风险

- 长事务会占用数据库连接，可能导致锁等待和死锁
- 建议事务执行时间控制在 **100ms 以内**

### 6. Context 取消

- 事务会自动使用传入的 `context.Context`
- 如果 context 被取消，事务会回滚

## 核心代码文件

- `pkg/database/plugin.go` — TxKey、WithTx、GetTx、TxPool（SQL 驱动层透明注入）
- `pkg/database/transaction.go` — TransactionManager 接口与实现（含 SavePoint 嵌套支持）
- `internal/infra/persistence.go` — NewTxPool 挂载到 db.ConnPool
- `internal/infra/transaction.go` — 提供 TransactionManager 实例（Wire）
