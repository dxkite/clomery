# 开发流程

## 添加新功能模块（完整流程）

本项目采用 **DDD 风格的模块化架构**，添加新功能需要按模块组织代码。

### 1. 创建模块目录结构

**位置**: `internal/modules/{module}/`

```
internal/modules/product/
├── provider.go          # Wire 提供者
├── errors/              # 模块错误定义
│   └── errors.go
├── model/               # 数据模型
│   └── product.go
├── repository/          # 数据访问层
│   └── product_repository.go
└── service/             # 业务逻辑层
    └── product_service.go
```

同时创建 API 层目录（遵循 types.go / service.go / handler.go 模式）：

```
api/product/v1/
├── types.go             # DTO 定义
├── service.go           # ProductService 接口
└── handler.go           # ProductHandler + RegisterProductRoutes()
```

### 2. 定义 Model（PO）

**位置**: `internal/modules/{module}/model/product.go`

```go
package model

// Product 产品模型（PO）
type Product struct {
    ID          int64  `gorm:"primaryKey;autoIncrement" json:"id"`
    Name        string `gorm:"type:varchar(100);not null" json:"name"`
    Description string `gorm:"type:text" json:"description"`
    Price       int64  `gorm:"not null" json:"price"` // 单位：分
    Status      string `gorm:"type:varchar(20);default:'active'" json:"status"`
    CreatedAt   time.Time `json:"createdAt"`
    UpdatedAt   time.Time `json:"updatedAt"`
    DeletedAt   gorm.DeletedAt `gorm:"index" json:"deletedAt"`
}

func (Product) TableName() string {
    return "products"
}
```

**要点**：
- ID 使用 `int64`
- 状态字段使用 `string` 类型（字面量枚举）
- 包含时间戳字段（CreatedAt、UpdatedAt、DeletedAt）
- 实现 `TableName()` 方法指定表名

### 2.5. 定义模块错误

**位置**: `internal/modules/{module}/errors/errors.go`

```go
package errors

import "clomery/pkg/errorx"

// Product 模块错误定义

var (
    ErrProductNotFound      = errorx.NewNotFound("产品不存在")
    ErrProductAlreadyExists = errorx.NewConflict("产品已存在")
    ErrInvalidProductID     = errorx.NewInvalidParameter("无效的产品ID")
    ErrInvalidProductStatus = errorx.NewInvalidParameter("无效的产品状态")
)
```

**要点**：
- 使用 `Err` 前缀命名
- 使用 `errorx` 包的函数创建错误实例
- 错误信息简洁明了

### 3. 定义 API 层（types.go + service.go + handler.go）

#### types.go — DTO 定义

**位置**: `api/{module}/v1/types.go`

```go
package v1

// CreateProductReq 创建产品请求
type CreateProductReq struct {
    Name        string `json:"name" validate:"required,max=100"`
    Description string `json:"description,omitempty"`
    Price       int64  `json:"price" validate:"required,min=0"`
}

// UpdateProductReq 更新产品请求
type UpdateProductReq struct {
    ID          string  `json:"id,omitempty"`
    Name        string  `json:"name,omitempty" validate:"omitempty,max=100"`
    Description string  `json:"description,omitempty"`
    Price       *int64  `json:"price,omitempty" validate:"omitempty,min=0"`
    Status      *string `json:"status,omitempty" validate:"omitempty,oneof=active disabled"`
}

// Product 产品响应
type Product struct {
    ID          string `json:"id,omitempty"`
    Name        string `json:"name,omitempty"`
    Description string `json:"description,omitempty"`
    Price       int64  `json:"price,omitempty"`
    Status      string `json:"status,omitempty"`
}

// 产品状态枚举
const (
    ProductStatusActive   = "active"
    ProductStatusDisabled = "disabled"
)
```

**要点**：
- 使用 `validate` 标签进行参数校验，**不使用 `binding` 标签**
- JSON 标签使用 `omitempty`
- 响应 DTO 的 ID 使用 `string` 类型
- 状态枚举定义在 types.go 中

#### service.go — 接口定义

**位置**: `api/{module}/v1/service.go`

```go
package v1

import "context"

// ProductService 产品服务接口
type ProductService interface {
    CreateProduct(ctx context.Context, req *CreateProductReq) (*Product, error)
    GetProduct(ctx context.Context, req *GetProductReq) (*Product, error)
    UpdateProduct(ctx context.Context, req *UpdateProductReq) (*Product, error)
    DeleteProduct(ctx context.Context, req *DeleteProductReq) error
    ListProducts(ctx context.Context, req *ListProductsReq) (*ListProductsResp, error)
}
```

#### handler.go — Handler + 路由注册

**位置**: `api/{module}/v1/handler.go`

```go
package v1

import (
    "clomery/pkg/errorx"
    "clomery/pkg/logx"
    "clomery/pkg/response"
    "github.com/gin-gonic/gin"
)

// ProductHandler 产品处理器
type ProductHandler struct {
    productService ProductService
}

// NewProductHandler 创建产品处理器
func NewProductHandler(productService ProductService) *ProductHandler {
    return &ProductHandler{
        productService: productService,
    }
}

// CreateProduct 创建产品
func (h *ProductHandler) CreateProduct(c *gin.Context) {
    var req CreateProductReq
    if err := c.ShouldBindJSON(&req); err != nil {
        logx.G(c).WithError(err).Error("参数校验失败")
        response.Error(c.Writer, errorx.InvalidParameter(err))
        return
    }

    product, err := h.productService.CreateProduct(c, &req)
    if err != nil {
        response.Error(c.Writer, err)
        return
    }

    response.Success(c.Writer, product)
}

// RegisterProductRoutes 注册产品路由
func RegisterProductRoutes(v1Group *gin.RouterGroup, productService ProductService) {
    h := NewProductHandler(productService)
    productGroup := v1Group.Group("/products")
    {
        productGroup.POST("", h.CreateProduct)
        productGroup.GET("/:id", h.GetProduct)
        productGroup.PUT("/:id", h.UpdateProduct)
        productGroup.DELETE("/:id", h.DeleteProduct)
        productGroup.GET("", h.ListProducts)
    }
}
```

### 4. 实现 Repository 层

**位置**: `internal/modules/{module}/repository/product_repository.go`

```go
package repository

import (
    "context"
    "clomery/internal/infra"
    "clomery/internal/modules/product/errors"
    "clomery/internal/modules/product/model"
    "clomery/pkg/errorx"
    "gorm.io/gorm"
)

// ProductRepository 产品仓储接口
type ProductRepository interface {
    Create(ctx context.Context, product *model.Product) error
    GetByID(ctx context.Context, productID int64) (*model.Product, error)
    Update(ctx context.Context, product *model.Product) error
    Delete(ctx context.Context, productID int64) error
    List(ctx context.Context, offset, limit int) ([]*model.Product, int64, error)
}

// productRepository 产品仓储实现
type productRepository struct {
    db *gorm.DB
}

// NewProductRepository 创建产品仓储
func NewProductRepository(persistence *infra.Persistence) ProductRepository {
    return &productRepository{db: persistence.DB}
}

// GetByID 根据ID获取产品
func (r *productRepository) GetByID(ctx context.Context, productID int64) (*model.Product, error) {
    var product model.Product
    if err := r.db.WithContext(ctx).Where("id = ?", productID).First(&product).Error; err != nil {
        if err == gorm.ErrRecordNotFound {
            return nil, errors.ErrProductNotFound  // 使用模块错误
        }
        return nil, errorx.System(err)
    }
    return &product, nil
}
```

### 5. 实现 Service 层

**位置**: `internal/modules/{module}/service/product_service.go`

```go
package service

import (
    "context"
    v1 "clomery/api/product/v1"
    "clomery/internal/modules/product/model"
    "clomery/internal/modules/product/repository"
    "clomery/pkg/errorx"
    "clomery/pkg/xid"
)

// productService 产品服务实现
type productService struct {
    productRepo repository.ProductRepository
}

// NewProductService 创建产品服务
func NewProductService(productRepo repository.ProductRepository) v1.ProductService {
    return &productService{productRepo: productRepo}
}

// CreateProduct 创建产品
func (s *productService) CreateProduct(ctx context.Context, req *v1.CreateProductReq) (*v1.Product, error) {
    product := &model.Product{
        Name:        req.Name,
        Description: req.Description,
        Price:       req.Price,
        Status:      v1.ProductStatusActive,
    }

    if err := s.productRepo.Create(ctx, product); err != nil {
        return nil, err
    }

    return &v1.Product{
        ID:          xid.FormatID(product.ID),
        Name:        product.Name,
        Description: product.Description,
        Price:       product.Price,
        Status:      product.Status,
    }, nil
}
```

### 6. 配置模块 Provider

**位置**: `internal/modules/{module}/provider.go`

```go
package product

import (
    v1 "clomery/api/product/v1"
    "clomery/internal/modules/product/repository"
    "clomery/internal/modules/product/service"
    "github.com/google/wire"
)

var ProviderSet = wire.NewSet(
    repository.NewProductRepository,
    service.NewProductService,
    NewModule,
)

// Module 结构
type Module struct {
    ProductService v1.ProductService
}

func NewModule(productService v1.ProductService) *Module {
    return &Module{
        ProductService: productService,
    }
}
```

### 7. 更新 internal/provider.go

**位置**: `internal/provider.go`

```go
package internal

import (
    "clomery/internal/infra"
    "clomery/internal/middleware"
    "clomery/internal/modules/article"
    articlebackend "clomery/internal/modules/article/backend"
    articlefrontend "clomery/internal/modules/article/frontend"
    "clomery/internal/modules/upload"
    "clomery/internal/modules/user"
    "clomery/internal/modules/product"  // 新增
    "github.com/google/wire"
)

var ProviderSet = wire.NewSet(
    infra.ProviderSet,
    middleware.ProviderSet,
    user.ProviderSet,
    upload.ProviderSet,
    article.SharedProviderSet,
    articlefrontend.ProviderSet,
    articlebackend.ProviderSet,
    product.ProviderSet,  // 新增
)
```

### 8. 注册路由

**位置**: `internal/app/backend.go` 的 `BackendApp.Bootstrap` 方法。把新模块加入 `BackendApp` 的字段与构造函数参数，在 `Bootstrap` 的 `a.modules = []any{...}` 和路由注册处分别追加。

```go
type BackendApp struct {
    cfg             *config.Config
    userModule      *user.Module
    uploadModule    *upload.Module
    articleModule   *articlebackend.Module
    productModule   *product.Module            // 新增
    middlewares     *middleware.Middlewares
    adminFileSystem web.AdminFileSystem

    modules []any
    server  *http.Server
}

func NewBackendApp(
    cfg *config.Config,
    userModule *user.Module,
    uploadModule *upload.Module,
    articleModule *articlebackend.Module,
    productModule *product.Module,             // 新增：Wire 注入
    middlewares *middleware.Middlewares,
    adminFileSystem web.AdminFileSystem,
) *BackendApp {
    return &BackendApp{cfg: cfg, userModule: userModule, uploadModule: uploadModule,
        articleModule: articleModule, productModule: productModule,
        middlewares: middlewares, adminFileSystem: adminFileSystem}
}

func (a *BackendApp) Bootstrap(ctx context.Context) error {
    a.modules = []any{a.userModule, a.uploadModule, a.articleModule, a.productModule} // 新增
    if err := bootstrapModules(ctx, a.modules); err != nil {
        return err
    }

    router := newGinEngine(a.cfg)
    router.Use(a.middlewares.Recovery, a.middlewares.Logger, a.middlewares.CORS,
        a.middlewares.Locale, a.middlewares.Authorize)

    v1Group := router.Group("/api/v1")
    v1user.RegisterAuthRoutes(v1Group, a.userModule.AuthService)
    v1user.RegisterRoleRoutes(v1Group, a.userModule.RoleService)
    v1user.RegisterUserRoutes(v1Group, a.userModule.UserService)
    v1upload.RegisterUploadRoutes(v1Group, a.uploadModule.UploadService, a.uploadModule.ChunkUploadService)
    v1article.RegisterAdminAPIRoutes(v1Group, a.articleModule.AdminAPIService)
    v1product.RegisterProductRoutes(v1Group, a.productModule.ProductService) // 新增

    mux := http.NewServeMux()
    mux.Handle("/api/", router)
    mux.Handle("/", http.FileServer(a.adminFileSystem))

    addr := fmt.Sprintf("%s:%d", a.cfg.Server.Backend.Host, a.cfg.Server.Backend.Port)
    a.server = &http.Server{Addr: addr, Handler: mux}
    return nil
}
```

**注意**：
- 如果新模块的路由是公开的（无需授权），则在 `internal/app/frontend.go` 的 `FrontendApp.Bootstrap` 中注册。
- 模块若需要事件订阅 / 后台任务，给其 `Module` 类型实现 `Bootstrap(ctx) error`（详见 [15-LIFECYCLE.md](15-LIFECYCLE.md)），**不要**把副作用写到 `NewModule`。

### 9. 生成 Wire 代码

```bash
go generate ./...
```

### 10. 更新数据库迁移

更新 `internal/app/migrate_app.go` 中的 `AutoMigrate` 方法，添加新模型：

```go
func (a *MigrateApp) AutoMigrate(ctx context.Context) error {
    db := a.persistence.DB
    return db.AutoMigrate(
        // ... 已有模型
        &productmodel.Product{},   // 新增产品模型
    )
}
```

然后运行迁移命令：

```bash
go run . auto-migrate
```

### 11. 测试验证

```bash
# 编译
go build ./...

# 数据库迁移
go run . auto-migrate

# 运行服务器
go run . server

# 测试接口（管理端在 Backend :8081）
curl -X POST http://localhost:8081/api/v1/products \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{"name":"测试产品","price":9900}'
```

## 数据库迁移策略

### 开发环境：使用 auto-migrate

```bash
# 自动创建/更新表结构
go run . auto-migrate

# 创建初始管理员用户
go run . create-root
```

**auto-migrate 支持的操作**：
- 创建新表
- 添加新字段
- 添加索引
- 修改字段类型（部分情况）

**不支持**：
- 删除字段（需要手动 SQL）
- 重命名字段（需要手动 SQL）

### 生产环境：使用 SQL 脚本

```bash
# 1. 备份数据库
mysqldump -u root -p go_api_template > backup.sql

# 2. 执行迁移脚本
mysql -u root -p < scripts/migrations/001_add_products.sql

# 3. 验证迁移
mysql -u root -p -e "SHOW TABLES FROM go_api_template;"
```

## 快速检查清单

- [ ] 模块目录结构已创建（`internal/modules/{module}/`）
- [ ] API 层目录已创建（`api/{module}/v1/`），遵循 types.go / service.go / handler.go 模式
- [ ] DTO 仅使用 `json`/`form`/`validate` 标签，不使用 `binding` 标签
- [ ] Model 定义（PO）
- [ ] 模块错误定义（`errors/errors.go`）
- [ ] API 层定义（types.go + service.go + handler.go）
- [ ] Repository 接口和实现
- [ ] Service 实现
- [ ] 模块 Provider 已创建（包含 Module 结构）
- [ ] internal/provider.go 已更新
- [ ] 路由已注册（`internal/app/backend.go` 或 `internal/app/frontend.go`）
- [ ] Wire 代码已生成（`go generate ./...`）
- [ ] **数据库迁移已完成（auto-migrate 或 SQL 脚本）**
- [ ] 测试验证通过（API 接口可正常访问）
- [ ] 代码编译通过（`go build ./...`）
